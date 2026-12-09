package kms

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	kmssdk "github.com/alibabacloud-go/kms-20160120/v3/client"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibabacloud-kms-agent/internal/conf"
	"github.com/aliyun/alibabacloud-kms-agent/internal/logger"
	"github.com/aliyun/alibabacloud-kms-agent/internal/useragent"
	mauthconfig "github.com/aliyun/alibabacloud-kms-agent/pkg/mauth/config"
	"github.com/aliyun/credentials-go/credentials"
	"github.com/aliyun/credentials-go/credentials/providers"
)

const (
	InstanceGatewayDomainSuffix = "cryptoservice.kms.aliyuncs.com"
)

type KeyManagementService struct {
	cloudNativeIdentitySMClient SMInterface
	ramIdentitySMClient         SMInterface
	config                      *openapi.Config
	cloudNativeAuthType         string
}

func NewKeyManagementService(cfg conf.KmsConfig, lw logger.Wrapper) (*KeyManagementService, error) {

	var kmsServiceManagement = &KeyManagementService{}

	config := &openapi.Config{
		RegionId:       tea.String(*cfg.Region),
		ReadTimeout:    tea.Int(3 * 1000),
		ConnectTimeout: tea.Int(3 * 1000),
		Protocol:       tea.String("https"),
		UserAgent:      tea.String(useragent.GetUserAgent()),
	}

	if *cfg.Endpoint != "" {
		config.Endpoint = tea.String(*cfg.Endpoint)
	}

	if *cfg.Endpoint != "" && strings.HasSuffix(*cfg.Endpoint, InstanceGatewayDomainSuffix) {
		if *cfg.CaFilePath != "" {
			data, err := os.ReadFile(*cfg.CaFilePath)
			if err != nil {
				return nil, fmt.Errorf("open ca file fail:%w", err)
			}
			config.Ca = tea.String(string(data))
		} else {
			if ca, ok := RegionIdAndCaMap[*cfg.Region]; !ok {
				return nil, errors.New("instance gateway private CA not found")
			} else {
				config.Ca = tea.String(ca)
			}
		}
	}
	kmsServiceManagement.config = config

	// cloud native credential
	var cloudNativeSmClient SMInterface
	var err error
	if cfg.AuthMethod != nil {
		if _, ok := mauthconfig.CloudNativeAccessMethodMap[*cfg.AuthMethod]; ok {
			cloudNativeSmClient, err = NewSecretManagerClientWithBearer(config, cfg, lw)
			if err != nil {
				return nil, fmt.Errorf("create secret manager client with bearer failed: %w", err)
			}
			kmsServiceManagement.cloudNativeIdentitySMClient = cloudNativeSmClient
			kmsServiceManagement.cloudNativeAuthType = *cfg.AuthMethod
			return kmsServiceManagement, nil
		}
	}

	// 兼容 ACK 场景
	if cfg.Environment != nil && *cfg.Environment == "ACK" {
		cfg.AuthMethod = tea.String(mauthconfig.ACKOidcJwt)
		cloudNativeSmClient, err = NewSecretManagerClientWithBearer(config, cfg, lw)
		if err != nil {
			return nil, fmt.Errorf("create secret manager client with bearer failed: %w", err)
		}
		kmsServiceManagement.cloudNativeIdentitySMClient = cloudNativeSmClient
		kmsServiceManagement.cloudNativeAuthType = *cfg.AuthMethod
	}

	// RAM credential
	// default credentials: https://help.aliyun.com/zh/sdk/developer-reference/v2-manage-go-access-credentials?spm=a2c4g.11186623.help-menu-262060.d_1_9_1_2.33a45c4fAoE9MW&scm=20140722.H_2579531._.OR_help-T_cn~zh-V_1#3ca299f04bw3c
	var ramIdentitySMClient SMInterface
	var credentialClient credentials.Credential
	var remoteRoleArn string
	if cfg.RemoteRoleArn != nil && *cfg.RemoteRoleArn != "" {
		remoteRoleArn = *cfg.RemoteRoleArn
	} else {
		remoteRoleArn = os.Getenv("KMS_AGENT_REMOTE_ROLE_ARN")
	}

	if remoteRoleArn == "" {
		credentialClient, err = credentials.NewCredential(nil)
	} else {
		// ACK 部署场景
		baseProvider := providers.NewDefaultCredentialsProvider()
		regionId := ""
		if cfg.Region != nil {
			regionId = *cfg.Region
		}
		ramRoleProvider, e := providers.NewRAMRoleARNCredentialsProviderBuilder().
			WithCredentialsProvider(baseProvider).
			WithRoleArn(remoteRoleArn).
			WithStsRegionId(regionId).
			Build()
		err = e
		credentialClient = credentials.FromCredentialsProvider("default", ramRoleProvider)
	}
	if err != nil {
		return nil, fmt.Errorf("create credential failed: %w", err)
	}
	config.Credential = credentialClient
	ramIdentitySMClient, err = newSecretManagerClient(config)
	if err != nil {
		return nil, fmt.Errorf("create secret manager client failed: %w", err)
	}
	kmsServiceManagement.ramIdentitySMClient = ramIdentitySMClient

	return kmsServiceManagement, nil
}

func (kms *KeyManagementService) GetSecretInfo(ctx context.Context, secretId, versionId, versionStage string) (string, error) {
	getSecretRequest := &kmssdk.GetSecretValueRequest{
		FetchExtendedConfig: tea.Bool(true),
		SecretName:          tea.String(secretId),
		VersionStage:        tea.String(versionStage),
		VersionId:           tea.String(versionId),
	}

	var ret *kmssdk.GetSecretValueResponseBody
	var err error

	var aapArn string
	val := ctx.Value("AapArn")
	if strVal, ok := val.(string); ok && strVal != "" {
		aapArn = strVal
	}

	// 指定 aap 肯定用云原生方式
	if aapArn != "" {
		if kms.cloudNativeIdentitySMClient == nil {
			return "", errors.New("cloud native identity sm client is nil")
		}

		ret, err = kms.cloudNativeIdentitySMClient.GetSecretValue(ctx, getSecretRequest)
		if err != nil {
			return "", err
		}
		return ret.String(), nil
	}

	if kms.ramIdentitySMClient != nil {
		ret, err = kms.ramIdentitySMClient.GetSecretValue(ctx, getSecretRequest)
		if err != nil {
			return "", err
		}
		return ret.String(), nil
	}

	ret, err = kms.cloudNativeIdentitySMClient.GetSecretValue(ctx, getSecretRequest)
	if err != nil {
		return "", err
	}

	return ret.String(), nil
}

func (kms *KeyManagementService) SelfCheck() error {

	var errs []error
	if kms.ramIdentitySMClient != nil {
		err := kms.ramIdentitySMClient.SelfCheck()
		if err != nil {
			errs = append(errs, fmt.Errorf("ramIdentitySMClient self check failed: %w", err))
		}
	}

	if kms.cloudNativeIdentitySMClient != nil {
		err := kms.cloudNativeIdentitySMClient.SelfCheck()
		if err != nil {
			errs = append(errs, fmt.Errorf("cloudNativeIdentitySMClient self check failed: %w", err))
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("kms self check failed: %w", errors.Join(errs...))
	}

	return nil
}

func (kms *KeyManagementService) GetCredentialType() string {

	var ret string

	if kms.cloudNativeIdentitySMClient != nil {
		ret = kms.cloudNativeAuthType
	}

	if kms.ramIdentitySMClient != nil {
		cred, _ := kms.config.Credential.GetCredential()
		if cred == nil {
			ret = fmt.Sprintf("%s & %s", ret, "")
		} else {
			ret = fmt.Sprintf("%s & %s", ret, *cred.Type)
		}
	}
	return ret
}

package kms

import (
	"context"
	"fmt"
	"os"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	kmssdk "github.com/alibabacloud-go/kms-20160120/v3/client"
	teautil "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibabacloud-kms-agent/internal/conf"
	"github.com/aliyun/alibabacloud-kms-agent/internal/logger"
	"github.com/aliyun/alibabacloud-kms-agent/internal/model"
	"github.com/aliyun/alibabacloud-kms-agent/pkg/mauth"
	mauthconfig "github.com/aliyun/alibabacloud-kms-agent/pkg/mauth/config"
)

const (
	ActionGetSecretValue = "GetSecretValue"
	ApiVersion20160102   = "2016-01-02"
)

type SecretManagerClientWithBearer struct {
	mauth           *mauth.MAuth
	commonApiConfig *openapi.Config
}

func NewSecretManagerClientWithBearer(openApiConfig *openapi.Config, cfg conf.KmsConfig, lw logger.Wrapper) (*SecretManagerClientWithBearer, error) {

	var authConfig = mauthconfig.AuthConfig{
		KmsEndpoint: *cfg.Endpoint,
		AuthMethod:  *cfg.AuthMethod,
	}
	// ecs, ack
	if cfg.AapArn != nil && *cfg.AapArn != "" {
		authConfig.AapArn = *cfg.AapArn
	}
	if cfg.TokenPath != nil && *cfg.TokenPath != "" {
		authConfig.TokenPath = *cfg.TokenPath
	}
	// client key
	if cfg.ClientKeyConfigPath != nil && *cfg.ClientKeyConfigPath != "" {
		authConfig.ClientKeyConfigPath = *cfg.ClientKeyConfigPath
	}
	if cfg.ClientKeyPasswordPath != nil && *cfg.ClientKeyPasswordPath != "" {
		authConfig.ClientKeyPasswordPath = *cfg.ClientKeyPasswordPath
	}

	// muti cloud
	if cfg.IDAASConfigPath != nil && *cfg.IDAASConfigPath != "" {
		authConfig.IdaasConfigPath = *cfg.IDAASConfigPath
	}

	if openApiConfig.Ca != nil && *openApiConfig.Ca != "" {
		authConfig.Ca = *openApiConfig.Ca
	}

	mauth, err := mauth.NewMAuth(authConfig, lw)
	if err != nil {
		return nil, fmt.Errorf("new mauth error: %w", err)
	}

	return &SecretManagerClientWithBearer{
		mauth:           mauth,
		commonApiConfig: openApiConfig,
	}, nil
}

/*
GetSecretValue
访问KMS 获取凭据
1. 使用 阿里云SDK
1. 签名
2. 使用 bearer token的 认证方式
3. 使用私钥
*/
func (sm *SecretManagerClientWithBearer) GetSecretValue(ctx context.Context, request *kmssdk.GetSecretValueRequest) (*kmssdk.GetSecretValueResponseBody, error) {

	var ret = new(kmssdk.GetSecretValueResponse)
	var err error
	for i := 0; i < 3; i++ {
		ret, err = sm.getSecretValue(ctx, request)
		if err == nil {
			break
		}

		sdkErr, ok := err.(*tea.SDKError)
		if !ok {
			break
		}

		// client key is deleted
		if *sdkErr.Code == "InvalidAccessKeyId.NotFound" {
			clearTokenErr := sm.mauth.ClearToken(ctx)
			if clearTokenErr != nil {
				return nil, fmt.Errorf("encountered InvalidAccessKeyId.NotFound[%v] and clear token error[%v]", sdkErr, clearTokenErr)
			}
			continue
		}

		// throttling or unexpected errors
		if *sdkErr.StatusCode == 429 || *sdkErr.StatusCode >= 500 {
			time.Sleep(time.Duration(getWaitTimeExponential(i+1) * int64(time.Millisecond)))
			continue
		} else {
			break
		}

	}

	if err != nil {
		if sdkErr, ok := err.(*tea.SDKError); ok {
			return nil, &model.ErrorResponse{StatusCode: *sdkErr.StatusCode, ErrorMsg: fmt.Sprintf("failed to get secret [%s]: %v", *request.SecretName, sdkErr.Error())}
		}
		return nil, err
	}
	return ret.Body, nil
}

func (sm *SecretManagerClientWithBearer) getSecretValue(ctx context.Context, request *kmssdk.GetSecretValueRequest) (*kmssdk.GetSecretValueResponse, error) {
	// 1. 获取认证令牌
	token, err := sm.mauth.GetToken(ctx)
	if err != nil || token == nil {
		return nil, fmt.Errorf("get token error: %w", err)
	}

	// 2. 构建签名参数， 进行签名
	queryParams, header, err := ExtractSignParams(request, token.TokenKeyId, ActionGetSecretValue)
	if err != nil {
		return nil, fmt.Errorf("extract sign params error: %w", err)
	}

	signature, err := Sign(queryParams, header, token.TokenValue)
	if err != nil {
		return nil, fmt.Errorf("sign error: %w", err)
	}

	// 复制原始配置并添加签名信息
	newOpenapiConfig := &openapi.Config{
		RegionId:       sm.commonApiConfig.RegionId,
		ReadTimeout:    sm.commonApiConfig.ReadTimeout,
		ConnectTimeout: sm.commonApiConfig.ConnectTimeout,
		Protocol:       sm.commonApiConfig.Protocol,
		Endpoint:       sm.commonApiConfig.Endpoint,
		Ca:             sm.commonApiConfig.Ca,
		UserAgent:      sm.commonApiConfig.UserAgent,
		BearerToken:    tea.String(signature),
	}
	kmsClient, err := kmssdk.NewClient(newOpenapiConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create sm client: %v", err)
	}

	// 把那些header 加到client 里去
	if kmsClient.Headers == nil {
		kmsClient.Headers = map[string]*string{}
	}
	for key, value := range header {
		kmsClient.Headers[key] = tea.String(value)
	}

	runtime := &teautil.RuntimeOptions{}
	runtime.Autoretry = tea.Bool(sdKAutoRetryEnabled(ctx))
	runtime.MaxAttempts = tea.Int(3)
	return kmsClient.GetSecretValueWithOptions(request, runtime)
}

func (sm *SecretManagerClientWithBearer) SelfCheck() error {
	token, err := sm.mauth.GetToken(context.Background())
	if err != nil {
		return err
	}

	if token == nil {
		return fmt.Errorf("token is nil")
	}

	_, _ = fmt.Fprintf(os.Stdout, "TokenType: %s, TokenKeyId: %s, ExpiresAt %s", token.TokenType, token.TokenKeyId, token.ExpiresAt.String())

	ctx := context.Background()
	_, err = sm.GetSecretValue(ctx, &kmssdk.GetSecretValueRequest{
		SecretName: tea.String(StartUpCheckSecretName),
	})
	if err == nil {
		return nil
	}
	if _, ok := err.(*model.ErrorResponse); ok {
		return nil
	}
	return fmt.Errorf("secret manager client self check falied: %w", err)
}

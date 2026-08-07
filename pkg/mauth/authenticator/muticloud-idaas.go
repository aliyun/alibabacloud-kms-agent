package authenticator

import (
	"context"
	"fmt"

	"github.com/aliyun/alibabacloud-kms-agent/pkg/mauth/utils"
	"github.com/cloud-idaas/idaas-go-core-sdk/config"
	"github.com/cloud-idaas/idaas-go-core-sdk/factory"
)

type MultiCloudIDaaSAuthenticator struct {
	IdaasConfigPath string
}

func (m *MultiCloudIDaaSAuthenticator) GetIdentity(ctx context.Context) (*Identity, error) {

	token, err := GetOauthToken(m.IdaasConfigPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get OAuth token: %v", err)
	}

	// 校验 JWT 格式
	if !utils.IsValidJWT(token) {
		return nil, fmt.Errorf("invalid JWT format")
	}

	// 构造身份信息
	identity := &Identity{
		IdentityType:  IdentityTypeJWT,
		IdentityValue: token,
	}
	return identity, nil
}

func GetOauthToken(idaasConfigPath string) (token string, err error) {
	// 加载配置
	reader := config.NewConfigReader()
	cfg, err := reader.LoadWithPriority(idaasConfigPath)
	if err != nil {
		return "", fmt.Errorf("failed to load config: %v", err)
	}

	// 初始化工厂
	factoryInstance := factory.GetInstance()
	err = factoryInstance.Initialize(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to initialize factory: %v", err)
	}

	// 获取凭证提供者
	provider, err := factoryInstance.CreateCredentialProvider()
	if err != nil {
		return "", fmt.Errorf("failed to create credential provider: %v", err)
	}

	// 获取访问令牌
	cred, err := provider.GetCredential()
	if err != nil {
		return "", fmt.Errorf("failed to get credential: %v", err)
	}

	return cred.GetAccessToken(), nil
}

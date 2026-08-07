package authenticator

import (
	"fmt"

	"github.com/aliyun/alibabacloud-kms-agent/pkg/mauth/utils"
)

const (
	ECSInstanceIdentity = "ECSInstanceIdentity"
	ACKOidcJwt          = "ACKOidcJwt"

	AwsEc2PKCS7           = "AwsEc2PKCS7"
	AwsEksOIDC            = "AwsEksOIDC"
	GcpVmOIDC             = "GcpVmOIDC"
	GcpGkeOIDC            = "GcpGkeOIDC"
	AzureVmOIDC           = "AzureVmOIDC"
	AzureAksOIDC          = "AzureAksOIDC"
	GenericKubernetesOIDC = "GenericKubernetesOIDC"

	IdentityTypePKCS7 = "PKCS7"
	IdentityTypeJWT   = "JWT"

	DefaultACKTokenPath = "/var/run/secrets/kubernetes.io/serviceaccount/token"
)

type Config struct {
	// Must
	AuthMethod string
	// ACKOidcJwt config
	TokenPath string
	// MutiCloud
	IdaasConfigPath string
}

// ValidateConfig 验证配置参数是否合法
func (c *Config) ValidateConfig() error {
	switch c.AuthMethod {
	case ECSInstanceIdentity:
	case ACKOidcJwt:
		// // 检查 JWT 文件是否存在且格式合法
		if c.TokenPath != "" {
			if !utils.IsValidJWTFile(c.TokenPath) {
				return fmt.Errorf("token file does not exist or has invalid JWT format: %s", c.TokenPath)
			}
		}
	case AwsEc2PKCS7, AwsEksOIDC, GcpVmOIDC, GcpGkeOIDC, AzureVmOIDC, AzureAksOIDC, GenericKubernetesOIDC:
		if c.IdaasConfigPath == "" {
			return fmt.Errorf("idaas config file does not exist or has invalid format: %s", c.IdaasConfigPath)
		}
		// 校验是不是 json格式
		if !utils.IsJSONFile(c.IdaasConfigPath) {
			return fmt.Errorf("idaas config file does not exist or has invalid JSON format: %s", c.IdaasConfigPath)
		}
	default:
		return fmt.Errorf("unsupported authentication method: %s", c.AuthMethod)
	}
	return nil
}

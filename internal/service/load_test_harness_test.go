package service

import (
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alibabacloud-go/tea/tea"
	"github.com/aliyun/alibabacloud-kms-agent/internal/cache"
	"github.com/aliyun/alibabacloud-kms-agent/internal/conf"
	"github.com/aliyun/alibabacloud-kms-agent/internal/kms"
)

// newMockKMSClient starts an in-process TLS endpoint and returns a KMS client
// pointed at it. The mock certificate becomes the process trust root, so each
// caller must run in its own test process.
func newMockKMSClient(t *testing.T, handler http.Handler) *kms.KeyManagementService {
	t.Helper()

	upstream := httptest.NewTLSServer(handler)
	t.Cleanup(upstream.Close)

	caFile := filepath.Join(t.TempDir(), "mock-kms.pem")
	cert := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: upstream.Certificate().Raw})
	if err := os.WriteFile(caFile, cert, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SSL_CERT_FILE", caFile)
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("https_proxy", "")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_ID", "mock-kms-access-key")
	t.Setenv("ALIBABA_CLOUD_ACCESS_KEY_SECRET", "mock-kms-access-secret")
	t.Setenv("ALIBABA_CLOUD_SECURITY_TOKEN", "")
	t.Setenv("KMS_AGENT_REMOTE_ROLE_ARN", "")

	client, err := kms.NewKeyManagementService(conf.KmsConfig{
		Region:   tea.String("cn-hangzhou"),
		Endpoint: tea.String(strings.TrimPrefix(upstream.URL, "https://")),
	}, loadTestLogger{})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func newLoadTestServer(kmsClient *kms.KeyManagementService, maxConn, cacheTTL int, ignoreTransientErrors bool) *Server {
	return &Server{
		cacheStore:            cache.NewInMemoryCache(16, cacheTTL, false),
		kmsClient:             kmsClient,
		loggerWrapper:         loadTestLogger{},
		pathPrefix:            conf.DefaultPathPrefix,
		maxConn:               maxConn,
		IgnoreTransientErrors: ignoreTransientErrors,
		ssrfToken:             "load-test-token",
		ssrfHeaders:           []string{"X-KMS-Token"},
	}
}

package service

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"

	"github.com/aliyun/alibabacloud-kms-agent/internal/conf"
)

// Run by itself because the TLS trust store is process-wide:
// KMS_AGENT_LOAD_TEST=1 go test ./internal/service -run '^TestForceRefreshRetryPolicy$' -v -count=1
func TestForceRefreshRetryPolicy(t *testing.T) {
	if os.Getenv("KMS_AGENT_LOAD_TEST") != "1" {
		t.Skip("set KMS_AGENT_LOAD_TEST=1 to run the loopback load test")
	}

	const (
		concurrency = 8
		secretURL   = QueryStylePath + "?secretId=retry-policy&versionStage=ACSCurrent"
	)

	var kmsCalls atomic.Int64
	kmsClient := newMockKMSClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		kmsCalls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"Code":"InternalError","Message":"mock server error","RequestId":"retry-policy"}`)
	}))

	// A 5xx is retried by the SDK (four attempts per outer attempt) unless the
	// request opts out; the outer loop always makes three attempts.
	for _, tc := range []struct {
		name       string
		force      bool
		perRequest int64
	}{
		{"normal_uses_sdk_and_outer_retry", false, 12},
		{"force_refresh_uses_outer_retry_only", true, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newLoadTestServer(kmsClient, conf.DefaultMaxConnections, conf.DefaultTtlSeconds, false)
			agent := httptest.NewServer(http.HandlerFunc(s.handleRequest))
			defer agent.Close()

			url := agent.URL + secretURL
			if tc.force {
				url += "&forceRefresh=true"
			}

			before := kmsCalls.Load()
			stats := issueLoadTestRequests(agent.Client(), url, concurrency)
			calls := kmsCalls.Load() - before

			if stats.failures != 0 || stats.otherStatuses[http.StatusInternalServerError] != concurrency {
				t.Fatalf("statuses=%v failures=%d, want %d server errors",
					stats.otherStatuses, stats.failures, concurrency)
			}
			if want := tc.perRequest * concurrency; calls != want {
				t.Fatalf("KMS calls = %d, want %d", calls, want)
			}
		})
	}
}

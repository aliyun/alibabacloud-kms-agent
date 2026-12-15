package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aliyun/alibabacloud-kms-agent/internal/conf"
)

// Run by itself: KMS_AGENT_LOAD_TEST=1 go test ./internal/service -run '^TestForceRefreshLoad$' -v -count=1
func TestForceRefreshLoad(t *testing.T) {
	if os.Getenv("KMS_AGENT_LOAD_TEST") != "1" {
		t.Skip("set KMS_AGENT_LOAD_TEST=1 to run the loopback load test")
	}

	const (
		concurrency = 128
		kmsLatency  = 20 * time.Millisecond
		secretURL   = QueryStylePath + "?secretId=load-test&versionStage=ACSCurrent"
	)
	const (
		cached = iota
		fresh
		throttled
	)

	var phase atomic.Int32
	var kmsCalls atomic.Int64
	kmsClient := newMockKMSClient(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		kmsCalls.Add(1)
		time.Sleep(kmsLatency)
		w.Header().Set("Content-Type", "application/json")
		switch phase.Load() {
		case cached:
			_, _ = io.WriteString(w, `{"SecretData":"cached"}`)
		case fresh:
			_, _ = io.WriteString(w, `{"SecretData":"fresh"}`)
		case throttled:
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, `{"Code":"Throttling","Message":"mock throttle","RequestId":"load-test"}`)
		}
	}))

	for _, tc := range []struct {
		name            string
		force           bool
		fallback        bool
		phase           int32
		wantStatus      int
		wantData        string
		callsPerRequest int64
		cacheTTL        int
	}{
		{"cache_hit", false, true, fresh, http.StatusOK, "cached", 0, conf.DefaultTtlSeconds},
		{"refresh", true, true, fresh, http.StatusOK, "fresh", 1, conf.DefaultTtlSeconds},
		{"normal_throttle_with_fallback", false, true, throttled, http.StatusOK, "cached", 3, 1},
		{"normal_throttle_without_fallback", false, false, throttled, http.StatusTooManyRequests, "", 3, 1},
		{"force_throttle_with_fallback", true, true, throttled, http.StatusTooManyRequests, "", 3, conf.DefaultTtlSeconds},
		{"force_throttle_without_fallback", true, false, throttled, http.StatusTooManyRequests, "", 3, conf.DefaultTtlSeconds},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newLoadTestServer(kmsClient, conf.DefaultMaxConnections, tc.cacheTTL, tc.fallback)
			agent := httptest.NewServer(http.HandlerFunc(s.handleRequest))
			defer agent.Close()
			client := agent.Client()
			client.Timeout = 10 * time.Second

			phase.Store(cached)
			status, data, _, err := getLoadTestSecret(client, agent.URL+secretURL)
			if err != nil || status != http.StatusOK || data != "cached" {
				t.Fatalf("cache warmup: status=%d value=%q err=%v", status, data, err)
			}
			if tc.cacheTTL == 1 {
				// Expire the warmed cache so normal requests exercise the stale fallback path.
				time.Sleep(2 * time.Second)
			}
			phase.Store(tc.phase)
			before := kmsCalls.Load()
			url := agent.URL + secretURL
			if tc.force {
				url += "&forceRefresh=true"
			}

			type result struct {
				status  int
				data    string
				body    string
				latency time.Duration
				err     error
			}
			results := make([]result, concurrency)
			start := make(chan struct{})
			var ready, done sync.WaitGroup
			ready.Add(concurrency)
			done.Add(concurrency)
			for i := range results {
				go func() {
					defer done.Done()
					ready.Done()
					<-start
					begin := time.Now()
					status, data, body, err := getLoadTestSecret(client, url)
					results[i] = result{status, data, body, time.Since(begin), err}
				}()
			}
			ready.Wait()
			begin := time.Now()
			close(start)
			done.Wait()
			elapsed := time.Since(begin)
			calls := kmsCalls.Load() - before

			statuses := make(map[int]int)
			values := make(map[string]int)
			latencies := make([]time.Duration, 0, concurrency)
			var firstUnexpected *result
			for i := range results {
				r := &results[i]
				statuses[r.status]++
				if r.status == http.StatusOK {
					values[r.data]++
				}
				latencies = append(latencies, r.latency)
				// A rejected response must not carry cached credential material.
				leak := tc.wantStatus != http.StatusOK && r.status != http.StatusOK && leaksCredentialMaterial(r.body)
				if firstUnexpected == nil && (r.err != nil || r.status != tc.wantStatus || r.data != tc.wantData || leak) {
					firstUnexpected = r
				}
			}
			sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
			percentile := func(p int) time.Duration { return latencies[(len(latencies)*p+99)/100-1].Round(time.Millisecond) }
			t.Logf("requests=%d http=%v values=%v kms_calls=%d elapsed=%v p50=%v p95=%v p99=%v",
				concurrency, statuses, values, calls, elapsed.Round(time.Millisecond), percentile(50), percentile(95), percentile(99))
			if firstUnexpected != nil {
				t.Errorf("unexpected response: %+v; want status=%d value=%q", *firstUnexpected, tc.wantStatus, tc.wantData)
			}
			if want := concurrency * tc.callsPerRequest; calls != want {
				t.Errorf("KMS calls = %d, want %d", calls, want)
			}
			if tc.phase == fresh && tc.force {
				status, data, _, err := getLoadTestSecret(client, agent.URL+secretURL)
				if err != nil || status != http.StatusOK || data != "fresh" || kmsCalls.Load() != before+calls {
					t.Errorf("cache read after refresh: status=%d value=%q extra_kms_calls=%d err=%v",
						status, data, kmsCalls.Load()-before-calls, err)
				}
			}
		})
	}
}

// getLoadTestSecret returns the status, the decoded SecretData, and the raw response body.
func getLoadTestSecret(client *http.Client, url string) (int, string, string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, "", "", err
	}
	req.Header.Set("X-KMS-Token", "load-test-token")
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		return resp.StatusCode, "", string(body), err
	}
	var secret struct{ SecretData string }
	if err := json.Unmarshal(body, &secret); err != nil {
		return resp.StatusCode, "", string(body), fmt.Errorf("decode mock secret: %w", err)
	}
	return resp.StatusCode, secret.SecretData, string(body), nil
}

// leaksCredentialMaterial reports whether a rejected response body carries secret
// material: the SecretData field or the synthetic values served by the mock upstream.
func leaksCredentialMaterial(body string) bool {
	return strings.Contains(body, "SecretData") ||
		strings.Contains(body, `"cached"`) || strings.Contains(body, `"fresh"`)
}

// KMS_AGENT_LOAD_TEST=1 go test ./internal/service -run '^TestMaxConnLoad$' -v -count=1
func TestMaxConnLoad(t *testing.T) {
	if os.Getenv("KMS_AGENT_LOAD_TEST") != "1" {
		t.Skip("set KMS_AGENT_LOAD_TEST=1 to run the loopback load test")
	}

	const (
		concurrency = 1000
		secretID    = "admission-test"
		secretURL   = QueryStylePath + "?secretId=" + secretID
	)
	for _, maxConn := range []int{1000, 800} {
		t.Run(fmt.Sprintf("maxconn_%d", maxConn), func(t *testing.T) {
			s := newLoadTestServer(nil, maxConn, conf.DefaultTtlSeconds, true)
			// A cached secret exercises route admission without upstream I/O or ping headroom.
			if err := s.cacheStore.Put(context.Background(), generateCacheKey(secretID, "", ""), `{"SecretData":"cached"}`); err != nil {
				t.Fatal(err)
			}
			for round := 1; round <= 2; round++ {
				t.Run(fmt.Sprintf("round_%d", round), func(t *testing.T) {
					ready := make(chan struct{}, concurrency)
					release := make(chan struct{})
					agent := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						s.handleRequest(&admissionGate{w, ready, release}, r)
					}))
					defer agent.Close()
					client := agent.Client()
					client.Timeout = 20 * time.Second
					done := make(chan loadStats, 1)
					go func() { done <- issueLoadTestRequests(client, agent.URL+secretURL, concurrency) }()

					// Hold admitted requests until every request has an admission decision.
					deadline := time.NewTimer(10 * time.Second)
					defer deadline.Stop()
					for i := 0; i < concurrency; i++ {
						select {
						case <-ready:
						case <-deadline.C:
							close(release)
							<-done
							t.Fatalf("only %d/%d requests reached admission", i, concurrency)
						}
					}
					held := atomic.LoadInt32(&s.connCount)
					close(release)
					stats := <-done
					left := atomic.LoadInt32(&s.connCount)
					t.Logf("ok=%d admission_429=%d held=%d conn_count=%d", stats.ok, stats.admissionRejected, held, left)
					if stats.ok != maxConn || stats.admissionRejected != concurrency-maxConn || stats.failures != 0 || len(stats.otherStatuses) != 0 {
						t.Errorf("unexpected admission results: %+v", stats)
					}
					if held != int32(maxConn) || left != 0 {
						t.Errorf("connection count held=%d left=%d, want %d and 0", held, left, maxConn)
					}
				})
			}
		})
	}
}

type admissionGate struct {
	http.ResponseWriter
	ready   chan<- struct{}
	release <-chan struct{}
}

func (g *admissionGate) WriteHeader(status int) {
	g.ready <- struct{}{}
	if status == http.StatusOK {
		<-g.release
	}
	g.ResponseWriter.WriteHeader(status)
}

type loadStats struct {
	ok                int
	admissionRejected int
	otherStatuses     map[int]int
	failures          int
	p50, p95, p99     time.Duration
}

func issueLoadTestRequests(client *http.Client, url string, n int) loadStats {
	type result struct {
		status  int
		body    string
		latency time.Duration
		err     error
	}
	results := make([]result, n)
	start := make(chan struct{})
	var ready, done sync.WaitGroup
	ready.Add(n)
	done.Add(n)
	for i := range results {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			begin := time.Now()
			status, body, err := doLoadTestRequest(client, url)
			results[i] = result{status, body, time.Since(begin), err}
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()

	stats := loadStats{otherStatuses: make(map[int]int)}
	latencies := make([]time.Duration, 0, n)
	for _, r := range results {
		latencies = append(latencies, r.latency)
		switch {
		case r.err != nil:
			stats.failures++
		case r.status == http.StatusOK:
			stats.ok++
		case r.status == http.StatusTooManyRequests && strings.Contains(r.body, "connection limit exceeded"):
			stats.admissionRejected++
		default:
			stats.otherStatuses[r.status]++
		}
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	stats.p50 = latencies[(len(latencies)*50+99)/100-1].Round(time.Millisecond)
	stats.p95 = latencies[(len(latencies)*95+99)/100-1].Round(time.Millisecond)
	stats.p99 = latencies[(len(latencies)*99+99)/100-1].Round(time.Millisecond)
	return stats
}

func doLoadTestRequest(client *http.Client, url string) (int, string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("X-KMS-Token", "load-test-token")
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, "", err
	}
	return resp.StatusCode, string(body), nil
}

type loadTestLogger struct{}

func (loadTestLogger) Debug(string, ...interface{}) {}
func (loadTestLogger) Info(string, ...interface{})  {}
func (loadTestLogger) Warn(string, ...interface{})  {}
func (loadTestLogger) Error(string, ...interface{}) {}

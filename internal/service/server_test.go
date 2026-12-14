package service

import (
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestValidateMaxConnRollsBackRejectedRequest(t *testing.T) {
	s := &Server{maxConn: 2}
	req := httptest.NewRequest("GET", QueryStylePath+"?secretId=s", nil)

	for i := 0; i < 2; i++ {
		if err := s.validateMaxConn(req); err != nil {
			t.Fatalf("admission %d rejected: %v", i+1, err)
		}
	}
	if err := s.validateMaxConn(req); err == nil {
		t.Fatal("expected the third request to be rejected")
	}
	if got := atomic.LoadInt32(&s.connCount); got != 2 {
		t.Fatalf("connCount = %d after rejection, want 2", got)
	}

	// Release the admitted requests. The rejected request must not have
	// consumed capacity permanently.
	atomic.AddInt32(&s.connCount, -2)
	if err := s.validateMaxConn(req); err != nil {
		t.Fatalf("admission after release rejected: %v", err)
	}
	if got := atomic.LoadInt32(&s.connCount); got != 1 {
		t.Fatalf("connCount = %d, want 1", got)
	}
}

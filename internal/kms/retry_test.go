package kms

import (
	"context"
	"testing"
)

func TestSDKAutoRetry(t *testing.T) {
	if !sdKAutoRetryEnabled(context.Background()) {
		t.Fatal("SDK auto retry must be enabled by default")
	}
	if sdKAutoRetryEnabled(WithoutSDKAutoRetry(context.Background())) {
		t.Fatal("SDK auto retry must be disabled when marked")
	}
}

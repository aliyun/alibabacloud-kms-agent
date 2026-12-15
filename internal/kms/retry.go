package kms

import "context"

type sdKAutoRetryKey struct{}

// WithoutSDKAutoRetry disables the SDK's built-in retry for this request.
// GetSecretValue keeps its own retry loop, so callers that already retry can
// opt out of the nested attempts without changing the default behavior.
func WithoutSDKAutoRetry(ctx context.Context) context.Context {
	return context.WithValue(ctx, sdKAutoRetryKey{}, false)
}

func sdKAutoRetryEnabled(ctx context.Context) bool {
	enabled, ok := ctx.Value(sdKAutoRetryKey{}).(bool)
	return !ok || enabled
}

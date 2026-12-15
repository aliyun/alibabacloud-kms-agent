package service

import "testing"

func TestGenerateCacheKey(t *testing.T) {
	tests := []struct {
		name         string
		secretId     string
		versionId    string
		versionStage string
		want         string
	}{
		{name: "secret only", secretId: "dbPassword", want: "secret_dbPassword"},
		{name: "with version id", secretId: "dbPassword", versionId: "v1", want: "secret_dbPassword_v1"},
		{name: "with version stage", secretId: "dbPassword", versionStage: "ACSCurrent", want: "secret_dbPassword_ACSCurrent"},
		{name: "with version id and stage", secretId: "dbPassword", versionId: "v1", versionStage: "ACSCurrent", want: "secret_dbPassword_v1_ACSCurrent"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := generateCacheKey(tt.secretId, tt.versionId, tt.versionStage); got != tt.want {
				t.Fatalf("generateCacheKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestGenerateCacheKeyIsolatesDifferentSecrets(t *testing.T) {
	a := generateCacheKey("dbPassword", "", "ACSCurrent")
	b := generateCacheKey("apiToken", "", "ACSCurrent")
	if a == b {
		t.Fatalf("different secrets produced the same cache key %q", a)
	}
}

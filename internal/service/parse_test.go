package service

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetParamsFromQueryForceRefresh(t *testing.T) {
	tests := []struct {
		name    string
		target  string
		want    bool
		wantErr bool
	}{
		{name: "absent", target: "/secretsmanager/get?secretId=s", want: false},
		{name: "true", target: "/secretsmanager/get?secretId=s&forceRefresh=true", want: true},
		{name: "false", target: "/secretsmanager/get?secretId=s&forceRefresh=false", want: false},
		{name: "invalid", target: "/secretsmanager/get?secretId=s&forceRefresh=abc", wantErr: true},
		{name: "repeated", target: "/secretsmanager/get?secretId=s&forceRefresh=false&forceRefresh=true", wantErr: true},
		{name: "repeated with invalid tail", target: "/secretsmanager/get?secretId=s&forceRefresh=true&forceRefresh=abc", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.target, nil)
			params, err := getParamsFromQuery(req)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if params.ForceRefresh != tt.want {
				t.Fatalf("ForceRefresh = %v, want %v", params.ForceRefresh, tt.want)
			}
		})
	}
}

func TestGetParamsFromPathForceRefresh(t *testing.T) {
	const pathPrefix = "/v1/secrets/"
	req := httptest.NewRequest("GET", pathPrefix+"dbPassword?forceRefresh=true", nil)
	params, err := getParamsFromPath(req, pathPrefix)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if params.SecretID != "dbPassword" {
		t.Fatalf("SecretID = %q, want %q", params.SecretID, "dbPassword")
	}
	if !params.ForceRefresh {
		t.Fatal("ForceRefresh = false, want true")
	}
}

func TestGetParamsFromQueryRejectsUnknownParameter(t *testing.T) {
	req := httptest.NewRequest("GET", "/secretsmanager/get?secretId=s&forceRefresh=true&unknown=1", nil)
	if _, err := getParamsFromQuery(req); err == nil {
		t.Fatal("expected unknown parameter error, got nil")
	}
}

func TestGetSecretRejectsInvalidQueryEncoding(t *testing.T) {
	s := Server{pathPrefix: "/v1/", loggerWrapper: loadTestLogger{}}
	for _, path := range []string{QueryStylePath + "?secretId=sample&", "/v1/sample?"} {
		t.Run(path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.URL.RawQuery += "forceRefresh=%"
			w := httptest.NewRecorder()
			// The handler must reject the request without accessing either backend.
			s.handleGetSecret(w, req)
			if w.Code != http.StatusBadRequest || w.Body.String() != "invalid query string\n" {
				t.Fatalf("got %d %q, want 400 invalid query string", w.Code, w.Body.String())
			}
		})
	}
}

func TestGetSecretParamsPreservesVersionSelectors(t *testing.T) {
	const options = "versionId=v1&version=v%2B2&versionStage=ACSCurrent&forceRefresh=TRUE"
	for _, target := range []string{QueryStylePath + "?secretId=sample&" + options, "/v1/sample?" + options} {
		p, err := getSecretParams(httptest.NewRequest(http.MethodGet, target, nil), "/v1/")
		if err != nil || p.SecretID != "sample" || p.VersionID != "v+2" || p.VersionStage != "ACSCurrent" || !p.ForceRefresh {
			t.Fatalf("unexpected parameters: %+v, %v", p, err)
		}
	}
}

func TestGetSecretParamsRejectsRepeatedForceRefresh(t *testing.T) {
	for _, target := range []string{
		QueryStylePath + "?secretId=sample&forceRefresh=false&forceRefresh=true",
		QueryStylePath + "?secretId=sample&forceRefresh=true&forceRefresh=abc",
		"/v1/sample?forceRefresh=false&forceRefresh=true",
	} {
		if _, err := getSecretParams(httptest.NewRequest(http.MethodGet, target, nil), "/v1/"); err == nil {
			t.Fatalf("expected repeated forceRefresh error for %q, got nil", target)
		}
	}
}

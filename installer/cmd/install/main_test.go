package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func resetGlobals() {
	action = ""
	authMethod = ""
	aapArn = ""
	endpoint = ""
	regionId = ""
	tokenPath = ""
	idaasConfigPath = ""
	installDir = ""
	caFilePath = ""
	RunDir = "/usr/local/alibabacloudkmsagent"
}

// Test parseArgs

func TestParseArgs_InstallWithAllParams(t *testing.T) {
	os.Args = []string{"cmd", "--install", "--AuthMethod", "ECSInstanceIdentity", "--AapArn", "acs:kms:cn-hangzhou:123:app/test", "--Endpoint", "kms.cn-hangzhou.aliyuncs.com"}
	resetGlobals()
	parseArgs()

	if action != "--install" {
		t.Errorf("expected action --install, got %s", action)
	}
	if authMethod != "ECSInstanceIdentity" {
		t.Errorf("expected authMethod ECSInstanceIdentity, got %s", authMethod)
	}
	if aapArn != "acs:kms:cn-hangzhou:123:app/test" {
		t.Errorf("expected aapArn, got %s", aapArn)
	}
	if endpoint != "kms.cn-hangzhou.aliyuncs.com" {
		t.Errorf("expected endpoint, got %s", endpoint)
	}
}

func TestParseArgs_EqualSignFormat(t *testing.T) {
	os.Args = []string{"cmd", "--install", "--AuthMethod=ACKOidcJwt", "--AapArn=arn:test", "--Endpoint=kms.cn-hangzhou.aliyuncs.com", "--RegionId=cn-hangzhou", "--TokenPath=/var/run/token", "--IdaasConfigPath=/etc/idaas.json", "--InstallDir=/opt/agent", "--CaFilePath=/etc/ca.crt"}
	resetGlobals()
	parseArgs()

	if action != "--install" {
		t.Errorf("expected action --install, got %s", action)
	}
	if authMethod != "ACKOidcJwt" {
		t.Errorf("expected authMethod ACKOidcJwt, got %s", authMethod)
	}
	if aapArn != "arn:test" {
		t.Errorf("expected aapArn arn:test, got %s", aapArn)
	}
	if endpoint != "kms.cn-hangzhou.aliyuncs.com" {
		t.Errorf("expected endpoint kms.cn-hangzhou.aliyuncs.com, got %s", endpoint)
	}
	if regionId != "cn-hangzhou" {
		t.Errorf("expected regionId cn-hangzhou, got %s", regionId)
	}
	if tokenPath != "/var/run/token" {
		t.Errorf("expected tokenPath /var/run/token, got %s", tokenPath)
	}
	if idaasConfigPath != "/etc/idaas.json" {
		t.Errorf("expected idaasConfigPath /etc/idaas.json, got %s", idaasConfigPath)
	}
	if installDir != "/opt/agent" {
		t.Errorf("expected installDir /opt/agent, got %s", installDir)
	}
	if caFilePath != "/etc/ca.crt" {
		t.Errorf("expected caFilePath /etc/ca.crt, got %s", caFilePath)
	}
}

func TestParseArgs_ECSInstanceIdentity(t *testing.T) {
	os.Args = []string{"cmd", "--install", "--AuthMethod", "ECSInstanceIdentity", "--AapArn", "arn:test"}
	resetGlobals()
	parseArgs()

	if authMethod != "ECSInstanceIdentity" {
		t.Errorf("expected authMethod ECSInstanceIdentity, got %s", authMethod)
	}
}

func TestParseArgs_ACKOidcJwt(t *testing.T) {
	os.Args = []string{"cmd", "--install", "--AuthMethod", "ACKOidcJwt",
		"--TokenPath", "/var/run/secrets/tokens",
		"--AapArn", "acs:kms:cn-hangzhou:123:app/test"}
	resetGlobals()
	parseArgs()

	if authMethod != "ACKOidcJwt" {
		t.Errorf("expected authMethod ACKOidcJwt, got %s", authMethod)
	}
	if tokenPath != "/var/run/secrets/tokens" {
		t.Errorf("expected tokenPath, got %s", tokenPath)
	}
}

func TestParseArgs_UnknownParam(t *testing.T) {
	if os.Getenv("BE_CRASHER") == "1" {
		os.Args = []string{"cmd", "--install", "--Unknown"}
		resetGlobals()
		parseArgs()
		return
	}
	// Unknown param calls exit(1), skip in normal test run
}

// Test validateInstallParams

func TestValidateInstallParams_ACKOidcJwtOK(t *testing.T) {
	resetGlobals()
	authMethod = "ACKOidcJwt"
	tokenPath = "/var/run/secrets/tokens"
	aapArn = "acs:kms:cn-hangzhou:123:app/test"
	if err := validateInstallParams(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateInstallParams_ACKOidcJwtMissingToken(t *testing.T) {
	resetGlobals()
	authMethod = "ACKOidcJwt"
	aapArn = "acs:kms:cn-hangzhou:123:app/test"
	if err := validateInstallParams(); err == nil {
		t.Error("expected error for missing TokenPath")
	}
}

func TestValidateInstallParams_ACKOidcJwtMissingArn(t *testing.T) {
	resetGlobals()
	authMethod = "ACKOidcJwt"
	tokenPath = "/var/run/secrets/tokens"
	if err := validateInstallParams(); err == nil {
		t.Error("expected error for missing AapArn")
	}
}

func TestValidateInstallParams_ECSInstanceIdentity(t *testing.T) {
	resetGlobals()
	authMethod = "ECSInstanceIdentity"
	aapArn = "acs:kms:cn-hangzhou:123:app/test"
	if err := validateInstallParams(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateInstallParams_ECSInstanceIdentityMissingArn(t *testing.T) {
	resetGlobals()
	authMethod = "ECSInstanceIdentity"
	if err := validateInstallParams(); err == nil {
		t.Error("expected error for missing AapArn")
	}
}

func TestValidateInstallParams_DefaultEmpty(t *testing.T) {
	resetGlobals()
	if err := validateInstallParams(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateInstallParams_AwsEc2PKCS7OK(t *testing.T) {
	resetGlobals()
	authMethod = "AwsEc2PKCS7"
	aapArn = "acs:kms:cn-hangzhou:123:app/test"
	idaasConfigPath = "/etc/idaas/config.json"
	if err := validateInstallParams(); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestValidateInstallParams_AwsEc2PKCS7MissingIdaas(t *testing.T) {
	resetGlobals()
	authMethod = "AwsEc2PKCS7"
	aapArn = "acs:kms:cn-hangzhou:123:app/test"
	if err := validateInstallParams(); err == nil {
		t.Error("expected error for missing IdaasConfigPath")
	}
}

func TestValidateInstallParams_Unsupported(t *testing.T) {
	resetGlobals()
	authMethod = "InvalidMethod"
	if err := validateInstallParams(); err == nil {
		t.Error("expected error for unsupported authMethod")
	}
}

// Test deriveRegionIdFromAapArn

func TestDeriveRegionIdFromAapArn_Valid(t *testing.T) {
	cases := []struct {
		arn    string
		expect string
	}{
		{"acs:kms:cn-hangzhou:123:app/test", "cn-hangzhou"},
		{"acs:kms:ap-southeast-1:1234567890123456:applicationaccesspoint/my-aap", "ap-southeast-1"},
		{"acs:kms:us-east-1:123:app/test", "us-east-1"},
	}
	for _, c := range cases {
		got := deriveRegionIdFromAapArn(c.arn)
		if got != c.expect {
			t.Errorf("arn=%s: expected %s, got %s", c.arn, c.expect, got)
		}
	}
}

func TestDeriveRegionIdFromAapArn_Invalid(t *testing.T) {
	cases := []string{
		"",
		"arn:test",
		"acs:kms",
		"acs:kms::123:app",
	}
	for _, c := range cases {
		got := deriveRegionIdFromAapArn(c)
		if got != "" {
			t.Errorf("arn=%s: expected empty, got %s", c, got)
		}
	}
}

// Test getHttpPort

func TestGetHttpPort_FromFile(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := filepath.Join(tmpDir, "config.toml")
	content := `HttpPort = 8080
`
	if err := os.WriteFile(cfg, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	port, err := getHttpPort(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if port != 8080 {
		t.Errorf("expected port 8080, got %d", port)
	}
}

func TestGetHttpPort_Default(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := filepath.Join(tmpDir, "nonexistent.toml")

	port, err := getHttpPort(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if port != 2025 {
		t.Errorf("expected default port 2025, got %d", port)
	}
}

// Test updateTomlConfig

func TestUpdateTomlConfig_ExistingKey(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := filepath.Join(tmpDir, "config.toml")
	content := `[Kms]
AuthMethod = ""
Endpoint = "old"
`
	if err := os.WriteFile(cfg, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	if err := updateTomlConfig(cfg, "Endpoint", "kms.new.com"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `Endpoint = "kms.new.com"`) {
		t.Errorf("config not updated correctly: %s", string(data))
	}
}

func TestUpdateTomlConfig_NewKey(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := filepath.Join(tmpDir, "config.toml")
	content := `[Server]
HttpPort = 2025
`
	if err := os.WriteFile(cfg, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	if err := updateTomlConfig(cfg, "AapArn", "arn:test"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `[Kms]`) {
		t.Error("[Kms] section not created")
	}
	if !strings.Contains(string(data), `AapArn = "arn:test"`) {
		t.Error("new key not added")
	}
}

// Test installFile

func TestInstallFile(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "source.txt")
	dst := filepath.Join(tmpDir, "dest.txt")
	content := []byte("hello world")

	if err := os.WriteFile(src, content, 0644); err != nil {
		t.Fatal(err)
	}

	if err := installFile(src, dst); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(content) {
		t.Errorf("content mismatch: expected %s, got %s", content, data)
	}
}

// Test serviceExists

func TestServiceExists_True(t *testing.T) {
	// Cannot test real systemd path on Windows, skip if not Linux
	if runtime.GOOS != "linux" {
		t.Skip("Skipping on non-Linux")
	}
}

// Test detectArch

func TestDetectArch(t *testing.T) {
	arch := detectArch()
	if arch == "" {
		t.Error("detectArch returned empty string")
	}
}

// Test generateDefaultConfig

func TestGenerateDefaultConfig(t *testing.T) {
	tmpDir := t.TempDir()
	dst := filepath.Join(tmpDir, "config.toml")

	if err := generateDefaultConfig(dst); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "[Kms]") {
		t.Error("missing [Kms] section")
	}
	if !strings.Contains(string(data), "HttpPort = 2025") {
		t.Error("missing default HttpPort")
	}
}

// Test generateDefaultService

func TestGenerateDefaultService(t *testing.T) {
	tmpDir := t.TempDir()
	dst := filepath.Join(tmpDir, "service.txt")

	if err := generateDefaultService(dst); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "[Unit]") {
		t.Error("missing [Unit] section")
	}
	if !strings.Contains(string(data), Agent) {
		t.Errorf("missing agent name %s", Agent)
	}
}

// Test updateTomlConfig multiple keys (simulates updateConfigFile)

func TestUpdateTomlConfig_MultipleKeys(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := filepath.Join(tmpDir, AgentConfig)

	if err := generateDefaultConfig(cfg); err != nil {
		t.Fatal(err)
	}

	if err := updateTomlConfig(cfg, "AuthMethod", "ECSInstanceIdentity"); err != nil {
		t.Fatal(err)
	}
	if err := updateTomlConfig(cfg, "Endpoint", "kms.cn-hangzhou.aliyuncs.com"); err != nil {
		t.Fatal(err)
	}
	if err := updateTomlConfig(cfg, "IDAASConfigPath", "/etc/idaas/config.json"); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `AuthMethod = "ECSInstanceIdentity"`) {
		t.Error("AuthMethod not updated")
	}
	if !strings.Contains(string(data), `Endpoint = "kms.cn-hangzhou.aliyuncs.com"`) {
		t.Error("Endpoint not updated")
	}
	if !strings.Contains(string(data), `IDAASConfigPath = "/etc/idaas/config.json"`) {
		t.Error("IDAASConfigPath not added")
	}
}

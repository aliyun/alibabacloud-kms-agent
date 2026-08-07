package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func installAgentBinary() (err error) {
	pluginDir := os.Getenv("PLUGIN_DIR")
	dst := filepath.Join(RunDir, Agent)

	if pluginDir != "" {
		src := filepath.Join(pluginDir, Agent)
		if _, err = os.Stat(src); err == nil {
			return installFile(src, dst)
		}
		srcArm := filepath.Join(pluginDir, AgentArm)
		if _, err = os.Stat(srcArm); err == nil {
			return installFile(srcArm, dst)
		}
	}

	var agentBinary []byte
	switch runtime.GOARCH {
	case "amd64":
		agentBinary = agentBinaryAMD64
	case "arm64":
		agentBinary = agentBinaryARM64
	default:
		return fmt.Errorf("unsupported architecture: %s", runtime.GOARCH)
	}

	if len(agentBinary) == 0 {
		return errors.New("agent binary not embedded; set PLUGIN_DIR")
	}
	if err = os.WriteFile(dst, agentBinary, 0755); err != nil {
		return
	}
	fmt.Println("Installed:", dst)
	return nil
}

func installConfigFile() (err error) {
	pluginDir := os.Getenv("PLUGIN_DIR")
	dst := filepath.Join(RunDir, AgentConfig)

	if pluginDir != "" {
		src := filepath.Join(pluginDir, AgentConfig)
		if _, err = os.Stat(src); err == nil {
			return installFile(src, dst)
		}
	}

	if len(defaultConfig) == 0 {
		return generateDefaultConfig(dst)
	}
	if err = os.WriteFile(dst, defaultConfig, 0644); err != nil {
		return
	}
	fmt.Println("Installed:", dst)
	return nil
}

func installSystemdFile() (err error) {
	pluginDir := os.Getenv("PLUGIN_DIR")
	dst := filepath.Join(SystemdFilesDir, Agent+".service")

	if pluginDir != "" {
		src := filepath.Join(pluginDir, Agent+".service")
		if _, err = os.Stat(src); err == nil {
			return installFile(src, dst)
		}
	}

	if len(defaultService) == 0 {
		return generateDefaultService(dst)
	}
	if err = os.WriteFile(dst, defaultService, 0644); err != nil {
		return
	}
	fmt.Println("Installed:", dst)
	return nil
}

func deriveEndpointFromAapArn(arn, method string) string {
	parts := strings.Split(arn, ":")
	if len(parts) < 4 || parts[2] == "" {
		return ""
	}
	region := parts[2]
	switch method {
	case "ECSInstanceIdentity", "ACKOidcJwt":
		return "kms-vpc." + region + ".aliyuncs.com"
	default:
		return "kms." + region + ".aliyuncs.com"
	}
}

func deriveRegionIdFromAapArn(arn string) string {
	parts := strings.Split(arn, ":")
	if len(parts) < 4 || parts[2] == "" {
		return ""
	}
	return parts[2]
}

func updateConfigFile() (err error) {
	cfgPath := filepath.Join(RunDir, AgentConfig)

	ep := endpoint
	if ep == "" && aapArn != "" {
		ep = deriveEndpointFromAapArn(aapArn, authMethod)
		if ep != "" {
			fmt.Printf("Auto-derived endpoint: %s\n", ep)
		}
	}

	rid := regionId
	if rid == "" && aapArn != "" {
		rid = deriveRegionIdFromAapArn(aapArn)
		if rid != "" {
			fmt.Printf("Auto-derived regionId: %s\n", rid)
		}
	}

	params := map[string]string{
		"AuthMethod":      authMethod,
		"AapArn":          aapArn,
		"Endpoint":        ep,
		"Region":          rid,
		"TokenPath":       tokenPath,
		"IDAASConfigPath": idaasConfigPath,
		"CaFilePath":      caFilePath,
	}
	for key, value := range params {
		if value == "" {
			continue
		}
		if err = updateTomlConfig(cfgPath, key, value); err != nil {
			return
		}
	}
	return nil
}

func generateDefaultConfig(dst string) (err error) {
	content := `[Server]
HttpPort = 2025
ResponseType = 0
IgnoreTransientErrors = true
DisableSSRFToken = false

[Kms]
Region = "cn-hangzhou"
Endpoint = "kms.cn-hangzhou.aliyuncs.com"
AuthMethod = ""
AapArn = ""

[Cache]
CacheType = "InMemory"
CacheSize = 1000
TtlSeconds = 300
EnableLRU = false

[Log]
LogLevel = "debug"
LogPath = "./logs/"
MaxSize = 100
MaxBackups = 2
`
	if err = os.WriteFile(dst, []byte(content), 0644); err != nil {
		return
	}
	fmt.Println("Generated default config:", dst)
	return nil
}

func generateDefaultService(dst string) (err error) {
	content := fmt.Sprintf(`[Unit]
Description=AlibabaCloud KMS Agent
After=network-online.target
Wants=network-online.target

[Service]
KillMode=process
KillSignal=SIGINT
User=root
WorkingDirectory=%s
Environment="KMS_TOKEN=file://%s"
Type=exec
Restart=always
TimeoutSec=1min
RestartSec=2
ExecStartPre=%s/%s token %s
ExecStart=%s/%s agent %s/%s

[Install]
WantedBy=multi-user.target
`, RunDir, TokenFile, RunDir, Agent, TokenFile, RunDir, Agent, RunDir, AgentConfig)

	if err = os.WriteFile(dst, []byte(content), 0644); err != nil {
		return
	}
	fmt.Println("Generated default service:", dst)
	return nil
}

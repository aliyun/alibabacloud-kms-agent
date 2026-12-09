package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

func installFile(src, dst string) (err error) {
	data, err := os.ReadFile(src)
	if err != nil {
		return
	}
	if err = os.WriteFile(dst, data, 0755); err != nil {
		return
	}
	fmt.Println("Installed:", dst)
	return nil
}

func updateTomlConfig(file, key, value string) (err error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return
	}

	lines := strings.Split(string(data), "\n")
	found := false
	sectionFound := false

	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "[Kms]" {
			sectionFound = true
		}
		if strings.HasPrefix(trimmed, key+" =") || strings.HasPrefix(trimmed, key+"=") {
			lines[i] = fmt.Sprintf(`%s = "%s"`, key, value)
			found = true
			break
		}
	}

	if !found {
		if sectionFound {
			for i, line := range lines {
				if strings.TrimSpace(line) == "[Kms]" {
					lines = append(lines[:i+1], append([]string{fmt.Sprintf(`%s = "%s"`, key, value)}, lines[i+1:]...)...)
					break
				}
			}
		} else {
			lines = append(lines, "", "[Kms]", fmt.Sprintf(`%s = "%s"`, key, value))
		}
	}

	if err = os.WriteFile(file, []byte(strings.Join(lines, "\n")), 0644); err != nil {
		return
	}
	fmt.Printf("Updated config: %s = %s\n", key, value)
	return nil
}

func getHttpPort(configPath string) (httpPort int, err error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return 2025, nil
	}

	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		if strings.HasPrefix(trimmed, "HttpPort") {
			parts := strings.SplitN(trimmed, "=", 2)
			if len(parts) == 2 {
				portStr := strings.TrimSpace(strings.Trim(parts[1], `"`))
				port, err := strconv.Atoi(portStr)
				if err == nil {
					return port, nil
				}
			}
		}
	}
	return 2025, nil
}

func serviceExists() bool {
	_, err := os.Stat(filepath.Join(SystemdFilesDir, Agent+".service"))
	return err == nil
}

func detectArch() string {
	arch := runtime.GOARCH
	switch arch {
	case "amd64", "arm64":
		return arch
	default:
		return arch
	}
}

func generateToken() (err error) {
	agentPath := filepath.Join(RunDir, Agent)
	if _, err = os.Stat(agentPath); err != nil {
		return fmt.Errorf("agent binary not found at %s", agentPath)
	}
	cmd := exec.Command(agentPath, "token", TokenFile)
	if err = cmd.Run(); err != nil {
		return err
	}
	fmt.Println("Generated SSRF token:", TokenFile)
	if err = os.Chmod(TokenFile, 0600); err != nil {
		return fmt.Errorf("chmod token file error %v", err)
	}
	return nil
}

func healthCheck() (err error) {
	httpPort, err := getHttpPort(filepath.Join(RunDir, AgentConfig))
	if err != nil {
		return err
	}

	url := fmt.Sprintf("http://127.0.0.1:%d/ping", httpPort)
	fmt.Printf("Waiting for agent on port %d ...\n", httpPort)

	const maxRetry = 10
	for i := 0; i < maxRetry; i++ {
		time.Sleep(1 * time.Second)
		resp, err := http.Get(url)
		if err != nil {
			fmt.Printf("Retry %d/%d ...\n", i+1, maxRetry)
			continue
		}

		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode == http.StatusOK && strings.TrimSpace(string(body)) == "healthy" {
			fmt.Println("Health check passed")
			return nil
		}
		fmt.Printf("Retry %d/%d ...\n", i+1, maxRetry)
	}

	return errors.New("health check failed: service is not responding")
}

func copyIdaasConfigIfRelative() (err error) {
	if idaasConfigPath == "" {
		return nil
	}
	if filepath.IsAbs(idaasConfigPath) {
		return nil
	}
	// Resolve relative path to absolute based on current working directory
	absPath, err := filepath.Abs(idaasConfigPath)
	if err != nil {
		return fmt.Errorf("resolve IDaaS config path error %v", err)
	}
	if _, err = os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("IDaaS config file not found: %s (resolved: %s)", idaasConfigPath, absPath)
	} else if err != nil {
		return fmt.Errorf("check IDaaS config file error %v", err)
	}
	dst := filepath.Join(RunDir, filepath.Base(idaasConfigPath))
	if err = installFile(absPath, dst); err != nil {
		return fmt.Errorf("copy IDaaS config error %v", err)
	}
	idaasConfigPath = dst
	fmt.Printf("Copied IDaaS config to: %s\n", dst)
	return nil
}

func copyCaFileIfRelative() (err error) {
	if caFilePath == "" {
		return nil
	}
	if filepath.IsAbs(caFilePath) {
		return nil
	}
	// Resolve relative path to absolute based on current working directory
	absPath, err := filepath.Abs(caFilePath)
	if err != nil {
		return fmt.Errorf("resolve CA file path error %v", err)
	}
	if _, err = os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("CA file not found: %s (resolved: %s)", caFilePath, absPath)
	} else if err != nil {
		return fmt.Errorf("check CA file error %v", err)
	}
	dst := filepath.Join(RunDir, filepath.Base(caFilePath))
	if err = installFile(absPath, dst); err != nil {
		return fmt.Errorf("copy CA file error %v", err)
	}
	caFilePath = dst
	fmt.Printf("Copied CA file to: %s\n", dst)
	return nil
}

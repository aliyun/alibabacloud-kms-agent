package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// ServiceManager defines the interface for managing the agent service.
type ServiceManager interface {
	Start() error
	Stop() error
	Restart() error
	Enable() error
	Disable() error
	DaemonReload() error
	IsAvailable() bool
}

// newServiceManager returns a ServiceManager based on systemctl availability.
func newServiceManager() ServiceManager {
	if runtime.GOOS == "windows" {
		return &DirectManager{}
	}
	if _, err := exec.LookPath("systemctl"); err == nil {
		// Verify systemctl actually works (container may have stub binary)
		if err := exec.Command("systemctl", "--version").Run(); err == nil {
			return &SystemdManager{}
		}
	}
	return &DirectManager{}
}

// SystemdManager manages the agent via systemd.
type SystemdManager struct{}

func (s *SystemdManager) Start() error {
	if err := s.Enable(); err != nil {
		fmt.Println("Warning: systemctl enable failed:", err)
	}
	if err := exec.Command("systemctl", "start", Agent).Run(); err != nil {
		fmt.Println("Warning: systemctl start failed, falling back to direct start")
		return (&DirectManager{}).Start()
	}
	fmt.Println("Started", Agent, "successfully")
	return nil
}

func (s *SystemdManager) Stop() error {
	if !serviceExists() {
		fmt.Println(Agent + " does not exist, skipping stop")
		return nil
	}
	if err := exec.Command("systemctl", "stop", Agent).Run(); err != nil {
		fmt.Println("Warning: systemctl stop failed, falling back to direct stop")
		return (&DirectManager{}).Stop()
	}
	if err := exec.Command("systemctl", "disable", Agent).Run(); err != nil {
		fmt.Println("Warning: systemctl disable failed")
	}
	fmt.Println("Stopped", Agent, "successfully")
	return nil
}

func (s *SystemdManager) Restart() error {
	if err := exec.Command("systemctl", "restart", Agent).Run(); err != nil {
		fmt.Println("Warning: systemctl restart failed, falling back to direct restart")
		return (&DirectManager{}).Restart()
	}
	fmt.Println("Restarted", Agent, "successfully")
	return nil
}

func (s *SystemdManager) Enable() error {
	if err := exec.Command("systemctl", "enable", Agent).Run(); err != nil {
		return fmt.Errorf("systemctl enable agent error %v", err.Error())
	}
	return nil
}

func (s *SystemdManager) Disable() error {
	if err := exec.Command("systemctl", "disable", Agent).Run(); err != nil {
		return fmt.Errorf("systemctl disable agent error %v", err.Error())
	}
	return nil
}

func (s *SystemdManager) DaemonReload() error {
	return exec.Command("systemctl", "daemon-reload").Run()
}

func (s *SystemdManager) IsAvailable() bool {
	_, err := exec.LookPath("systemctl")
	return err == nil
}

// DirectManager manages the agent by directly starting/stopping the process.
type DirectManager struct{}

func (d *DirectManager) Start() error {
	// Ensure SSRF token exists (systemd handles this via ExecStartPre)
	if _, err := os.Stat(TokenFile); os.IsNotExist(err) {
		if err := generateToken(); err != nil {
			fmt.Println("Warning: generate token failed:", err)
		}
	}

	cmd := exec.Command(filepath.Join(RunDir, Agent), "agent", filepath.Join(RunDir, AgentConfig))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Dir = RunDir

	// Pass KMS_TOKEN via environment (systemd handles this via Environment= in service file)
	tokenPath := strings.ReplaceAll(TokenFile, `\`, `/`)
	if runtime.GOOS != "windows" && !strings.HasPrefix(tokenPath, "/") {
		tokenPath = "/" + tokenPath
	}
	cmd.Env = append(os.Environ(), fmt.Sprintf("KMS_TOKEN=file://%s", tokenPath))

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("failed to start agent: %v", err)
	}

	// Write PID file for later stop/restart
	pidFile := filepath.Join(RunDir, Agent+".pid")
	if err := os.WriteFile(pidFile, []byte(fmt.Sprintf("%d", cmd.Process.Pid)), 0644); err != nil {
		fmt.Println("Warning: failed to write PID file:", err)
	}

	fmt.Println("Started", Agent, "directly")
	return nil
}

func (d *DirectManager) Stop() error {
	pidFile := filepath.Join(RunDir, Agent+".pid")
	pidData, err := os.ReadFile(pidFile)
	if err == nil {
		pidStr := strings.TrimSpace(string(pidData))
		if pid, err := strconv.Atoi(pidStr); err == nil {
			proc, _ := os.FindProcess(pid)
			if proc != nil {
				if sigErr := proc.Signal(os.Interrupt); sigErr != nil {
					_ = proc.Kill()
				}
				fmt.Println("Stopped", Agent, "directly")
			}
		}
		_ = os.Remove(pidFile)
		return nil
	}

	// Fallback to process name based termination
	if runtime.GOOS == "windows" {
		exec.Command("taskkill", "/F", "/IM", Agent).Run()
	} else {
		if err := exec.Command("pkill", "-x", Agent).Run(); err != nil {
			if err := exec.Command("killall", Agent).Run(); err != nil {
				fmt.Println(Agent, "is not running or could not be stopped")
				return nil
			}
		}
	}
	fmt.Println("Stopped", Agent, "directly")
	return nil
}

func (d *DirectManager) Restart() error {
	_ = d.Stop()
	return d.Start()
}

func (d *DirectManager) Enable() error {
	return nil
}

func (d *DirectManager) Disable() error {
	return nil
}

func (d *DirectManager) DaemonReload() error {
	return nil
}

func (d *DirectManager) IsAvailable() bool {
	return true
}

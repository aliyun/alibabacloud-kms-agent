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
	"strings"
)

func main() {
	parseArgs()

	if installDir != "" {
		RunDir = installDir
	}

	if action == "" {
		help()
		exit(1, "No action specified")
	}

	var err error
	switch action {
	case "--install":
		err = install()
	case "--uninstall":
		err = uninstall()
	case "--start":
		err = start()
	case "--stop":
		err = stop()
	case "--restart":
		err = restart()
	case "--status":
		err = status()
	case "--upgrade":
		err = upgrade()
	case "--help":
		help()
	default:
		err = errors.New("invalid action: " + action)
	}

	if err != nil {
		exit(3, fmt.Sprintf("action: %s, errMsg: %v", action, err))
	}
	exit(0, "")
}

func help() {
	fmt.Println("Usage: install_alibabacloud_kms_agent {--install|--uninstall|--start|--stop|--restart|--status|--upgrade}")
	fmt.Println()
	fmt.Println("Install options:")
	fmt.Println("  --AuthMethod          <method>  ECSInstanceIdentity | ACKOidcJwt | AwsEc2PKCS7 | AwsEksOIDC | GcpVmOIDC | GcpGkeOIDC | AzureVmOIDC | AzureAksOIDC | GenericKubernetesOIDC | \"\"")
	fmt.Println("  --AapArn              <arn>     Application Access Point ARN")
	fmt.Println("  --Endpoint            <url>     KMS endpoint (auto-derived from AapArn if omitted)")
	fmt.Println("  --RegionId            <id>      KMS region (auto-derived from AapArn if omitted)")
	fmt.Println("  --TokenPath           <path>    Required for ACKOidcJwt")
	fmt.Println("  --IdaasConfigPath     <path>    Required for multi-cloud auth (Aws/Gcp/Azure/GenericK8s)")
	fmt.Println("  --CaFilePath          <path>    CA certificate file path")
	fmt.Println("  --InstallDir          <path>    Custom installation directory (default: /usr/local/alibabacloudkmsagent)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  install_alibabacloud_kms_agent --install --AuthMethod ECSInstanceIdentity --AapArn <arn>")
	fmt.Println("  install_alibabacloud_kms_agent --status")
	fmt.Println("  install_alibabacloud_kms_agent --upgrade")
	fmt.Println("  install_alibabacloud_kms_agent --uninstall")
}

func checkRoot() (err error) {
	if runtime.GOOS == "windows" {
		return nil
	}
	if os.Geteuid() != 0 {
		return fmt.Errorf("this script must be run as root")
	}
	return nil
}

// Initialize the agent
func install() (err error) {
	if err = checkRoot(); err != nil {
		return
	}
	if err = validateInstallParams(); err != nil {
		return
	}

	// mkdir
	err = os.MkdirAll(RunDir, 0755)
	if err != nil {
		err = fmt.Errorf("mkdir run dir error %v", err.Error())
		return
	}

	// install agent binary
	err = installAgentBinary()
	if err != nil {
		err = fmt.Errorf("install agent error %v", err.Error())
		return
	}

	// install config file
	err = installConfigFile()
	if err != nil {
		err = fmt.Errorf("install agent config error %v", err.Error())
		return
	}

	// copy IDaaS config if relative path
	if err = copyIdaasConfigIfRelative(); err != nil {
		err = fmt.Errorf("copy IDaaS config error %v", err.Error())
		return
	}

	// copy CA file if relative path
	if err = copyCaFileIfRelative(); err != nil {
		err = fmt.Errorf("copy CA file error %v", err.Error())
		return
	}

	// update config with user parameters
	err = updateConfigFile()
	if err != nil {
		err = fmt.Errorf("update agent config error %v", err.Error())
		return
	}

	// Windows: use absolute log path to avoid working directory issues when running as service
	if runtime.GOOS == "windows" {
		logDir := filepath.Join(os.Getenv("ProgramData"), "AlibabaCloud", "KMSAgent", "logs")
		if err = os.MkdirAll(logDir, 0755); err != nil {
			err = fmt.Errorf("mkdir log dir error %v", err.Error())
			return
		}
		cfgPath := filepath.Join(RunDir, AgentConfig)
		logPath := strings.ReplaceAll(logDir+`/`, `\`, `/`)
		if err = updateTomlConfig(cfgPath, "LogPath", logPath); err != nil {
			err = fmt.Errorf("update log path error %v", err.Error())
			return
		}
	}

	// install systemd service file (Linux only)
	if runtime.GOOS != "windows" {
		err = installSystemdFile()
		if err != nil {
			err = fmt.Errorf("install system service config error %v", err.Error())
			return
		}
	}

	// mkdir for token file
	err = os.MkdirAll(filepath.Dir(TokenFile), 0755)
	if err != nil {
		err = fmt.Errorf("mkdir token dir error %v", err.Error())
		return
	}

	// generate SSRF token
	if err = generateToken(); err != nil {
		err = fmt.Errorf("generate token error %v", err.Error())
		return
	}

	// start service
	sm := newServiceManager()
	if systemd, ok := sm.(*SystemdManager); ok {
		if err = systemd.DaemonReload(); err != nil {
			fmt.Println("Warning: systemctl daemon-reload failed. Falling back to direct start.")
			sm = &DirectManager{}
		}
	}
	if err = sm.Start(); err != nil {
		return err
	}

	// health check
	if err = healthCheck(); err != nil {
		err = fmt.Errorf("health check failed: %v", err.Error())
		return
	}

	fmt.Println("Installation completed successfully")
	return nil
}

// Uninstall the agent
func uninstall() (err error) {
	if err = checkRoot(); err != nil {
		return
	}

	sm := newServiceManager()
	if err = sm.Stop(); err != nil {
		fmt.Printf("Warning: %v\n", err)
	}

	if runtime.GOOS == "windows" {
		os.RemoveAll(RunDir)
		os.Remove(TokenFile)
	} else {
		exec.Command("rm", "-f", SystemdFilesDir+"/"+Agent+".service").Run()
		exec.Command("rm", "-rf", RunDir).Run()
		exec.Command("rm", "-f", TokenFile).Run()
		sm.DaemonReload()
	}

	fmt.Println("Uninstallation completed successfully")
	return nil
}

// Start the agent
func start() (err error) {
	return newServiceManager().Start()
}

// Stop the agent
func stop() (err error) {
	return newServiceManager().Stop()
}

// Restart the agent
func restart() (err error) {
	return newServiceManager().Restart()
}

// Check the status of the agent
func status() (err error) {
	var httpPort int
	httpPort, err = getHttpPort(filepath.Join(RunDir, AgentConfig))
	if err != nil {
		return errors.New("Error retrieving HTTP port:" + err.Error())
	}

	response, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/ping", httpPort))
	if err != nil {
		return errors.New("Error getting status: " + err.Error())
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return errors.New("Service is not healthy. Response StatusCode: " + response.Status)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return errors.New("Error reading response body: " + err.Error())
	}

	bodyString := strings.TrimSpace(string(body))
	if bodyString != "healthy" {
		return errors.New("Service is not healthy. Response Body: " + bodyString)
	}

	fmt.Println("Service is healthy, Response Body:" + string(body))
	return nil
}

// Upgrade the agent
func upgrade() (err error) {
	if err = checkRoot(); err != nil {
		return
	}
	err = installAgentBinary()
	if err != nil {
		err = fmt.Errorf("install agent error %v", err.Error())
		return
	}
	err = restart()
	if err != nil {
		return
	}
	fmt.Println("Upgrade completed successfully")
	return nil
}

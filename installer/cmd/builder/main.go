package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// =============================================================================
// Build Script: Compile KMS Agent from source and package into install binary
// =============================================================================

var (
	agentSourceDir = flag.String("agent-src", "", "Path to agent source directory (default: auto-detect from ..)")
	outputName     = flag.String("o", "install_alibabacloud_kms_agent", "Output filename for install binary")
	buildArm64     = flag.Bool("arm64", true, "Also build arm64 variant")
	targetOS       = flag.String("os", "linux", "Target OS for install program (linux|windows)")
)

// Target architectures to build
type targetArch struct {
	goos   string
	goarch string
	suffix string
}

func main() {
	flag.Parse()

	fmt.Println("========================================")
	fmt.Println("KMS Agent Install Builder")
	fmt.Println("========================================")

	// Determine project root from current working directory
	// Assumes we are running from <root>/cmd/builder/
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get working directory: %v\n", err)
		os.Exit(1)
	}
	projectRoot := filepath.Join(wd, "..", "..")
	projectRoot, err = filepath.Abs(projectRoot)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to resolve project root: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Project root:", projectRoot)

	// Determine agent source directory
	var agentDir string
	if *agentSourceDir != "" {
		agentDir = *agentSourceDir
	} else {
		// Try default relative path from project root
		agentDir = filepath.Join(projectRoot, "..")
	}
	agentDir, err = filepath.Abs(agentDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to resolve agent source path: %v\n", err)
		os.Exit(1)
	}

	if _, err := os.Stat(agentDir); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Agent source directory not found: %s\n", agentDir)
		fmt.Fprintln(os.Stderr, "Use -agent-src to specify the correct path")
		os.Exit(1)
	}
	fmt.Println("Agent source:", agentDir)

	// Platform-specific directory for embedded resources
	platformDir := filepath.Join(projectRoot, "cmd", "install", *targetOS)
	if err := os.MkdirAll(platformDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create platform directory: %v\n", err)
		os.Exit(1)
	}

	installDir := filepath.Join(projectRoot, "cmd", "install")

	// Build install program for each architecture separately,
	// so each install binary only embeds the agent for its own architecture.
	installArchs := []targetArch{}
	if *targetOS == "linux" {
		installArchs = append(installArchs, targetArch{goos: "linux", goarch: "amd64", suffix: ""})
		if *buildArm64 {
			installArchs = append(installArchs, targetArch{goos: "linux", goarch: "arm64", suffix: "-linux-arm64"})
		}
	} else {
		installArchs = append(installArchs, targetArch{goos: "windows", goarch: "amd64", suffix: ".exe"})
		if *buildArm64 {
			installArchs = append(installArchs, targetArch{goos: "windows", goarch: "arm64", suffix: "-arm64.exe"})
		}
	}

	for idx, t := range installArchs {
		fmt.Println()
		fmt.Printf("--- Building install program for %s/%s ---\n", t.goos, t.goarch)

		// Clean platform dir to ensure only current-arch agent is embedded
		if err := cleanPlatformDir(platformDir); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to clean platform directory: %v\n", err)
			os.Exit(1)
		}

		// Build agent for current architecture only
		if err := buildAgent(agentDir, platformDir, t); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to build agent for %s/%s: %v\n", t.goos, t.goarch, err)
			os.Exit(1)
		}

		// Create empty placeholder for the other architecture to satisfy go:embed
		otherArch := "arm64"
		if t.goarch == "arm64" {
			otherArch = "amd64"
		}
		if err := createPlaceholder(platformDir, *targetOS, otherArch); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create placeholder: %v\n", err)
			os.Exit(1)
		}

		// Copy static files
		if err := copyStaticFiles(agentDir, platformDir, *targetOS); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to copy static files: %v\n", err)
			os.Exit(1)
		}
		if err := cleanupEmbedConfig(platformDir, *targetOS); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to cleanup embed config: %v\n", err)
			os.Exit(1)
		}

		// Build install program
		var outputPath string
		if idx == 0 {
			outputPath = filepath.Join(projectRoot, *outputName)
		} else {
			outputPath = filepath.Join(projectRoot, *outputName+"_"+t.goarch)
		}
		if *targetOS == "windows" {
			outputPath += ".exe"
		}
		if err := buildInstall(installDir, *targetOS, t.goarch, outputPath); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to build install program (%s): %v\n", t.goarch, err)
			os.Exit(1)
		}
	}

	fmt.Println()
	fmt.Println("========================================")
	fmt.Println("Build completed successfully!")
	fmt.Println("========================================")
}

func buildAgent(agentDir, embedDir string, t targetArch) error {
	outputName := "alibabacloud-kms-agent" + t.suffix
	outputPath := filepath.Join(embedDir, outputName)

	fmt.Printf("Building agent: GOOS=%s GOARCH=%s -> %s\n", t.goos, t.goarch, outputPath)

	cmd := exec.Command("go", "build", "-o", outputPath, ".")
	cmd.Dir = agentDir
	cmd.Env = append(os.Environ(),
		"CGO_ENABLED=0",
		"GOOS="+t.goos,
		"GOARCH="+t.goarch,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, string(output))
	}

	fmt.Println("  OK:", outputPath)
	return nil
}

func copyStaticFiles(agentDir, platformDir, targetOS string) error {
	// Extract default config from README
	readmePath := filepath.Join(agentDir, "README.md")
	configContent, err := extractConfigFromREADME(readmePath)
	if err != nil {
		return fmt.Errorf("extract config from README: %v", err)
	}
	cfgPath := filepath.Join(platformDir, "config.toml")
	fmt.Printf("Extracting config from %s -> %s\n", readmePath, cfgPath)
	if err := os.WriteFile(cfgPath, []byte(configContent), 0644); err != nil {
		return fmt.Errorf("write config.toml: %v", err)
	}

	files := []struct {
		src string
		dst string
	}{}

	// Linux-only: copy systemd service file
	if targetOS == "linux" {
		files = append(files, struct {
			src string
			dst string
		}{
			src: filepath.Join(agentDir, "deploy", "linux", "alibabacloud-kms-agent.service"),
			dst: filepath.Join(platformDir, "alibabacloud-kms-agent.service"),
		})
	}

	for _, f := range files {
		fmt.Printf("Copying %s -> %s\n", f.src, f.dst)
		data, err := os.ReadFile(f.src)
		if err != nil {
			return fmt.Errorf("read %s: %v", f.src, err)
		}
		if err := os.WriteFile(f.dst, data, 0644); err != nil {
			return fmt.Errorf("write %s: %v", f.dst, err)
		}
	}

	return nil
}

func extractConfigFromREADME(readmePath string) (string, error) {
	data, err := os.ReadFile(readmePath)
	if err != nil {
		return "", err
	}
	content := string(data)
	// Find first ```toml block
	startIdx := strings.Index(content, "```toml")
	if startIdx == -1 {
		return "", fmt.Errorf("no toml code block found in README")
	}
	startIdx += len("```toml")
	endIdx := strings.Index(content[startIdx:], "```")
	if endIdx == -1 {
		return "", fmt.Errorf("unclosed toml code block in README")
	}
	return strings.TrimSpace(content[startIdx : startIdx+endIdx]), nil
}

func cleanupEmbedConfig(embedDir, targetOS string) error {
	cfgPath := filepath.Join(embedDir, "config.toml")
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	var out []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		// 移除所有注释行
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		// 移除硬编码的杭州地域
		if strings.HasPrefix(trimmed, `Region = "cn-hangzhou"`) {
			continue
		}
		// 移除硬编码的 Endpoint
		if strings.HasPrefix(trimmed, `Endpoint = "kms.cn-hangzhou.aliyuncs.com"`) {
			continue
		}
		// 移除 ClientKey 相关配置
		if strings.HasPrefix(trimmed, "ClientKeyConfigPath") || strings.HasPrefix(trimmed, "ClientKeyPasswordPath") {
			continue
		}
		// Windows: 使用绝对日志路径避免服务运行时工作目录问题
		if targetOS == "windows" && strings.HasPrefix(trimmed, `LogPath = "./logs/"`) {
			out = append(out, `LogPath = "C:/ProgramData/AlibabaCloud/KMSAgent/logs/"`)
			continue
		}
		out = append(out, line)
	}
	content := strings.Join(out, "\n")
	// 清理连续空行
	content = regexp.MustCompile(`\n{3,}`).ReplaceAllString(content, "\n\n")
	return os.WriteFile(cfgPath, []byte(content), 0644)
}

func cleanPlatformDir(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".go") {
			continue
		}
		path := filepath.Join(dir, name)
		fmt.Printf("Removing stale file: %s\n", path)
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return nil
}

func createPlaceholder(platformDir, goos, arch string) error {
	var name string
	if goos == "linux" {
		if arch == "amd64" {
			name = "alibabacloud-kms-agent"
		} else {
			name = "alibabacloud-kms-agent-linux-arm64"
		}
	} else {
		if arch == "amd64" {
			name = "alibabacloud-kms-agent.exe"
		} else {
			name = "alibabacloud-kms-agent-arm64.exe"
		}
	}
	path := filepath.Join(platformDir, name)
	if err := os.WriteFile(path, []byte{}, 0644); err != nil {
		return err
	}
	fmt.Printf("Created placeholder for %s/%s: %s\n", goos, arch, path)
	return nil
}

func buildInstall(installDir, goos, goarch, output string) error {
	fmt.Printf("Building install program: GOOS=%s GOARCH=%s -> %s\n", goos, goarch, output)

	cmd := exec.Command("go", "build", "-o", output, ".")
	cmd.Dir = installDir
	cmd.Env = append(os.Environ(),
		"CGO_ENABLED=0",
		"GOOS="+goos,
		"GOARCH="+goarch,
	)

	outputBytes, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("%v: %s", err, string(outputBytes))
	}

	fmt.Println("  OK:", output)
	return nil
}

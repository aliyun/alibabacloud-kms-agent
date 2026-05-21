package cmd

import (
	"encoding/json"
	"fmt"
	"github.com/aliyun/alibabacloud-kms-agent/internal/conf"
	"github.com/spf13/cobra"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

var waitCmd = &cobra.Command{
	Use:   "wait",
	Short: "wait till kms agent is launched successfully",
	Run: func(cmd *cobra.Command, args []string) {
		var configPath string
		if len(args) > 0 {
			// Specify configuration file
			configPath = args[0]
		} else {
			// Find configuration files in the same directory
			exePath, err := os.Executable()
			if err != nil {
				_, _ = fmt.Fprintf(os.Stderr, "cat get execute opath: %v\n", err)
				os.Exit(1)
			}

			exeDir := filepath.Dir(exePath)
			if fileExists(exeDir + "/" + "config.toml") {
				configPath = exeDir + "/" + "config.toml"
			}
		}
		waitUntilReady(configPath)
	},
}

func loadConfig(configPath string) conf.Config {
	var cfg conf.Config
	var err error
	_, _ = fmt.Fprintf(os.Stderr, "loading config from %s\n", configPath)
	if configPath == "" {
		cfg = conf.DefaultConfig()
	} else {
		cfg, err = conf.LoadConfigFormFile(configPath)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "failed to load config from file: %v\n", err)
			os.Exit(1)
		}
	}
	{
		b, _ := json.Marshal(cfg)
		_, _ = fmt.Fprintf(os.Stderr, "success load config: %s\n", string(b))
	}
	return cfg
}

func waitUntilReady(configPath string) {
	fmt.Println("Waiting for KMS Agent ...")
	cfg := loadConfig(configPath)
	port := *cfg.Server.HttpPort

	count := 0
	timer := time.NewTimer(200 * time.Millisecond)
	defer timer.Stop()
	for {
		<-timer.C
		resp, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/ping", port))
		if err == nil && resp != nil && resp.StatusCode == http.StatusOK {
			fmt.Println("OK")
			return
		}
		if count++; count%10 == 0 {
			fmt.Printf("ping count: %d\n", count)
		}
		timer.Reset(200 * time.Millisecond)
	}
}

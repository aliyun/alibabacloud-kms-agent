package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/aliyun/alibabacloud-kms-agent/internal/cache"
	"github.com/aliyun/alibabacloud-kms-agent/internal/conf"
	"github.com/aliyun/alibabacloud-kms-agent/internal/kms"
	"github.com/aliyun/alibabacloud-kms-agent/internal/logger"
	"github.com/aliyun/alibabacloud-kms-agent/internal/service"
	"github.com/spf13/cobra"
)

var agentCmd = &cobra.Command{
	Use:   "agent",
	Short: "run the alibabacloud-kms-agent",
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

		startAgent(configPath)
	},
}

func startAgent(configPath string) {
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

	var lw logger.Wrapper
	if cfg.Log.LogMode == nil || *cfg.Log.LogMode == conf.LogModeFile {
		// 未设置或者为File则输出到文件
		lw, err = logger.NewLogger(cfg.Log)
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
			os.Exit(1)
		}
	} else if *cfg.Log.LogMode == conf.LogModeStdout {
		// 显式设置为Stdout则输出到stdout，主要用于ACK场景
		lw, err = logger.NewDefaultLogger()
		if err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "failed to initialize default logger: %v\n", err)
			os.Exit(1)
		}
	} else {
		_, _ = fmt.Fprintf(os.Stderr, "invalid log mode: %v\n", *cfg.Log.LogMode)
		os.Exit(1)
	}

	cacheStore, err := cache.NewCacheStore(cfg.Cache)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to initialize cache store: %v\n", err)
		os.Exit(1)
	}

	kmsClient, err := kms.NewKeyManagementService(cfg.Kms, lw)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to initialize kms: %v\n", err)
		os.Exit(1)
	}

	lw.Info("initialize kms with credentials: %v\n", kmsClient.GetCredentialType())
	_, _ = fmt.Fprintf(os.Stdout, "initialize kms with credentials: %v\n", kmsClient.GetCredentialType())

	err = kmsClient.SelfCheck()
	if err != nil {
		lw.Error("kms self check failed: %v\n", err)
	}

	server, err := service.NewServer(cfg.Server, cacheStore, kmsClient, lw)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "failed to initialize http server: %v\n", err)
		os.Exit(1)
	}

	// start server
	server.Serve()
}

func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return err == nil && !info.IsDir()
}

const (
	EnvACK = "ACK"
	EnvECS = "ECS"
)

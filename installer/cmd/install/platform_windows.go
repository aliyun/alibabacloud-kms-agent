//go:build windows

package main

import "install-kms-agent/cmd/install/windows"

var agentBinaryAMD64 = windows.AgentBinaryAMD64
var agentBinaryARM64 = windows.AgentBinaryARM64
var defaultConfig = windows.DefaultConfig
var defaultService = windows.DefaultService

const (
	Agent           = windows.Agent
	AgentArm        = windows.AgentArm
	AgentConfig     = windows.AgentConfig
	SystemdFilesDir = windows.SystemdFilesDir
)

var (
	RunDir    = windows.RunDir
	TokenFile = windows.TokenFile
)

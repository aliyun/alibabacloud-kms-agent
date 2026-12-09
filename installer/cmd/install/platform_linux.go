//go:build linux

package main

import "install-kms-agent/cmd/install/linux"

var agentBinaryAMD64 = linux.AgentBinaryAMD64
var agentBinaryARM64 = linux.AgentBinaryARM64
var defaultConfig = linux.DefaultConfig
var defaultService = linux.DefaultService

const (
	Agent           = linux.Agent
	AgentArm        = linux.AgentArm
	AgentConfig     = linux.AgentConfig
	SystemdFilesDir = linux.SystemdFilesDir
	TokenFile       = linux.TokenFile
)

var RunDir = linux.RunDir

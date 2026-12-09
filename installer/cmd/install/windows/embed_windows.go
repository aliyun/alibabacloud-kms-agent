package windows

import _ "embed"

//go:embed alibabacloud-kms-agent.exe
var AgentBinaryAMD64 []byte

//go:embed alibabacloud-kms-agent-arm64.exe
var AgentBinaryARM64 []byte

//go:embed config.toml
var DefaultConfig []byte

// Windows does not use systemd service files
var DefaultService []byte

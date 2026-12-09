package linux

import _ "embed"

//go:embed alibabacloud-kms-agent
var AgentBinaryAMD64 []byte

//go:embed alibabacloud-kms-agent-linux-arm64
var AgentBinaryARM64 []byte

//go:embed config.toml
var DefaultConfig []byte

//go:embed alibabacloud-kms-agent.service
var DefaultService []byte

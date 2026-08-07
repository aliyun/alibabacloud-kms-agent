package windows

import (
	"os"
	"path/filepath"
)

const (
	Agent           = "alibabacloud-kms-agent.exe"
	AgentArm        = "alibabacloud-kms-agent-arm64.exe"
	AgentConfig     = "config.toml"
	SystemdFilesDir = ""
)

var (
	RunDir    = filepath.Join(os.Getenv("ProgramFiles"), "AlibabaCloud", "KMSAgent")
	TokenFile = filepath.Join(os.Getenv("ProgramData"), "AlibabaCloud", "KMSAgent", "token")
)

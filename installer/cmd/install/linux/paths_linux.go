package linux

const (
	Agent           = "alibabacloud-kms-agent"
	AgentArm        = "alibabacloud-kms-agent-linux-arm64"
	AgentConfig     = "config.toml"
	SystemdFilesDir = "/etc/systemd/system"
	TokenFile       = "/var/run/kmstoken"
)

var RunDir = "/usr/local/alibabacloudkmsagent"

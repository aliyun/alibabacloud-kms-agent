package useragent

const DefaultUserAgent = "alibabacloud-kms-agent"

var globalUserAgent = DefaultUserAgent

func RegisterUserAgent(useragent string) {
	globalUserAgent = globalUserAgent + "/" + useragent
}

func GetUserAgent() string {
	return globalUserAgent
}

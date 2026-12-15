# Alibaba Cloud KMS Agent

English | [简体中文](README-zh.md)
![](https://aliyunsdk-pages.alicdn.com/icons/AlibabaCloud.svg)

Alibaba Cloud KMS Agent is an HTTP proxy service that can be deployed in local development environments, virtual machines, and container environments.
It provides a more convenient way for business applications to access Alibaba Cloud KMS.
KMS Agent currently offers secret retrieval functionality, fetching secrets from Alibaba Cloud KMS and providing them to applications, thus simplifying the authentication and caching management tasks for directly accessing KMS.

The Alibaba Cloud KMS Agent uses the Alibaba Cloud [Default Credential Chain](https://help.aliyun.com/zh/sdk/developer-reference/v2-manage-go-access-credentials?spm=a2c4g.11186623.help-menu-262060.d_1_9_1_2.33a45c4fAoE9MW&scm=20140722.H_2579531._.OR_help-T_cn~zh-V_1#3ca299f04bw3c) to access KMS.
It supports authentication methods such as Alibaba Cloud AK/SK, STSToken, ECSRAMRole, and OIDC.
Additionally, the KMS Agent supports both public gateway and dedicated instance gateway options for accessing Alibaba Cloud KMS.

The KMS Agent consists of four parts: HTTPServer, Caching, KMS Service, and Log Management.
These components can be configured via a configuration file. By default, the KMS Agent enables protection against Server-Side Request Forgery (SSRF) in the HTTPServer.
When enabled, applications need to provide an SSRF Token to access the Agent and retrieve secrets.
It is highly recommended to enable this protection when deploying in VM or physical machine environments.

## Download Prebuilt Binaries

Starting from version 1.1.0, prebuilt binaries for common platforms are automatically published to [GitHub Releases](https://github.com/aliyun/alibabacloud-kms-agent/releases) via GitHub Actions when a new tag is pushed.

The following platform binaries are provided:

| Platform | Architecture |
|----------|-------------|
| Linux    | amd64, arm64 |
| Windows  | amd64, arm64 |
| macOS    | amd64, arm64 |

Visit the release page and download the binary matching your platform. No compilation is required.

## Build Agent Binary

> If you have already downloaded the prebuilt binary, you can skip this section.

For source code installation, you need to have the Go environment installed, download the source code, and compile it.

Install Go Environment
Reference: https://go.dev/doc/install

### Download Source Code
```bash
git clone https://github.com/aliyun/alibabacloud-kms-agent
go mod download
```

### Compiling
#### Compiling 64-bit executable programs for Linux and Windows on Mac
```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build .
```

#### Compiling 64-bit executable programs for Mac and Windows on Linux
```bash
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build .
```

#### Compiling 64-bit executable programs for Mac and Linux on Windows
```bash
SET CGO_ENABLED=0 SET GOOS=darwin SET GOARCH=amd64 go build .
SET CGO_ENABLED=0 SET GOOS=linux SET GOARCH=amd64 go build  .
```

## Deploy the Agent
### Agent Configuration Instructions
```toml
# All configurations
[Server]
# Optional, the default is 2025. By default, listens on the local address 127.0.0.1:2025
HttpPort = 2025
# Optional, the default is ["X-KMS-Token", "X-Vault-Token"]
# Agent will check SSRF Token carried in the SSRFHeaders list header
SSRFHeaders = ["X-KMS-Token"]
# Optional, the default is 2025 ["KMS_TOKEN", "KMS_SESSION_TOKEN", "KMS_CONTAINER_AUTHORIZATION_TOKEN"]. Variable values can be specific values or file paths like file:///var/run/awssmatoken.
# Agent will parse SSRF Token from the SSRFEnvVariables list’s Env and compare with Token in request Header. Access is allowed if they match
SSRFEnvVariables = ["KMS_TOKEN"]
# Optional, the default is "/v1/".
# Sets URI prefix for path-based access
PathPrefix = "/v1/"
# Optional, the default is 800
# Maximum number of requests Agent can handle concurrently
MaxConn = 800
# Optional, the default is 0
# 0 indicates secrets are returned in KMS GetSecretvalue format; 1 indicates AWS SeceretManager GetSecretvalue format; 2 indicates key-value format
ResponseType = 0
# Optional, the default is true
# When accessing Alibaba Cloud KMS services fails and cached secrets have expired, IgnoreTransientErrors returns expired credentials when true, and a failure when false
IgnoreTransientErrors = true

[Kms]
# Optional, the default is cn-hangzhou
# Region of the KMS being accessed
Region = "cn-hangzhou"
# Optional, defaults to Alibaba Cloud SDK addressing logic
# Can set Endpoint to choose between public or dedicated gateway for KMS service access
#Endpoint = <instanceId>.cryptoservice.kms.aliyuncs.com # Dedicated gateway address for KMS instance
Endpoint = "kms.cn-hangzhou.aliyuncs.com"  # Public gateway address for KMS
# Optional, the default is "". Only required for KMS instance gateway access.
# Agent has built-in CA certificates for some regional instance gateways, which don’t require setting this parameter as per alibaba-kms-agent/internal/kms/privateca.go.
CaFilePath = ""
# Optional, the default value is "", ECSInstanceIdentity, ACKOidcJwt, ClientKey
AuthMethod = ""
# Optional, the default value is ""
AapArn = ""
# Optional, the default value is "", just for ACKOidcJwt
TokenPath = ""
# Optional, the default value is "", just for ClientKey
ClientKeyConfigPath = ""
# # Optional, the default value is "", just for ClientKey
ClientKeyPasswordPath = ""

[Cache]
# Optional, cache type, the default is InMemory. Currently, only supports InMemory cache
CacheType = "InMemory"
# Optional, defaults to cache a maximum of 1000 secrets. With CacheSize=0, cache is disabled, and every request accesses Alibaba Cloud KMS service
CacheSize = 1000
# Optional, defaults to cache validity period of 300s
TtlSeconds = 300
# Optional, the default is false.
# When cache secrets reach the CacheSize limit, EnableLRU is false, and it deletes the earliest cached credentials by start time. When true, deletes the least recently used credentials.
EnableLRU = false

[Log]
# Optional, the default is debug. Options include info, warn, error
LogLevel = "debug"
# Optional, defaults to log storage in the application’s startup directory as ./logs/
LogPath = "./logs/"
# Optional, single log size, the default is 100M
MaxSize = 100
# Optional, maximum number of  log files, the default is 2
MaxBackups = 2
```

### Local Deployment
#### 1. Set Environment Variables
```bash
export ALIBABA_CLOUD_ACCESS_KEY_ID=***
export ALIBABA_CLOUD_ACCESS_KEY_SECRET=***
export KMS_TOKEN='file:///var/run/kmstoken'
```
#### 2. Set SSRF Token
```bash
# Generate a random SSRF token and save it to the local file /var/run/kmstoken
./alibabacloud-kms-agent token /var/run/kmstoken
```
#### 3. Configuration File
Refer to the Agent configuration instructions to modify the configuration file as needed.
```toml
# Config demo
[Server]
HttpPort = 2025

[AliyunKMS]
Region = "cn-hangzhou"

[Cache]
CacheType = "InMemory"
CacheSize = 1000
TtlSeconds = 300

[Log]
LogLevel = "Debug"
LogPath = "./logs/"
MaxSize = 100
MaxBackups = 2
```
#### 4. Start the Agent
Place the binary and configuration file in the same directory, and start the process.
```bash
./alibabacloud-kms-agent agent ./config.toml
```

### Linux Environment Deployment
Deploy the KMS agent on a Linux server and manage it with systemd.

#### 1. Set Identity Credentials
If the deployment environment is Alibaba Cloud ECS, it is recommended to use ECSRamRole for secure authentication to access Alibaba Cloud KMS. You can also use environment variables or Credentials configuration files for authentication.
Refer to [Attach an Instance RAM Role](https://help.aliyun.com/zh/ecs/user-guide/attach-an-instance-ram-role-to-an-ecs-instance?spm=a2c4g.11174283.help-menu-25365.d_4_11_3.15cade53RS4CV9&scm=20140722.H_61175._.OR_help-T_cn~zh-V_1) for setting an Instance RAM Role for ECS.

#### 2. Install and Start the Agent
```bash
cd alibabacloud-kms-agent/deploy/linux
```
Ensure current directory contains alibabacloud-kms-agent, config.toml, and alibabacloud-kms-agent.service, then execute the installation script.
```bash
sudo bash -x ./install.sh
```
Executing install.sh  will create the SSRF token file and manage the alibabacloud-kms-agent process with systemd, starting it. You can modify the User field in alibabacloud-kms-agent.service to change the system user running the Agent.

### Sidecar Container Deployment
Use the docker-compose tool to orchestrate the Agent sidecar container and application container.
Navigate to deploy/docker-compose.
```bash
cd alibabacloud-kms-agent/deploy/docker-compose/
```

#### 1. Create Container Dockerfiles
Create Dockerfile for both Agent Sidecar container and business container. Refer to Dockerfile.agent and Dockerfile.app in the deploy/docker-compose/ directory. 

#### 2. Write a Container Orchestration File
Create docker-compose.yaml, referring to docker-compose.yaml in the deploy/docker-compose/ directory.

#### 3. Compile and Start the Containers
Place alibabacloud-kms-agent, config.toml, Dockerfile.agent, Dockerfile.app in the same directory, then execute:
```bash
docker-compose up --build
```
#### 4. Log into the app container and access the agent inside the container.

### Deploy to Alibaba Cloud ACK Container Service
Deploy the KMS Agent as a sidecar container along with the application container in Alibaba Cloud ACK Container Service.
Navigate to deploy/ack.

#### 1. Set Identity Credentials
In Alibaba Cloud ACK Container Service, it is recommended to use RRSA (RAM Roles for Service Accounts) to access KMS. You can also use environment variables or Credentials configuration files for authentication.
Refer to [Configure ServiceAccount's RAM Permissions with RRSA]((https://help.aliyun.com/zh/ack/ack-managed-and-ack-dedicated/user-guide/use-rrsa-to-authorize-pods-to-access-different-cloud-services?spm=a2c4g.11186623.0.0.7dcc2da79k2DVz)
) for enabling and configuring RRSA for the ACK cluster.

#### 2. Compile the Agent Sidecar Container Image
Navigate to the deploy/ack/agent directory, create a Dockerfile, and compile the Agent container image.
Place alibabacloud-kms-agent, config.toml in the same directory.
```bash
cd alibabacloud-kms-agent/deploy/ack/agent
docker build -t registry.cn-hangzhou.aliyuncs.com/<namespace>/<repository>:kmsagent-1.0 .
docker push registry.cn-hangzhou.aliyuncs.com/<namespace>/<repository>:kmsagent-1.0
```
#### 3. Compile the Application Container Image
Navigate to the deploy/ack/app directory, create a Dockerfile, and compile the application container image.
```bash
cd alibabacloud-kms-agent/deploy/ack/app
docker build -t registry.cn-hangzhou.aliyuncs.com/<namespace>/<repository> .
docker push registry.cn-hangzhou.aliyuncs.com/<namespace>/<repository>:app-1.0
```
#### 4. Write the K8s YAML Resource File and Deploy the Containers
Refer to the deployment-demo.yaml file in alibabacloud-kms-agent/deploy/ack/ to deploy the application and Agent containers together.

## Retrieve Secret
### Curl
```bash
# Read token from file
curl -v -H "X-Vault-Token:$(</var/run/kmstoken)" 'http://localhost:2025/secretsmanager/get?secretId=<SecretId>'

# Directly write token
curl -v -H "X-Vault-Token:<token>" 'http://localhost:2025/secretsmanager/get?secretId=<SecretId>'
```

### Force Refresh Cache
By default, a credential is served from the local cache while it is still valid. To fetch the latest value from KMS, append `forceRefresh=true` to the request:
```bash
curl -v -H "X-Vault-Token:<token>" 'http://localhost:2025/secretsmanager/get?secretId=<SecretId>&forceRefresh=true'
```
Force refresh bypasses the local cache and calls KMS. If the refresh fails, the KMS error is returned; a stale cached value is never returned. Normal requests still honor `IgnoreTransientErrors`.

### Using Go Code
```go
package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func main() {
	url := fmt.Sprintf("http://localhost:2025/secretsmanager/get?secretId=%s", "agent-test")

	token, err := ioutil.ReadFile("/var/run/kmstoken")
	if err != nil {
		fmt.Printf("error reading token file: %v\n", err)
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("error creating request: %v\n", err)
	}

	req.Header.Add("X-KMS-Token", string(token))

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("error sending request: %v \n", err)
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	fmt.Printf("status code %d - %s \n", resp.StatusCode, string(body))
}
```
## Release Note
| Version | Date       | Change Log        |
|---------|------------|---------|
| 1.0.0   | 2025-01-19 | Initial release  |
| 1.1.0   | 2026-05-20 | Support for Alibaba Cloud native authentication |

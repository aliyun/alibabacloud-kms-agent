# install-alibabacloud-kms-agent

KMS Agent 一键安装工具。将 Agent 二进制、配置文件、systemd 服务文件打包为单个可执行文件，实现零依赖、零网络下载的离线安装。

## 功能特性

- **单文件分发**：install 程序内嵌 agent 二进制、默认配置和 systemd 服务模板，无需外部依赖
- **多架构支持**：自动检测目标机器架构（amd64 / arm64），分发对应二进制
- **多种安装来源**：
  - 内嵌二进制（默认，完全离线）
  - `PLUGIN_DIR` 环境变量指定预置文件
- **多云认证**：支持阿里云 ECS/ACK、AWS EC2/EKS、GCP VM/GKE、Azure VM/AKS、通用 Kubernetes 等
- **systemd 集成**：自动注册、启用并启动 systemd 服务
- **健康检查**：安装完成后自动检查 HTTP `/ping` 接口
- **完整测试**：包含单元测试覆盖参数解析、配置更新、文件操作等

## 支持的系统

| 系统    | 架构   | 说明                |
|---------|--------|---------------------|
| Linux   | amd64  | 内嵌预编译二进制    |
| Linux   | arm64  | 内嵌预编译二进制    |
| Windows | amd64  | 内嵌预编译二进制    |


## 支持的认证方式

### 阿里云

| 云平台     | AuthMethod            |
|------------|-----------------------|
| 阿里云 ECS | `ECSInstanceIdentity` |
| 阿里云 ACK | `ACKOidcJwt`          |

### 默认凭证链

| 说明               | AuthMethod |
|--------------------|------------|
| 阿里云默认凭证链 | （不传）   |

### 多云认证

| 云平台    | AuthMethod              | 必需参数                                      |
|-----------|-------------------------|-----------------------------------------------|
| AWS EC2   | `AwsEc2PKCS7`           | `--AapArn`、`--IdaasConfigPath`               |
| AWS EKS   | `AwsEksOIDC`            | `--AapArn`、`--IdaasConfigPath`               |
| GCP VM    | `GcpVmOIDC`             | `--AapArn`、`--IdaasConfigPath`               |
| GCP GKE   | `GcpGkeOIDC`            | `--AapArn`、`--IdaasConfigPath`               |
| Azure VM  | `AzureVmOIDC`           | `--AapArn`、`--IdaasConfigPath`               |
| Azure AKS | `AzureAksOIDC`          | `--AapArn`、`--IdaasConfigPath`               |
| 通用 K8s  | `GenericKubernetesOIDC` | `--AapArn`、`--IdaasConfigPath`               |


## 安装目录

安装后文件分布如下：

```
/usr/local/alibabacloudkmsagent/           # 主目录
├── alibabacloud-kms-agent                  # Agent 可执行二进制
└── config.toml                             # Agent 配置文件

/etc/systemd/system/
└── alibabacloud-kms-agent.service          # Systemd 服务文件

/var/run/kmstoken                           # SSRF Token 文件
```

## 快速开始

### 1. 构建安装程序

```bash
cd cmd/builder && go run main.go -agent-src <agent源码路径>
```

或使用项目根目录的 `build.ps1`（PowerShell）：

```powershell
.\build.ps1
```

构建完成后，项目根目录生成：
- `install_alibabacloud_kms_agent`（Linux amd64）
- `install_alibabacloud_kms_agent_arm64`（Linux arm64）
- `install_alibabacloud_kms_agent.exe`（Windows amd64）

### 2. 安装 Agent

**阿里云 ECS（最简示例，完全离线）**

```bash
./install_alibabacloud_kms_agent --install --AuthMethod ECSInstanceIdentity --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" 
```

**阿里云 ACK（需指定 OIDC Token 路径）**

```bash
./install_alibabacloud_kms_agent --install --AuthMethod ACKOidcJwt --TokenPath /var/run/secrets/tokens/oidc-token --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" 
```

**AWS EC2（多云认证，PKCS7 联邦认证）**

> 适用场景：在 AWS EC2 实例上运行，通过 EC2 实例身份（PKCS7 签名）向阿里云 IDaaS 换取访问令牌，进而调用 KMS。

**前置准备（在阿里云控制台完成）**

| 序号 | 操作 | 获取物 |
|------|------|--------|
| 1 | 在 KMS 控制台创建 **Application Access Point (AAP)** | AAP ARN（如 `acs:kms:ap-southeast-1:1234567890123456:applicationaccesspoint/my-aap`） |
| 2 | 在 KMS 控制台为 AAP 绑定 **专属实例** | KMS Endpoint（如 `kst-xxx.cryptoservice.kms.aliyuncs.com`） |
| 3 | 在 **IDaaS M2M 应用管理** 中创建应用，认证方式选择 **AWS EC2 / PKCS7** | IDaaS 配置文件（如 `xxx_idaasApplicationInfo.json`，请替换为实际文件名） |
| 4 | 若使用专属实例，下载 **专属 CA 证书** | CA 文件（如 `PrivateKmsCA_kst-xxx.pem`） |

**安装步骤**

1. 把以下文件放到 EC2 实例的同一个目录（如 `/home/ec2-user/kms`）：
   - `install_alibabacloud_kms_agent`
   - `xxx_idaasApplicationInfo.json`（IDaaS 配置文件，请替换为实际文件名）
   - `PrivateKmsCA_kst-xxx.pem`（如有）

2. 执行一键安装：

```bash
sudo ./install_alibabacloud_kms_agent --install \
  --AuthMethod AwsEc2PKCS7 \
  --AapArn "acs:kms:ap-southeast-1:1234567890123456:applicationaccesspoint/my-aap" \
  --Endpoint "kst-xxx.cryptoservice.kms.aliyuncs.com" \
  --CaFilePath "PrivateKmsCA_kst-xxx.pem" \
  --IdaasConfigPath "xxx_idaasApplicationInfo.json"
```

3. 查看安装结果：

```bash
# 看服务状态
./install_alibabacloud_kms_agent --status

# 手动测试健康检查
curl http://127.0.0.1:2025/ping
```

4. 调用 KMS API（使用 SSRF Token 鉴权）：

```bash
TOKEN=$(cat /var/run/kmstoken)
curl -H "X-KMS-Token: $TOKEN" \
  "http://127.0.0.1:2025/secretsmanager/get?secretId=my-secret"
```

**AWS EKS**

```bash
./install_alibabacloud_kms_agent --install \
  --AuthMethod AwsEksOIDC \
  --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" \
  --IdaasConfigPath "xxx_idaasApplicationInfo.json"
```

**GCP VM**

```bash
./install_alibabacloud_kms_agent --install \
  --AuthMethod GcpVmOIDC \
  --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" \
  --IdaasConfigPath "xxx_idaasApplicationInfo.json"
```

**GCP GKE**

```bash
./install_alibabacloud_kms_agent --install \
  --AuthMethod GcpGkeOIDC \
  --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" \
  --IdaasConfigPath "xxx_idaasApplicationInfo.json"
```

**Azure VM**

```bash
./install_alibabacloud_kms_agent --install \
  --AuthMethod AzureVmOIDC \
  --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" \
  --IdaasConfigPath "xxx_idaasApplicationInfo.json"
```

**Azure AKS**

```bash
./install_alibabacloud_kms_agent --install \
  --AuthMethod AzureAksOIDC \
  --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" \
  --IdaasConfigPath "xxx_idaasApplicationInfo.json"
```

**通用 Kubernetes**

```bash
./install_alibabacloud_kms_agent --install \
  --AuthMethod GenericKubernetesOIDC \
  --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" \
  --IdaasConfigPath "xxx_idaasApplicationInfo.json"
```

**默认凭证链（不传 AuthMethod）**

```bash
./install_alibabacloud_kms_agent --install
```

**自定义安装目录**

```bash
./install_alibabacloud_kms_agent --install --InstallDir /opt/kms-agent --AuthMethod ECSInstanceIdentity --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap"
```

> **注意**：如果安装时指定了 `--InstallDir`，后续所有操作（`--status`、`--start`、`--stop`、`--restart`、`--uninstall`、`--upgrade`）也必须带上相同的 `--InstallDir`，否则将操作默认安装目录。

**指定 PLUGIN_DIR（覆盖内嵌资源）**

```bash
PLUGIN_DIR=/opt/kms-agent ./install_alibabacloud_kms_agent --install --AuthMethod ECSInstanceIdentity --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap"
```

**提前放置 IDaaS 配置文件**

```bash
# 方式一：放在当前目录，通过 --IdaasConfigPath 指定
cp xxx_idaasApplicationInfo.json ./
./install_alibabacloud_kms_agent --install --AuthMethod GcpVmOIDC --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" --IdaasConfigPath xxx_idaasApplicationInfo.json

# 方式二：通过 --IdaasConfigPath 指定绝对路径
./install_alibabacloud_kms_agent --install --AuthMethod AwsEc2PKCS7 --AapArn "acs:kms:cn-hangzhou:1234567890123456:applicationaccesspoint/my-aap" --IdaasConfigPath /etc/idaas/xxx_idaasApplicationInfo.json
```

### 3. 其他操作

```bash
# 卸载
./install_alibabacloud_kms_agent --uninstall

# 启动 / 停止 / 重启 / 状态
./install_alibabacloud_kms_agent --start
./install_alibabacloud_kms_agent --stop
./install_alibabacloud_kms_agent --restart
./install_alibabacloud_kms_agent --status

# 升级（替换二进制并重启）
./install_alibabacloud_kms_agent --upgrade

# 提示：如果安装时使用了 --InstallDir，以上命令均需加上相同的 --InstallDir
```

## 参数说明

| 参数                    | 说明                                                                 |
|-------------------------|----------------------------------------------------------------------|
| `--install`             | 安装并启动 agent                                                     |
| `--uninstall`           | 停止并卸载 agent                                                     |
| `--start`               | 启动 systemd 服务                                                    |
| `--stop`                | 停止 systemd 服务                                                    |
| `--restart`             | 重启 systemd 服务                                                    |
| `--status`              | HTTP 健康检查                                                        |
| `--upgrade`             | 替换二进制并重启                                                     |
| `--AuthMethod`          | 认证方式（见上表）                                                   |
| `--AapArn`              | AAP ARN（除默认凭证链外必需）                                        |
| `--Endpoint`            | KMS Endpoint（如 `kms.cn-hangzhou.aliyuncs.com`）
| `--RegionId`            | KMS Region（如 `cn-hangzhou`），按需指定                                          |
| `--TokenPath`           | ACK OIDC Token 路径（ACKOidcJwt 时必需）                             |
| `--CaFilePath`          | 专属 CA 证书路径（可选，使用专属实例时指定）                         |
| `--IdaasConfigPath`     | IDaaS 配置文件路径（多云认证必需）                                     |
| `--InstallDir`          | 自定义安装目录（默认：/usr/local/alibabacloudkmsagent）                |

## 项目结构

```
.
├── cmd/
│   ├── builder/
│   │   └── main.go                    # 构建工具：从源码编译 agent 并打包进 install
│   └── install/
│       ├── main.go                    # 入口：命令分发与核心操作流程
│       ├── config.go                  # 参数解析、校验
│       ├── installer.go               # 安装业务逻辑：二进制/配置/服务安装
│       ├── utils.go                   # 工具函数：文件操作、TOML 更新、健康检查
│       ├── main_test.go               # 单元测试
│       ├── linux/                     # Linux 平台内嵌资源
│       │   ├── embed_linux.go
│       │   ├── paths_linux.go
│       │   ├── alibabacloud-kms-agent              # amd64 二进制占位符
│       │   ├── alibabacloud-kms-agent-linux-arm64  # arm64 二进制占位符
│       │   ├── config.toml
│       │   └── alibabacloud-kms-agent.service
│       └── windows/                   # Windows 平台内嵌资源
│           ├── embed_windows.go
│           ├── paths_windows.go
│           ├── alibabacloud-kms-agent.exe          # amd64 二进制占位符
│           ├── alibabacloud-kms-agent-arm64.exe    # arm64 二进制占位符
│           └── config.toml
├── go.mod
├── build.ps1                          # PowerShell 构建脚本
└── README.md
```

## 测试

```bash
cd cmd/install && go test -v
```

测试覆盖：
- 参数解析（`parseArgs`）
- 安装参数校验（`validateInstallParams`）
- 安装参数校验（`validateInstallParams`）
- HTTP 端口读取（`getHttpPort`）
- TOML 配置更新（`updateTomlConfig`）
- 文件安装（`installFile`）
- 默认配置/服务生成（`generateDefaultConfig` / `generateDefaultService`）

## 工作原理

### Agent 二进制获取优先级

1. **`PLUGIN_DIR` 环境变量** — 若存在且包含对应架构的 agent 二进制，直接使用
2. **内嵌二进制** — 从 install 程序自身解压预编译的 amd64/arm64 二进制

### SSRF Token 防护

安装流程在启动服务前执行：

```bash
/usr/local/alibabacloudkmsagent/alibabacloud-kms-agent token /var/run/kmstoken
```

生成的 token 通过 systemd 环境变量 `KMS_TOKEN=file:///var/run/kmstoken` 传给 agent，用于校验请求，防止 SSRF 攻击。

## License

Copyright (c) Alibaba Cloud. All rights reserved.

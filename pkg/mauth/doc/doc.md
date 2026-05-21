# 产品诉求
身份认证：

1. 简化 阿里云 ECS、ACK 访问 KMS 配置流程，RAMROLE、RRSA 配置对用户来说复杂度高；
2. 支持多云身份认证，AWS EC2、AWS EKS 等；
3. 支持用户自建身份通过访问 KMS，基于 IDAAS 实现；

安全和体验：

1. Agent避免任何登录到机器上的人执行以下 curl 都能获取凭据；
2. <font style="background-color:#FBDE28;">异构环境代码一致，屏蔽底层环境差异，应用代码不关心底层是谁在认证。 </font>

# 对 IDAAS  诉求
## SDK 
1. KMS客户端需要 IDAAS GO 语言 SDK，根据 IDAAS 配置文件，动态获取 Access Token.

## 应用配置
1. <font style="background-color:#FBDE28;">IDAAS 需要开放身份基础能力。允许 KMS 在 IDAAS 建托管 M2M 应用，打通 KMS客户自建身份到云上KMS的身份链路 </font>[@沐瑛](https://www.yuque.com/muwenjing.mwj)<font style="background-color:#FBDE28;">。</font>
2. IDAAS 内置 KMS Server 应用，给用户 client 应用做默认授权，降低用户配置复杂度。

# <font style="background-color:#ECAA04;">参考：</font>
滔哥实例标识文档：[https://aliyuque.antfin.com/kms/design/alibaba-cloud-native-direct-access#q3CpM](https://aliyuque.antfin.com/kms/design/alibaba-cloud-native-direct-access#q3CpM)

IDAAS客户端身份配置： [https://help.aliyun.com/zh/idaas/eiam/developer-reference/environmental-preparation?spm=a2c4g.11186623.help-menu-111120.d_4_2_2_0_0.377c77a6nzcDeG#eb38d40d34dln](https://help.aliyun.com/zh/idaas/eiam/developer-reference/environmental-preparation?spm=a2c4g.11186623.help-menu-111120.d_4_2_2_0_0.377c77a6nzcDeG#eb38d40d34dln)

IDAAS换取 STS Token： [https://help.aliyun.com/zh/idaas/eiam/use-cases/secure-eiam-accessstoken-and-ram-sts-token-in-ecs?spm=a2c4g.11186623.help-menu-111120.d_3_2_3.616c7c06xG59n7](https://help.aliyun.com/zh/idaas/eiam/use-cases/secure-eiam-accessstoken-and-ram-sts-token-in-ecs?spm=a2c4g.11186623.help-menu-111120.d_3_2_3.616c7c06xG59n7)

IDAAS M2M 配置：[https://help.aliyun.com/zh/idaas/eiam/user-guide/m2m-application-inter-machine-rights-management/?spm=a2c4g.11186623.help-menu-111120.d_2_2_0_4.7f461fb5cTOBPf&scm=20140722.H_2869230._.OR_help-T_cn~zh-V_1](https://help.aliyun.com/zh/idaas/eiam/user-guide/m2m-application-inter-machine-rights-management/?spm=a2c4g.11186623.help-menu-111120.d_2_2_0_4.7f461fb5cTOBPf&scm=20140722.H_2869230._.OR_help-T_cn~zh-V_1)

IDAAS 客户端SDK：[https://help.aliyun.com/zh/idaas/eiam/developer-reference/sdk-overview?spm=a2c4g.11186623.help-menu-111120.d_4_2_2_0.1d9e2eae7mTvx8](https://help.aliyun.com/zh/idaas/eiam/developer-reference/sdk-overview?spm=a2c4g.11186623.help-menu-111120.d_4_2_2_0.1d9e2eae7mTvx8)

ACK <font style="color:rgb(38, 38, 38);">内部二方服务客户集群访问权限获取说明</font>： [https://aliyuque.antfin.com/op0cg2/ekiy8e/mogdu0](https://aliyuque.antfin.com/op0cg2/ekiy8e/mogdu0)  

ACK 标准的OIDC协议的well_known地址：[https://oidc-ack-cn-hongkong.oss-cn-hongkong.aliyuncs.com/c29c2cab7aeff4e3f919bd7f90dd64055/.well-known/openid-configuration](https://oidc-ack-cn-hongkong.oss-cn-hongkong.aliyuncs.com/c29c2cab7aeff4e3f919bd7f90dd64055/.well-known/openid-configuration)

Hashicorp Vault auth method: [https://developer.hashicorp.com/vault/docs/auth](https://developer.hashicorp.com/vault/docs/auth)

JWT 解析：[https://www.jwt.io/](https://www.jwt.io/)

# 产品能力
## 应用接入点(AAP)
<!-- 这是一张图片，ocr 内容为：AMG,ONTERPRPR... C-阿里云 图明管理服务3.0 限人力 创建应用接入点 接入点 洗涤 网络规算! 权想第略 计对植物化的话底按照这路和不同的认证有六越建筑电,完成白理已用房入 用户有问题的开发现象的各系统现保证券已经有严禁起成分析的可以保持的期情入所待入所功,道保证号及严禁起回送,无游情况观测出现用进入员. 图用接入点名神 Q 买明D请出择 认证方式 *认证方式 KMS-PLBIC-OCCSS CLENTKEY CIONTKAY KST-HZZ684700E2 PEENE2075MKPH 出租事件 -->
![](https://intranetproxy.alipay.com/skylark/lark/0/2026/png/324129/1775613812339-af40186c-84fc-4339-a483-46f215010db6.png)

<font style="color:rgb(13, 18, 57);">kms 访问目前支持 RAMRole 和 自建 aap 身份，aap 支持 RamRole 和 ClientKey。将新增的非RAM身份统一转映射为 kms aap，以 kms aap 为中心进行管理和授权。</font>

<font style="color:rgb(13, 18, 57);">新增 OIDC、InstanceIdentity、IDAAS 3 种身份认证方式。OIDC 用于认证阿里云 ACK 部署的应用，Instance Indentidy 认证阿里云ECS(包含轻量级服务器)上部署的应用， IDAAS 认证阿里云以外环境部署的应用。</font>

![画板](https://intranetproxy.alipay.com/skylark/lark/0/2026/jpeg/324129/1776154689591-6a091f11-e44f-4d7d-a31f-844dfc7577da.jpeg)

### 新增认证配置流程
#### 创建 OIDC 认证方式 AAP
1. <font style="background-color:#FBDE28;">创建 应用接入点 -> 选择 认证方式 OIDC -> 选择 ACK 集群 -> 填写(选择) namespace、serviceaccount</font>
2. 创建 权限策略 -> 选择作用域 -> 允许访问资源
3. 权限策略关联到应用接入点

#### 创建 InstanceIndentity 认证方式 AAP
1. <font style="background-color:#FBDE28;">创建 应用接入点 -> 选择 认证方式 </font><font style="color:rgb(13, 18, 57);background-color:#FBDE28;">InstanceIdentity</font><font style="background-color:#FBDE28;"> -> 选择 阿里云(仅执行阿里云) -> ECS 实例</font>
2. 创建 权限策略 -> 选择作用域 -> 允许访问资源
3. 权限策略关联到应用接入点

#### 创建  IDAAS 认证方式 AAP
1. <font style="background-color:#FBDE28;">创建 应用接入点 -> 选择 认证方式 IDAAS -> 选择 IDAAS M2M 应用</font>
2. 创建 权限策略 -> 选择作用域 -> 允许访问资源
3. 权限策略关联到应用接入点

**<font style="background-color:#FBDE28;">体验优化：</font>**

当前 aap 操作层级过多，创建aap 需要创建 network rule -> 创建policy -> 创建 aap ，然后层层绑定。可以将整体配置统一到一个页面上来，让用户在一个页面一次性操作。

![画板](https://intranetproxy.alipay.com/skylark/lark/0/2026/jpeg/324129/1776131706127-804d25bd-7cfd-4ee6-8e1a-f88a7e4566ec.jpeg)

## 应用接入
### 接入方式：SDK & Agent
#### SDK改造
我们提供给用户的有 SDK 和 Agent，目前 SDK 有 KMS  POP  SDK，凭据客户端、RAM 插件、JDBC 插件。在 SDK 上支持支持非RAM和多云身份认证， 需要将所有SDK 升级一次，这个过程建议按客户需求逐步实现，可能耗时较长。

| <font style="color:rgb(255, 255, 255);">客户端名称</font> | <font style="color:rgb(255, 255, 255);">SDK 名称</font> | <font style="color:rgb(255, 255, 255);">语言</font> | <font style="color:rgb(255, 255, 255);">备注</font> |
| --- | --- | --- | --- |
| 阿里云SKD<br/> | <font style="color:rgb(0, 0, 0);">aliyun-${language}-sdk-kms</font> | <font style="color:rgb(102, 102, 102);">所有语言</font> | <font style="color:rgb(0, 0, 0);">阿里云V1 SDK</font> |
| | <font style="color:rgb(0, 0, 0);">kms20160120</font> | <font style="color:rgb(102, 102, 102);">所有语言</font> | <font style="color:rgb(0, 0, 0);">阿里云V2 SDK</font> |
| <font style="color:rgb(0, 0, 0);">凭据客户端</font> | <font style="color:rgb(0, 0, 0);">alibabacloud-secretsmanager-client</font> | <font style="color:rgb(0, 0, 0);">JAVA</font> | <font style="color:rgb(0, 0, 0);">底层依赖阿里云V1 SDK</font> |
| | <font style="color:rgb(0, 0, 0);">alibabacloud-secretsmanager-client-v2</font> | <font style="color:rgb(0, 0, 0);">JAVA</font> | <font style="color:rgb(0, 0, 0);">底层依赖阿里云V2 SDK</font> |
| | <font style="color:rgb(0, 0, 0);">aliyun-secretsmanager-client-go</font> | <font style="color:rgb(0, 0, 0);">Golang</font> | <font style="color:rgb(0, 0, 0);">底层依赖阿里云V1 SDK</font> |
| | <font style="color:rgb(0, 0, 0);">alibabacloud-secretsmanager-client-go-v2</font> | <font style="color:rgb(0, 0, 0);">Golang</font> | <font style="color:rgb(0, 0, 0);">底层依赖阿里云V2 SDK</font> |
| | <font style="color:rgb(0, 0, 0);">aliyun-secretsmanager-client-python</font> | <font style="color:rgb(0, 0, 0);">Python</font> | <font style="color:rgb(0, 0, 0);">底层依赖阿里云V1 SDK</font> |
| | <font style="color:rgb(0, 0, 0);">alibabacloud-secretsmanager-client-python-v2</font> | <font style="color:rgb(0, 0, 0);">Python</font> | <font style="color:rgb(0, 0, 0);">底层依赖阿里云V2 SDK</font> |
| <font style="color:rgb(0, 0, 0);">凭据RAM插件客户端</font> | `<font style="color:rgb(0, 0, 0);">aliyun-java-tea-openapi-sdk-managed-credentials-provider</font>` | <font style="color:rgb(0, 0, 0);">JAVA</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| | `<font style="color:rgb(0, 0, 0);">aliyun-java-sdk-managed-credentials-provider</font>` | <font style="color:rgb(0, 0, 0);">JAVA</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| | `<font style="color:rgb(0, 0, 0);">aliyun-oss-java-sdk-managed-credentials-provider</font>` | <font style="color:rgb(0, 0, 0);">JAVA</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| | `<font style="color:rgb(0, 0, 0);">ons-client-managed-credentials-provider</font>` | <font style="color:rgb(0, 0, 0);">JAVA</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| | `<font style="color:rgb(0, 0, 0);">alibaba-cloud-sdk-go-managed-credentials-provider</font>` | <font style="color:rgb(0, 0, 0);">Golang</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| | `<font style="color:rgb(0, 0, 0);">aliyun-oss-go-sdk-managed-credentials-provider</font>` | <font style="color:rgb(0, 0, 0);">Golang</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| | `<font style="color:rgb(0, 0, 0);">aliyun-openapi-python-sdk-managed-credentials-provider</font>` | <font style="color:rgb(0, 0, 0);">Python</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| | `<font style="color:rgb(0, 0, 0);">aliyun-oss-python-sdk-managed-credentials-provider</font>` | <font style="color:rgb(0, 0, 0);">Python</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| <font style="color:rgb(0, 0, 0);">凭据JDBC客户端</font> | <font style="color:rgb(0, 0, 0);">aliyun-secretsmanager-jdbc</font> | <font style="color:rgb(0, 0, 0);">JAVA</font> | <font style="color:rgb(0, 0, 0);">底层依赖凭据客户端V1 SDK</font> |
| <font style="color:rgb(0, 0, 0);">KMS Agent客户端</font> | <font style="color:rgb(0, 0, 0);">alibabacloud-kms-agent</font> | <font style="color:rgb(0, 0, 0);">Golang</font> | <font style="color:rgb(0, 0, 0);">底层依赖阿里云V2 SDK</font> |


#### Agent 接入
使用 Agent 接入，在Agent 里支持多种身份，只需要更新 Agent 开源代码。客户使用 Agent 可以通过修改 Agent 配置文件指定认证方式，应用代码里只要从Agent 获取凭据，不需要关心认证相关代码和配置。能做到不同环境代码一致，屏蔽底层物理环境差异。

![画板](https://intranetproxy.alipay.com/skylark/lark/0/2026/jpeg/324129/1776129832289-8d2c6334-4515-48b0-9650-dbb861385f21.jpeg)

### Agent 认证方式配置
Agent  身份认证逻辑，优先使用配置文件中配置的 AuthMethod，如果没有指定，继续走 RAM的 默认凭证链，使用RAM 身份访问KMS。

#### Instance Indentity
```bash
{"AuthMethod":"instance-identity-ecs", "AapId":"aap-prod"}
```

#### ACK OIDC
```bash
{"AuthMethod":"oidc-jwt-ack","TokenPath":"/var/run/secrets/tokens/vault-token","AapId":"aap-prod"}
```

#### IDAAS
```bash
{"AuthMethod":"idaas-m2m","CloudIdaasConfigPath":"~/.cloud_idaas/client-config.json","AapId":"aap-prod"}
```

#### ClientKey
```bash
{"AuthMethod":"kms-clientkey","ClientKeyConfigPath":"~/clientkey-config.json","AapId":"aap-prod"}
```



### SDK 
SDK 配置相同。

### 应用获取凭据
与之前方式一样，通过本地 HTTP 获取。

```bash
# Read token from file
curl -v -H "X-KMS-Token:$(</var/run/kmstoken)" 'http://localhost:2025/secretsmanager/get?secretId=<SecretId>'
```

# 技术实现
## 技术架构
1. **<font style="color:rgb(13, 18, 57);background-color:rgb(246, 247, 248);">实现插件化可扩展的身份认证方式</font>**
2. **<font style="color:rgb(13, 18, 57);background-color:rgb(246, 247, 248);">核心业务对外部服务无实时依赖</font>**

![画板](https://intranetproxy.alipay.com/skylark/lark/0/2026/jpeg/324129/1776130188897-5d349cd0-89e8-412d-a17e-8945048098f5.jpeg)

### <font style="color:rgb(13, 18, 57);">身份统一化</font>
<font style="color:rgb(13, 18, 57);">KMS提供应用(AAP) 注册，访问控制以及管理，将客户应用多种环境身份能够统一映射到 kms aap。</font>

### 原生身份认证
<font style="color:rgb(13, 18, 57);">Agent 能够根据 Auth Method 自动从运行环境（ECS、ACK、IDC/IdP），利用各类原生身份凭证（Identity Document、OIDC JWT、Access Token）向 KMS 实例证明自己的身份。</font>

### 短期凭证管理
<font style="color:rgb(13, 18, 57);">通过环境身份证明获取短期凭证，使用短期凭证访问KMS业务 API。在本地进行短期凭证的缓存、自动轮转与失效管理。</font>

## 短期凭证(临时 Client Key)
短期凭证的引入目的：

1. **身份归一化**。将分散在 ECS、ACK、IdaaS 等不同环境下的异构身份证明，全部转化为统一格式的凭证。使得 KMS 的核心链路无需处理多云适配的复杂逻辑，统一按凭证进行鉴权。短期凭凭证复用 Client key 逻辑。
2. **稳定性**。只在初始阶段换取短期凭证时使用环境身份认证，需要访问外部三方服务。在核心业务流程中使用KMS 短期凭证 Client Key，对外部无任何实时依赖，比使用RAM身份还稳定。
3. **降低泄漏风险**。即使“短期凭证”被泄露，其危害也被限制在较短的生命周期内，且由于它是动态生成的，攻击者很难利用它进行长期持久化攻击。
4. **权限解耦**。避免直接用“环境身份”去访问 KMS 资源，使用临时凭证代表具体的 “业务授权”。 KMS API 审计日志记录具体的临时凭证ID和应用身份，与目前 AAP Client Key 审计日志保持一致。

:::warning
**临时Client Key 注销机制**：

临时 Client Key 只存在与Agent 内存，有效期 12 小时，12 小时内临时 Client Key 都能访问KMS，，Agent 每 6 小时主动轮换一次。

当 用户某台机器被攻破，希望吊销 这台机器的 访问权限，同时失效掉 Agent 内存里的 临时 ClientKey。

1. 在 KMS AAP 准入配置中删除该机器；
2. 将 临时 Client key 从  AAP Client key 页面删除掉。

**Agent 兜底机制：**

临时 Client Key 注销后，Agent 访问 KMS 返回 Client Key 不存在。Agent 会再次发起身份认证申请临时 Client Key，对业务获取凭据无感知。

:::

## 核心流程
### ECS -> KMS
<!-- 这是一个文本绘图，源码为：sequenceDiagram
    participant App as 业务应用
    participant Agent as Agent (Sidecar)
    participant KMS as KMS实例
    participant Cloud as ECS MetaServer

    Note over App, Agent: 第一阶段：环境认证与凭证获取
    Agent->>Agent: 1. 检测宿主环境ECS
    Agent->>Cloud: 2. 获取 Identity Document
    Cloud-->>Agent: 3. 返回 Identity Document
    Agent->>KMS: 4. 提交(Identity Document + AAPId)
    KMS->>KMS: 5. 验证签名
		KMS->>KMS: 6. 验证准入，基于配置AAP时候写的InstanceId
    Cloud-->>KMS: 7. 认证成功
    KMS-->>Agent: 7. 颁发短期访问凭证(client key)
    Agent->>Agent: 8. 本地缓存短期凭证

    Note over App, Agent: 第二阶段：业务资源访问
		App->>Agent: 1. 请求获取凭据
    Agent->>KMS: 2. 携带短期凭证访问KMS
    KMS->>KMS: 3. 认证、鉴权
    KMS-->>Agent: 14. 返回凭据
    Agent-->>App: 15. 交付凭据
 -->
![](https://intranetproxy.alipay.com/skylark/lark/__mermaid_v3/5310844d6c381e7353076c1c7d0b15f9.svg)

如何获取凭据参考：[https://aliyuque.antfin.com/kms/design/alibaba-cloud-native-direct-access#q3CpM](https://aliyuque.antfin.com/kms/design/alibaba-cloud-native-direct-access#q3CpM)

### <font style="color:rgb(13, 18, 57);">ACK -> KMS</font>
<!-- 这是一个文本绘图，源码为：sequenceDiagram
    participant App as 业务应用
    participant Agent as Agent (Sidecar)
    participant KMS as KMS实例
    participant Cloud as ACK服务

    Note over App, Agent: 第一阶段：环境认证与凭证获取
    Agent->>Agent: 1. 检测宿主环境 ACK
    Agent->>Agent: 2. 从本地读取 JWT Token
    Agent->>KMS: 3. 提交(JWT + AAPId)
		KMS->>Cloud: 5. 获取集群 well-known
		KMS->>Cloud: 5. 获取公钥集合
    KMS->>KMS : 5. 校验签名
		KMS->>KMS: 6. 验证准入，验证 Claims，是否与配置AAP时候写的 ns、sa 一致
    Cloud-->>KMS: 7. 认证成功
    KMS-->>Agent: 7. 颁发短期访问凭证(client key)
    Agent->>Agent: 8. 本地缓存短期凭证

    Note over App, Agent: 第二阶段：业务资源访问
		App->>Agent: 1. 请求获取凭据
    Agent->>KMS: 2. 携带短期凭证访问KMS
    KMS->>KMS: 3. 认证、鉴权
    KMS-->>Agent: 14. 返回凭据
    Agent-->>App: 15. 交付凭据
 -->
![](https://intranetproxy.alipay.com/skylark/lark/__mermaid_v3/b85a5b3428fae46ef6e30254f0a3ee88.svg)

:::warning
k8s 里有 2种 token，service account token 和 oidc token，当开启 oidc 能力以后，service account token 与 oidc token 是一样的。 这两种差异：

1. service account token 永久有效（或一年内有效），oidc token短期有效（一个小时）；
2. oidc token 可以指定受众；
3. oidc token 符合标准，全网公认；

<font style="color:rgb(13, 18, 57);">现在的 K8s 推荐的做法就是：用 ServiceAccount 机制，签发符合 OIDC 标准的 JWT，用于跨系统身份认证，ACK 上开启 OIDC 功能非常简单，一键开启。所以这里选择使用 OIDC 作为认证方式，而不是用原始的 service account token。</font>

:::

### IDAAS -> KMS 
<!-- 这是一个文本绘图，源码为：sequenceDiagram
    participant App as 业务应用
    participant Agent as Agent
    participant KMS as KMS实例
    participant Cloud as IDAAS

    Note over App, Agent: 第一阶段：环境认证与凭证获取
    Agent->>Agent: 1. 读取认证配置
    Agent->>Agent: 2. 从本地读取 Idass config 文件
		Agent->>Cloud: 3. 访问 IDAAS 获取 JWT Access Token
    Agent->>KMS: 4. 提交(JWT + AAPId)
		KMS->>Cloud: 5. 校验 JWT，认证来源身份是否与AAP 配置的应用一致
    Cloud-->>KMS: 6. 认证成功
		Note over KMS, Cloud: 在线调用服务认证失败，使用本地缓存公钥认证
    KMS-->>Agent: 7. 颁发短期访问凭证(client key)
    Agent->>Agent: 8. 本地缓存短期凭证

    Note over App, Agent: 第二阶段：业务资源访问
		App->>Agent: 1. 请求获取凭据
    Agent->>KMS: 2. 携带短期凭证访问KMS
    KMS->>KMS: 3. 认证、鉴权
    KMS-->>Agent: 4. 返回凭据
    Agent-->>App: 5. 交付凭据
 -->
![](https://intranetproxy.alipay.com/skylark/lark/__mermaid_v3/d194faef84ba245f55ba5f2d1314f7da.svg)

:::warning
KMS 只需要认证 IDAAS Client 应用身份，不过 IDAAS Client 应用 必须有 Server 应用授权，才能获取到 Access Token。用户在 IDAAS 注册一个 M2M 应用，使用 IDAAS 内置 Server 颁发 access token，简化用户配置流程，不需要再配Server 和 授权。

:::

<!-- 这是一张图片，ocr 内容为：GENERATEOAUTHTOKEN 调用结果 调用历史 相关示例 错误码 流控 SDK示例 CLI示例 文档 以指定应用作为客户端身份获取访问资源服务器的ACCESS TOKEN 平台将使用已登录用户的临时ACCESSKEY进行操作,发起调用会影响当前账号的线上资源,请谨慎操作, 服务地址: 华东1(杭州) 调用结果 参数配置 高级配置 需要请求示例 口查看日志 状态码 调用成功 耗时:937MS 200 输入参数 展示全部参数 LINES INSTANCELD 实例ID 6 "ACCESSTOKEN": "EYJRANF-SEL3BYVRIUETFRUIDDADXNTTHNOBKXHANF-SEL3AFCSER3AFC3VURKRNTCISINFSZYIDIUZIND. IDAAS_UQ4WJ2LFZRWVS3Q4GI7VLGQ5GU VNDSISILGPZGFHC190YWCIOIJJBGLLBNQTYXV0ACJ9. APPLICATIONLD 应用ID APP_NHLWFLMUUQ7CPJTCQZ2CIUIH3A 7 "EXPIRESAT":1775730875 失效时间,格式为 UNIX 时间碗,单位为秒. 8 SCOPEVALUES 权限范围 6 回回 权限值 EQUEST HEADER USER.READ.ALL 5 LINES +添加 "USER-AGENT": "ALIBABACLOUD API WORKBENCH", AUDIENCE 资源服务器的受众标识 "CONTENT-TYPE":"APPLICATION/X-WWW-FORM-URLENCODED", "HOST":"EIAM.CN-HANGZHOU.ALIVUNCS.COM" KMS.COM 了 -->
![](https://intranetproxy.alipay.com/skylark/lark/0/2026/png/324129/1775728827627-a58f6fd0-4555-4c44-9047-c78dba0299cd.png)




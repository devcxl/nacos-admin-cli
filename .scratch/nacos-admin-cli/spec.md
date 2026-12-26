# nacos-admin：面向 Agent 的 Nacos 3.x 运维 CLI 规格说明

Status: ready-for-agent

## 问题陈述

Agent 与运维自动化需要通过命令行管理 Nacos 3.x 运维 API（`/v3/admin/*`）提供的全部管理能力：Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入、Agent 管理共 11 个模块、195 个端点。

现有路径都不理想：

- 官方 nacos-cli 只覆盖 Config / Skill / AgentSpec 的一小部分，带交互式终端与同步守护进程，不是按 Agent 使用方式设计的。
- 直接 curl 需要记住 195 个路径、参数位置（query / form / JSON body / multipart）、认证流程（登录换 token、SPAS 签名、OIDC Client Credentials），且默认 JSON 输出括号冒号多、占上下文，错误信息不可机器分类，没有只读/写/删除提示。

结果就是 Agent 调用 Nacos 管理接口时容易拼错命令、浪费上下文、误做破坏性操作，也无法稳定判断失败原因。

## 解决方案

`nacos-admin`：一个 Go 单二进制 CLI，覆盖 Nacos 3.x `/v3/admin/*` 全量 11 个模块，按 Agent 使用方式设计：

- 精选资源命令（资源 + 动词两级、扁平顶层单数资源）覆盖各模块核心操作，长尾接口统一走 `api` 逃生舱。
- 默认 TOON 输出（省上下文），可选 `--format json|yaml|table`；`--select` 字段投影、`--all` 自动翻页。
- 错误走 stderr 单行结构化文本 + hint，退出码分五类。
- 五种认证：`none`、`nacos`（用户名/密码登录换 token 并缓存）、`aliyun`（阿里云 MSE SPAS 签名）、`token`（静态 token）、`oidc`（Client Credentials 或静态 token）；多 profile。
- 机器可读自描述 `nacos-admin schema [command...]` 与高密度 `--help`，命令标注 `[read]` / `[write]` / `[delete]`。
- 删除类命令支持 `--dry-run` 预览请求。

## 用户故事

1. 作为 Agent，我希望 `nacos-admin --help` 列出所有顶层命令及一句话说明，以便快速知道工具能做什么。
2. 作为 Agent，我希望每个命令的 `--help` 包含用法、对应接口（章节号 + 方法 + 路径）、参数与 flag（必填、默认、取值）和 1–2 个示例，以便一次拼对命令。
3. 作为 Agent，我希望 `nacos-admin schema [command...]` 输出机器可读的命令树元数据（名称、摘要、位置参数、flag、access 属性、对应 API 端点、since 版本），默认 TOON、可用 `--format json`，以便不解析帮助文本。
4. 作为 Agent，我希望每个命令标注访问级别 `[read]` / `[write]` / `[delete]`，以便判断调用风险。
5. 作为 Agent，我希望 `nacos-admin version` 输出 CLI 版本。
6. 作为用户，我希望用 profile 文件保存多个 Nacos 环境的 server、namespace、认证配置，以便一条命令切换环境。
7. 作为用户，我希望 `--profile <name>`、`NACOS_ADMIN_PROFILE` 和 `profile use <name>` 决定当前 profile，以便灵活切换。
8. 作为用户，我希望 `profile list | show [name] | use <name>` 管理 profile，且 `show` 对凭证脱敏，以便安全查看配置。
9. 作为用户，我希望 `--config <path>` / `NACOS_ADMIN_CONFIG` 直接指定单个配置文件并忽略 profile 机制，以便 CI 或项目内固定使用。
10. 作为用户，我希望配置来源优先级为 flags > 环境变量 > profile 文件 > 默认值，以便临时覆盖。
11. 作为用户，我希望 `--server`、`-n/--namespace`、`--timeout` 全局 flag 可覆盖 profile 设置。
12. 作为用户，我希望环境变量统一 `NACOS_ADMIN_*` 前缀，以便不与官方 nacos-cli 互相干扰。
13. 作为用户，我希望 `auth.type: none` 时不发送认证头，以便连接关闭了 Admin 鉴权的实例。
14. 作为用户，我希望 `auth.type: nacos` 用用户名/密码登录换取 accessToken 并缓存，以便后续命令不重复登录。
15. 作为用户，我希望 token 剩余不足 60 秒时自动重登/刷新，遇到 403 + `code 10001` 时强制重登并重试一次，以便 token 过期无感且权限不足能正确报错。
16. 作为用户，我希望 `auth.type: aliyun` 对每个请求做 SPAS 签名（支持可选 `securityToken`），以便连接阿里云 MSE 实例。
17. 作为用户，我希望 `auth.type: token` 使用静态 accessToken，以便使用 OIDC 或其它方式获取的 Bearer token。
18. 作为用户，我希望 `auth.type: oidc` 用 Client Credentials 向 IdP 取 token 并缓存刷新，以便服务间无交互登录。
19. 作为用户，我希望省略 `auth.type` 时按已有字段推断认证方式，以便少写配置。
20. 作为用户，我希望支持 `--username`、`--password`（stderr 警告）、`--password-stdin`、`--token-stdin`，以便一次性或安全地传凭证。
21. 作为用户，我希望错误输出与 `--dry-run` 中密码、token、secret、签名头一律脱敏，以便日志安全。
22. 作为 Agent，我希望默认 TOON 输出且只包含解包后的 `data`，以便节省上下文。
23. 作为 Agent，我希望用 `--format json|yaml|table` 切换输出格式，以便脚本解析或人类阅读。
24. 作为 Agent，我希望 `data` 为 null 时 stdout 不输出任何内容且退出码为 0，以便确认命令成功但无返回数据。
25. 作为 Agent，我希望用 `--select a,b.c` 点号路径投影只输出关心的字段（保留嵌套结构），以便进一步省上下文。
26. 作为 Agent，我希望长字段（如配置内容、SKILL.md）不自动截断，以便拿到完整数据。
27. 作为 Agent，我希望分页命令默认单页、原样输出 Page 结构（`totalCount`/`pageNumber`/`pagesAvailable`/`pageItems`），并支持 `--page`/`--page-size`，以便精确控制翻页。
28. 作为 Agent，我希望 `--all` 自动翻完所有页并输出合并后的 `pageItems` 数组，以便一次拿全量列表。
29. 作为 Agent，我希望错误写到 stderr 单行 `error: <category>: <message>`（可跟 `(http=... nacos_code=...)`），必要时另起一行 `hint: ...`，以便区分失败类型并自我纠正。
30. 作为 Agent，我希望退出码 0/1/2/3/4 分别表示成功、业务/服务端错误、用法与参数错误、鉴权与权限失败、网络与连接失败，以便程序化决策。
31. 作为 Agent，我希望 `--verbose` 把脱敏后的请求摘要等调试信息写到 stderr，以便排查问题。
32. 作为人类，我希望 `--format table` 只用于资源命令且列由命令定义（如 `config list` 显示 dataId/group/type/md5），以便终端阅读。
33. 作为 Agent，我希望用 `namespace list | get | create | update | delete | exists` 管理命名空间。
34. 作为 Agent，我希望用 `config get | list | search | publish | delete | batch-delete | import | export | clone | listeners | metadata set | history list|get|previous | gray get|publish|delete` 管理配置中心。
35. 作为 Agent，我希望用 `service list | get | create | update | delete | subscribers` 和 `instance list | get | register | deregister | update | partial-update | update-metadata | delete-metadata`、`client list | get` 管理 Naming 服务、实例与客户端查询。
36. 作为 Agent，我希望用 `plugin list | get | enable | disable | config set`、`node list | self`、`status [cluster] | liveness | readiness` 查看与操作 Core 节点、插件和集群状态。
37. 作为 Agent，我希望 `mcp`、`prompt`、`skill`、`agentspec`、`agent` 五个 AI 资源使用统一生命周期动词（`draft create|update|delete`、`submit`、`publish`、`force-publish`、`redraft`、`online`、`offline`、`version list|get`、`delete`，以及 `labels set`、`biz-tags set`、`scope set` 等），以便举一反三。
38. 作为 Agent，我希望用 `agentcard` 管理 A2A AgentCard，用 `pipeline list | get` 查询 Pipeline 执行记录，用 `import sources | search | validate | execute` 做 AI 资源导入。
39. 作为 Agent，我希望上传类命令接受本地 ZIP 路径（`config import`、`skill upload`/`upload-batch`/`upload-precheck`、`agentspec upload`），下载类命令用 `-o` 写文件，以便处理二进制。
40. 作为 Agent，我希望主标识用位置参数（如 `config get <dataId> --group g`、`instance deregister <serviceName> <ip> <port>`），其余选项用 flag，以便命令简短。
41. 作为 Agent，我希望 API 要求传 JSON 字符串的参数（如 `serverSpecification`、`metadata`、`selector`、`callInterfaces`、`selectedItems`、`labels`）的 flag 接受内联 JSON 或 `@file.json`（`-` 读 stdin），校验合法后重新序列化传给 API，以便不手写转义字符串。
42. 作为 Agent，我希望删除类命令支持 `--dry-run` 预览请求（不发送），以便先确认再执行。
43. 作为 Agent，我希望 `api [METHOD] <path>` 逃生舱能调用任何 `/v3/admin/*` 接口，支持 `-p/--param`（自动路由）、`-q/--query`、`--json <json|@file|->`、`-F/--file k=@path`、`-o/--output`，以便覆盖未包装的长尾接口。
44. 作为 Agent，我希望 `api` 仅允许 `/v3/admin/*` 并容忍带 `/nacos` 前缀的路径，以便不误调其它 API。
45. 作为 Agent，我希望 `api --dry-run` 输出结构化请求对象（`method`、`url`、`query`、`headers` 脱敏、`body`），以便确认请求。
46. 作为 Agent，我希望 `api` 不支持 `--format table` 并报用法错误，以便格式契约一致。
47. 作为维护者，我希望仓库固化 Swagger 快照并提供刷新脚本与覆盖度检查，以便 API 演进可追踪。
48. 作为维护者，我希望有 httptest 假服务端的单元测试和按需运行的 Docker 集成测试，以便验证真实 Nacos 行为。
49. 作为维护者，我希望用 goreleaser 发布 linux/darwin/windows × amd64/arm64 产物和 checksums，以便用户下载或 `go install`。
50. 作为维护者，我希望仓库提供 AGENTS.md 片段、OpenCode skill 和 README，以便 Agent 接入。

## 实现决策

### 范围与版本

- 只支持 Nacos 3.x 的 `/v3/admin/*` 运维 API；不兼容 2.x 及 v1/v2 Admin API。
- 覆盖文档 11 个模块的全部 195 个端点：资源命令覆盖核心操作，其余全部可经 `api` 逃生舱调用。
- 模块与命令映射以调研清单（`research/api-inventory` 分支的 `docs/research/api-inventory.md` / `.json`）为准。

### 命名与命令模型

- 扁平顶层资源、单数资源名、资源 + 动词两级；CRUD 动词 `get/list/create/update/delete`；设置类子资源用 `X set`；多词动词 kebab-case（`batch-delete`、`force-publish`、`partial-update`、`upload-batch`、`upload-precheck`）。
- 主标识用位置参数，其余用 flag；命名空间走全局 `-n/--namespace`。
- AI 五资源（`mcp`/`prompt`/`skill`/`agentspec`/`agent`）统一生命周期动词：`draft create|update|delete`、`submit`、`publish`、`force-publish`、`redraft`、`online`、`offline`、`version list|get`、`delete`。
- A2A 模块命令名 `agentcard`；导入模块命令名 `import`。
- 通用命令：`api`、`profile`、`schema`、`version`、`completion`、`help`。

定稿命令树：

```text
namespace list | get <id> | create | update | delete <id> | exists <id>
plugin    list | get <type> <name> | enable <type> <name> | disable <type> <name> | config set
node      list | self
status    [cluster] | liveness | readiness

config    get <dataId> | list | search | publish | delete | batch-delete
          import <zip> | export | clone | listeners | metadata set
          history list | history get | history previous
          gray get | gray publish | gray delete

service   list | get <name> | create | update | delete <name> | subscribers <name>
instance  list <service> | get | register | deregister | update | partial-update
          update-metadata | delete-metadata
client    list | get <clientId>

mcp       list | get | create | update | delete | version list | version get
          draft create|update|delete | submit | publish | force-publish | redraft
          online | offline | labels set | enable | disable | scope set

agentcard list | get <agentName> | create | update | delete | version list

prompt    list | get <promptKey> | metadata get|set | description set | biz-tags set
          version list | version get | version download
          draft create|update|delete | submit | publish | force-publish | redraft
          online | offline | label bind|unbind | labels set | delete

skill     list | get <skillName> | delete | upload <zip> | upload-batch <zip> | upload-precheck <zip>
          version get | version download | draft create|update|delete
          submit | publish | force-publish | redraft | online | offline
          labels set | biz-tags set | scope set

agentspec list | get <name> | delete | upload <zip> | version get | version meta
          draft create|update|delete | submit | publish | force-publish | redraft
          online | offline | labels set | biz-tags set | scope set

pipeline  list | get <pipelineId>
import    sources | search | validate | execute

agent     list | get <agentName> | delete | metadata update | version list | version get
          runtime-endpoints | draft create|update|delete | submit | publish | force-publish
          redraft | online | offline | labels set | scope set
```

- 长尾只走 `api` 逃生舱（不做资源命令）：Core 的 raft、日志级别、loader 连接查看/均衡、集群地址发现、节点更新、ID 生成器；Naming 的开关、指标、日志、客户端发布/订阅/负责服务器明细、集群更新、健康检查器、选择器类型、健康状态更新；Config 的容量、本地缓存刷新、日志、Derby、客户端订阅信息与指标、beta 灰度；Pipeline 重复路径（9.3–9.4）。
- `config list` 对应 3.15（命名空间下配置数组），`config search` 对应 3.6（分页内容搜索）；Prompt 新旧接口（如 6.1 与 6.20）按 deprecated 标记与文档推荐路径取舍；Pipeline 9.1/9.2 与 9.3/9.4 以实测为准。

### `api` 逃生舱

- 调用形式 `nacos-admin api [METHOD] <path>`：METHOD 省略默认 GET（大小写不敏感）；path 以 `/v3/admin/...` 书写，自动拼 profile 的 server URL + contextPath；容忍带 `/nacos` 前缀的完整路径（自动剥离）；仅允许 `/v3/admin/*`，越界报用法错误。
- 参数：`-p/--param k=v` 可重复，按方法自动路由（GET/DELETE 进 query，POST/PUT 进 form body）；`-q/--query k=v` 强制 query；`--json <json|@file|->` JSON body；`-F/--file k=@path` 走 multipart（可重复，也支持 `k=value` 普通字段）；`-o/--output <file>` 写二进制响应。重复 key 保留顺序；参数值原样透传，不解析 JSON 字符串参数。
- 响应：JSON 响应解包 `data` 后按当前 `--format`（默认 TOON）渲染；业务 `code≠0` 或 HTTP 非 2xx 走统一错误契约；非 JSON 文本原样输出；二进制响应必须 `-o <file>`（未指定报用法错误），成功后只输出文件路径。
- `--dry-run`：以当前 `--format` 输出结构化请求对象（`method`、`url`、`query`、`headers` 敏感头脱敏、`body`），不发请求。

### 输出契约

- 成功：解包信封后只把 `data` 写 stdout；`data` 为 null 时 stdout 空（退出码 0）；成功 `message` 不输出；警告/进度/调试写 stderr。
- 格式：`--format toon|json|yaml|table`，默认 `toon`；`json` 紧凑单行，`yaml` 标准缩进；不自动截断长字段。
- 字段投影：全局 `--select a,b.c`（逗号分隔点号路径，保留嵌套结构，只作用于 `data`）；与 `--format table` 不兼容，报用法错误。
- 分页：默认单页，原样输出 Page 结构；`--page` / `--page-size` 映射 `pageNo`/`pageSize`；`--all` 自动翻完所有页并输出合并后的 `pageItems` 数组（仅编号分页命令；与 `--page` 互斥）；游标分页（10.2）不适用 `--all`，原样输出。
- `--format table` 只用于资源命令，列由命令定义；`api` 逃生舱不支持 table。
- 提供 `--verbose`（请求摘要等调试写 stderr，脱敏）；不做 `--quiet`。

### 错误与退出码

- stderr 单行 `error: <category>: <message>`，可跟 `(http=<status> nacos_code=<code>)`；有建议时另起一行 `hint: ...`。
- `category` 稳定取值：`usage`、`auth`、`network`、`business`、`internal`。
- 退出码：0 成功；1 业务/服务端错误（`code≠0`、5xx、internal）；2 用法与参数错误；3 鉴权与权限失败（403/10001、登录失败）；4 网络与连接失败（超时、DNS、连接拒绝）。
- 常见 hint：缺必填参数给正确用法示例；403 提示检查 profile/auth 类型与权限；资源不存在提示对应 `list` 命令；`api` 路径越界提示只允许 `/v3/admin/*`；OIDC 模式下误用登录提示改用 `oidc`/`token`。

### Profile 与配置

- 每 profile 一个 YAML 文件 `~/.nacos-admin/<name>.yaml`；当前 profile 记在 `~/.nacos-admin/current`（单行名字，缺省 `default`）；`--config` / `NACOS_ADMIN_CONFIG` 直接指定单个配置文件并忽略 profile 机制。
- 切换：`--profile <name>` > `NACOS_ADMIN_PROFILE` > `current`；子命令只做 `profile list | show [name] | use <name>`（`show` 脱敏），创建/编辑由用户手写文件。
- Profile 字段：

```yaml
server: http://127.0.0.1:8848/nacos   # scheme+host+port+contextPath 一体；缺 scheme 默认 http，缺 contextPath 默认 /nacos
namespace: public                      # 缺省 public
timeout: 30s                           # 可选
auth:
  type: nacos                          # none | nacos | aliyun | token | oidc，可省，按字段推断
  username: nacos
  password: ...
  # aliyun: accessKey, secretKey, securityToken（可选，STS 临时凭证）
  # token:  token
  # oidc:   issuer 或 tokenEndpoint, clientId, clientSecret, scope（默认 openid）
```

- `auth.type` 推断：有 username/password → `nacos`；有 accessKey/secretKey → `aliyun`；有 token → `token`；有 issuer/clientId → `oidc`；否则 `none`。
- 优先级：flags > 环境变量（`NACOS_ADMIN_*`）> profile 文件 > 默认值。
- 环境变量：`NACOS_ADMIN_SERVER`、`NACOS_ADMIN_NAMESPACE`、`NACOS_ADMIN_PROFILE`、`NACOS_ADMIN_CONFIG`、`NACOS_ADMIN_AUTH_TYPE`、`NACOS_ADMIN_USERNAME`、`NACOS_ADMIN_PASSWORD`、`NACOS_ADMIN_ACCESS_KEY`、`NACOS_ADMIN_SECRET_KEY`、`NACOS_ADMIN_SECURITY_TOKEN`、`NACOS_ADMIN_TOKEN`、`NACOS_ADMIN_OIDC_ISSUER`、`NACOS_ADMIN_OIDC_CLIENT_ID`、`NACOS_ADMIN_OIDC_CLIENT_SECRET`、`NACOS_ADMIN_OIDC_SCOPE`、`NACOS_ADMIN_TIMEOUT`。
- 全局连接 flag：`--profile`、`--config`、`--server`、`-n/--namespace`、`--timeout`；凭证类 flag 只开放 `--username`、`--password`、`--password-stdin`、`--token-stdin`；accessKey/secretKey 只走 env/profile。
- 凭证安全：profile 文件 0600 明文存储（不做自研加密）；权限过宽时 stderr 警告；`--password` 允许但 stderr 警告；错误输出与 `--dry-run` 中密码、token、secret、签名头一律脱敏。

### 认证与 token 缓存

- 统一用请求头 `accessToken: <token>` 携带 Nacos/OIDC token（默认鉴权插件与 OIDC 插件均支持，与运维 API 文档一致）。
- `none`：不带头；收到 403 时 hint 提示实例可能开启了鉴权。
- `nacos`：`POST {server}/v3/auth/user/login`（form `username`/`password`）→ 扁平 JSON `accessToken`/`tokenTtl`；登录失败是 HTTP 403 纯文本，单独解析；插件不是 nacos/ldap 时登录返回 `code=23000`，hint 提示改用 `oidc`/`token`。
- `aliyun`：不登录，每请求加 SPAS 签名头 `timeStamp`（Unix 毫秒）、`Spas-AccessKey`、`Spas-Signature = Base64(HMAC-SHA1(secretKey, signData))`，STS 时加 `Spas-SecurityToken`；`signData` 规则：`/cs/config*` 用 namespaceId+groupName，`/ai/*` 用 namespaceId（`public` 归一为空）+ `DEFAULT_GROUP`；其余 Admin 路径的签名 resource 规则未确认（规格标注待实测）；不做 v4/region 签名。
- `token`：静态 accessToken 直接放 `accessToken` 头，不刷新，不缓存。
- `oidc`：Client Credentials——由 `issuer` 发现 `/.well-known/openid-configuration` 取 token endpoint（或直接用 `tokenEndpoint`），form 提交 `grant_type=client_credentials`、`client_id`、`client_secret`、`scope`（默认 `openid`），取 `access_token`/`expires_in`，提前刷新（约剩余 10% 窗口，缺 `expires_in` 按 300 秒）。
- Token 缓存：磁盘缓存 `$XDG_CACHE_HOME/nacos-admin/`（缺省 `~/.cache/nacos-admin/`），0600，文件名取 sha256(profile 名 + server + 认证身份)，只存 token 与过期时间；剩余 <60s 自动重登/刷新；请求返回 403 + `code=10001` 时强制重登/刷新并重试一次，仍失败则报错（不无限重试）。

### 客户端与依赖

- 架构：规格驱动表 + 手写传输层 + 响应透传，不引入 oapi-codegen/ogen。
- 契约基线：Swagger 快照固化到仓库 `spec/api.json`（记录来源 URL `https://nacos.io/swagger/admin/zh/api.json`、版本、sha256）；`make spec-update` 刷新并 diff；自写小生成器从快照生成 operation 元数据表（path、method、参数与位置、必填、since、deprecated、JSON body/multipart/download），驱动 `api` 逃生舱的参数校验、`--dry-run`、帮助文本与 195 端点覆盖度检查。
- 传输层手写：URL 拼接、认证、query/form 编码（GET/DELETE 用 query，POST/PUT 用 form body；4 个 JSON body、6 个 multipart、3 个二进制下载单独处理）、`Result` 解包、错误映射与退出码、超时、403 重登重试一次、`--dry-run`、脱敏。
- 响应不建模：`json.RawMessage` / `map[string]any` 直接交给输出层；资源命令的请求参数手写强类型 struct。
- JSON 字符串参数：资源命令中 API 要求传 JSON 字符串的参数（`serverSpecification`、`metadata`、`selector`、`callInterfaces`、`selectedItems`、`labels` 等）的 flag 接受内联 JSON 或 `@file.json`（`-` 读 stdin），校验合法后重新序列化为字符串传给 API；`api` 逃生舱原样透传。
- 依赖：`spf13/cobra`、`gopkg.in/yaml.v3`、`github.com/toon-format/toon-go`、`github.com/go-resty/resty/v2`；表格用标准库 `text/tabwriter`。
- 超时与重试：默认超时 30s（`--timeout` / `profile.timeout` 覆盖）；不自动重试（认证 403 重登重试一次除外）；不做批量并发。

### Agent 可发现性

- `--help`：自定义 cobra 模板，含用法、一句话说明、对应接口（章节号 + 方法 + 路径）、参数/flag（必填、默认、取值）、1–2 个示例；命令标题旁标 `[read]` / `[write]` / `[delete]`。
- `schema` 子命令：`nacos-admin schema [command...]` 输出命令树元数据（名称、摘要、位置参数、flag、`access` 属性、对应 API 端点章节号/方法/路径、since 版本），默认 TOON、`--format json` 可选；不带参数输出全量命令树；纯本地元数据，不发请求。
- `access` 属性由 operation 元数据推导：GET=read；DELETE 或 delete/offline/stop 类=delete；其余 POST/PUT=write；在 `--help` 与 `schema` 中展示；`delete` 类命令支持 `--dry-run`。
- Agent 接入材料：`AGENTS.md` 片段、OpenCode skill `skills/nacos-admin/SKILL.md`（何时用、常用命令、输出格式、错误处理、删除前先 `--dry-run`）、README（安装与快速上手）。
- 版本演进：以 `spec/api.json` 快照刷新（`make spec-update` + diff）与 operation 表 `deprecated` 标记为准；废弃接口不包装为资源命令、只走 `api` 并在帮助里标注。

### 工程结构、测试与发布

- Go 模块 `github.com/devcxl/nacos-admin-cli`，仓库名 `nacos-admin-cli`，二进制 `nacos-admin`（`go install github.com/devcxl/nacos-admin-cli/cmd/nacos-admin@latest`）。版本号 semver，`-ldflags -X main.version` 注入，`nacos-admin version` 输出，User-Agent `nacos-admin/<version>`。
- 目录布局：`cmd/nacos-admin`（仅装配）＋ `internal/cli`（命令树、help、schema、输出渲染、错误与退出码）＋ `internal/client`（传输、认证、token 缓存、错误映射、dry-run）＋ `internal/config`（profile 加载、优先级、权限检查）＋ `internal/spec`（生成的 operation 表与覆盖度检查）＋ `spec/api.json` ＋ `skills/nacos-admin/` ＋ `AGENTS.md` ＋ `scripts/` ＋ `Makefile` ＋ `.goreleaser.yaml` ＋ `.github/workflows/`。
- 测试：单元测试用 `httptest` 假 Nacos 服务；`make test-integration` 用 docker compose 起 Nacos 3.3（鉴权开/关两种模式）验证 query/form 行为、上传下载、403 语义；集成测试按需跑（手动/定时触发），不阻塞每个 PR。
- 发布：goreleaser 交叉编译 linux/darwin/windows × amd64/arm64，tar.gz/zip + checksums.txt；tag `v*` 触发 release workflow，测试通过后发布。
- CI：`ci.yml` 跑 gofmt 检查、`go vet`、`go test -race`、`go build`、规格覆盖度检查；Action 固定 commit SHA、最小权限；`release.yml` 由 tag `v*` 触发；dependabot 周检；集成测试单独手动/定时 workflow。
- Makefile 目标：`build`、`install`、`test`、`vet`、`fmt`、`test-integration`、`spec-update`、`dist`。

## 测试决策

- 好的测试只测外部行为，不测实现细节：通过 CLI 接缝断言 stdout、stderr、退出码以及假服务端收到的 HTTP 请求（方法、路径、query、头、body），不断言内部函数调用或私有结构。
- **主接缝**：`cli.App` 的 `Run(args)`（依赖注入 stdout/stderr/stdin、env 查询函数、工作目录、HTTP 传输），测试构造 `App` 并传入 `httptest` 起的假 Nacos 服务，断言输出、退出码与收到的请求。命令树、参数与位置参数、JSON 字符串参数、输出格式（TOON/JSON/YAML/table）、`--select`、分页与 `--all`、错误格式与 hint、退出码分类、`--dry-run`、认证流程（登录/token 缓存/403 重登重试/SPAS 签名/OIDC Client Credentials）、`profile` 与配置优先级都在这一层覆盖。
- **纯函数单元测试**（不另开接缝）：SPAS `signData` 与签名计算、`--select` 投影、TOON/YAML/table 渲染边界、`api` 参数自动路由、operation 表生成与覆盖度检查、profile 权限检查。
- **真实服务接缝**：编译出的 `nacos-admin` 二进制对 docker compose 起的 Nacos 3.3（鉴权开/关）跑端到端只读与写路径，按需执行（`make test-integration`，手动/定时 CI）；用于验证调研中未实测的点：query vs form 行为、1.2/1.3 响应、1.17 返回类型、Pipeline 9.1–9.4 重复路径、403/10001 语义、上传下载。
- 测试先例（来自 `research/cli-conventions` 的调研）：v2ex-cli 的 `App` 依赖注入 + `httptest` 全覆盖 + 错误/退出码测试；CLI 文本输出过滤终端控制字符。

## 范围之外

- MCP server 模式（官方已有 Nacos MCP，本工具只做 CLI）。
- 控制台 UI / 交互式 REPL（官方 nacos-cli 已有交互模式）。
- Nacos 2.x 及 v1/v2 Admin API 兼容。
- 业务应用运行时客户端 SDK 能力（读配置、注册实例等；仅运维/管理面）。
- 改造或 fork 官方 nacos-cli。
- OIDC 浏览器授权码流程、设备码流程；Hiclaw/AgentTeams 等专有 STS 控制器协议。
- 阿里云 MSE 的 v4/region 签名。
- 自动重试策略、批量并发、`--quiet`、自动截断长字段。

## 补充说明

- 调研笔记（在 `research/*` 分支，未合并回 main）：`docs/research/auth-facts.md`、`docs/research/api-inventory.md`（+ `.json`）、`docs/research/openapi-and-reuse.md`、`docs/research/cli-conventions.md`。
- 待实测的已知不一致点（由集成测试确认）：1.2/1.3 成功响应是否纯文本、1.17 返回 boolean 还是 integer、Pipeline 9.1/9.2 与 9.3/9.4 哪套为现行、10.1 sourceId 列表、MSE 对 `/v3/admin/*` 的 SPAS 验签规则、非 2xx 错误体是否总是 JSON 信封。
- 决策来源：`.scratch/nacos-admin-cli/map.md` 与 `issues/01`–`11` 的 Answer。

# nacos-admin

面向 Agent 的 Nacos 3.x 运维 API CLI。覆盖 Nacos 3.x `/v3/admin/*` 全部 11 个模块（Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入、Agent 管理）共 195 个端点：核心操作用资源命令，长尾接口统一走 `api` 逃生舱。

- 默认 **TOON** 输出（省上下文），可选 `--format json|yaml|table`
- 只输出解包后的 `data`；`data` 为 null 时静默；`--select` 点号投影；`--all` 自动翻页
- 错误写 stderr：`error: <category>: <message>` + `hint:`，退出码 0/1/2/3/4 分类
- 五种认证：`none`、`nacos`（登录换 token + 缓存）、`aliyun`（MSE SPAS 签名）、`token`（静态 token）、`oidc`（Client Credentials）
- 多 profile：`~/.nacos-admin/<name>.yaml`；优先级 flags > `NACOS_ADMIN_*` 环境变量 > profile > 默认值
- Agent 自描述：高密度 `--help`（标注 `[read]`/`[write]`/`[delete]`）与 `nacos-admin schema`
- 删除类命令支持 `--dry-run` 预览请求；不强制交互确认

## 安装

```bash
# Go 安装（模块路径 github.com/devcxl/nacos-admin-cli，二进制名 nacos-admin）
go install github.com/devcxl/nacos-admin-cli/cmd/nacos-admin@latest

# 或从 GitHub Releases 下载对应平台归档，解压后放到 PATH
# 或本地构建
make build            # 产物 bin/nacos-admin
make install          # go install ./cmd/nacos-admin
```

## 快速上手

```bash
# 公开端点，无需认证
nacos-admin --server http://127.0.0.1:8848/nacos status
nacos-admin --server http://127.0.0.1:8848/nacos status liveness

# 创建 profile（凭证从 stdin 传入，写入 0600 文件并设为当前）
printf 'nacos' | nacos-admin profile add default --server http://127.0.0.1:8848/nacos --username nacos --password-stdin --use
nacos-admin --version

# 使用 profile（~/.nacos-admin/default.yaml）
nacos-admin namespace list
nacos-admin config get my-data                    # --group 默认 DEFAULT_GROUP，可用 -g 覆盖
nacos-admin config publish my-data --content @app.yaml --type yaml
nacos-admin --format json config search --config-detail 'server.port' --all
nacos-admin --format table service list

# 逃生舱：调用任意 /v3/admin/* 接口
nacos-admin api GET /v3/admin/core/namespace/list
nacos-admin api POST /v3/admin/ns/ops/switches -p entry=pushEnabled -p value=true
nacos-admin api POST /v3/admin/cs/config/clone -q namespaceId=public --json @clone.json
nacos-admin api POST /v3/admin/ai/skills/upload -F file=@skill.zip -p overwrite=true
nacos-admin api GET /v3/admin/cs/config/export -p dataId=my-data -p groupName=DEFAULT_GROUP -o config.zip
```

## 配置与 Profile

每个 profile 一个 YAML 文件：`~/.nacos-admin/<name>.yaml`；当前 profile 记在 `~/.nacos-admin/current`（缺省 `default`）。`--profile <name>` > `NACOS_ADMIN_PROFILE` > `current`。`--config <path>` / `NACOS_ADMIN_CONFIG` 直接指定单个配置文件并忽略 profile 机制。

```yaml
server: http://127.0.0.1:8848/nacos   # 缺 scheme 默认 http，缺 contextPath 默认 /nacos
namespace: public                      # 缺省 public
timeout: 30s                           # 缺省 30s
auth:
  type: nacos                          # none | nacos | aliyun | token | oidc；省略时按字段推断
  username: nacos
  password: your-password
  # aliyun: accessKey / secretKey / securityToken（可选，STS）
  # token:  token
  # oidc:   issuer 或 tokenEndpoint / clientId / clientSecret / scope（默认 openid）
```

```bash
# 非交互创建 profile（推荐用 stdin 传凭证；--server/-n/--timeout/--username 复用全局选项）
printf 'nacos' | nacos-admin profile add default --server http://127.0.0.1:8848/nacos --username nacos --password-stdin --use
printf 'token' | nacos-admin profile add prod --server https://nacos.example.com/nacos --token-stdin --use
nacos-admin profile add local --server 127.0.0.1:8848 --auth-type none

nacos-admin profile list [--format table]
nacos-admin profile show [name]        # 凭证脱敏
nacos-admin profile use dev            # 写入 current
```

`profile add` 支持 `none`/`nacos`/`aliyun`/`token`/`oidc`：aliyun 用 `--access-key` + `--secret-key-stdin`（可选 `--security-token-stdin`），oidc 用 `--issuer` 或 `--token-endpoint` + `--client-id` + `--client-secret-stdin`；已存在需 `--force` 覆盖。凭证类值也可来自 `NACOS_ADMIN_*` 环境变量。Profile 文件固定写为 `0600`（权限过宽会在 stderr 给出警告）；凭证明文存储，不做自研加密。

### 认证方式

| `auth.type` | 行为 | 关键配置 |
| --- | --- | --- |
| `none` | 不发送认证头 | — |
| `nacos` | `POST /v3/auth/user/login` 换取 accessToken，缓存到 `$XDG_CACHE_HOME/nacos-admin/`（0600）；剩余 <60s 自动重登；403+`code 10001` 强制重登并重试一次 | `username`、`password` |
| `aliyun` | 每请求 SPAS 签名：`timeStamp`、`Spas-AccessKey`、`Spas-Signature`、可选 `Spas-SecurityToken` | `accessKey`、`secretKey`、`securityToken` |
| `token` | 静态 token 放 `accessToken` 头，不缓存不刷新 | `token` |
| `oidc` | Client Credentials（发现 `issuer/.well-known/openid-configuration` 或直接用 `tokenEndpoint`），按有效期约 90% 提前刷新，token 走磁盘缓存 | `issuer`/`tokenEndpoint`、`clientId`、`clientSecret`、`scope` |

`auth.type` 省略时按字段推断：`username/password` → `nacos`；`accessKey/secretKey` → `aliyun`；`token` → `token`；`issuer/tokenEndpoint/clientId` → `oidc`；否则 `none`。

凭证类 flag：`--username`、`--password`（会在 stderr 警告）、`--password-stdin`、`--token-stdin`。accessKey/secretKey 只通过 profile 或环境变量提供。

### 环境变量

`NACOS_ADMIN_SERVER`、`NACOS_ADMIN_NAMESPACE`、`NACOS_ADMIN_PROFILE`、`NACOS_ADMIN_CONFIG`、`NACOS_ADMIN_TIMEOUT`、`NACOS_ADMIN_AUTH_TYPE`、`NACOS_ADMIN_USERNAME`、`NACOS_ADMIN_PASSWORD`、`NACOS_ADMIN_ACCESS_KEY`、`NACOS_ADMIN_SECRET_KEY`、`NACOS_ADMIN_SECURITY_TOKEN`、`NACOS_ADMIN_TOKEN`、`NACOS_ADMIN_OIDC_ISSUER`、`NACOS_ADMIN_OIDC_TOKEN_ENDPOINT`、`NACOS_ADMIN_OIDC_CLIENT_ID`、`NACOS_ADMIN_OIDC_CLIENT_SECRET`、`NACOS_ADMIN_OIDC_SCOPE`。

## 全局选项

| 选项 | 说明 |
| --- | --- |
| `--profile <name>` | 选择 profile |
| `--config <path>` | 指定单个配置文件（忽略 profile） |
| `--server <url>` | Nacos 服务地址 |
| `-n, --namespace <id>` | 命名空间 ID（默认 `public`） |
| `--timeout <duration>` | 请求超时（默认 `30s`） |
| `--format toon\|json\|yaml\|table` | 输出格式（默认 `toon`；`table` 仅资源命令，`api` 不支持） |
| `--select a,b.c` | 对 `data` 做点号路径投影（保留嵌套结构；不能与 `table` 同用） |
| `--dry-run` | 输出结构化请求对象（method/url/query/headers 脱敏/body），不发送请求 |
| `--verbose` | 把脱敏后的请求摘要写 stderr |
| `-o, --output <file>` | 把响应体写入文件（下载类命令与 `api`；二进制响应必须指定） |
| `--username` / `--password` / `--password-stdin` / `--token-stdin` | 一次性凭证覆盖 |
| `--version` | 输出版本号（等价于 `nacos-admin version`） |

## 输出、分页与错误

- 成功只输出解包后的 `data`；`data` 为 `null` 时 stdout 为空、退出码 0；成功 `message` 不输出。
- 分页命令默认单页、原样输出 Page 结构（`totalCount`/`pageNumber`/`pagesAvailable`/`pageItems`）；`--page`/`--page-size` 控制单页；`--all` 自动翻完所有页并输出合并后的 `pageItems` 数组（与 `--page` 互斥）。游标分页（`import search`）原样输出。
- 请求 API 需要 JSON 字符串的参数（如 `metadata`、`selector`、`labels`、`serverSpecification`、`callInterfaces`）的 flag 接受内联 JSON、`@file.json` 或 `-`（读 stdin），校验合法后压缩为 JSON 字符串传给 API。
- 自由文本参数（`config publish --content`、`config gray publish --content`、`prompt draft create|update --template`）同样接受内联文本、`@file` 或 `-`（读 stdin，原样保留内容与换行）；字面量以 `@` 开头时写成 `@@text`。
- `config` 单配置操作（`get`/`publish`/`delete`/`listeners`/`metadata set`/`history`/`gray`）的 `-g/--group` 默认 `DEFAULT_GROUP`，可省略；`config search`、`config export` 的 `--group` 是过滤条件，不设默认。`service`/`instance` 的 `--group` 同样支持 `-g`。
- 错误：stderr 输出 `error: <category>: <message>`（可带 `(http=... nacos_code=...)`），必要时另起 `hint: ...`；`category` ∈ `usage`/`auth`/`network`/`business`/`internal`。
- 退出码：`0` 成功；`1` 业务或服务端错误；`2` 用法与参数错误；`3` 鉴权与权限失败；`4` 网络与连接失败。
- 凭证、token、secret、签名头在错误、`--verbose`、`--dry-run` 输出中一律脱敏为 `***`。

## 命令树

```text
namespace list | get <id> | create | update | delete <id> | exists <id>
plugin    list | get <type> <name> | enable <type> <name> | disable <type> <name> | config set
node      list | self
status    [cluster] | liveness | readiness

config    get <dataId> | list | search | publish <dataId> | delete <dataId> | batch-delete
          import <zip> | export | clone | listeners <dataId> | metadata set <dataId>
          history list|get|previous | gray get|publish|delete

service   list | get <name> | create <name> | update <name> | delete <name> | subscribers <name>
instance  list <service> | get|register|deregister|update|partial-update <serviceName> <ip> <port>
          update-metadata|delete-metadata <serviceName>
client    list | get <clientId>

mcp       list | get | create | update | delete | version list|get
          draft create|update|delete | submit | publish | force-publish | redraft
          online | offline | labels set | enable | disable | scope set

agentcard list | get <agentName> | create | update | delete <agentName> | version list <agentName>

prompt    list | get <promptKey> | metadata get|set | description set | biz-tags set
          version list|get|download | draft create|update|delete
          submit | publish | force-publish | redraft | online | offline
          label bind|unbind | labels set | delete

skill     list | get <skillName> | delete <skillName> | upload|upload-batch|upload-precheck <zip>
          version get|download | draft create|update|delete
          submit | publish | force-publish | redraft | online | offline
          labels set | biz-tags set | scope set

agentspec list | get <name> | delete <name> | upload <zip> | version get|meta
          draft create|update|delete | submit | publish | force-publish | redraft
          online | offline | labels set | biz-tags set | scope set

pipeline  list | get <pipelineId>
import    sources | search | validate | execute

agent     list | get <agentName> | delete <agentName> | metadata update <agentName>
          version list|get | runtime-endpoints | draft create|update|delete
          submit | publish | force-publish | redraft | online | offline
          labels set | scope set

api | profile list|show|use | schema | version | completion | help
```

每个命令的 `--help` 包含用法、对应接口（章节号 + 方法 + 路径 + since）、位置参数、flag（必填/默认/取值）、示例与访问级别 `[read]`/`[write]`/`[delete]`。长尾接口（Raft/日志级别/loader 连接/集群地址发现、Naming 开关与指标、Config 容量与本地缓存、Derby、beta 灰度、Pipeline 旧路径等）只通过 `api` 调用。

### `api` 逃生舱

```text
nacos-admin api [METHOD] <path> [flags]
```

- METHOD 省略默认 GET（大小写不敏感）；`path` 必须以 `/v3/admin/` 开头，带 `/nacos` 前缀会自动剥离；越界报用法错误。
- `-p/--param k=v` 可重复，按方法自动路由：GET/DELETE 进 query，POST/PUT 进 form body；使用 `--json` 或 `-F` 时进 query。
- `-q/--query k=v` 强制 query；`--json <json|@file|->` 发送 JSON body；`-F/--file k=@path` 走 multipart（`k=value` 为普通字段）；`-o/--output <file>` 写二进制响应。
- 响应为 JSON 信封时解包 `data` 后按 `--format` 渲染；非 JSON 文本原样输出；二进制响应必须 `-o`，成功后 stdout 只输出文件路径。
- `--dry-run` 输出结构化请求对象；不支持 `--format table`。

### 自描述

```bash
nacos-admin schema                              # 全量命令树（默认 TOON）
nacos-admin --format json schema                # 机器可读 JSON
nacos-admin schema config get                   # 单个命令的完整元数据
```

## Agent 接入

- `AGENTS.md`：可直接粘贴到使用方仓库的 Agent 使用约定。
- `skills/nacos-admin/SKILL.md`：OpenCode skill（何时使用、常用命令、输出格式、错误处理、删除前先 `--dry-run`）。

## 开发

```bash
make build            # 构建 bin/nacos-admin
make test             # 单元测试（httptest 假 Nacos 服务）
make vet              # go vet
make fmt              # gofmt
make fmt-check        # 检查 gofmt
make generate         # 从 spec/api.json + spec/chapters.json 生成 operation 表
make spec-check       # 校验 operation 表与快照覆盖度（195 端点）
make spec-update      # 拉取最新 Swagger 快照并重新生成（scripts/spec-update.sh）
make test-integration # docker compose 起 Nacos 3.3（鉴权开/关）+ 二进制端到端测试
make dist             # goreleaser 快照构建
```

- 规格快照：`spec/api.json`（来源 `https://nacos.io/swagger/admin/zh/api.json`，版本与 sha256 记录在 `spec/SOURCE.json`）；章节号映射在 `spec/chapters.json`；`internal/spec/gen` 生成 `internal/spec/operations_gen.go`。
- 调研笔记：`docs/research/`（`api-inventory.md/json`、`auth-facts.md`、`openapi-and-reuse.md`、`cli-conventions.md`）。
- 单元测试主接缝：`cli.App.Run(args)`（注入 I/O、env、工作目录、HTTP 传输与时钟），用 `httptest` 模拟 Nacos/IdP/MSE 服务；纯函数（SPAS 签名、`--select`、渲染、分页合并、operation 表）直接单测。
- 集成测试（`test/integration`，`integration` build tag）对真实 Nacos 3.3 验证登录/403、query/form、上传下载、资源命令与 `api`；`integration.yml` 在相关路径的 PR、每周定时和手动触发时运行，也可本地 `make test-integration`。
- CI（`.github/workflows/ci.yml`）：gofmt、`go vet`、golangci-lint、actionlint、规格覆盖度检查、`go test -race -shuffle=on`（coverage 作为 artifact 上传）、Linux/macOS/Windows 构建与版本注入、`govulncheck`。另有 CodeQL 扫描、PR 依赖审查和 Dependabot 周检。
- CD（`.github/workflows/release.yml`）：`v*` tag（或手动指定已有 tag）先跑完整校验，再由 goreleaser 发布 linux/darwin/windows × amd64/arm64 归档与 `checksums.txt`，并通过 `actions/attest-build-provenance` 生成构建来源证明。

## 范围之外

- MCP server 模式、交互式 REPL / 控制台 UI
- Nacos 2.x 及 v1/v2 Admin API
- 业务应用运行时客户端 SDK 能力（仅运维管理面）
- OIDC 浏览器授权码/设备码流程；Hiclaw/AgentTeams 专有 STS 控制器
- 阿里云 MSE v4/region 签名
- 自动重试策略、批量并发、`--quiet`、自动截断长字段

## 集成验证记录（Nacos 3.3.0 真实实例）

`make test-integration` 已对 `nacos/nacos-server:v3.3.0-slim`（Admin 鉴权开/关两套）验证：

- query 与 form body 两种参数位置均被服务端接受（POST/PUT 使用 form body 正常）。
- 未鉴权访问 `/v3/admin/*` 返回 HTTP 403 + `code=10001`；登录失败返回 403 纯文本；错误信封的 `data` 字符串细节会拼进错误信息。
- `namespace exists`（1.17）返回 `data=1`（integer，与文档的 boolean 描述不一致）。
- Pipeline 旧路径 9.1/9.2 返回 HTTP 410 + `code=40000`（`API deprecated`，提示改用 `/list`）；`pipeline list/get` 使用现行的 9.3/9.4。
- `loader/reloadCurrent`（1.2）成功时 `data` 为 null。
- 已端到端验证：status 公开端点、nacos 登录与 token 缓存、`api` 逃生舱、namespace/plugin/node、config 发布/读取/搜索/监听者/历史/元数据/导出 ZIP/导入 ZIP/删除、service/instance/client。

仍待真实环境确认：

- 阿里云 MSE 对 `/v3/admin/*` 非 AI/非 Config 路径的 SPAS 验签 resource 规则（当前按通用 tenant/group 规则签名，见 `internal/client/spas.go` 注释）。
- `loader/reloadClient`（1.3）的响应形态（需要真实 connectionId）。

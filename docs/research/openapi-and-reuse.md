# Nacos 运维 API 的 OpenAPI 规格与官方封装调研

> 调研日期：2026-12-27。范围：Nacos 3.x `/v3/admin/*`（运维 API）、官方 `nacos-cli`、`nacos-maintainer-client`。
> 结论先行：**存在可用的 OpenAPI 3.1 静态快照，但只建议用它生成数据模型/接口清单，不建议直接以生成 client 作为 CLI 核心；传输、认证、错误处理和表单编码仍需手写薄层。**

## 1. 结论摘要

| 问题 | 结论 | 依据 |
| --- | --- | --- |
| 是否有 `/v3/admin/*` 的 OpenAPI/Swagger 规格 | **有**，发布在 nacos.io 的静态快照：`https://nacos.io/swagger/admin/zh/api.json`（及 `en`），OpenAPI 3.1.0，154 个 path / 195 个 operation / 187 个 schema | 见 §2.1、§2.2 |
| 覆盖是否完整 | 与文档 0.4 节所指运维 API 文档**逐 path 对齐**（154/154），覆盖 11 个模块（core/cs/ns/ai 下的 mcp/a2a/prompt/skills/agentspecs/pipelines/import/agents） | 见 §2.2 |
| 运行时是否提供 `/v3/api-docs/admin-api` | **官方 `develop`（6ba5e325）和 3.3.1 发布源码中未找到 springdoc / DocConfig / api-docs 配置**；规格由维护者分支 `v3.0-develop-swagger-generator` 的 springdoc 构建导出，再提交到文档仓库。不能假定任意 Nacos 3.x 实例都暴露该端点 | 见 §2.3 |
| 官方封装可复用性 | `nacos-maintainer-client` 是 Java SDK（70 文件 / 21,470 行含测试），架构可借鉴但代码不能直接复用；`nacos-cli` 是 Go + cobra，只覆盖 3 个领域（config、skills、agentspecs），可作为薄客户端/配置加密参考 | 见 §3 |
| 手写 vs 代码生成 | **混合**：从规格生成类型/模型 + 规格驱动的接口清单；手写传输层（认证、表单编码、错误、重试、multipart、流式下载）与少量精选资源命令。直接用生成 client 前需处理 query/form 语义、JSON 字符串参数、通用 schema 命名和无错误模型 | 见 §4、§5 |

## 2. OpenAPI/Swagger 规格现状

### 2.1 文档 0.4 节是什么形态

运维 API 文档（最新版 3.3）0.4 节原文：

> Nacos 3.X 的运维 API 也提供了 Swagger 风格的文档，您可以通过访问 [Nacos Swagger 运维 API](https://nacos.io/swagger/admin/) 查看。

- 文档页：<https://nacos.io/docs/latest/manual/admin/admin-api/>
- 文档源文件：<https://github.com/nacos-group/nacos-group.github.io/blob/develop-astro-nacos/src/content/docs/latest/zh-cn/manual/admin/admin-api.md>（第 56–58 行）
- Swagger UI 页面：<https://nacos.io/swagger/admin/>，页面内加载 `url:'/swagger/admin/zh/api.json'`；页面源码见 <https://github.com/nacos-group/nacos-group.github.io/blob/develop-astro-nacos/src/pages/swagger/admin/index.astro>

因此“Swagger 类型文档”= **一个用 Swagger UI 展示的 OpenAPI JSON 静态快照**，不是在线交互式服务，也不是仓库里的 `.yaml` 契约文件。

### 2.2 规格元数据与质量（实测）

直接拉取并解析 `https://nacos.io/swagger/admin/zh/api.json`（2026-12-27 实测，SHA-256 `a57b1db78e86651dbcb9f31a20384b976c30f84a69e54875b660c7937035ae3f`，255,689 字节）：

| 指标 | 值 |
| --- | --- |
| OpenAPI 版本 | `3.1.0` |
| `info.title` / `info.version` | `Nacos 运维 API` / `3.3.0-RC`（英文版为 `Nacos Admin APIs`） |
| paths / operations | 154 / 195 |
| HTTP 方法分布 | GET 76、POST 59、PUT 40、DELETE 20 |
| schemas | 187（其中 70 个泛型命名，如 `Result<AgentOverview>`、`Page<AgentSummary>`、`Result<Collection<Member>>`） |
| 模块分布（operation 数） | core 25、cs 28、ns 29、ai 113（mcp 19、a2a 6、prompt 24、skills 20、agentspecs 18、agents 18、pipelines 4、import 4） |
| 安全声明 | 192 个 operation 声明 `security: [{"nacos":[]}]`；仅 `GET /v3/admin/core/state`、`/state/readiness`、`/state/liveness` 3 个探活接口无安全声明 |
| securityScheme | 只有一个：`type: apiKey, in: header, name: accessToken`（描述为 login 接口获得的 accessToken） |
| 响应 | 195 个 operation 都只声明 `200`；192 个 `application/json`（其中 192 个外层为 `Result<T>`），3 个 `application/octet-stream`（下载类）；**没有 4xx/5xx 错误响应 schema** |
| 请求体 | 仅 10 个 operation 有 `requestBody`：4 个 `application/json`、6 个 `multipart/form-data`；其余 185 个无 body，参数全部标成 `query`（共 709 个 query 参数、1 个 path 参数 `/v3/admin/ai/pipelines/{pipelineId}`） |
| 参数中的 JSON 字符串 | 至少 58 个参数描述明确要求传 JSON 字符串（如 `metadata`、`selector`、`tags`、`provider`、`callInterfaces`、`labels`、`selectedItems`），schema 为 `string` 而非结构化对象 |
| 版本元数据 | 每个 operation 带 `x-nacos-api-since.version`：3.0.0(74)、3.0.1(5)、3.1.0(7)、3.2.0(46)、3.2.1(18)、3.2.2(12)、3.3.0(33) |
| 废弃接口 | 8 个 operation 标 `deprecated: true`（prompt metadata/label/detail/发布、pipelines 旧查询等） |
| operationId | 195 个唯一，但由方法名自动加后缀生成，如 `detail`、`detail_1`、`update`、`update_1`、`setLogLevel_1`，跨模块语义弱 |
| tags | 24 个中文 tag（如 `Nacos注册中心服务相关API`），无稳定英文标识 |
| servers | 占位值 `http://127.0.0.1:28848/nacos`（"Generated server url"） |
| 结构特征 | 38 个无字段的 free-form object、69 处 `additionalProperties`、6 处 `allOf`、无 `oneOf/anyOf`/`nullable` |

**与文档覆盖对比**：从 `admin-api.md` 提取的 `/nacos/v3/admin/*` URL 去重后 154 个，与规格的 154 个 path（去掉 `/nacos` 前缀）完全一致，双向差集均为 0。文档章节数 195 与 operation 数一致。

**重要语义差异（生成 client 的主要坑）**：

- 文档里大量写操作示例用 `-d "a=1&b=2"` 即 `application/x-www-form-urlencoded` 表单体（例如 `POST /nacos/v3/admin/ai/skills/publish`），文档只对 13 个接口显式标注“请求体类型：`application/x-www-form-urlencoded`”；但规格把这 185 个无 body operation 的字段全部建模为 `in: query`。
- 官方 Java Maintainer SDK 对这些写操作实际发送的是 **form 表单体**（`ClientHttpProxy` 的 `postForm` / `putForm`），不是 query string。
- 因此生成器若照规格发 query 参数，是否在每个接口都能被 Spring 绑定接受**未实测**；按文档/官方 SDK 应发 form 体，这层需要手写或改写生成结果。
- 认证头规格写 `accessToken`，而官方 Go CLI 实际用 `Authorization: Bearer <token>`（是否两者都支持见认证事实票，不在本文重复验证）。

### 2.3 规格来源、版本与运行时可用性

- 文档仓库的刷新脚本 `.agents/skills/nacos-api-doc-update/scripts/refresh_swagger.py`（<https://github.com/nacos-group/nacos-group.github.io/blob/develop-astro-nacos/.agents/skills/nacos-api-doc-update/scripts/refresh_swagger.py>）从本地服务抓取：
  - admin：`{server-base}/v3/api-docs/admin-api`（默认 `http://localhost:8848/nacos`）
  - console：`{console-base}/v3/api-docs/console-api`
  - client：`{server-base}/v3/api-docs/client-api`
- 规格快照在文档仓库的最近一次更新：commit `13eb7f3860`（2026-10-26，`docs(next): refresh v3 HTTP API documentation (#1165)`），提交说明写明对齐 Nacos commit `81aa3b8a4`；同次提交更新了 `public/swagger/admin/{zh,en}/api.json`。
- Nacos commit `81aa3b8a470caf6e9ee8b61a2d76affc5022eb3d`（2026-10-26，作者 KomachiSion，“Fix v3 Swagger annotations and response schemas”）存在于 alibaba/nacos 对象库，但**不在 `develop` 分支**（`compare/81aa3b8a4...develop` 显示 diverged: ahead 106 / behind 67），也不在 3.3.1 标签内。
- 该 Swagger 生成能力来自分支 `v3.0-develop-swagger-generator`（当前 alibaba/nacos 上同名分支已不存在，fork `KomachiSion/nacos` 仍保留，HEAD 即 `81aa3b8a4`）。PR #13190（base `v3.0-develop-swagger-generator`，2025-03-18 合并）向 `console/pom.xml` 加入 `org.springdoc:springdoc-openapi-starter-webmvc-ui`，并新增 `DocConfig.java`（springdoc `GroupedOpenApi` 分组 `console-api` 等，配置 `api-docs` 分组）。
- **官方 `alibaba/nacos` 当前 `develop`（`6ba5e325`，2026-12-25）与 3.3.1 标签（`a82b95acd2`，2026-11-27，root pom revision 3.3.1）源码中 grep 不到 `springdoc` / `api-docs` / `DocConfig`**。也就是说 `/v3/api-docs/admin-api` 是维护者 Swagger 分支构建的产物，**不是官方发布包保证暴露的运行时端点**。
- 实测公共演示站 `https://console.nacos.io/nacos/v3/api-docs/admin-api` 返回 500 `No static resource`（2026-12-27）；公共实例版本未知，仅作旁证。
- 版本滞后：站点快照 `info.version = 3.3.0-RC`，而文档最新版是 3.3、Nacos 已发布 3.3.1（2026-11-27）。规格能否随每个 release 及时刷新，取决于文档仓库手动运行刷新脚本。

## 3. 官方封装调研

### 3.1 `nacos-group/nacos-cli`（Go）

- 仓库：<https://github.com/nacos-group/nacos-cli>，调研 HEAD `28574ce5631712916896039962788524af879844`（2026-11-23），`go.mod`：`go 1.21`，依赖 `spf13/cobra`、`go-resty/resty/v2`、`gopkg.in/yaml.v3`、`chzyer/readline`、`golang.org/x/term`；Go 代码共 26,817 行（其中非测试 18,315 行）。
- 结构：
  - `cmd/*.go`：每个命令一个文件，`config-get/set/list`、`skill-*`、`agentspec-*`、`profile`、`interactive`、`skill-sync`（本地目录与 Nacos 同步守护进程）、`completion`；交互模式与同步守护属于超出本项目范围的能力。
  - `internal/client/nacos_client.go`（767 行）：单个 `NacosClient` 承载认证、HTTP、配置读写；没有按模块拆分 client。
  - `internal/config/config.go`（1001 行）+ `crypto.go`：`~/.nacos-cli/<profile>.conf` YAML + `settings.yaml`；凭证字段落盘前用 AES-256-GCM 加密（`ENC[v1:aes-256-gcm:...]`），密钥文件 `key` 0600；配置文件 0600。
  - `internal/skill/`、`internal/agentspec/`：业务服务层、ZIP 打包/multipart 上传、本地同步状态等。
- 认证（`internal/client/nacos_client.go`）：
  - 支持 `none`、`token`、`nacos`（用户名密码）、`aliyun`（AK/SK）、`sts-hiclaw`、`sts-agentteams` 六种 `AuthType`。
  - 用户名密码：先 `POST /nacos/v3/auth/user/login`（表单 `username/password`），失败回退 `POST /nacos/v1/auth/login`；解析 `data.accessToken` 与 `tokenTtl`，过期前 5 秒刷新；后续请求带 `Authorization: Bearer <token>`。
  - 阿里云/STS：SPAS 签名，HMAC-SHA1 + Base64，请求头 `timeStamp`、`Spas-AccessKey`、`Spas-Signature`，STS 另有 `Spas-SecurityToken`；AI 资源签名固定 `group=DEFAULT_GROUP`、tenant 为 namespaceId（`public` 归一化为空）。
  - STS 临时凭证从 `StsURL` 拉取，提前 30 秒刷新；`doWithStsRetry` 仅对凭证过期类失败重试。
  - 默认 30s 超时，无通用指数退避重试。
- 错误处理：
  - `ParseHTTPError(statusCode, body, operation)`：从 v3 响应体提取 `message`，并把 `data` 里的具体校验原因拼到 message；对 401/403/404/500 追加排查 hint；其余状态码截断 body。
  - 统一响应结构 `V3Response{Code, Message, Data json.RawMessage}`；非 0 `code` 返回 `fmt.Errorf("... failed: code=%d, message=%s")`。没有结构化错误类型/退出码分类（CLI 层统一打印）。
- 覆盖：全仓库非测试代码仅 18 处 `v3/admin` 引用，实际覆盖 `cs/config`（list/get/publish）、`ai/skills`（list/get/publish/submit/upload/scope/biz-tags 等）、`ai/agentspecs`（list/describe/publish/submit/upload/review/release 等），加上 v1 配置兼容回退。**不覆盖** core、naming、MCP、A2A、Prompt、Pipeline、AI 资源导入、Agent 管理。
- 可借鉴：
  - profile 配置目录 + 凭证加密落盘（0600）的 Go 实现可直接参考；
  - v3 登录 + token 过期刷新 + `Authorization: Bearer` 行为；
  - SPAS 签名拼接方式（若支持 MSE AK/SK）；
  - `ParseHTTPError` 的“业务 message + data 细节 + 状态码 hint”思路；
  - 命令文件按动词命名、cobra 组织方式。
- 不建议照搬：单文件 767 行 client 混入配置/登录/STS/业务方法；手写 URL 字符串散落；v1 回退逻辑；交互式/skill-sync 守护进程；错误类型过于扁平。

### 3.2 `nacos-maintainer-client`（Java）

- 位置：`alibaba/nacos` 仓库 `maintainer-client/` 模块（<https://github.com/alibaba/nacos/tree/develop/maintainer-client>），root pom `<revision>3.3.1</revision>`；文档：<https://nacos.io/docs/latest/manual/admin/maintainer-sdk/>（说明仅支持 Java，基于 Admin API 实现）。
- 规模与结构：70 个 Java 文件、21,470 行（含测试）；按模块拆服务接口 + 实现：
  - `config/`：`ConfigMaintainerService`、`ConfigHistoryMaintainerService`、`ConfigOpsMaintainerService`、`BetaConfigMaintainerService`
  - `naming/`：`NamingMaintainerService`、`ServiceMaintainerService`、`InstanceMaintainerService`、`NamingClientMaintainerService`
  - `core/`：`CoreMaintainerService`
  - `ai/`：`AiMaintainerService` 门面，委托 `SkillMaintainerService`、`AgentSpecMaintainerService`、`AgentMaintainerService`、`McpMaintainerService`、`A2aMaintainerService`、`PromptMaintainerService`、`PipelineMaintainerService`（`NacosAiMaintainerServiceImpl` 统一持有 `AiMaintainerHttpContext`）
  - 工厂：`NacosMaintainerFactory` / `ConfigMaintainerFactory` / `NamingMaintainerFactory` / `AiMaintainerFactory`，入参 `Properties`（serverAddr、namespace、认证等）。
  - 路径常量集中在 `constants/Constants.java`（23 个基础路径，覆盖 core/cs/ns/ai 的 mcp、a2a、agents、prompt、skills、agentspecs、pipelines；**未包含 `/v3/admin/ai/import`**）。
- 请求与认证（`remote/ClientHttpProxy.java`、`remote/HttpClientManager.java`、`utils/ParamUtil.java`）：
  - `DefaultServerListManager` 维护 server 列表；失败时切换下一个 server 重试（`maxRetry` 次，每次间隔 100ms，受 readTimeout 截止时间约束）。
  - 认证走插件 SPI：`ClientAuthPluginManager` / `ClientAuthService`，初始化登录并定时 `scheduleWithFixedDelay` 刷新；401/403 响应触发 `reLogin()`；`RequestResource` 用于按资源计算签名/身份。
  - 请求构造：`HttpRequest.Builder`（method、path、query/form 参数、body、headers、multipart/file、resource）；GET/DELETE 走 query，POST/PUT 无 body 时走 form（`postForm`/`putForm`），有 JSON body 走 `postJson`，multipart 表单手写 boundary，文件上传用 `HttpURLConnection` 流式写文件。
  - 响应解析：所有服务实现把 `Result<T>` 的 `data` 取出并反序列化为领域模型；`ClientHttpProxy.resolveRequestException` 区分 HTTP 错误与 HTTP 200 内业务 `code != 0`，构造 `NacosApiException(httpCode, businessCode, message, data)` 或 `NacosException`。
  - Pipeline 新方法返回 `Result<PipelineExecution>` 由调用方检查 `code`；旧 `JsonNode` 方法已 `@Deprecated`（文档 12.3/12.4）。
- 可借鉴：
  - 按模块接口拆分 + 统一 `HttpContext`（认证/服务地址/参数编码集中管理）的边界划分；
  - 明确区分“传输/HTTP 失败”与“HTTP 200 业务失败（Result.code/message）”；
  - 写操作默认 form 编码、JSON 操作显式 `application/json`、multipart 文件上传的分类方式；
  - 401/403 触发重登录、token 定时刷新、失败切 server 重试；
  - 版本化路径常量 + 资源级签名上下文（为阿里云 MSE / STS 预留）。
- 局限：Java 实现无法在 Go 中复用；`ai/import` 未覆盖；重试策略较简单（固定 100ms、仅切 server）；认证插件体系对 CLI 来说偏重。

## 4. 手写 vs 代码生成

### 4.1 规格是否足够生成 Go client / 类型

**类型（models）：基本够用，但需后处理。**
- 优点：195 个 operation 都有唯一 `operationId`、`tags`、`summary`、`x-nacos-api-since`、参数 `required` 与示例；187 个 schema 覆盖主要请求/响应模型；`oapi-codegen` 当前 README 明确支持 OpenAPI 3.0 与 3.1（<https://github.com/oapi-codegen/oapi-codegen>），`ogen` 也支持 OpenAPI 3.x（<https://github.com/ogen-go/ogen>）。
- 需要处理的缺陷：
  1. 70 个泛型命名 schema（`Result<T>`、`Page<T>`、`Result<List<...>>`）——Go 生成器会生成带尖括号/特殊字符的类型名或扁平化结构，可读性差，建议生成后重命名/收敛为统一 `Result[T]` 或手写泛型包装。
  2. 58 个参数是“JSON 字符串字段”（`metadata`、`selector`、`tags`、`provider`、`callInterfaces` 等），生成结果只是 `*string`，丢失类型；需要在模型层或命令层补 JSON 校验/解析。
  3. 只有 200 响应、无错误模型；`Result<T>` 的 `code/message/data` 语义需要统一封装（`code != 0` 也算失败）。
  4. 38 个 free-form object 与 69 处 `additionalProperties` 会生成 `map[string]interface{}`/`any`，Agent 输出与校验仍需自行约束。
  5. 规格是静态快照（3.3.0-RC），不是运行时保证；生成代码与真实部署版本可能漂移。

**完整 client：不建议直接生成后当核心用。**
- 规格把 255 个 POST 参数、165 个 PUT 参数都建模为 `in: query`，而文档 curl 示例和官方 Java SDK 对写操作使用 `application/x-www-form-urlencoded` 表单体。生成器会生成 query 风格调用；虽可能被 Spring 参数绑定接受，但**未逐接口验证**，且与文档契约不一致。
- `securityScheme` 为 header `accessToken`，而项目已确定的认证体系包含无认证、用户名密码（v3 登录拿 token）、阿里云 MSE AK/SK、OIDC/OAuth2；token 刷新、SPAS 签名、错误提示、重试、`--dry-run` 等都不在规格里。
- `operationId` 自动加后缀（`detail_1`、`update_2`），tags 是中文展示名，直接生成的方法/类型命名不适合作为 CLI 内部 API。
- 3 个下载接口返回 `application/octet-stream`，6 个 multipart 上传（含 ZIP/文件流），生成器通常只生成内存缓冲版本，CLI 需要流式/临时文件处理。

### 4.2 证据化建议

**推荐：混合方案（规格生成类型 + 手写薄传输层 + 规格驱动的接口注册表）。**

| 层 | 做法 | 理由 |
| --- | --- | --- |
| 契约基线 | 把 `zh/api.json`（+ `en` 结构校验）作为只读输入固化到仓库或生成脚本；刷新时 diff path/method/params/schema/`x-nacos-api-since` | 154/154 path 与文档一致，且带起始版本，可做版本门禁与变更检测；避免依赖不保证存在的运行时 `/v3/api-docs` |
| 模型/类型 | 用 `oapi-codegen`（或 `ogen`）**只生成 types**，生成后做规范化：泛型 `Result<T>`/`Page<T>` 统一、JSON 字符串字段补解析、废弃 operation 标注 | 187 schema 手写成本高且易漏字段；类型生成收益最大、风险最低 |
| 传输/认证/错误 | 手写统一 `internal/client`：URL 拼接、query/form 分类（写操作按文档发 form，JSON 4 个、multipart 6 个、download 3 个单独处理）、token 登录/刷新、SPAS 签名、`Result` 解包、HTTP 状态与业务码错误分类、超时/重试/`--dry-run` | 规格未表达或表达错误的部分；官方 Go CLI 与 Java SDK 都证明这些必须显式实现 |
| 接口/命令层 | 用规格生成“operation 元数据表”（path、method、参数、since、deprecated、是否 multipart/download），驱动 `api` 通用逃生舱与覆盖度检查；高频/多步生命周期接口（config、namespace、service、skill/agent 发布流）手写精选命令 | 195 个 operation 全手写约 4k–8k 行胶水代码且易随文档漂移；全生成又受命名/编码缺陷拖累。表驱动让 180+ 接口低成本可达，精选命令保证 Agent 体验 |
| 验证 | 对生成的类型/参数表与文档做自动 diff；在真实 Nacos 3.3.x 上验证 query vs form 行为、认证头、下载/上传、错误响应 | 规格的 query/form 语义与运行时端点可用性目前均未实测 |

**不推荐纯手写 195 个接口的理由**：
- 官方 Java Maintainer SDK 为同一套 API 手写了 21,470 行（含测试、70 文件），且仍未覆盖 `ai/import`；官方 Go CLI 只覆盖 3 个领域就已有 767 行单文件 client + 大量命令代码。全量手写 195 operation 的 endpoint 封装、模型与参数校验，维护成本显著高于“生成类型 + 表驱动”。
- 但也不推荐“一键生成 client 直接用”：规格的 form/query 表达、JSON 字符串参数、泛型命名、无错误响应、认证 scheme 单一，决定了生成层之上必须有手写包装；在未做 PoC 前不应把生成 client 作为架构前提。

## 5. 仍未知 / 待验证

1. 官方发布的 Nacos 3.3.x 二进制是否以某种方式暴露 `/nacos/v3/api-docs/admin-api`：本次只在源码（develop / 3.3.1）与公共演示站验证，未启动 3.3.1 服务实测；结论倾向“不保证存在”。
2. 规格把写操作参数标为 query，真实服务端是否对所有 185 个无 body operation 都接受 query 传参（而不是必须 form 体），未实测；官方 SDK 与文档 curl 均使用 form 体，实现时应以 form 为准并做兼容性测试。
3. 规格快照 `3.3.0-RC` 与 Nacos 3.3.1 / 文档 3.3 的差异范围未逐项比对；下次刷新是否会产生破坏性变更未知。
4. `accessToken` 请求头与 `Authorization: Bearer` 的服务器接受矩阵、以及 OIDC/OAuth2 在 `/v3/admin/*` 的用法不在本票范围（见认证事实票）。
5. 未对 `oapi-codegen`/`ogen` 在本规格上做实际生成 PoC；生成结果对泛型 schema、`Result<T>`、multipart/octet-stream 的可用性需在实现票中验证。

## 6. 来源清单

- 运维 API 文档（3.3）：<https://nacos.io/docs/latest/manual/admin/admin-api/>；源文件：<https://github.com/nacos-group/nacos-group.github.io/blob/develop-astro-nacos/src/content/docs/latest/zh-cn/manual/admin/admin-api.md>
- Swagger UI：<https://nacos.io/swagger/admin/>；规格 JSON：<https://nacos.io/swagger/admin/zh/api.json>、<https://nacos.io/swagger/admin/en/api.json>
- 文档仓库刷新脚本与快照提交：
  - <https://github.com/nacos-group/nacos-group.github.io/blob/develop-astro-nacos/.agents/skills/nacos-api-doc-update/scripts/refresh_swagger.py>
  - commit `13eb7f3860`（2026-10-26，PR #1165）
  - 快照路径：`public/swagger/admin/zh/api.json`（sha256 `a57b1db7…ae3f`）
- Nacos 主仓：
  - `develop` HEAD `6ba5e325fc51e7d3c2264e17b2ba108ebce6511e`（2026-12-25）
  - 标签 `3.3.1` commit `a82b95acd29f0a69c6701b4c7d9e68d423c58458`（2026-11-27），root pom revision 3.3.1
  - Swagger 生成分支 commit `81aa3b8a470caf6e9ee8b61a2d76affc5022eb3d`（2026-10-26）：<https://github.com/alibaba/nacos/commit/81aa3b8a470caf6e9ee8b61a2d76affc5022eb3d>；分支保留于 <https://github.com/KomachiSion/nacos/tree/v3.0-develop-swagger-generator>（`console/src/main/java/com/alibaba/nacos/console/config/DocConfig.java`、`console/pom.xml` 的 springdoc 依赖）
  - PR #13190（springdoc 接入，base `v3.0-develop-swagger-generator`）：<https://github.com/alibaba/nacos/pull/13190>
  - Maintainer SDK 源码：<https://github.com/alibaba/nacos/tree/develop/maintainer-client>；文档：<https://nacos.io/docs/latest/manual/admin/maintainer-sdk/>
- 官方 Go CLI：<https://github.com/nacos-group/nacos-cli>，HEAD `28574ce5631712916896039962788524af879844`（2026-11-23）
  - 认证/错误：`internal/client/nacos_client.go`
  - 配置加密：`internal/config/config.go`、`internal/config/crypto.go`
- Go 生成器能力：<https://github.com/oapi-codegen/oapi-codegen>（README 声明支持 OpenAPI 3.0/3.1）、<https://github.com/ogen-go/ogen>

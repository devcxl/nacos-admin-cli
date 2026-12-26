# 地图：nacos-admin — 面向 Agent 的 Nacos 3.x 运维 CLI

Type: map
Status: complete

## 终点

一份可交接的实现规格与命令树设计：`nacos-admin`（Go）覆盖 Nacos 3.x `/v3/admin/*` 全部 11 个模块，按 Agent 使用方式设计。地图走到所有决策票关闭、路径清晰为止，不写实现代码。

## Notes

- 领域：Nacos 3.x 运维 API（<https://nacos.io/docs/latest/manual/admin/admin-api/>），全量 11 个模块：Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入、Agent 管理。
- 画图阶段已定的基础决定：
  - 语言 Go；CLI 框架 cobra；独立新工具（不复用官方 nacos-cli）
  - 命令模型：精选资源命令 + `api` 通用逃生舱
  - 输出默认 TOON，`--format json|yaml|table`；错误走 stderr + 非零退出码
  - 认证：无认证 + Nacos 用户名/密码 + 阿里云 MSE AK/SK + OIDC/OAuth2 全部支持
  - 版本兼容：仅 Nacos 3.x `/v3/admin/*`
  - 写操作：删除类支持 `--dry-run`，不强制确认
  - 命令名 `nacos-admin`；分发 `go install` + GitHub Releases
- 追踪器：本地 markdown（`.scratch/nacos-admin-cli/`）。Wayfinding 操作约定见 `~/.config/opencode/skills/developer/setup-workflow/issue-tracker-local.md`。
- 常设偏好：轻量低依赖、Linux 原生、CLI/自动化优先；中文、先结论后原因；规格只写结论不写过程。
- 可加载 skill：grilling、domain-modeling；研究票用 research。
- 每个会话最多解决一张票（research 票除外）。

## 已定决策

<!-- 每张关闭的票一行：标题（链接）：一句话结论 -->

- [调研用户已有 Go CLI 项目的工程约定](issues/04-existing-cli-conventions.md)：现有 CLI 都不用框架，v2ex-cli 的测试/输出/错误/安全/CI 做法可借鉴，cobra、profile、goreleaser 需新建（`research/cli-conventions` 分支 `docs/research/cli-conventions.md` @ `21cd9ff`）
- [调研 Nacos 3.x 运维 API 四种认证方式的接入事实](issues/01-auth-facts.md)：用户名/密码走 `/v3/auth/user/login` 取 `accessToken`（TTL 默认 18000s，无 refresh）；MSE 用每请求 SPAS HMAC-SHA1 签名不换 token；OIDC token 由 IdP 签发走 Bearer/accessToken 头，无设备码流程；鉴权失败统一 HTTP 403 + `code 10001`（`research/auth-facts` 分支 `docs/research/auth-facts.md` @ `f881cc2`）
- [查证是否存在可复用的 OpenAPI/Swagger 规格与官方封装](issues/03-openapi-and-reuse.md)：存在 OpenAPI 3.1.0 静态快照（154 path / 195 operation，来自维护者 Swagger 分支非官方发布），但有 query/form 语义偏差、JSON 字符串参数、无错误模型等缺陷；建议生成类型 + 手写传输层 + 规格驱动接口表（`research/openapi-and-reuse` 分支 `docs/research/openapi-and-reuse.md` @ `98f783c`）
- [盘点 11 个模块的接口清单与通用请求/响应契约](issues/02-api-inventory.md)：文档去重后 195 个唯一端点（Core 25、Naming 29、Config 28、MCP 19、A2A 6、Prompt 24、Skills 20、AgentSpec 18、Pipeline 4、AI 资源导入 4、Agent 18），与 Swagger 3.3.0-RC 一致；若干文档/Swagger 不一致点待实测（`research/api-inventory` 分支 `docs/research/api-inventory.md` + `.json` @ `fa29774`）
- [定命令树：哪些接口做成资源命令、怎么命名](issues/05-command-tree.md)：扁平顶层单数资源 + 资源/动词两级，主标识位置参数；AI 五资源统一生命周期动词表；A2A 命令名 `agentcard`，导入命令名 `import`；长尾诊断走 `api`
- [定 `api` 逃生舱的参数与输入输出契约](issues/06-api-escape-hatch.md)：`api [METHOD] <path>`（默认 GET，仅 `/v3/admin/*`，容忍 `/nacos` 前缀）；`-p` 自动路由 query/form + `-q`/`--json`/`-F`/`-o` 兜底；响应同资源命令，二进制必须 `-o`；`--dry-run` 输出结构化请求对象
- [定认证与 profile 配置模型](issues/07-auth-profile.md)：每 profile 一个 YAML（`~/.nacos-admin/<name>.yaml`），`server` 单 URL；`auth.type` 五类（none/nacos/aliyun/token/oidc）可推断；`NACOS_ADMIN_*` 环境变量；token 磁盘缓存 `~/.cache/nacos-admin/` 自动刷新、403 重试一次；明文 0600 + 脱敏；`profile list|show|use`
- [定输出与错误契约细节（TOON 渲染、分页、退出码）](issues/08-output-error-contract.md)：只输出 `data`，null 静默；`--select` 点号投影；`--page/--page-size/--all`；错误 stderr 单行 `error: <category>: <message>` + hint；退出码 0/1/2/3/4（成功/业务/用法/鉴权/网络）；table 限资源命令；`--verbose`
- [定客户端实现：手写还是代码生成](issues/09-client-implementation.md)：规格驱动表（固化 `spec/api.json` 快照 + 生成 operation 表）+ 手写传输层 + 响应 RawMessage 透传；不用代码生成器；JSON 字符串参数接受内联 JSON/`@file` 并校验；依赖 cobra + yaml.v3 + toon-go + resty；30s 超时不自动重试
- [定 Agent 接入与命令可发现性设计](issues/10-agent-discovery.md)：自定义高密度 `--help`（含对应接口与 `[read|write|delete]` 标注）；`nacos-admin schema [command...]` 机器可读自描述（默认 TOON）；仓库附 AGENTS 片段 + OpenCode skill + README；常见错误附 `hint:`
- [定仓库结构、测试与发布流程](issues/11-repo-testing-release.md)：模块 `github.com/devcxl/nacos-admin-cli`（二进制 `nacos-admin`）；cmd + internal 布局；单测 + Docker 集成按需跑；goreleaser 发布；完整 CI（gofmt/vet/race/build/覆盖度检查）

## 尚未明确

（无）

## 范围之外

- MCP server 模式（官方已有 Nacos MCP，本工具只做 CLI）
- 控制台 UI / 交互式 REPL（官方 nacos-cli 已有交互模式）
- Nacos 2.x 及 v1/v2 Admin API 兼容
- 业务应用运行时客户端 SDK 能力（读配置、注册实例等；仅运维/管理面）
- 改造或 fork 官方 nacos-cli

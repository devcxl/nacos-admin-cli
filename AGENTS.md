# AGENTS.md

## 项目

`nacos-admin` 是面向 Agent 的 Nacos 3.x 运维 API（`/v3/admin/*`）命令行工具，Go 模块 `github.com/devcxl/nacos-admin-cli`，二进制名 `nacos-admin`。

- `cmd/nacos-admin`：仅装配（注入 I/O、version、os.Exit）
- `internal/cli`：cobra 命令树、自定义 help、`schema`、输出渲染（TOON/JSON/YAML/table、`--select`）、分页、`api` 逃生舱、错误与退出码
- `internal/client`：HTTP 传输（resty）、五种认证（none/nacos/aliyun/token/oidc）、token 缓存、错误映射、`--dry-run` 预览
- `internal/config`：profile 加载、优先级合并、server 归一化、权限检查
- `internal/spec`：`operations_gen.go`（由 `internal/spec/gen` 生成，**不要手改**）、覆盖度检查
- `spec/`：`api.json`（Swagger 快照）、`SOURCE.json`（来源 URL/版本/sha256）、`chapters.json`（章节号映射）
- `docs/research/`：调研笔记；`test/integration/`：真实 Nacos 3.3 集成测试（`integration` build tag）
- `skills/nacos-admin/SKILL.md`：OpenCode skill

## 开发约定

- 规格变更流程：`make spec-update` 刷新 `spec/api.json` + `spec/SOURCE.json` 并重新生成 operation 表；新端点需要在 `spec/chapters.json` 补章节号，否则覆盖度检查失败。
- 资源命令用 `internal/cli/commands_*.go` 里的声明式 `CommandSpec`；请求参数位置由引擎按“GET/DELETE → query、POST/PUT → form body、JSON body/multipart 例外”统一处理，`namespaceId` 自动取全局 `-n/--namespace`。
- 新命令必须提供：`Short`、至少一个 `Examples`、对应 endpoint 章节号（`Chapters`）；访问级别由方法推导（GET=read，DELETE/delete/offline=delete，其余=write）。
- 测试主接缝是 `cli.App.Run(args)` + `httptest` 假服务（见 `internal/cli/helpers_test.go`）；断言 stdout/stderr/退出码与假服务收到的请求，不断言内部实现。纯函数（SPAS、`--select`、渲染、operation 表）直接单测。
- 错误必须走 `internal/apperr`（category ∈ usage/auth/network/business/internal）；退出码 0/1/2/3/4 不要另起体系。任何新输出路径都要经过脱敏。
- 凭证、token、签名头不得出现在 stdout、stderr、`--verbose` 或 `--dry-run` 中（统一用 `***`）。
- 提交前运行：`make fmt-check && make vet && make test && make spec-check`；改动集成相关时跑 `make test-integration`（Docker）。
- 文档与帮助默认中文，错误消息与 hint 用英文。

## 使用 nacos-admin（Agent 接入片段）

把下面这段放进使用方仓库的 `AGENTS.md` 即可让 Agent 知道如何调用本工具：

```markdown
### 使用 nacos-admin 操作 Nacos 3.x

- 先看 `nacos-admin schema --format json` 或 `nacos-admin <command> --help`，不要猜参数；每个命令帮助都写明对应接口（章节号 + 方法 + 路径）与 `[read]`/`[write]`/`[delete]` 访问级别。
- 默认输出 TOON（省上下文），脚本解析用 `--format json`；只要部分字段用 `--select a,b.c`；人类阅读用 `--format table`（仅资源命令）。
- 成功只输出解包后的 `data`；`data` 为 null 时 stdout 为空。失败时读 stderr：`error: <category>: <message>` + 可选 `hint:`，退出码 0 成功 / 1 业务或服务端 / 2 用法 / 3 鉴权 / 4 网络。
- 删除、下线类命令先加 `--dry-run` 确认请求（method/url/query/headers 脱敏/body），确认后再去掉 `--dry-run` 执行；不会弹交互确认。
- 列表接口默认单页并保留 Page 结构；要全量用 `--all`（输出合并后的 `pageItems` 数组），或 `--page`/`--page-size` 精确翻页。
- 未包装的长尾接口用 `nacos-admin api [METHOD] <path>`（仅 `/v3/admin/*`；`-p` 自动路由 query/form，`--json` 发 JSON body，`-F` 走 multipart，`-o` 写二进制）；先 `--dry-run` 可核对请求。
- 连接配置来自 `~/.nacos-admin/<profile>.yaml`（`--profile` 选择）或 `--server` + `NACOS_ADMIN_*`；凭证不要写进命令行，用 profile 或 `--password-stdin`/`--token-stdin`。
- API 需要 JSON 字符串的参数（metadata、selector、labels、serverSpecification 等）的 flag 直接传内联 JSON、`@file.json` 或 `-`（stdin），工具会校验并序列化。
```

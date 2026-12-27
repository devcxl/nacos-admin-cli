# 10: `prompt` + `agent`

**What to build:** 补齐 AI Prompt 管理与 Agent 管理两组资源命令。

**Blocked by:** 08

**Status:** done

- [x] `prompt` 全部命令：`list`（6.6）、`get <promptKey>`（6.3）、`metadata get|set`（6.7/6.8）、`description set`（6.11）、`biz-tags set`（6.10）、`version list`（6.9）、`version get`（6.23）、`version download`（6.24，`-o` 写文件）、`draft create|update|delete`（6.12/6.13/6.14）、`submit`（6.22）、`publish`（6.20，与 6.1 按 deprecated 标记选定）、`force-publish`（6.15）、`redraft`（6.21）、`online`（6.19）、`offline`（6.18）、`label bind`（6.4）、`label unbind`（6.5）、`labels set`（6.17）、`delete`（6.2）
- [x] `agent` 全部命令：`list`（11.17）、`get <agentName>`（11.1）、`delete`（11.3）、`metadata update`（11.2）、`version list`（11.14）、`version get`（11.15）、`runtime-endpoints`（11.16）、`draft create|update|delete`（11.6/11.5/11.7）、`submit`（11.8）、`publish`（11.10）、`force-publish`（11.13）、`redraft`（11.9）、`online`（11.11）、`offline`（11.12）、`labels set`（11.4）、`scope set`（11.18）
- [x] `variables`、`callInterfaces`、`labels`、`provider` 等 JSON 字符串参数接受内联 JSON 或 `@file` 并校验后序列化
- [x] 删除类命令（`prompt delete`、`agent delete`、`offline` 等）支持 `--dry-run`；`--help` 含对应接口/示例/access 标注；`--format table` 对 `prompt list`、`agent list` 有定义好的列
- [x] httptest 假服务测试覆盖两个资源的代表性命令（列表、版本、生命周期、下载、dry-run、错误）

## Result

- `prompt publish` 使用 6.20（6.1 已 deprecated）；`prompt get` / `metadata get|set` / `label bind|unbind` 按票面章节实现（Swagger 标注 deprecated，帮助中显示 `[deprecated]`）。
- 测试见 `internal/cli/ai_commands_test.go`。

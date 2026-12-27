# 09: `mcp` + `agentcard` + `pipeline` + `import`

**What to build:** 补齐 MCP 管理、A2A AgentCard、Pipeline 执行记录查询与 AI 资源导入四组资源命令。

**Blocked by:** 08

**Status:** done

- [x] `mcp` 全部命令：`list`（4.1）、`get`（4.2）、`create`（4.4）、`update`（4.3）、`delete`（4.5）、`version list`（4.6）、`version get`（4.7）、`draft create|update|delete`（4.8/4.9/4.10）、`submit`（4.11）、`publish`（4.12）、`force-publish`（4.13）、`redraft`（4.14）、`online`（4.15）、`offline`（4.16）、`labels set`（4.17）、`enable`（4.18）、`disable`（4.18）、`scope set`（4.19）
- [x] `agentcard`：`list`（5.2）、`get <agentName>`（5.3）、`create`（5.5）、`update`（5.4）、`delete`（5.6）、`version list`（5.1）
- [x] `pipeline list`（9.1 或 9.3，按 deprecated 标记与实测选定现行路径）、`pipeline get <pipelineId>`（9.2 或 9.4）
- [x] `import sources`（10.1）、`search`（10.2，游标分页原样输出）、`validate`（10.3）、`execute`（10.4）；`selectedItems` 等 JSON 字符串参数接受内联 JSON 或 `@file`
- [x] 删除类命令（`mcp delete`、`agentcard delete`、`offline` 等）支持 `--dry-run`；`--help` 含对应接口/示例/access 标注；`--format table` 对 `mcp list`、`agentcard list`、`pipeline list` 有定义好的列
- [x] httptest 假服务测试覆盖各资源代表性命令与错误路径

## Result

- Pipeline 使用现行路径 9.3 `/v3/admin/ai/pipelines/list` 与 9.4 `/v3/admin/ai/pipelines/detail`（9.1/9.2 在 Swagger 中标记 deprecated；真实 Nacos 3.3.0 对旧路径返回 HTTP 410 + code 40000 `API deprecated`）。
- `mcp enable` / `disable` 固定发送 `enabled=true|false` 到 4.18。

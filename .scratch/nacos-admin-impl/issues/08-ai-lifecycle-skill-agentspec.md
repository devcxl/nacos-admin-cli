# 08: AI 生命周期共享机制 + `skill` + `agentspec`

**What to build:** 沉淀 AI 资源统一的版本生命周期命令机制（草稿→提交→发布→上下线→版本查询→标签/可见范围/删除），并用它交付 `skill` 与 `agentspec` 两个资源的全部命令（含 ZIP 上传与下载）。

**Blocked by:** 04

**Status:** done

- [x] 生命周期共享机制：`draft create|update|delete`、`submit`、`publish`、`force-publish`、`redraft`、`online`、`offline`、`version list|get`、`delete`、`labels set`、`biz-tags set`、`scope set` 可被各 AI 资源复用，每个资源只声明自身差异（名称参数、路径、返回形状、JSON 字符串参数）
- [x] `skill` 全部命令：`list`（7.5）、`get <skillName>`（7.1）、`delete`（7.4）、`upload <zip>`（7.6）、`upload-batch <zip>`（7.20）、`upload-precheck <zip>`（7.21）、`version get`（7.11）、`version download`（7.12，`-o` 写文件）、`draft create|update|delete`（7.2/7.3/7.7）、`submit`（7.17）、`publish`（7.15）、`force-publish`（7.18）、`redraft`（7.19）、`online`（7.14）、`offline`（7.13）、`labels set`（7.9）、`biz-tags set`（7.8）、`scope set`（7.16）
- [x] `agentspec` 全部命令：`list`（8.8）、`get <name>`（8.1）、`delete`（8.2）、`upload <zip>`（8.14）、`version get`（8.15）、`version meta`（8.18）、`draft create|update|delete`（8.4/8.5/8.6）、`submit`（8.13）、`publish`（8.11）、`force-publish`（8.16）、`redraft`（8.17）、`online`（8.10）、`offline`（8.9）、`labels set`（8.7）、`biz-tags set`（8.3）、`scope set`（8.12）
- [x] `skillCard`、`agentSpecCard`、`labels`、`bizTags` 等 JSON 字符串参数接受内联 JSON 或 `@file` 并校验后序列化
- [x] `delete`/`offline` 等删除类命令支持 `--dry-run`；`--help` 含对应接口/示例/access 标注；`--format table` 对两个 `list` 命令有定义好的列
- [x] httptest 假服务测试覆盖两个资源的代表性命令（列表、上传、下载、生命周期、dry-run、错误）

## Result

- 7.3 / 8.5 的 API 不接收 `skillName` / `agentSpecName`（目标由 `skillCard` / `agentSpecCard` 中的名称确定），因此 `skill draft update` 与 `agentspec draft update` 不带位置参数，直接传 `--skill-card` / `--agent-spec-card`。
- 其余验收项全部完成；测试见 `internal/cli/ai_commands_test.go`。

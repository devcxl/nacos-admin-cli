# 定命令树：哪些接口做成资源命令、怎么命名

Type: grilling
Status: open
Blocked by: 02

## 问题

基于接口清单（票 02），定出 `nacos-admin` 的资源命令树：

- 每个模块（Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入、Agent 管理）哪些高频操作升级为资源命令，哪些只走 `api` 逃生舱
- 命名规范：`config get` 还是 `config-get`、资源单复数、动作词表（list/get/create/update/delete/publish/...）、别名
- 全局 flags 与各命令自有 flags 的划分；命名空间 `--namespace` 的默认与覆盖方式
- 命令树深度与帮助文本结构

产物：命令树清单与命名规范，写入规格。

# 盘点 11 个模块的接口清单与通用请求/响应契约

Type: research
Status: open

## 问题

从 <https://nacos.io/docs/latest/manual/admin/admin-api/> 整理全量 11 个模块（Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入、Agent 管理）的接口清单与共性契约，供命令树、`api` 逃生舱和输出契约设计使用：

- 每个接口：章节编号、名称、HTTP 方法、路径、起始版本、参数位置（query / form / JSON body / multipart）、必填参数、返回 data 形状要点
- 统一响应信封（`code` / `message` / `data`）与 HTTP 状态码的关系、常见业务错误码
- 分页参数与分页响应的各种形状（`pageNo`/`pageSize`、`page`/`size`、游标 `nextCursor`/`hasMore` 等）
- 特殊传输：ZIP 上传/下载、multipart、二进制响应（配置导出、Skill 下载、Derby 操作等）
- 各模块接口数量统计

产物：结构化清单写到 `docs/research/api-inventory.md`（分支 `research/api-inventory`，可附机器可读的 json/yaml 附件），并在票里留指针。

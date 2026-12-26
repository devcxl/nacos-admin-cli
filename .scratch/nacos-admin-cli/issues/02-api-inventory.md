# 盘点 11 个模块的接口清单与通用请求/响应契约

Type: research
Status: resolved

## 问题

从 <https://nacos.io/docs/latest/manual/admin/admin-api/> 整理全量 11 个模块（Core、Naming、Config、MCP、A2A、Prompt、Skills、AgentSpec、Pipeline、AI 资源导入、Agent 管理）的接口清单与共性契约，供命令树、`api` 逃生舱和输出契约设计使用：

- 每个接口：章节编号、名称、HTTP 方法、路径、起始版本、参数位置（query / form / JSON body / multipart）、必填参数、返回 data 形状要点
- 统一响应信封（`code` / `message` / `data`）与 HTTP 状态码的关系、常见业务错误码
- 分页参数与分页响应的各种形状（`pageNo`/`pageSize`、`page`/`size`、游标 `nextCursor`/`hasMore` 等）
- 特殊传输：ZIP 上传/下载、multipart、二进制响应（配置导出、Skill 下载、Derby 操作等）
- 各模块接口数量统计

产物：结构化清单写到 `docs/research/api-inventory.md`（分支 `research/api-inventory`，可附机器可读的 json/yaml 附件），并在票里留指针。

## Answer

- 文档共 196 个接口小节（7.10 是 7.13–7.17 的汇总表，不单独计数），实际 **195 个唯一端点**，与 Swagger 3.3.0-RC 的 195 个 operation 完全一致；模块数：Core 25、Naming 29、Config 28、MCP 19、A2A 6、Prompt 24、Skills 20、AgentSpec 18、Pipeline 4、AI 资源导入 4、Agent 18。
- 统一信封 `{code, message, data}`，`code=0` 成功；非 2xx 映射来自 Nacos 源码规范（400 缺参/校验/MediaType、403 鉴权失败、500 数据/未处理异常、410 已废弃），文档/Swagger 只声明 200；3 个下载接口返回二进制不包信封，1.2/1.3 示例为纯文本 `success`（待实测）。
- 参数位置：只有 4 个 JSON body（1.8、1.9、1.12、3.11）与 6 个 multipart（3.9、3.21、7.6、7.20、7.21、8.14），其余为 query/form（Swagger 全标 `in=query`）；唯一 path 参数是 9.2 的 `{pipelineId}`。
- 分页：编号分页 `pageNo/pageSize`（默认 1/100）→ `Page<T>{totalCount, pageNumber, pagesAvailable, pageItems}`，共 15 个接口；游标分页仅 10.2（`cursor/limit` → `{nextCursor, hasMore, items}`）。
- 文档缺口：20 个接口缺「返回数据」小节（6.10–6.15、6.17–6.22、7.7–7.9、7.18–7.19、8.16–8.17、10.1，已用 Swagger 补齐并标注）；1.5/7.11/7.12 缺鉴权小节；9.1/9.2 与 9.3/9.4 路径重复；1.17/5.1/10.1 存在文档与 Swagger 不一致。

指针：分支 `research/api-inventory`，文件 `docs/research/api-inventory.md`（+ 机器可读 `docs/research/api-inventory.json`）@ `fa297743da825989cac16c3d0ffe8f50c4b5e2c4`。

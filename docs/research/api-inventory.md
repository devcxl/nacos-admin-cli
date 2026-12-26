# Nacos 3.x Admin API 接口清单与共性契约

> 来源：官方运维 API 文档 <https://nacos.io/docs/latest/manual/admin/admin-api/>（原始 Markdown 来自 `nacos-group.github.io` `develop-astro-nacos` 分支，commit `b60dc4d9`，2026-10-30）；统一返回体与错误码来自 <https://nacos.io/docs/latest/manual/user/overview/api-overview/>；参数位置与返回类型用 <https://nacos.io/swagger/admin/zh/api.json>（Swagger 3.3.0-RC）交叉核对；HTTP 状态映射来自 Nacos 源码 `specs/zh-cn/http-api/response-error-spec.md`（`nacos-group/nacos` commit `6ba5e32`）。采集日期：2026-12-27。

机器可读版本：同目录 `api-inventory.json`（含每个接口的完整参数表、默认值、Swagger operationId、响应字段与异常说明）。

## 一、结论速览

- 文档共 **196 个接口小节**，其中 **7.10 是 7.13–7.17 的汇总表**，不构成独立端点；实际唯一端点为 **195 个**，与 Swagger 的 195 个 operation（method + path）完全一致。
- 所有接口使用统一响应信封 `{code, message, data}`（`code=0` 成功），但 **3 个下载接口返回二进制**，不包信封；少数遗留/运维接口可能返回纯文本。
- **只有 4 个接口使用 JSON 请求体**（1.8、1.9、1.12、3.11），**6 个使用 multipart/form-data**（3.9、3.21、7.6、7.20、7.21、8.14）；其余接口的参数是 query/form 参数（3.18 无参数）；Swagger 全部标 `in=query`，Spring `@RequestParam` 同时接受 query 与 form。
- 分页只有两种：**编号分页** `pageNo/pageSize` → `Page<T>{totalCount, pageNumber, pagesAvailable, pageItems}`（15 个接口），**游标分页**仅 10.2（`cursor/limit` → `{nextCursor, hasMore, items}`）。
- 版本分布：3.0.0（74）、3.0.1（5）、3.1.0（7）、3.2.0（46）、3.2.1（18）、3.2.2（12）、3.3.0（33）。

### 各模块接口数量统计

| 模块 | 路径前缀 | 接口小节数 | 唯一端点数 | GET | POST | PUT | DELETE | 起始版本分布 |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| 1. Nacos Core 运维 API | `/v3/admin/core/*` | 25 | 25 | 13 | 5 | 6 | 1 | 3.0.0:21、3.2.0:4 |
| 2. Nacos Naming 运维 API | `/v3/admin/ns/*` | 29 | 29 | 16 | 2 | 8 | 3 | 3.0.0:29 |
| 3. Nacos Config 运维 API | `/v3/admin/cs/*` | 28 | 28 | 15 | 7 | 2 | 4 | 3.0.0:24、3.1.0:1、3.2.2:3 |
| 4. MCP 管理 | `/v3/admin/ai/mcp*` | 19 | 19 | 4 | 8 | 5 | 2 | 3.0.1:5、3.3.0:14 |
| 5. A2A注册中心 | `/v3/admin/ai/a2a*` | 6 | 6 | 3 | 1 | 1 | 1 | 3.1.0:6 |
| 6. AI Prompt 管理 | `/v3/admin/ai/prompt*` | 24 | 24 | 7 | 8 | 6 | 3 | 3.2.0:9、3.2.1:13、3.2.2:2 |
| 7. AI Skills 管理 | `/v3/admin/ai/skills*` | 21（含 7.10 汇总表） | 20 | 4 | 10 | 4 | 2 | 3.2.0:16、3.2.1:1、3.2.2:2、3.3.0:1 |
| 8. AgentSpec 管理 | `/v3/admin/ai/agentspecs*` | 18 | 18 | 4 | 8 | 4 | 2 | 3.2.0:15、3.2.1:2、3.2.2:1 |
| 9. Pipeline 执行记录 | `/v3/admin/ai/pipelines*` | 4 | 4 | 4 | 0 | 0 | 0 | 3.2.0:2、3.2.1:2 |
| 10. AI 资源导入 | `/v3/admin/ai/import*` | 4 | 4 | 1 | 3 | 0 | 0 | 3.2.2:4 |
| 11. Agent 管理 | `/v3/admin/ai/agents*` | 18 | 18 | 5 | 7 | 4 | 2 | 3.3.0:18 |
| **合计** | `/v3/admin/*` | **196** | **195** | **76** | **59** | **40** | **20** | — |

## 二、共性契约

### 2.1 路径、端口与版本

- 路径格式：`[/$nacos.server.contextPath]/v3/admin/[module]/[subPath]...`；`nacos.server.contextPath` 默认 `/nacos`，Web 端口 `nacos.server.main.port` 默认 `8848`。下文路径均按默认 `/nacos` 书写；Swagger 的 `servers` 为 `http://127.0.0.1:28848/nacos`（文档站演示端口）。
- 模块路径：Core=`core`、Naming=`ns`、Config=`cs`、AI 全部在 `ai/*`（`mcp`、`a2a`、`prompt`、`skills`、`agentspecs`、`pipelines`、`import`、`agents`）。
- 起始版本：每个接口的「起始版本」字段与 Swagger 的 `x-nacos-api-since.version` 完全一致。
- Swagger 入口：<https://nacos.io/swagger/admin/>（JSON：<https://nacos.io/swagger/admin/zh/api.json>，版本 `3.3.0-RC`）。

### 2.2 鉴权与请求头

- Admin API 默认开启鉴权。默认鉴权插件先调用登录接口获取 `accessToken`，随后以请求头 `accessToken: <token>` 携带（Swagger 定义 `apiKey` 安全方案，`in: header`，`name: accessToken`）。
- 公开接口（无需身份信息，共 3 个，均在 Core）：`GET /nacos/v3/admin/core/state`（1.19）、`GET /nacos/v3/admin/core/state/liveness`（1.20）、`GET /nacos/v3/admin/core/state/readiness`（1.21）。
- 可选请求头 `Nacos-Request-Id`（Nacos 3.3+）：用于关联调用方与服务端的一次请求；缺失或空白时服务端生成 UUID；不是身份凭据或幂等键，不保证响应回显。
- 鉴权状态分类（按文档「鉴权状态」统计）：
  - 需管理员权限：122 个
  - 需对应命名空间的`读`权限：27 个
  - 需对应命名空间的`写`权限：24 个
  - 需通过 Admin API 鉴权，并具备目标资源的写权限。：13 个
  - 文档缺失（推断需管理员权限）：3 个
  - 公开接口，无需身份信息。：3 个
  - 需通过 Admin API 鉴权，并具备目标资源的读权限。：2 个
  - 需要具有对应`命名空间写入`权限的用户身份。：1 个
  - 文档缺少「鉴权状态」小节：1.5、7.11、7.12（Swagger 均带 accessToken 安全声明，推断需管理员权限）。
- 非「需管理员权限」的接口（按文档鉴权状态分组）：
  - 需对应命名空间的`读`权限（27）：2.5、2.6、2.7、2.8、2.9、2.10、2.21、2.22、2.25、2.26、2.28、2.29、3.1、3.5、3.6、3.8、3.10、3.12、3.13、3.14、3.15、3.22、4.1、4.2、5.1、5.2、5.3
  - 需对应命名空间的`写`权限（24）：2.12、2.13、2.14、2.15、2.16、2.17、2.18、2.19、2.20、2.23、2.24、2.27、3.2、3.3、3.4、3.7、3.9、3.11、4.3、4.4、4.5、5.4、5.5、5.6
  - 需通过 Admin API 鉴权，并具备目标资源的写权限。（13）：4.8、4.9、4.10、4.11、4.12、4.13、4.14、4.15、4.16、4.17、4.18、4.19、11.18
  - 公开接口，无需身份信息。（3）：1.19、1.20、1.21
  - 需通过 Admin API 鉴权，并具备目标资源的读权限。（2）：4.6、4.7
  - 需要具有对应`命名空间写入`权限的用户身份。（1）：3.25

### 2.3 统一响应信封、HTTP 状态与业务错误码

所有 JSON 响应（成功或失败）统一为：

```json
{ "code": 0, "message": "success", "data": {} }
```

- `code`：`int`，`0` 成功，非 `0` 失败；`message`：成功固定 `success`，失败为错误提示；`data`：成功时为业务数据，失败时为详细出错信息（常为 `null`）。
- 文档正文各接口的「返回数据」表只描述 `data` 字段（部分接口写成 `data` 为 `null` 或 `"ok"`）。
- Swagger 的 195 个 operation 全部只声明 HTTP `200` 响应；**非 2xx 状态与业务码的对应关系不在 Admin API 页面**，由 Nacos 源码规范定义：

| 场景 | HTTP 状态 | 响应信封 code |
| --- | --- | --- |
| NacosApiException | 异常携带的 HTTP 状态 | 异常携带的业务错误码 |
| NacosException | 异常携带的 HTTP 状态 | SERVER_ERROR (30000) |
| 缺少请求参数 | 400 | PARAMETER_MISSING (10000) |
| 非法参数/数字格式错误 | 400 | PARAMETER_VALIDATE_ERROR (20002) |
| Media type 错误 | 400 | MEDIA_TYPE_ERROR (20003) |
| AccessException（鉴权失败） | 403 | ACCESS_DENIED (10001) |
| 数据访问/Servlet/IO 失败 | 500 | DATA_ACCESS_ERROR (10002) |
| 未处理异常 | 500 | 通用失败（30000 server error） |
| 已废弃 v3 API 且 compatibility.enabled=false | 410 | API_DEPRECATED |
| readiness 未就绪 | 500 | 响应体为 Result<String> |

响应形态例外：
- 文件下载端点返回 ResponseEntity<byte[]>（二进制），不使用 JSON Result
- 部分遗留/运维端点可能返回纯文本（如 1.2/1.3 文档示例为 success）
- Config/Naming 旧模块级 ExceptionHandler 可能返回纯文本错误体（规范列为待收敛项）

常见业务错误码（`api-overview` 3.3 全量；`...` 表示文档省略号，非完整枚举）：

| 错误码 | 提示信息 | 含义 |
| ---: | --- | --- |
| `0` | `success` | 成功执行 |
| `10000` | `parameter missing` | 参数缺失 |
| `10001` | `access denied` | 访问拒绝 |
| `10002` | `data access error` | 数据访问错误 |
| `20001` | `'tenant' parameter error` | tenant 参数错误 |
| `20002` | `parameter validate error` | 参数验证错误 |
| `20003` | `MediaType Error` | 请求的 MediaType 错误 |
| `20004` | `resource not found` | 资源未找到 |
| `20005` | `resource conflict` | 资源访问冲突 |
| `20006` | `config listener is null` | 监听配置为空 |
| `20007` | `config listener error` | 监听配置错误 |
| `20008` | `invalid dataId` | 无效的 dataId（鉴权失败） |
| `20009` | `parameter mismatch` | 请求参数不匹配 |
| `21000` | `service name error` | serviceName 服务名错误 |
| `21001` | `weight error` | weight 权重参数错误 |
| `21002` | `instance metadata error` | 实例 metadata 元数据错误 |
| `21003` | `instance not found` | instance 实例不存在 |
| `21004` | `instance error` | 实例信息错误 |
| `21005` | `service metadata error` | 服务 metadata 元数据错误 |
| `21006` | `selector error` | 访问策略 selector 错误 |
| `21007` | `service already exist` | 服务已存在 |
| `21008` | `service not exist` | 服务不存在 |
| `21009` | `service delete failure` | 存在服务实例，服务删除失败 |
| `21010` | `healthy param miss` | healthy 参数缺失 |
| `21011` | `health check still running` | 健康检查仍在运行 |
| `22000` | `illegal namespace` | 命名空间不合法 |
| `22001` | `namespace not exist` | 命名空间不存在 |
| `22002` | `namespace already exist` | 命名空间已存在 |
| `23000` | `illegal state` | 状态不合法 |
| `23001` | `node info error` | 节点信息错误 |
| `23002` | `node down failure` | 节点离线操作出错 |
| `30000` | `server error` | 其他内部错误 |

### 2.4 参数位置与请求体

- **query / form**：除下列 JSON body 与 multipart 接口外，所有参数都是 `@RequestParam` 风格（query 或 `application/x-www-form-urlencoded` 表单均可绑定）。Swagger 把全部非请求体参数标为 `in: query`；文档对 MCP 4.8–4.19 与 11.18 显式写 `application/x-www-form-urlencoded`，多数 POST/PUT/DELETE 的 curl 示例用 `-d` 表单。CLI 实现建议：GET/DELETE 用 query；POST/PUT 可统一用 query 或 form（文档示例偏好 form）。
- **path 参数**：仅 9.2 `GET /nacos/v3/admin/ai/pipelines/{pipelineId}` 的 `pipelineId` 位于路径；其余接口的 `pipelineId`（9.4）在 query。
- **JSON body（4 个）**：

| 章节 | 接口 | 方法 | 路径 | 请求体要点 |
| --- | --- | --- | --- | --- |
| 1.8 | Raft 相关操作 | POST | `/nacos/v3/admin/core/ops/raft` | RaftCommandForm {command*, value*, groupId} |
| 1.9 | 动态修改Nacos Core相关日志级别 | PUT | `/nacos/v3/admin/core/ops/log` | LogUpdateRequest {logName*, logLevel*} |
| 1.12 | 更新集群节点信息 | PUT | `/nacos/v3/admin/core/cluster/node/list` | array<Member> {ip, port, state, extendInfo, address, abilities, grpcReportEnabled, failAccessCnt} |
| 3.11 | 克隆配置 | POST | `/nacos/v3/admin/cs/config/clone` | array<ConfigCloneInfo> [{configId, targetGroupName, targetDataId}]（namespaceId*、sourceNamespaceId、policy、src_user 在 query） |

- **multipart/form-data（6 个）**：

| 章节 | 接口 | 方法 | 路径 | 文件字段 | 其他表单字段 |
| --- | --- | --- | --- | --- | --- |
| 3.9 | 导入并发布配置 | POST | `/nacos/v3/admin/cs/config/import` | 配置 ZIP | file*、namespaceId、src_user、policy（ABORT/SKIP/OVERWRITE，默认 ABORT） |
| 3.21 | 导入 Derby 数据库数据 | POST | `/nacos/v3/admin/cs/ops/derby/import` | Derby 数据文件 | file* |
| 7.6 | 从 ZIP 文件上传技能 | POST | `/nacos/v3/admin/ai/skills/upload` | Skill ZIP | file*、namespaceId、overwrite、targetVersion、commitMsg、uploadAction、autoPublishIfNew |
| 7.20 | 批量上传 Skill | POST | `/nacos/v3/admin/ai/skills/upload/batch` | 含多个 Skill 子目录的 ZIP | file*、namespaceId、overwrite |
| 7.21 | 预检查 Skill 上传 | POST | `/nacos/v3/admin/ai/skills/upload/precheck` | Skill ZIP（可含多个） | file*、namespaceId（Query 与 multipart 均支持） |
| 8.14 | 上传 AgentSpec | POST | `/nacos/v3/admin/ai/agentspecs/upload` | AgentSpec ZIP | file*、namespaceId、overwrite |

- **特殊前置条件**：3.20/3.21 需开启 `nacos.config.derby.ops.enabled=true` 且数据库为 Derby；3.20 仅允许 `SELECT`。

### 2.5 分页参数与响应形状

**编号分页（15 个接口）**：请求参数 `pageNo`（页码，默认 `1`，正整数）、`pageSize`（每页条数，默认 `100`，正整数）；响应 `data` 为：

```json
{ "totalCount": 0, "pageNumber": 1, "pagesAvailable": 0, "pageItems": [] }
```

| 章节 | 接口 | 方法 | 路径 | pageNo/pageSize 必填 | 响应 data 类型 |
| --- | --- | --- | --- | --- | --- |
| 2.26 | 查询服务列表 | GET | `/nacos/v3/admin/ns/service/list` | 可选（默认 1/100） | `Object` |
| 2.28 | 查询订阅者列表 | GET | `/nacos/v3/admin/ns/service/subscribers` | 可选（默认 1/100） | `Page<SubscriberInfo>` |
| 3.6 | 通过配置内容查询配置列表 | GET | `/nacos/v3/admin/cs/config/list` | 可选（默认 1/100） | `Page<ConfigBasicInfo>` |
| 3.12 | 查询配置历史列表 | GET | `/nacos/v3/admin/cs/history/list` | 可选（默认 1/100） | `Page<ConfigHistoryBasicInfo>` |
| 4.1 | 查询MCP服务的服务列表 | GET | `/nacos/v3/admin/ai/mcp/list` | 可选（默认 1/100） | `Page<McpServerBasicInfo>` |
| 4.6 | 查询 MCP 生命周期版本列表 | GET | `/nacos/v3/admin/ai/mcp/versions` | 可选（默认 1/100） | `Page<McpServerVersionSummary>` |
| 5.2 | 查询AgentCard的列表 | GET | `/nacos/v3/admin/ai/a2a/list` | 可选（默认 1/100） | `Page<AgentCardVersionInfo>` |
| 6.6 | 查询 Prompt 列表 | GET | `/nacos/v3/admin/ai/prompt/list` | 必填 | `Page<PromptMetaSummary>` |
| 6.9 | 查询 Prompt 版本列表 | GET | `/nacos/v3/admin/ai/prompt/versions` | 必填 | `Page<PromptVersionSummary>` |
| 7.5 | 查询技能列表 | GET | `/nacos/v3/admin/ai/skills/list` | 可选（默认 1/100） | `Page<SkillSummary>` |
| 8.8 | 查询 AgentSpec 列表 | GET | `/nacos/v3/admin/ai/agentspecs/list` | 可选（默认 1/100） | `Page<AgentSpecSummary>` |
| 9.1 | 查询 Pipeline 执行记录列表 | GET | `/nacos/v3/admin/ai/pipelines` | 可选（默认 1/100） | `Page<PipelineExecution>` |
| 9.3 | 查询 Pipeline 执行记录列表 | GET | `/nacos/v3/admin/ai/pipelines/list` | 可选（默认 1/100） | `Page<PipelineExecution>` |
| 11.14 | 查询 Agent 版本列表 | GET | `/nacos/v3/admin/ai/agents/versions` | 可选（默认 1/100） | `Page<AgentVersionSummary>` |
| 11.17 | 查询 Agent 列表 | GET | `/nacos/v3/admin/ai/agents/list` | 可选（默认 1/100） | `Page<AgentSummary>` |

**游标分页（仅 1 个接口）**：10.2 `POST /nacos/v3/admin/ai/import/search`，请求 `cursor`（string，可选）、`limit`（integer，可选）；响应 `data` 为 `{sourceId, resourceType, nextCursor, hasMore, items[]}`。

- 注意：分页响应统一为 `totalCount/pageNumber/pagesAvailable/pageItems`（没有 `pageNo`/`pageSize`/`total`/`list` 别名）；游标响应使用 `nextCursor`/`hasMore`/`items`。
- 6.6、6.9 的 `pageNo`/`pageSize` 在文档中为必填；其余分页接口为可选。2.26 的 Swagger `dataType` 为 `Object`，文档与示例仍为上述 Page 结构。
- 非分页列表接口直接返回数组（如 1.1、1.18、2.5、2.7–2.10、2.21、2.29、3.15、11.16 等），无分页参数。

### 2.6 特殊传输（二进制 / ZIP / multipart / Derby）

**二进制下载（3 个，不包 JSON Result，成功响应为文件字节流）**：

| 章节 | 接口 | 方法 | 路径 | Content-Type 与内容 | 参数 |
| --- | --- | --- | --- | --- | --- |
| 3.10 | 导出配置 | GET | `/nacos/v3/admin/cs/config/export` | application/octet-stream（ZIP 文件，含配置内容与元数据） | namespaceId, groupName, dataId, ids, appName（均非必填） |
| 6.24 | 下载 Prompt 版本 | GET | `/nacos/v3/admin/ai/prompt/version/download` | application/octet-stream（Markdown 文件） | promptKey*；namespaceId、version 可选 |
| 7.12 | 下载技能版本 ZIP 包 | GET | `/nacos/v3/admin/ai/skills/version/download` | application/zip（文档）/ application/octet-stream（Swagger）；ZIP 文件 | skillName*；namespaceId、version 可选 |

**Derby 运维（2 个）**：

| 章节 | 接口 | 方法 | 路径 | 参数 | 说明 |
| --- | --- | --- | --- | --- | --- |
| 3.20 | 执行Derby数据库操作 | GET | `/nacos/v3/admin/cs/ops/derby` | sql*（仅 SELECT） | 需 nacos.config.derby.ops.enabled=true 且数据库为 Derby |
| 3.21 | 导入Derby数据库数据 | POST | `/nacos/v3/admin/cs/ops/derby/import` | file*（multipart） | 需 nacos.config.derby.ops.enabled=true 且数据库为 Derby |

ZIP 上传接口见 2.4 的 multipart 表（3.9 配置 ZIP、3.21 Derby 数据、7.6/7.20/7.21 Skill ZIP、8.14 AgentSpec ZIP）；Skill 批量上传与预检查接受含多个 Skill 子目录的 ZIP。

### 2.7 文档缺口与不一致（实现前需留意）

- 7.10「上下线与发布技能版本」是一张汇总表，包含 5 个已单独列出的接口（POST offline、POST online、POST publish、PUT scope、POST submit，对应 7.13–7.17）；不构成独立端点。
- 文档共 196 个 ### 接口小节，去除 7.10 汇总后为 195 个唯一端点；与 Swagger（3.3.0-RC）的 195 个 operation 完全一致（method+path 全匹配）。
- 文档缺少「返回数据」小节：6.10–6.15、6.17–6.22、7.7–7.9、7.18–7.19、8.16–8.17、10.1（共 20 个）；已用 Swagger 的 Result<T> 与示例补齐，均标「据 Swagger」。
- 文档缺少「鉴权状态」小节：1.5、7.10、7.11、7.12；Swagger 中除 3 个公开状态接口（1.19–1.21）外均带 accessToken 安全声明，推断 1.5/7.11/7.12 需管理员权限。
- 文档缺少「接口描述」小节：7.11、7.12。
- 1.2/1.3 返回示例为纯文本 success（非 JSON 信封），Swagger 标 Result<String> 且示例 data=null，存在不一致；1.10 示例为 JSON data=null。
- 1.11 返回数据表漏写 data 包装，示例为 data: array<{resource, info{currentId, workerId}}>；2.7–2.11 的返回表同样漏写 data 包装。
- 1.17 文档称 data 为 boolean（示例 false），Swagger schema 为 Result<Integer>（示例 1），存在不一致。
- 5.1 文档 data 为 [{version, createdAt, updatedAt, latest}]，Swagger 类型名为 List<AgentVersionDetail>，以文档示例为准。
- 2.26 Swagger dataType 为 Object，文档与示例为 Page 结构（totalCount/pageNumber/pagesAvailable/pageItems）。
- 3.23/3.24 文档返回表的参数类型为空字符串，实际 data 为 map<namespaceId, {...}>。
- 7.12 文档写 application/zip，Swagger 写 application/octet-stream（binary），两者均为二进制 ZIP 语义。
- 9.1/9.2 与 9.3/9.4 功能重复但路径不同（/pipelines vs /pipelines/list；/pipelines/{pipelineId} vs /pipelines/detail），起始版本标注交叉（3.2.1/3.2.0 vs 3.2.0/3.2.1），使用前需实测确认。
- 10.1 文档正文称固定 sourceId 为 mcp-official/mcp-registry-protocol/skills-sh/skills-well-known，Swagger 示例 sourceId 为 github，存在不一致。
- Swagger 的 195 个 operation 全部只声明 HTTP 200 响应；非 2xx 状态与业务错误码的映射来自 Nacos 源码规范 specs/zh-cn/http-api/response-error-spec.md，而非 Admin API 页面。
- Swagger 中所有非请求体参数均为 in=query（含 POST/PUT/DELETE），但文档对 4.8–4.19 与 11.18 显式标注 application/x-www-form-urlencoded，示例多用 -d 表单。

## 三、各模块接口清单

列说明：**章节** 对应官方文档编号；**路径** 为默认 contextPath `/nacos` 下的完整路径；**参数位置**：`query` / `form`（`@RequestParam`，query 或 form 均可）/ `JSON body` / `multipart` / `path`（仅 9.2）/ `—`（无参数，3.18）；**必填参数** 带 `*`；**data 形状要点** 描述成功时信封中 `data` 字段。

### 1. Nacos Core 运维 API（25 个端点）

> 公开接口：1.19、1.20、1.21；其余需管理员权限（1.5 文档缺鉴权状态小节，Swagger 带鉴权）。

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1.1 | 获取当前节点连接 | GET | `/nacos/v3/admin/core/loader/current` | 3.0.0 | query | — | map<connectionId, Connection>（每项含 abilityTable、metaInfo{clientIp, localPort, version, createTime, lastActiveTime, labels.source 等}） |
| 1.2 | 均衡指定数量的连接 | POST | `/nacos/v3/admin/core/loader/reloadCurrent` | 3.0.0 | form | count* | string/null（文档称成功返回 `success`；Swagger 示例 data=null，待实测） |
| 1.3 | 均衡指定的单个连接 | POST | `/nacos/v3/admin/core/loader/reloadClient` | 3.0.0 | form | connectionId* | string/null（同 1.2，待实测） |
| 1.4 | 获取集群连接概览信息 | GET | `/nacos/v3/admin/core/loader/cluster` | 3.0.0 | query | — | ServerLoaderMetrics {total, min, avg, max, memberCount, metricsCount, detail[]} |
| 1.5 | 获取本节点信息 | GET | `/nacos/v3/admin/core/cluster/node/self` | 3.0.0 | query | — | Member {ip, port, state, extendInfo, address, failAccessCnt, abilities, grpcReportEnabled} |
| 1.6 | 获取集群所有节点信息 | GET | `/nacos/v3/admin/core/cluster/node/list` | 3.0.0 | query | — | array<Member>（同 1.5 的节点对象列表） |
| 1.7 | 动态修改Server集群地址发现方式 | PUT | `/nacos/v3/admin/core/cluster/lookup` | 3.0.0 | form | type* | boolean（true=更新成功） |
| 1.8 | Raft 相关操作 | POST | `/nacos/v3/admin/core/ops/raft` | 3.0.0 | JSON body | command*, value*, body* | string |
| 1.9 | 动态修改Nacos Core相关日志级别 | PUT | `/nacos/v3/admin/core/ops/log` | 3.0.0 | JSON body | logName*, logLevel*, body* | null（固定为 null） |
| 1.10 | 自动均衡指定数量的连接 | POST | `/nacos/v3/admin/core/loader/smartReloadCluster` | 3.0.0 | form | — | null（成功 code=0；失败示例 code=30000） |
| 1.11 | 获取ID生成器信息 | GET | `/nacos/v3/admin/core/ops/ids` | 3.0.0 | query | — | array<IdGeneratorInfo {resource, info{currentId, workerId}}>（文档表漏写 data 包装，按示例） |
| 1.12 | 更新集群节点信息 | PUT | `/nacos/v3/admin/core/cluster/node/list` | 3.0.0 | JSON body | body* | boolean |
| 1.13 | 获取命名空间详情 | GET | `/nacos/v3/admin/core/namespace` | 3.0.0 | query | namespaceId* | Namespace {namespace, namespaceShowName, namespaceDesc, quota, configCount, type} |
| 1.14 | 更新命名空间 | PUT | `/nacos/v3/admin/core/namespace` | 3.0.0 | form | namespaceId*, namespaceName* | boolean（true=成功） |
| 1.15 | 创建新命名空间 | POST | `/nacos/v3/admin/core/namespace` | 3.0.0 | form | namespaceId*, namespaceName* | boolean（true=成功） |
| 1.16 | 删除命名空间 | DELETE | `/nacos/v3/admin/core/namespace` | 3.0.0 | query | namespaceId* | boolean（true=成功） |
| 1.17 | 检查命名空间是否存在 | GET | `/nacos/v3/admin/core/namespace/check` | 3.0.0 | query | namespaceId* | boolean（true=已存在，false=不存在；Swagger schema 标 Integer 与文档示例不一致） |
| 1.18 | 获取Nacos命名空间列表 | GET | `/nacos/v3/admin/core/namespace/list` | 3.0.0 | query | — | array<Namespace>（每项同 1.13） |
| 1.19 | 获取Nacos集群状态信息 | GET | `/nacos/v3/admin/core/state` | 3.0.0 | query | — | map<string,string>（version、startup_mode、auth_enabled 等集群状态键值） |
| 1.20 | 获取Nacos集群的存活状态 | GET | `/nacos/v3/admin/core/state/liveness` | 3.0.0 | query | — | string（"ok"） |
| 1.21 | 获取Nacos集群的可读状态 | GET | `/nacos/v3/admin/core/state/readiness` | 3.0.0 | query | — | string（"ok"） |
| 1.22 | 更新插件配置 | PUT | `/nacos/v3/admin/core/plugin/config` | 3.2.0 | form | pluginType*, pluginName*, config* | string（操作结果消息） |
| 1.23 | 获取插件详情 | GET | `/nacos/v3/admin/core/plugin/detail` | 3.2.0 | query | pluginType*, pluginName* | PluginDetailVO {pluginId, pluginType, pluginName, enabled, critical, typeCritical, executionMode, exclusive, configurable, config, configDefinitions[], configValueMetas} |
| 1.24 | 获取插件列表 | GET | `/nacos/v3/admin/core/plugin/list` | 3.2.0 | query | — | array<PluginInfoVO>（插件对象列表） |
| 1.25 | 启用或禁用插件 | PUT | `/nacos/v3/admin/core/plugin/status` | 3.2.0 | form | pluginType*, pluginName*, enabled* | string（操作结果消息） |

**备注**：
- 1.5：文档缺少「鉴权状态」小节
- 1.8：JSON body 字段：command*、value*、groupId；command 取值 doSnapshot/transferLeader/restRaftCluster/removePeer/removePeers/changePeers 等
- 1.9：JSON body 字段：logName*、logLevel*
- 1.12：JSON body 为 Member 数组（字段 ip、port、state、extendInfo、address、abilities、grpcReportEnabled、failAccessCnt）

### 2. Nacos Naming 运维 API（29 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 2.1 | 查看Naming模块的相关开关 | GET | `/nacos/v3/admin/ns/ops/switches` | 3.0.0 | query | — | SwitchDomain（Naming 开关字段集合） |
| 2.2 | 修改Naming模块的相关开关 | PUT | `/nacos/v3/admin/ns/ops/switches` | 3.0.0 | form | entry*, value* | string（"ok"） |
| 2.3 | 查询系统当前数据指标 | GET | `/nacos/v3/admin/ns/ops/metrics` | 3.0.0 | query | — | MetricsInfo {status, serviceCount, instanceCount, subscribeCount, clientCount, connectionBasedClientCount, ephemeralIpPortClientCount, persistentIpPortClientCount...} |
| 2.4 | 修改日志级别 | PUT | `/nacos/v3/admin/ns/ops/log` | 3.0.0 | form | logName*, logLevel* | string（"ok"） |
| 2.5 | 查询所有客户端列表 | GET | `/nacos/v3/admin/ns/client/list` | 3.0.0 | query | — | array<string>（clientId 列表） |
| 2.6 | 查询客户端详细信息 | GET | `/nacos/v3/admin/ns/client` | 3.0.0 | query | clientId* | ClientSummaryInfo {clientId, ephemeral, lastUpdatedTime, clientType, connectType, appName, version, clientIp...} |
| 2.7 | 查询客户端注册的服务列表 | GET | `/nacos/v3/admin/ns/client/publish/list` | 3.0.0 | query | clientId* | array<ClientServiceInfo {namespaceId, groupName, serviceName, publisherInfo{ip, port, clusterName}}>（文档表漏写 data 包装） |
| 2.8 | 查询客户端订阅的服务列表 | GET | `/nacos/v3/admin/ns/client/subscribe/list` | 3.0.0 | query | clientId* | array<ClientServiceInfo {namespaceId, groupName, serviceName, subscriberInfo{appName, agent, address}}>（文档表漏写 data 包装） |
| 2.9 | 查询注册指定服务的客户端列表 | GET | `/nacos/v3/admin/ns/client/service/publisher/list` | 3.0.0 | query | serviceName* | array<ClientPublisherInfo {clientId, ip, port, clusterName}>（文档表漏写 data 包装） |
| 2.10 | 查询订阅指定服务的客户端列表 | GET | `/nacos/v3/admin/ns/client/service/subscriber/list` | 3.0.0 | query | serviceName* | array<ClientSubscriberInfo {clientId, address, agent, appName}>（文档表漏写 data 包装） |
| 2.11 | 查询客户端的负责服务器 | GET | `/nacos/v3/admin/ns/client/distro` | 3.0.0 | query | ip*, port* | {responsibleServer}（文档表漏写 data 包装） |
| 2.12 | 更新集群信息 | PUT | `/nacos/v3/admin/ns/cluster` | 3.0.0 | form | serviceName*, clusterName*, checkPort*, useInstancePort4Check*, healthChecker* | string（"ok"） |
| 2.13 | 更新实例健康状态 | PUT | `/nacos/v3/admin/ns/health/instance` | 3.0.0 | form | serviceName*, ip*, port*, healthy* | string（"ok"） |
| 2.14 | 获取所有健康检查器 | GET | `/nacos/v3/admin/ns/health/checkers` | 3.0.0 | query | — | map<type, AbstractHealthChecker> |
| 2.15 | 注册实例 | POST | `/nacos/v3/admin/ns/instance` | 3.0.0 | form | serviceName*, ip*, port* | string（"ok"） |
| 2.16 | 注销实例 | DELETE | `/nacos/v3/admin/ns/instance` | 3.0.0 | query | serviceName*, ip*, port* | string（"ok"） |
| 2.17 | 更新实例 | PUT | `/nacos/v3/admin/ns/instance` | 3.0.0 | form | serviceName*, ip*, port* | string（"ok"） |
| 2.18 | 批量更新实例元数据 | PUT | `/nacos/v3/admin/ns/instance/metadata/batch` | 3.0.0 | form | serviceName*, metadata* | InstanceMetadataBatchResult {updated: array<string>} |
| 2.19 | 批量删除实例元数据 | DELETE | `/nacos/v3/admin/ns/instance/metadata/batch` | 3.0.0 | query | serviceName*, metadata* | InstanceMetadataBatchResult {updated: array<string>} |
| 2.20 | 部分更新实例 | PUT | `/nacos/v3/admin/ns/instance/partial` | 3.0.0 | form | serviceName*, ip*, port* | string（"ok"） |
| 2.21 | 查询服务实例列表 | GET | `/nacos/v3/admin/ns/instance/list` | 3.0.0 | query | serviceName* | array<Instance>（每项含 serviceName, clusterName, ip, port, weight, healthy, enabled, ephemeral, metadata） |
| 2.22 | 查询实例详情 | GET | `/nacos/v3/admin/ns/instance` | 3.0.0 | query | serviceName*, ip*, port* | Instance {serviceName, clusterName, ip, port, weight, healthy, enabled, ephemeral, metadata} |
| 2.23 | 创建服务 | POST | `/nacos/v3/admin/ns/service` | 3.0.0 | form | serviceName* | string（"ok"） |
| 2.24 | 删除服务 | DELETE | `/nacos/v3/admin/ns/service` | 3.0.0 | query | serviceName* | string（"ok"） |
| 2.25 | 查询服务详情 | GET | `/nacos/v3/admin/ns/service` | 3.0.0 | query | serviceName* | ServiceDetailInfo {namespaceId, groupName, serviceName, ephemeral, protectThreshold, selector, metadata, clusterMap} |
| 2.26 | 查询服务列表 | GET | `/nacos/v3/admin/ns/service/list` | 3.0.0 | query | — | Page<ServiceBasicInfo> {totalCount, pageNumber, pagesAvailable, pageItems[]}（Swagger 标 Object） |
| 2.27 | 更新服务 | PUT | `/nacos/v3/admin/ns/service` | 3.0.0 | form | serviceName* | string（"ok"） |
| 2.28 | 查询订阅者列表 | GET | `/nacos/v3/admin/ns/service/subscribers` | 3.0.0 | query | serviceName* | Page<SubscriberInfo> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 2.29 | 查询选择器类型 | GET | `/nacos/v3/admin/ns/service/selector/types` | 3.0.0 | query | — | array<string>（如 label、none） |

### 3. Nacos Config 运维 API（28 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 3.1 | 获取配置 | GET | `/nacos/v3/admin/cs/config` | 3.0.0 | query | groupName*, dataId* | ConfigDetailInfo {id, dataId, groupName, namespaceId, content, desc, md5, type, schema, appName, configTags...} |
| 3.2 | 发布配置 | POST | `/nacos/v3/admin/cs/config` | 3.0.0 | form | groupName*, dataId*, content* | boolean |
| 3.3 | 删除配置 | DELETE | `/nacos/v3/admin/cs/config` | 3.0.0 | query | groupName*, dataId* | boolean |
| 3.4 | 批量删除配置 | DELETE | `/nacos/v3/admin/cs/config/batch` | 3.0.0 | query | ids* | boolean |
| 3.5 | 查询配置的监听者 | GET | `/nacos/v3/admin/cs/config/listener` | 3.0.0 | query | dataId*, groupName* | ConfigListenerInfo {queryType, listenersStatus: map<string,string>} |
| 3.6 | 通过配置内容查询配置列表 | GET | `/nacos/v3/admin/cs/config/list` | 3.0.0 | query | configDetail* | Page<ConfigBasicInfo> {totalCount, pagesAvailable, pageNumber, pageItems[]} |
| 3.7 | 停止Beta配置 | DELETE | `/nacos/v3/admin/cs/config/beta` | 3.0.0 | query | dataId*, groupName* | boolean |
| 3.8 | 查询Beta配置 | GET | `/nacos/v3/admin/cs/config/beta` | 3.0.0 | query | dataId*, groupName* | ConfigGrayInfo {id, dataId, groupName, namespaceId, content, desc, md5, grayName, grayRule...} |
| 3.9 | 导入并发布配置 | POST | `/nacos/v3/admin/cs/config/import` | 3.0.0 | multipart | file* | {succCount, skipCount}（map<string, any>） |
| 3.10 | 导出配置 | GET | `/nacos/v3/admin/cs/config/export` | 3.0.0 | query | — | 二进制 ZIP（application/octet-stream），不包 Result |
| 3.11 | 克隆配置 | POST | `/nacos/v3/admin/cs/config/clone` | 3.0.0 | JSON body | namespaceId*, body* | {succCount, skipCount} |
| 3.12 | 查询配置历史列表 | GET | `/nacos/v3/admin/cs/history/list` | 3.0.0 | query | groupName*, dataId* | Page<ConfigHistoryBasicInfo> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 3.13 | 查询配置某一历史版本详情 | GET | `/nacos/v3/admin/cs/history` | 3.0.0 | query | groupName*, dataId*, nid* | ConfigHistoryDetailInfo {id, dataId, groupName, namespaceId, content, appName, opType...} |
| 3.14 | 查询配置上一版本信息 | GET | `/nacos/v3/admin/cs/history/previous` | 3.0.0 | query | groupName*, dataId*, id* | ConfigHistoryDetailInfo（同 3.13） |
| 3.15 | 查询指定命名空间下的配置列表 | GET | `/nacos/v3/admin/cs/history/configs` | 3.0.0 | query | namespaceId* | array<ConfigBasicInfo>（每项含 dataId、groupName 等） |
| 3.16 | 查询容量信息 | GET | `/nacos/v3/admin/cs/capacity` | 3.0.0 | query | — | Capacity {id, groupName, namespaceId, quota, usage, maxSize, maxAggrCount, maxAggrSize, gmtCreate, gmtModified} |
| 3.17 | 更新容量信息 | POST | `/nacos/v3/admin/cs/capacity` | 3.0.0 | form | — | boolean |
| 3.18 | 手动触发本地缓存更新 | POST | `/nacos/v3/admin/cs/ops/localCache` | 3.0.0 | — | — | string（操作结果消息） |
| 3.19 | 设置日志级别 | PUT | `/nacos/v3/admin/cs/ops/log` | 3.0.0 | form | logName*, logLevel* | string（操作结果消息） |
| 3.20 | 执行Derby数据库操作 | GET | `/nacos/v3/admin/cs/ops/derby` | 3.0.0 | query | sql* | array<map<string, any>>（每项一行，列值可为任意 JSON 值） |
| 3.21 | 导入Derby数据库数据 | POST | `/nacos/v3/admin/cs/ops/derby/import` | 3.0.0 | multipart | file* | string（操作结果消息） |
| 3.22 | 获取客户端订阅信息 | GET | `/nacos/v3/admin/cs/listener` | 3.0.0 | query | ip* | ConfigListenerInfo {queryType, listenersStatus: map<string,string>} |
| 3.23 | 获取集群客户端指标 | GET | `/nacos/v3/admin/cs/metrics/cluster` | 3.0.0 | query | ip*, dataId*, groupName* | map<namespaceId, {isFixedServer, snapshotDir, clientVersion, serverUrls, listenConfigSize, metricValues{cacheData, snapshotData}}> |
| 3.24 | 获取本地客户端指标 | GET | `/nacos/v3/admin/cs/metrics/ip` | 3.0.0 | query | ip*, dataId*, groupName* | map<namespaceId, {isFixedServer, snapshotDir, clientVersion, serverUrls, listenConfigSize, metricValues{cacheData, snapshotData}}> |
| 3.25 | 更新配置元数据 | PUT | `/nacos/v3/admin/cs/config/metadata` | 3.1.0 | form | dataId*, groupName* | boolean |
| 3.26 | 查询灰度配置 | GET | `/nacos/v3/admin/cs/config/gray` | 3.2.2 | query | groupName*, dataId*, grayName* | ConfigGrayInfo {id, schema, dataId, groupName, namespaceId, content, grayName, grayRule...} |
| 3.27 | 发布灰度配置 | POST | `/nacos/v3/admin/cs/config/gray` | 3.2.2 | form | groupName*, dataId*, content*, grayName*, grayVersion* | boolean |
| 3.28 | 删除灰度配置 | DELETE | `/nacos/v3/admin/cs/config/gray` | 3.2.2 | query | groupName*, dataId*, grayName* | boolean |

**备注**：
- 3.9：multipart 字段：file*、namespaceId、src_user、policy（默认 ABORT）
- 3.10：二进制响应，不包 Result 信封
- 3.11：JSON body 为配置数组 [{configId, targetGroupName, targetDataId}]；namespaceId 必填且在 query
- 3.20：需开启 nacos.config.derby.ops.enabled 且为 Derby；仅 SELECT
- 3.21：multipart 字段：file*；需开启 nacos.config.derby.ops.enabled 且为 Derby
- 3.23：data 按 namespaceId 为 key 映射
- 3.24：data 按 namespaceId 为 key 映射

### 4. MCP 管理（19 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 4.1 | 查询MCP服务的服务列表 | GET | `/nacos/v3/admin/ai/mcp/list` | 3.0.1 | query | — | Page<McpServerBasicInfo> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 4.2 | 查询MCP服务的详情 | GET | `/nacos/v3/admin/ai/mcp` | 3.0.1 | query | — | McpServerDetailInfo {id, name, namespaceId, protocol, frontProtocol, description, repository, versionDetail, enabled, capabilities...} |
| 4.3 | 更新MCP服务 | PUT | `/nacos/v3/admin/ai/mcp` | 3.0.1 | form | serverSpecification* | string（"ok"） |
| 4.4 | 创建MCP服务 | POST | `/nacos/v3/admin/ai/mcp` | 3.0.1 | form | serverSpecification* | string（"ok"） |
| 4.5 | 删除MCP服务 | DELETE | `/nacos/v3/admin/ai/mcp` | 3.0.1 | query | — | string（"ok"） |
| 4.6 | 查询 MCP 生命周期版本列表 | GET | `/nacos/v3/admin/ai/mcp/versions` | 3.3.0 | query | mcpName* | Page<McpServerVersionSummary> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 4.7 | 查询 MCP 生命周期版本详情 | GET | `/nacos/v3/admin/ai/mcp/version` | 3.3.0 | query | mcpName*, version* | McpServerVersionDetail |
| 4.8 | 创建 MCP 草稿 | POST | `/nacos/v3/admin/ai/mcp/draft` | 3.3.0 | form | mcpName*, version*, serverSpecification* | McpServerVersionDetail |
| 4.9 | 更新 MCP 草稿 | PUT | `/nacos/v3/admin/ai/mcp/draft` | 3.3.0 | form | mcpName*, version*, serverSpecification* | McpServerVersionDetail |
| 4.10 | 删除 MCP 草稿 | DELETE | `/nacos/v3/admin/ai/mcp/draft` | 3.3.0 | form | mcpName*, version* | null |
| 4.11 | 提交 MCP 版本 | POST | `/nacos/v3/admin/ai/mcp/submit` | 3.3.0 | form | mcpName*, version* | McpServerVersionSummary |
| 4.12 | 发布 MCP 版本 | POST | `/nacos/v3/admin/ai/mcp/publish` | 3.3.0 | form | mcpName*, version* | McpServerVersionSummary |
| 4.13 | 强制发布 MCP 版本 | POST | `/nacos/v3/admin/ai/mcp/force-publish` | 3.3.0 | form | mcpName*, version* | McpServerVersionSummary |
| 4.14 | 重新编辑 MCP 版本 | POST | `/nacos/v3/admin/ai/mcp/redraft` | 3.3.0 | form | mcpName*, version* | McpServerVersionSummary |
| 4.15 | 上线 MCP 版本 | POST | `/nacos/v3/admin/ai/mcp/online` | 3.3.0 | form | mcpName*, version* | McpServerVersionSummary |
| 4.16 | 下线 MCP 版本 | POST | `/nacos/v3/admin/ai/mcp/offline` | 3.3.0 | form | mcpName*, version* | McpServerVersionSummary |
| 4.17 | 更新 MCP 版本标签 | PUT | `/nacos/v3/admin/ai/mcp/labels` | 3.3.0 | form | mcpName* | map<string,string>（更新后的版本标签映射） |
| 4.18 | 更新 MCP 启用状态 | PUT | `/nacos/v3/admin/ai/mcp/status` | 3.3.0 | form | mcpName*, enabled* | string（"ok"） |
| 4.19 | 更新 MCP 可见范围 | PUT | `/nacos/v3/admin/ai/mcp/scope` | 3.3.0 | form | mcpName*, scope* | string（"ok"） |

**备注**：
- 4.3：serverSpecification 等复杂字段以 JSON 字符串放在 query/form 参数中
- 4.4：serverSpecification 等复杂字段以 JSON 字符串放在 query/form 参数中

### 5. A2A注册中心（6 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 5.1 | 查询指定AgentCard的版本列表 | GET | `/nacos/v3/admin/ai/a2a/version/list` | 3.1.0 | query | agentName* | array<{version, createdAt, updatedAt, latest}>（Swagger 类型名 List<AgentVersionDetail>，以文档示例为准） |
| 5.2 | 查询AgentCard的列表 | GET | `/nacos/v3/admin/ai/a2a/list` | 3.1.0 | query | search* | Page<AgentCardVersionInfo> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 5.3 | 查询AgentCard的详情 | GET | `/nacos/v3/admin/ai/a2a` | 3.1.0 | query | agentName* | AgentCardDetailInfo（AgentCard 全量字段：protocolVersion, name, description, version, capabilities, skills, url, signatures...） |
| 5.4 | 更新AgentCard | PUT | `/nacos/v3/admin/ai/a2a` | 3.1.0 | form | agentCard* | string（"ok"） |
| 5.5 | 创建AgentCard | POST | `/nacos/v3/admin/ai/a2a` | 3.1.0 | form | agentCard* | string（"ok"） |
| 5.6 | 删除AgentCard | DELETE | `/nacos/v3/admin/ai/a2a` | 3.1.0 | query | agentName* | string（"ok"） |

### 6. AI Prompt 管理（24 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 6.1 | 发布 Prompt | POST | `/nacos/v3/admin/ai/prompt` | 3.2.0 | form | promptKey*, version* | boolean（true=成功） |
| 6.2 | 删除 Prompt | DELETE | `/nacos/v3/admin/ai/prompt` | 3.2.0 | query | promptKey* | boolean（true=成功） |
| 6.3 | 查询 Prompt 详情 | GET | `/nacos/v3/admin/ai/prompt/detail` | 3.2.0 | query | promptKey* | PromptVersionInfo {version, template, commitMsg, variables[]...} |
| 6.4 | 绑定标签 | PUT | `/nacos/v3/admin/ai/prompt/label` | 3.2.0 | form | promptKey*, label*, version* | boolean（true=成功） |
| 6.5 | 解绑标签 | DELETE | `/nacos/v3/admin/ai/prompt/label` | 3.2.0 | query | promptKey*, label* | boolean（true=成功） |
| 6.6 | 查询 Prompt 列表 | GET | `/nacos/v3/admin/ai/prompt/list` | 3.2.0 | query | pageNo*, pageSize* | Page<PromptMetaSummary> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 6.7 | 查询 Prompt 元数据 | GET | `/nacos/v3/admin/ai/prompt/metadata` | 3.2.0 | query | promptKey* | PromptMetaInfo {promptKey, description, bizTags[], labels, versionDetails[]...} |
| 6.8 | 更新 Prompt 元数据 | PUT | `/nacos/v3/admin/ai/prompt/metadata` | 3.2.0 | form | promptKey* | boolean（true=成功） |
| 6.9 | 查询 Prompt 版本列表 | GET | `/nacos/v3/admin/ai/prompt/versions` | 3.2.0 | query | promptKey*, pageNo*, pageSize* | Page<PromptVersionSummary> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 6.10 | 更新 Prompt 业务标签 | PUT | `/nacos/v3/admin/ai/prompt/biz-tags` | 3.2.1 | form | promptKey* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.11 | 更新 Prompt 描述 | PUT | `/nacos/v3/admin/ai/prompt/description` | 3.2.1 | form | promptKey*, description* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.12 | 创建 Prompt 草稿 | POST | `/nacos/v3/admin/ai/prompt/draft` | 3.2.1 | form | promptKey* | string（版本号如 "1.0.1"，据 Swagger；文档缺返回数据节） |
| 6.13 | 更新 Prompt 草稿 | PUT | `/nacos/v3/admin/ai/prompt/draft` | 3.2.1 | form | promptKey*, template* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.14 | 删除 Prompt 草稿 | DELETE | `/nacos/v3/admin/ai/prompt/draft` | 3.2.1 | query | promptKey* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.15 | 强制发布 Prompt 版本 | POST | `/nacos/v3/admin/ai/prompt/force-publish` | 3.2.1 | form | promptKey*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.16 | 查询 Prompt 治理详情 | GET | `/nacos/v3/admin/ai/prompt/governance` | 3.2.1 | query | promptKey* | PromptMetaInfo {promptKey, labels, versionDetails[]...} |
| 6.17 | 更新 Prompt 标签 | PUT | `/nacos/v3/admin/ai/prompt/labels` | 3.2.1 | form | promptKey*, labels* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.18 | 下线 Prompt 版本 | POST | `/nacos/v3/admin/ai/prompt/offline` | 3.2.1 | form | promptKey*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.19 | 上线 Prompt 版本 | POST | `/nacos/v3/admin/ai/prompt/online` | 3.2.1 | form | promptKey*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.20 | 发布 Prompt 版本 | POST | `/nacos/v3/admin/ai/prompt/publish` | 3.2.1 | form | promptKey*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.21 | 重新编辑 Prompt 版本 | POST | `/nacos/v3/admin/ai/prompt/redraft` | 3.2.2 | form | promptKey*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.22 | 提交 Prompt 版本审核 | POST | `/nacos/v3/admin/ai/prompt/submit` | 3.2.1 | form | promptKey* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 6.23 | 查询 Prompt 版本详情 | GET | `/nacos/v3/admin/ai/prompt/version` | 3.2.1 | query | promptKey* | PromptVersionInfo {version, template, commitMsg, variables[]...} |
| 6.24 | 下载 Prompt 版本 | GET | `/nacos/v3/admin/ai/prompt/version/download` | 3.2.2 | query | promptKey* | 二进制 Markdown（application/octet-stream），不包 Result |

**备注**：
- 6.10：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.11：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.12：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.13：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.14：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.15：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.17：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.18：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.19：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.20：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.21：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.22：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 6.24：二进制响应，不包 Result 信封

### 7. AI Skills 管理（20 个端点）

> 7.10 是汇总表（对应 7.13–7.17 的 5 个端点），不计入端点数；本节实际 20 个唯一端点。

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 7.1 | 获取技能详情 | GET | `/nacos/v3/admin/ai/skills` | 3.2.0 | query | skillName* | SkillMeta {name, description, enable, labels, frontMatter, versions[]...} |
| 7.2 | 创建技能草稿版本 | POST | `/nacos/v3/admin/ai/skills/draft` | 3.2.0 | form | — | string（草稿版本号如 "1.1.0-SNAPSHOT"） |
| 7.3 | 更新技能草稿内容 | PUT | `/nacos/v3/admin/ai/skills/draft` | 3.2.0 | form | skillCard* | string（"ok"） |
| 7.4 | 删除技能 | DELETE | `/nacos/v3/admin/ai/skills` | 3.2.0 | query | skillName* | string（"ok"） |
| 7.5 | 查询技能列表 | GET | `/nacos/v3/admin/ai/skills/list` | 3.2.0 | query | — | Page<SkillSummary> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 7.6 | 从 ZIP 文件上传技能 | POST | `/nacos/v3/admin/ai/skills/upload` | 3.2.0 | multipart | file* | string（上传后的技能名称） |
| 7.7 | 删除技能草稿版本 | DELETE | `/nacos/v3/admin/ai/skills/draft` | 3.2.0 | query | skillName* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 7.8 | 更新技能业务标签 | PUT | `/nacos/v3/admin/ai/skills/biz-tags` | 3.2.0 | form | skillName*, bizTags* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 7.9 | 更新技能版本标签 | PUT | `/nacos/v3/admin/ai/skills/labels` | 3.2.0 | form | skillName*, labels* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 7.11 | 查询技能版本详情 | GET | `/nacos/v3/admin/ai/skills/version` | 3.2.0 | query | skillName* | Skill {name, description, namespaceId, skillMd, resource: map<string, SkillResource>} |
| 7.12 | 下载技能版本 ZIP 包 | GET | `/nacos/v3/admin/ai/skills/version/download` | 3.2.0 | query | skillName* | 二进制 ZIP（文档 application/zip；Swagger 标 application/octet-stream），不包 Result |
| 7.13 | 下线技能 | POST | `/nacos/v3/admin/ai/skills/offline` | 3.2.0 | form | skillName* | string（"ok"） |
| 7.14 | 上线技能 | POST | `/nacos/v3/admin/ai/skills/online` | 3.2.0 | form | skillName* | string（"ok"） |
| 7.15 | 发布技能版本 | POST | `/nacos/v3/admin/ai/skills/publish` | 3.2.0 | form | skillName*, version* | string（"ok"） |
| 7.16 | 更新技能可见范围 | PUT | `/nacos/v3/admin/ai/skills/scope` | 3.2.0 | form | skillName*, scope* | string（"ok"） |
| 7.17 | 提交技能版本审核 | POST | `/nacos/v3/admin/ai/skills/submit` | 3.2.0 | form | skillName* | string（pipelineId） |
| 7.18 | 强制发布 Skill 版本 | POST | `/nacos/v3/admin/ai/skills/force-publish` | 3.2.1 | form | skillName*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 7.19 | 重新编辑 Skill 版本 | POST | `/nacos/v3/admin/ai/skills/redraft` | 3.2.2 | form | skillName*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 7.20 | 批量上传 Skill | POST | `/nacos/v3/admin/ai/skills/upload/batch` | 3.2.2 | multipart | file* | BatchUploadResult {succeeded[], failed[], results[]} |
| 7.21 | 预检查 Skill 上传 | POST | `/nacos/v3/admin/ai/skills/upload/precheck` | 3.3.0 | multipart | file* | array<SkillUploadPrecheckResult>（namespaceId, entryPath, skillName, reason, owner, maxPublishedVersion, parsedVersion, targetVersion, exists, editingVersion, reviewingVersion, precheckCode） |

**备注**：
- 7.2：skillCard 与 basedOnVersion 至少提供一个（未设置 basedOnVersion 时 skillCard 必填）
- 7.6：multipart 字段：file*、namespaceId、overwrite、targetVersion、commitMsg、uploadAction、autoPublishIfNew
- 7.7：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 7.8：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 7.9：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 7.11：文档缺少「鉴权状态」小节
- 7.11：文档缺少「接口描述」小节
- 7.12：文档缺少「鉴权状态」小节
- 7.12：文档缺少「接口描述」小节
- 7.12：二进制响应，不包 Result 信封
- 7.18：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 7.19：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 7.20：multipart 字段：file*、namespaceId、overwrite
- 7.21：multipart 字段：file*、namespaceId（Query 与 multipart 均支持）

### 8. AgentSpec 管理（18 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 8.1 | 查询 AgentSpec | GET | `/nacos/v3/admin/ai/agentspecs` | 3.2.0 | query | agentSpecName* | AgentSpecMeta {namespaceId, name, description, updateTime, enable, bizTags, from, scope, labels, editingVersion, reviewingVersion, onlineCnt, downloadCount, versions[]} |
| 8.2 | 删除 AgentSpec | DELETE | `/nacos/v3/admin/ai/agentspecs` | 3.2.0 | query | agentSpecName* | string（"ok"） |
| 8.3 | 更新 AgentSpec 业务标签 | PUT | `/nacos/v3/admin/ai/agentspecs/biz-tags` | 3.2.0 | form | agentSpecName*, bizTags* | string（"ok"） |
| 8.4 | 创建 AgentSpec 草稿版本 | POST | `/nacos/v3/admin/ai/agentspecs/draft` | 3.2.0 | form | agentSpecName* | string（草稿版本号） |
| 8.5 | 更新 AgentSpec 草稿内容 | PUT | `/nacos/v3/admin/ai/agentspecs/draft` | 3.2.0 | form | agentSpecCard* | string（"ok"） |
| 8.6 | 删除 AgentSpec 草稿版本 | DELETE | `/nacos/v3/admin/ai/agentspecs/draft` | 3.2.0 | query | agentSpecName* | string（"ok"） |
| 8.7 | 更新 AgentSpec 版本标签 | PUT | `/nacos/v3/admin/ai/agentspecs/labels` | 3.2.0 | form | agentSpecName*, labels* | string（"ok"） |
| 8.8 | 查询 AgentSpec 列表 | GET | `/nacos/v3/admin/ai/agentspecs/list` | 3.2.0 | query | — | Page<AgentSpecSummary> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 8.9 | 下线 AgentSpec | POST | `/nacos/v3/admin/ai/agentspecs/offline` | 3.2.0 | form | agentSpecName* | string（"ok"） |
| 8.10 | 上线 AgentSpec | POST | `/nacos/v3/admin/ai/agentspecs/online` | 3.2.0 | form | agentSpecName* | string（"ok"） |
| 8.11 | 发布 AgentSpec 版本 | POST | `/nacos/v3/admin/ai/agentspecs/publish` | 3.2.0 | form | agentSpecName*, version* | string（"ok"） |
| 8.12 | 更新 AgentSpec 可见范围 | PUT | `/nacos/v3/admin/ai/agentspecs/scope` | 3.2.0 | form | agentSpecName*, scope* | string（"ok"） |
| 8.13 | 提交 AgentSpec 版本审核 | POST | `/nacos/v3/admin/ai/agentspecs/submit` | 3.2.0 | form | agentSpecName* | string（pipelineId） |
| 8.14 | 上传 AgentSpec | POST | `/nacos/v3/admin/ai/agentspecs/upload` | 3.2.0 | multipart | file* | string（上传后的 AgentSpec 名称） |
| 8.15 | 查询 AgentSpec 版本 | GET | `/nacos/v3/admin/ai/agentspecs/version` | 3.2.0 | query | agentSpecName* | AgentSpec {namespaceId, name, description, bizTags, content, resource: map<string, AgentSpecResource>} |
| 8.16 | 强制发布 AgentSpec 版本 | POST | `/nacos/v3/admin/ai/agentspecs/force-publish` | 3.2.1 | form | agentSpecName*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 8.17 | 重新编辑 AgentSpec 版本 | POST | `/nacos/v3/admin/ai/agentspecs/redraft` | 3.2.2 | form | agentSpecName*, version* | string（"ok"，据 Swagger；文档缺返回数据节） |
| 8.18 | 查询 AgentSpec 版本元数据 | GET | `/nacos/v3/admin/ai/agentspecs/version/meta` | 3.2.1 | query | agentSpecName* | AgentSpec {namespaceId, name, resource: map<string, AgentSpecResource>}（仅元数据，不加载资源文件） |

**备注**：
- 8.14：multipart 字段：file*、namespaceId、overwrite
- 8.16：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 8.17：文档缺少「返回数据」小节；data 形状据 Swagger 补齐

### 9. Pipeline 执行记录（4 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 9.1 | 查询 Pipeline 执行记录列表 | GET | `/nacos/v3/admin/ai/pipelines` | 3.2.1 | query | resourceType* | Page<PipelineExecution> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 9.2 | 查询 Pipeline 执行记录详情 | GET | `/nacos/v3/admin/ai/pipelines/{pipelineId}` | 3.2.0 | path | pipelineId* | PipelineExecution {executionId, resourceType, resourceName, namespaceId, version, status, pipeline[], createTime, updateTime} |
| 9.3 | 查询 Pipeline 执行记录列表 | GET | `/nacos/v3/admin/ai/pipelines/list` | 3.2.0 | query | resourceType* | Page<PipelineExecution> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 9.4 | 查询 Pipeline 执行记录详情 | GET | `/nacos/v3/admin/ai/pipelines/detail` | 3.2.1 | query | pipelineId* | PipelineExecution {executionId, resourceType, resourceName, namespaceId, version, status, pipeline[], createTime, updateTime} |

**备注**：
- 9.1：与 9.3 功能重复，路径不同
- 9.2：唯一 path 参数：{pipelineId}
- 9.2：与 9.4 功能重复，路径不同
- 9.3：与 9.1 功能重复，路径不同
- 9.4：与 9.2 功能重复，路径不同

### 10. AI 资源导入（4 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 10.1 | 查询 AI 资源导入源 | GET | `/nacos/v3/admin/ai/import/sources` | 3.2.2 | query | — | array<AiResourceImportSourceInfo {sourceId, resourceTypes[]}>（据 Swagger；文档缺返回数据节） |
| 10.2 | 搜索外部 AI 资源 | POST | `/nacos/v3/admin/ai/import/search` | 3.2.2 | form | resourceType*, sourceId* | AiResourceImportSearchResponse {sourceId, resourceType, nextCursor, hasMore, items[]} |
| 10.3 | 校验 AI 资源导入项 | POST | `/nacos/v3/admin/ai/import/validate` | 3.2.2 | form | resourceType*, sourceId*, selectedItems* | AiResourceImportValidateResponse {sourceId, resourceType, validationToken, items[]} |
| 10.4 | 执行 AI 资源导入 | POST | `/nacos/v3/admin/ai/import/execute` | 3.2.2 | form | resourceType*, sourceId*, selectedItems* | AiResourceImportExecuteResponse {success, totalCount, successCount, failedCount, skippedCount, results[]} |

**备注**：
- 10.1：文档缺少「返回数据」小节；data 形状据 Swagger 补齐
- 10.1：文档正文称固定 sourceId 为 mcp-official/mcp-registry-protocol/skills-sh/skills-well-known；Swagger 示例为 github，存在不一致

### 11. Agent 管理（18 个端点）

| 章节 | 名称 | 方法 | 路径 | 起始版本 | 参数位置 | 必填参数 | data 形状要点 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 11.1 | 获取 Agent 概览 | GET | `/nacos/v3/admin/ai/agents` | 3.3.0 | query | agentName* | AgentOverview {agent: AgentSummary, versionPage: Page<AgentVersionSummary>} |
| 11.2 | 更新 Agent 元数据 | PUT | `/nacos/v3/admin/ai/agents` | 3.3.0 | form | agentName*, status* | AgentSummary（含 namespaceId、status、owner、scope、provider、tags、extensions、versionInfo、metaVersion 等） |
| 11.3 | 删除 Agent | DELETE | `/nacos/v3/admin/ai/agents` | 3.3.0 | query | agentName* | null |
| 11.4 | 更新 Agent 标签 | PUT | `/nacos/v3/admin/ai/agents/labels` | 3.3.0 | form | agentName*, labels* | AgentSummary |
| 11.5 | 更新 Agent 草稿 | PUT | `/nacos/v3/admin/ai/agents/draft` | 3.3.0 | form | agentName*, version*, callInterfaces* | AgentVersionDetail（AgentVersionSummary 字段 + namespaceId、agentName、callInterfaces[]） |
| 11.6 | 创建 Agent 草稿 | POST | `/nacos/v3/admin/ai/agents/draft` | 3.3.0 | form | agentName*, version* | AgentVersionDetail |
| 11.7 | 删除 Agent 草稿 | DELETE | `/nacos/v3/admin/ai/agents/draft` | 3.3.0 | query | agentName*, version* | null |
| 11.8 | 提交 Agent 草稿 | POST | `/nacos/v3/admin/ai/agents/submit` | 3.3.0 | form | agentName*, version* | AgentVersionSummary {version, status, publishPipelineInfo, author, changeDescription, contentDigest, labels, protocols, createTime, updateTime} |
| 11.9 | 重新草稿化 Agent 版本 | POST | `/nacos/v3/admin/ai/agents/redraft` | 3.3.0 | form | agentName*, version* | AgentVersionSummary |
| 11.10 | 发布 Agent 版本 | POST | `/nacos/v3/admin/ai/agents/publish` | 3.3.0 | form | agentName*, version* | AgentVersionSummary |
| 11.11 | 上线 Agent 版本 | POST | `/nacos/v3/admin/ai/agents/online` | 3.3.0 | form | agentName*, version* | AgentVersionSummary |
| 11.12 | 下线 Agent 版本 | POST | `/nacos/v3/admin/ai/agents/offline` | 3.3.0 | form | agentName*, version* | AgentVersionSummary |
| 11.13 | 强制发布 Agent 版本 | POST | `/nacos/v3/admin/ai/agents/force-publish` | 3.3.0 | form | agentName*, version* | AgentVersionSummary |
| 11.14 | 查询 Agent 版本列表 | GET | `/nacos/v3/admin/ai/agents/versions` | 3.3.0 | query | agentName* | Page<AgentVersionSummary> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 11.15 | 获取 Agent 版本 | GET | `/nacos/v3/admin/ai/agents/version` | 3.3.0 | query | agentName*, version* | AgentVersionDetail |
| 11.16 | 获取 Agent 运行时端点 | GET | `/nacos/v3/admin/ai/agents/runtime-endpoints` | 3.3.0 | query | agentName*, protocol* | RuntimeEndpointSnapshot {namespaceId, agentName, version, callInterface: AgentCallInterface}（不分页） |
| 11.17 | 查询 Agent 列表 | GET | `/nacos/v3/admin/ai/agents/list` | 3.3.0 | query | — | Page<AgentSummary> {totalCount, pageNumber, pagesAvailable, pageItems[]} |
| 11.18 | 更新 Agent 可见范围 | PUT | `/nacos/v3/admin/ai/agents/scope` | 3.3.0 | form | agentName*, scope* | string（"ok"） |

**备注**：
- 11.6：callInterfaces 与 basedOnVersion 二选一；首次创建 Agent 时必须提供 callInterfaces

## 四、完整参数与响应字段

每个接口的全部参数（含类型、必填、默认值、说明、参数位置）与文档返回字段已写入 `docs/research/api-inventory.json` 的 `endpoints` 数组；`common` 节包含信封、错误码、分页、特殊传输与文档异常的结构化版本。

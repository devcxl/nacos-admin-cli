# 定 `api` 逃生舱的参数与输入输出契约

Type: grilling
Status: resolved
Blocked by: 02

## 问题

`api` 逃生舱覆盖所有未被资源命令包装的 `/v3/admin/*` 接口，需要定下：

- 调用形式（如 `nacos-admin api GET /v3/admin/...`）与 base path 处理
- query 参数、form 字段、JSON body 的传法；stdin 传 body
- multipart 文件上传（Skill ZIP 上传等）与二进制响应下载（Skill ZIP 下载、配置导出等）怎么表达（`--output` 写文件？）
- `--dry-run` 展示的内容与格式
- 响应是原样透传还是经过统一信封解包/TOON 渲染
- 错误处理与退出码是否与资源命令一致

产物：`api` 命令的完整契约，写入规格。

## Answer

- **调用形式**：`nacos-admin api [METHOD] <path>`；METHOD 省略默认 GET（大小写不敏感）。path 以 `/v3/admin/...` 书写，自动拼上 profile 的 server URL + contextPath；也接受带 `/nacos` 前缀的完整路径（自动剥离，避免重复拼接）。仅允许 `/v3/admin/*`，越界报用法错误。
- **参数**：`-p/--param k=v` 可重复，按方法自动路由（GET/DELETE 进 query，POST/PUT 进 form body）；`-q/--query k=v` 强制 query（如 3.11 clone 的 namespaceId 与 `--json` 同用）；`--json <json|@file|->` 作为 JSON body（`-` 读 stdin）；`-F/--file k=@path` 走 multipart（可重复，也支持 `k=value` 普通表单字段）；`-o/--output <file>` 写二进制响应。重复 key 保留顺序；参数值原样透传，不解析 JSON 字符串参数（如 `serverSpecification`、`selectedItems`）。
- **响应**：与资源命令一致——JSON 响应解包 `data` 后按当前 `--format`（默认 TOON）渲染；业务 `code≠0` 或 HTTP 非 2xx 走统一错误契约；非 JSON 文本原样输出；二进制响应必须 `-o <file>`（未指定报用法错误），成功后只输出文件路径。
- **`--dry-run`**：以当前 `--format` 输出结构化请求对象（`method`、`url`、`query`、`headers` 敏感头脱敏、`body`），不发请求。

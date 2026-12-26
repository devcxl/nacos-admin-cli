# 定输出与错误契约细节（TOON 渲染、分页、退出码）

Type: grilling
Status: resolved
Blocked by: 02

## 问题

默认输出 TOON、`--format json|yaml|table`、错误走 stderr 的大方向已定，需要定细节：

- TOON 渲染规则：对象/数组如何映射、嵌套较深或不规则数据是否降级、是否保留分页 meta、是否截断长字段
- 分页参数与分页结果的呈现：是否提供 `--all` 自动翻页、游标类接口如何处理
- 错误输出格式（单行结构化文本？字段有哪些）、退出码分类表（参数错误、鉴权失败、网络失败、业务错误等）
- 成功但无 data（`data: null`）时的输出
- `--format table` 的适用命令与列选择；人类可读模式是否需要
- `--quiet` / `--verbose` 等全局输出开关

产物：输出与错误契约，写入规格。

## Answer

- **成功输出**：解包信封后只把 `data` 写 stdout；`data` 为 null 时 stdout 不输出任何内容（退出码 0）；成功 `message` 不输出。警告、进度、调试写 stderr。
- **格式**：`--format toon|json|yaml|table`，默认 `toon`；`json` 紧凑单行，`yaml` 标准缩进。不自动截断长字段。
- **字段投影**：全局 `--select a,b.c`（逗号分隔点号路径，保留嵌套结构，只作用于 `data`）；与 `--format table` 不兼容，报用法错误。
- **分页**：默认单页，原样输出 Page 结构（`totalCount`/`pageNumber`/`pagesAvailable`/`pageItems`）；`--page` / `--page-size` 映射 `pageNo`/`pageSize`；`--all` 自动翻完所有页并输出合并后的 `pageItems` 数组（仅编号分页命令；与 `--page` 互斥）；游标分页（10.2）不适用 `--all`，原样输出。
- **错误**：stderr 单行 `error: <category>: <message>`，可跟 `(http=<status> nacos_code=<code>)`；有建议时另起一行 `hint: ...`。`category` 稳定取值：`usage`、`auth`、`network`、`business`、`internal`。
- **退出码**：0 成功；1 业务/服务端错误（`code≠0`、5xx、internal）；2 用法与参数错误；3 鉴权与权限失败（403/10001、登录失败）；4 网络与连接失败（超时、DNS、连接拒绝）。
- **table 与调试**：`--format table` 只用于资源命令，列由命令定义（如 `config list`：dataId/group/type/md5）；`api` 逃生舱不支持 table，报用法错误。提供 `--verbose`（请求摘要等调试写 stderr，脱敏）；不做 `--quiet`。

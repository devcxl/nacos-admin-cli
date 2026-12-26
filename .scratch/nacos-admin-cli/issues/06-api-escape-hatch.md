# 定 `api` 逃生舱的参数与输入输出契约

Type: grilling
Status: open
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

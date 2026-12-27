# 04: `api` 逃生舱 + 规格快照 + operation 元数据表 + 覆盖度检查

**What to build:** 用 `nacos-admin api [METHOD] <path>` 能调用任何 `/v3/admin/*` 接口（含 JSON body、multipart 上传、二进制下载、`--dry-run`），背后的契约来自仓库固化的 Swagger 快照与生成的 operation 元数据表，并有覆盖度检查保证 195 个端点都在表里；同时沉淀后续资源命令复用的参数/响应助手。

**Blocked by:** 03

**Status:** ready-for-agent

- [ ] `spec/api.json` 固化 Swagger 快照并记录来源 URL、版本、sha256；`make spec-update` 可刷新并 diff；生成器产出 operation 元数据表（path、method、参数与位置、必填、since、deprecated、JSON body/multipart/download 标记）
- [ ] 覆盖度检查确认元数据表覆盖 195 个端点且与文档接口清单一致，接入 CI
- [ ] `nacos-admin api [METHOD] <path>`：METHOD 省略默认 GET（大小写不敏感）；仅允许 `/v3/admin/*`，越界报用法错误；容忍带 `/nacos` 前缀的完整路径并自动剥离
- [ ] 参数：`-p/--param k=v` 可重复并按方法自动路由（GET/DELETE→query，POST/PUT→form body）；`-q/--query k=v` 强制 query；`--json <json|@file|->` 作为 JSON body；`-F/--file k=@path` 走 multipart（可重复，也支持 `k=value`）；重复 key 保留顺序；参数值原样透传不解析
- [ ] 响应：JSON 解包 `data` 后按 `--format` 渲染；业务 `code≠0` 或 HTTP 非 2xx 走统一错误契约；非 JSON 文本原样输出；二进制响应必须 `-o <file>`（未指定报用法错误），成功后只输出文件路径
- [ ] `--dry-run` 输出结构化请求对象（method/url/query/headers 脱敏/body）；`--format table` 在 `api` 上报用法错误
- [ ] 共享助手（供后续资源命令复用）：JSON 字符串参数 flag 接受内联 JSON 或 `@file`（`-` 读 stdin），校验合法后重新序列化为字符串；`--page`/`--page-size`/`--all` 分页助手（`--all` 翻完并输出合并后的 `pageItems` 数组，与 `--page` 互斥）；multipart 上传助手；下载写文件助手
- [ ] 上述行为有单元测试（路由/校验/投影/翻页）与 httptest 假服务测试（含 JSON body、multipart、二进制下载、错误映射）

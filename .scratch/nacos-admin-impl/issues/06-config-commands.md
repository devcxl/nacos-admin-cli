# 06: Config 资源命令：`config` 全部子命令

**What to build:** 用户可以用 `config` 资源命令完成配置中心的日常管理与灰度操作，覆盖配置读写、导入导出、克隆、监听者、历史版本、元数据与灰度配置。

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] `config get <dataId>`（3.1）、`list`（3.15）、`search`（3.6）、`publish`（3.2）、`delete`（3.3）、`batch-delete`（3.4）、`listeners`（3.5）
- [ ] `config import <zip>`（3.9，multipart，支持 `policy` 等字段）、`config export`（3.10，二进制写 `-o`，未指定报用法错误）、`config clone`（3.11，JSON body + namespaceId 走 query）
- [ ] `config metadata set`（3.25，JSON 字符串参数接受内联 JSON 或 `@file`）；`config history list`（3.12）、`history get`（3.13）、`history previous`（3.14）
- [ ] `config gray get`（3.26）、`gray publish`（3.27）、`gray delete`（3.28）
- [ ] 分页命令支持 `--page`/`--page-size`/`--all`（`--all` 输出合并后的 `pageItems` 数组，与 `--page` 互斥）
- [ ] 删除类命令（`delete`、`batch-delete`、`gray delete`）支持 `--dry-run`；`--help` 含对应接口/示例/access 标注
- [ ] `--format table` 对 `config list`、`config search`、`config history list` 有定义好的列（如 dataId/group/type/md5）
- [ ] httptest 假服务测试覆盖每个命令的请求构造（含 multipart、JSON body、二进制响应）与输出

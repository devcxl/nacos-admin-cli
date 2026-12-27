# 07: Naming 资源命令：`service`、`instance`、`client`

**What to build:** 用户可以用资源命令管理注册中心的服务、实例与客户端查询。

**Blocked by:** 04

**Status:** ready-for-agent

- [ ] `service list`（2.26）、`get <name>`（2.25）、`create`（2.23）、`update`（2.27）、`delete <name>`（2.24）、`subscribers <name>`（2.28）
- [ ] `instance list <service>`（2.21）、`get`（2.22）、`register`（2.15）、`deregister`（2.16）、`update`（2.17）、`partial-update`（2.20）、`update-metadata`（2.18）、`delete-metadata`（2.19）
- [ ] `client list`（2.5）、`get <clientId>`（2.6）
- [ ] 主标识用位置参数（如 `instance deregister <serviceName> <ip> <port>`）；`metadata` 等 JSON 字符串参数接受内联 JSON 或 `@file`
- [ ] 分页命令（`service list`、`service subscribers`）支持 `--page`/`--page-size`/`--all`
- [ ] 删除类命令（`service delete`、`instance deregister`、`instance delete-metadata`）支持 `--dry-run`；`--help` 含对应接口/示例/access 标注
- [ ] `--format table` 对 `service list`、`instance list`、`client list` 有定义好的列
- [ ] httptest 假服务测试覆盖每个命令的请求构造与输出

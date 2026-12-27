# 05: Core 资源命令：`namespace`、`plugin`、`node`

**What to build:** 用户可以用资源命令管理 Core 模块的核心对象：命名空间、插件、节点，不再手写 `api` 调用。

**Blocked by:** 02

**Status:** ready-for-agent

- [ ] `namespace list | get <id> | create | update | delete <id> | exists <id>` 分别对应接口 1.18、1.13、1.15、1.14、1.16、1.17
- [ ] `plugin list | get <type> <name> | enable <type> <name> | disable <type> <name> | config set` 对应接口 1.24、1.23、1.25、1.25、1.22
- [ ] `node list | self` 对应接口 1.6、1.5
- [ ] 主标识用位置参数，其余用 flag；`-n/--namespace` 全局覆盖生效
- [ ] 删除类命令（`namespace delete`）支持 `--dry-run` 预览请求且不发请求
- [ ] 每个命令的 `--help` 含对应接口、必填/默认/取值说明、示例与 `[read]`/`[write]`/`[delete]` 标注
- [ ] `--format table` 对 `namespace list`、`plugin list`、`node list` 有定义好的列并可读
- [ ] httptest 假服务测试覆盖每个命令的请求构造（方法/路径/参数位置/头）与输出

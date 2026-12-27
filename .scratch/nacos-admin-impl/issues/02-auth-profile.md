# 02: 认证与 profile：none + nacos 登录/token 缓存 + profile 子命令 + 配置优先级

**What to build:** 用户能用 profile 文件或环境变量/flag 配置 Nacos 连接与用户名/密码认证，`nacos-admin` 自动登录换取 accessToken、缓存并刷新，能管理多个 profile；错误与调试输出对凭证脱敏。

**Blocked by:** 01

**Status:** ready-for-agent

- [ ] profile 文件 `~/.nacos-admin/<name>.yaml` 按 YAML 解析（`server` 单 URL，缺 scheme 默认 http、缺 contextPath 默认 `/nacos`；`namespace` 缺省 public；`timeout` 可选；`auth` 字段）；当前 profile 由 `~/.nacos-admin/current` 决定，缺省 `default`
- [ ] `--profile` > `NACOS_ADMIN_PROFILE` > `current` 的切换优先级正确；`--config` / `NACOS_ADMIN_CONFIG` 直接指定单文件并忽略 profile 机制
- [ ] `profile list | show [name] | use <name>` 可用，`show` 对密码等凭证脱敏，`use` 改写 `current`
- [ ] 配置优先级 flags > `NACOS_ADMIN_*` 环境变量 > profile 文件 > 默认值；支持规格列出的全部环境变量
- [ ] `auth.type: none` 不发认证头；`auth.type: nacos` 调 `/v3/auth/user/login`（form `username`/`password`）取 `accessToken`/`tokenTtl`，后续请求带 `accessToken: <token>` 头；省略 `auth.type` 时按字段推断
- [ ] 登录失败（HTTP 403 纯文本）解析为 `auth` 类错误与退出码 3；403 + `code=10001` 的鉴权失败有 hint 提示检查 profile/auth 类型与权限
- [ ] token 磁盘缓存（`$XDG_CACHE_HOME/nacos-admin/` 或 `~/.cache/nacos-admin/`，文件 0600，按 profile+server+认证身份哈希命名，只存 token 与过期时间）；剩余 <60s 自动重登；403+10001 时强制重登并重试一次，仍失败报错不循环
- [ ] 凭证类 flag `--username`、`--password`（stderr 警告）、`--password-stdin`、`--token-stdin` 生效；错误、`--verbose`、`--dry-run` 输出中密码/token/secret 一律脱敏；profile 文件权限过宽时 stderr 警告
- [ ] 上述行为均有 httptest 假服务测试（含登录、缓存命中、过期刷新、403 重试、脱敏）

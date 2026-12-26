# 调研 Nacos 3.x 运维 API 四种认证方式的接入事实

Type: research
Status: open

## 问题

`nacos-admin` 需要支持四种认证：无认证、Nacos 用户名/密码、阿里云 MSE AK/SK、OIDC/OAuth2。查证每种方式对接 `/v3/admin/*` 的事实：

- 登录/换取凭证的端点、请求与响应字段；凭证放在哪个请求头、格式如何
- 凭证有效期、刷新/续期方式、鉴权失败的 HTTP 状态与业务 code
- 阿里云 MSE 认证的实际做法（官方 nacos-cli 的 `aliyun` 认证类型如何实现、AK/SK 怎么参与签名或换 token、需要哪些额外信息如 region/instance）
- OIDC/OAuth2 在 Nacos 3.x 运维 API 的用法（参考 <https://nacos.io/docs/latest/manual/admin/oidc-auth/>：token 从哪来、怎么传给 Admin API、CLI 能否走设备码/浏览器/直接粘贴 token）
- 无认证模式与鉴权开关（`nacos.core.auth.enabled` 等）的关系

产物：带来源链接与版本号的研究笔记，写到 `docs/research/auth-facts.md`（分支 `research/auth-facts`），区分已确认事实与未知；在票里留指针。

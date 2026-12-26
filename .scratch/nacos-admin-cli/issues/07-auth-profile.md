# 定认证与 profile 配置模型

Type: grilling
Status: open
Blocked by: 01

## 问题

基于认证事实（票 01），定下配置与认证模型：

- profile 文件位置、格式（TOML/YAML/JSON）、字段结构；多 profile 切换方式
- 配置来源优先级（flags > 环境变量 > profile 文件）与具体环境变量命名
- 四种认证各自的配置字段与登录流程（无认证、用户名/密码、阿里云 MSE、OIDC/OAuth2）
- accessToken 缓存位置、有效期处理、并发与刷新策略
- 凭证安全：文件权限、密码是否允许写在命令行（安全提示）、是否支持从 stdin/env 读取

产物：配置模型与认证流程，写入规格。

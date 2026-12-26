# 定仓库结构、测试与发布流程

Type: grilling
Status: open

## 问题

定下工程骨架与质量门禁：

- Go 模块路径、目录布局、包职责划分
- 测试策略：单元测试（TOON 渲染、参数拼装、错误映射）；集成测试是否用 Docker 起 Nacos 3.3（单机 + 鉴权开关两种模式）
- CI：GitHub Actions 的检查项（build/test/lint）
- 发布：goreleaser 配置范围（linux/darwin/windows × amd64/arm64）、版本号与 tag 规则、`go install` 可用性
- Makefile / 常用开发命令

产物：仓库结构、测试与发布方案，写入规格。

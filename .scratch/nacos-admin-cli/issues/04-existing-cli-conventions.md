# 调研用户已有 Go CLI 项目的工程约定

Type: research
Status: open

## 问题

查看用户现有项目（重点 `/home/devcxl/Projects/v2ex-cli`，可顺带看其他 Go CLI 项目）的约定，作为 `nacos-admin` 规格的对齐依据：

- cobra 命令组织、参数与全局 flag 风格、输出格式处理
- 配置文件/profile 位置与加载优先级、环境变量约定
- 目录布局、Makefile、测试组织、CI/发布（goreleaser 等）
- 有哪些可直接借鉴或应避免的做法

产物：研究笔记写到 `docs/research/cli-conventions.md`（分支 `research/cli-conventions`），带文件路径引用；在票里留指针。

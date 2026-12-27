package cli

func namespaceSpec() *CommandSpec {
	list := cmd("list", "获取命名空间列表", "1.18").
		table(col("namespace", "namespace"), col("namespaceShowName", "namespaceShowName"), col("namespaceDesc", "namespaceDesc"), col("quota", "quota"), col("configCount", "configCount"), col("type", "type")).
		examples("nacos-admin namespace list", "nacos-admin --format table namespace list")
	get := cmd("get", "获取命名空间详情", "1.13").use("get <id>").
		arg("id", "namespaceId", "命名空间 ID").
		examples("nacos-admin namespace get public")
	create := cmd("create", "创建命名空间", "1.15").
		flag(
			req(fStr("id", "namespaceId", "命名空间 ID")),
			req(fStr("name", "namespaceName", "命名空间显示名")),
			fStr("desc", "namespaceDesc", "命名空间描述"),
		).
		examples("nacos-admin namespace create --id dev --name dev --desc '开发环境'")
	update := cmd("update", "更新命名空间", "1.14").
		flag(
			req(fStr("id", "namespaceId", "命名空间 ID")),
			req(fStr("name", "namespaceName", "命名空间显示名")),
			fStr("desc", "namespaceDesc", "命名空间描述"),
		).
		examples("nacos-admin namespace update --id dev --name dev --desc '开发环境'")
	del := cmd("delete", "删除命名空间", "1.16").use("delete <id>").
		arg("id", "namespaceId", "命名空间 ID").
		examples("nacos-admin namespace delete dev --dry-run", "nacos-admin namespace delete dev")
	exists := cmd("exists", "检查命名空间是否存在", "1.17").use("exists <id>").
		arg("id", "namespaceId", "命名空间 ID").
		examples("nacos-admin namespace exists dev")
	return group("namespace", "命名空间管理", list, get, create, update, del, exists).resource("namespace")
}

func pluginSpec() *CommandSpec {
	list := cmd("list", "获取插件列表", "1.24").
		flag(fStr("plugin-type", "pluginType", "插件类型，不传则返回全部")).
		table(col("pluginId", "pluginId"), col("pluginType", "pluginType"), col("pluginName", "pluginName"), col("enabled", "enabled"), col("critical", "critical"), col("configurable", "configurable"), col("exclusive", "exclusive")).
		examples("nacos-admin plugin list", "nacos-admin plugin list --plugin-type auth")
	get := cmd("get", "获取插件详情", "1.23").use("get <type> <name>").
		arg("type", "pluginType", "插件类型，如 auth").
		arg("name", "pluginName", "插件名称").
		examples("nacos-admin plugin get auth nacos-default-auth-plugin")
	enable := cmd("enable", "启用插件", "1.25").use("enable <type> <name>").
		arg("type", "pluginType", "插件类型").
		arg("name", "pluginName", "插件名称").
		flag(fBool("local-only", "localOnly", "仅写入当前节点本地来源")).
		fixed("enabled", "true").
		examples("nacos-admin plugin enable auth nacos-default-auth-plugin")
	disable := cmd("disable", "禁用插件", "1.25").use("disable <type> <name>").
		arg("type", "pluginType", "插件类型").
		arg("name", "pluginName", "插件名称").
		flag(fBool("local-only", "localOnly", "仅写入当前节点本地来源")).
		fixed("enabled", "false").
		examples("nacos-admin plugin disable auth nacos-default-auth-plugin")
	configSet := cmd("set", "更新插件配置", "1.22").use("set <type> <name>").
		arg("type", "pluginType", "插件类型，如 auth").
		arg("name", "pluginName", "插件名称").
		flag(
			req(fJSON("plugin-config", "config", "插件完整配置（JSON 对象，支持内联 JSON、@file.json 或 - 读 stdin）")),
			fBool("local-only", "localOnly", "仅写入当前节点本地来源"),
		).
		examples("nacos-admin plugin config set auth nacos-default-auth-plugin --plugin-config '{\"token.secret.key\":\"...\"}'")
	return group("plugin", "插件管理", list, get, enable, disable,
		group("config", "插件配置", configSet),
	).resource("plugin")
}

func nodeSpec() *CommandSpec {
	list := cmd("list", "获取集群所有节点信息", "1.6").
		flag(fStr("address", "address", "按节点地址过滤"), fStr("state", "state", "按节点状态过滤：UP|DOWN|SUSPICIOUS")).
		table(col("ip", "ip"), col("port", "port"), col("state", "state"), col("address", "address"), col("failAccessCnt", "failAccessCnt")).
		examples("nacos-admin node list", "nacos-admin node list --state UP")
	self := cmd("self", "获取当前节点信息", "1.5").
		examples("nacos-admin node self")
	return group("node", "集群节点", list, self).resource("node")
}

func statusSpec() *CommandSpec {
	cs := cmd("status", "查看 Nacos 集群状态（默认 cluster；子命令 liveness / readiness）", "1.19")
	cs.long("公开端点，不需要认证。不带参数或传 cluster 时调用 GET /v3/admin/core/state；liveness 与 readiness 是独立子命令。")
	cs.optArg("cluster", "", "可选，只接受 cluster", "cluster")
	cs.mapTable()
	cs.examples("nacos-admin --server http://127.0.0.1:8848/nacos status", "nacos-admin status liveness", "nacos-admin --format json status readiness")
	liveness := cmd("liveness", "获取集群存活状态", "1.20").table(col("value", ".")).examples("nacos-admin status liveness")
	readiness := cmd("readiness", "获取集群可读状态", "1.21").table(col("value", ".")).examples("nacos-admin status readiness")
	cs.Children = []*CommandSpec{liveness, readiness}
	return cs
}

package cli

func serviceSpec() *CommandSpec {
	list := cmd("list", "查询服务列表（分页）", "2.26").paged(0, 0).
		flag(
			fStr("group-name-param", "groupNameParam", "按分组名过滤"),
			fStr("service-name-param", "serviceNameParam", "按服务名过滤"),
			fBool("ignore-empty-service", "ignoreEmptyService", "是否忽略空服务"),
			fBool("with-instances", "withInstances", "是否附带实例信息"),
		).
		table(col("name", "name"), col("groupName", "groupName"), col("clusterCount", "clusterCount"), col("ipCount", "ipCount"), col("healthyInstanceCount", "healthyInstanceCount"), col("triggerFlag", "triggerFlag")).
		examples("nacos-admin service list", "nacos-admin service list --page 1 --page-size 20")
	get := cmd("get", "查询服务详情", "2.25").use("get <name>").
		arg("name", "serviceName", "服务名").
		flag(fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP")).
		examples("nacos-admin service get my-service --group DEFAULT_GROUP")
	create := cmd("create", "创建服务", "2.23").use("create <name>").
		arg("name", "serviceName", "服务名").
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fJSON("metadata", "metadata", "服务元数据（JSON 对象字符串）"),
			fBool("ephemeral", "ephemeral", "是否临时实例"),
			fFloat("protect-threshold", "protectThreshold", "保护阈值"),
			fJSON("selector", "selector", "访问策略选择器（JSON 对象字符串）"),
		).
		examples("nacos-admin service create my-service --group DEFAULT_GROUP")
	update := cmd("update", "更新服务元数据", "2.27").use("update <name>").
		arg("name", "serviceName", "服务名").
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fJSON("metadata", "metadata", "服务元数据（JSON 对象字符串）"),
			fFloat("protect-threshold", "protectThreshold", "保护阈值"),
			fJSON("selector", "selector", "访问策略选择器（JSON 对象字符串）"),
		).
		examples("nacos-admin service update my-service --group DEFAULT_GROUP --metadata '{\"version\":\"1.0\"}'")
	del := cmd("delete", "删除服务", "2.24").use("delete <name>").
		arg("name", "serviceName", "服务名").
		flag(fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP")).
		examples("nacos-admin service delete my-service --group DEFAULT_GROUP --dry-run")
	subscribers := cmd("subscribers", "查询服务订阅者列表（分页）", "2.28").use("subscribers <name>").paged(0, 0).
		arg("name", "serviceName", "服务名").
		flag(fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"), fBoolDef("aggregation", "aggregation", "是否聚合", true)).
		examples("nacos-admin service subscribers my-service --group DEFAULT_GROUP")
	return group("service", "服务管理", list, get, create, update, del, subscribers).resource("service")
}

func instanceSpec() *CommandSpec {
	commonArgs := func(cs *CommandSpec) *CommandSpec {
		return cs.
			arg("serviceName", "serviceName", "服务名").
			arg("ip", "ip", "实例 IP").
			arg("port", "port", "实例端口")
	}
	list := cmd("list", "查询服务实例列表", "2.21").use("list <service>").
		arg("service", "serviceName", "服务名").
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fStr("cluster-name", "clusterName", "集群名"),
			fBool("healthy-only", "healthyOnly", "只返回健康实例"),
		).
		table(col("ip", "ip"), col("port", "port"), col("clusterName", "clusterName"), col("healthy", "healthy"), col("enabled", "enabled"), col("weight", "weight"), col("serviceName", "serviceName")).
		examples("nacos-admin instance list my-service --group DEFAULT_GROUP", "nacos-admin --format table instance list my-service")
	get := commonArgs(cmd("get", "查询实例详情", "2.22").use("get <serviceName> <ip> <port>")).
		flag(fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"), fStr("cluster-name", "clusterName", "集群名")).
		examples("nacos-admin instance get my-service 127.0.0.1 8080 --group DEFAULT_GROUP")
	register := commonArgs(cmd("register", "注册实例", "2.15").use("register <serviceName> <ip> <port>")).
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fStr("cluster-name", "clusterName", "集群名"),
			fBool("ephemeral", "ephemeral", "是否临时实例"),
			fFloat("weight", "weight", "权重"),
			fBool("healthy", "healthy", "是否健康"),
			fBool("enabled", "enabled", "是否启用"),
			fJSON("metadata", "metadata", "实例元数据（JSON 对象字符串）"),
		).
		examples("nacos-admin instance register my-service 127.0.0.1 8080 --group DEFAULT_GROUP --weight 1")
	deregister := commonArgs(cmd("deregister", "注销实例", "2.16").use("deregister <serviceName> <ip> <port>")).
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fStr("cluster-name", "clusterName", "集群名"),
			fBool("ephemeral", "ephemeral", "是否临时实例"),
		).
		examples("nacos-admin instance deregister my-service 127.0.0.1 8080 --group DEFAULT_GROUP --dry-run")
	update := commonArgs(cmd("update", "更新实例", "2.17").use("update <serviceName> <ip> <port>")).
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fStr("cluster-name", "clusterName", "集群名"),
			fFloat("weight", "weight", "权重"),
			fBool("healthy", "healthy", "是否健康"),
			fBool("enabled", "enabled", "是否启用"),
			fJSON("metadata", "metadata", "实例元数据（JSON 对象字符串）"),
			fBool("ephemeral", "ephemeral", "是否临时实例"),
		).
		examples("nacos-admin instance update my-service 127.0.0.1 8080 --group DEFAULT_GROUP --weight 2")
	partial := commonArgs(cmd("partial-update", "部分更新实例", "2.20").use("partial-update <serviceName> <ip> <port>")).
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fStr("cluster-name", "clusterName", "集群名"),
			fFloat("weight", "weight", "权重"),
			fBool("enabled", "enabled", "是否启用"),
			fJSON("metadata", "metadata", "实例元数据（JSON 对象字符串）"),
		).
		examples("nacos-admin instance partial-update my-service 127.0.0.1 8080 --weight 2")
	updateMeta := cmd("update-metadata", "批量更新实例元数据", "2.18").use("update-metadata <serviceName>").
		arg("serviceName", "serviceName", "服务名").
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fJSON("instances", "instances", "实例列表（JSON 数组字符串），为空表示所有实例"),
			req(fJSON("metadata", "metadata", "元数据（JSON 对象字符串）")),
			fStr("consistency-type", "consistencyType", "一致性类型"),
		).
		examples("nacos-admin instance update-metadata my-service --group DEFAULT_GROUP --metadata '{\"version\":\"2.0\"}'")
	deleteMeta := cmd("delete-metadata", "批量删除实例元数据", "2.19").use("delete-metadata <serviceName>").
		arg("serviceName", "serviceName", "服务名").
		flag(
			fStr("group", "groupName", "分组名，默认 DEFAULT_GROUP"),
			fJSON("instances", "instances", "实例列表（JSON 数组字符串），为空表示所有实例"),
			req(fJSON("metadata", "metadata", "元数据（JSON 对象字符串）")),
			fStr("consistency-type", "consistencyType", "一致性类型"),
		).
		examples("nacos-admin instance delete-metadata my-service --group DEFAULT_GROUP --metadata '{\"version\":\"2.0\"}' --dry-run")
	return group("instance", "服务实例管理", list, get, register, deregister, update, partial, updateMeta, deleteMeta).resource("instance")
}

func clientSpec() *CommandSpec {
	list := cmd("list", "查询所有客户端列表", "2.5").
		table(col("clientId", ".")).
		examples("nacos-admin client list", "nacos-admin --format table client list")
	get := cmd("get", "查询客户端详细信息", "2.6").use("get <clientId>").
		arg("clientId", "clientId", "客户端连接 ID").
		examples("nacos-admin client get 127.0.0.1:58856#true")
	return group("client", "客户端查询", list, get).resource("client")
}

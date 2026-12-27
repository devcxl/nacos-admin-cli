package cli

func mcpSpec() *CommandSpec {
	list := cmd("list", "查询 MCP 服务列表（分页）", "4.1").paged(0, 0).
		flag(fStr("mcp-name", "mcpName", "按 MCP 名称过滤"), fStr("search", "search", "搜索模式：blur 或 accurate")).
		table(col("name", "name"), col("protocol", "protocol"), col("enabled", "enabled"), col("description", "description")).
		examples("nacos-admin mcp list", "nacos-admin --format table mcp list")
	get := cmd("get", "查询 MCP 服务详情", "4.2").
		flag(fStr("mcp-name", "mcpName", "MCP 名称"), fStr("mcp-id", "mcpId", "MCP ID"), fStr("version", "version", "版本号")).
		examples("nacos-admin mcp get --mcp-name my-mcp", "nacos-admin mcp get --mcp-id my-mcp-id --version 1.0.0")
	create := cmd("create", "创建 MCP 服务", "4.4").
		flag(
			fStr("mcp-name", "mcpName", "MCP 名称"),
			fStr("mcp-id", "mcpId", "MCP ID"),
			req(fJSON("server-specification", "serverSpecification", "McpServerBasicInfo（JSON 对象字符串）")),
			fJSON("tool-specification", "toolSpecification", "McpToolSpecification（JSON 对象字符串）"),
			fJSON("resource-specification", "resourceSpecification", "McpResourceSpecification（JSON 对象字符串）"),
			fJSON("endpoint-specification", "endpointSpecification", "McpEndpointSpec（JSON 对象字符串）"),
		).
		examples("nacos-admin mcp create --mcp-name my-mcp --server-specification @server.json")
	update := cmd("update", "更新 MCP 服务", "4.3").
		flag(
			fStr("mcp-name", "mcpName", "MCP 名称"),
			fStr("mcp-id", "mcpId", "MCP ID"),
			req(fJSON("server-specification", "serverSpecification", "McpServerBasicInfo（JSON 对象字符串）")),
			fJSON("tool-specification", "toolSpecification", "McpToolSpecification（JSON 对象字符串）"),
			fJSON("resource-specification", "resourceSpecification", "McpResourceSpecification（JSON 对象字符串）"),
			fJSON("endpoint-specification", "endpointSpecification", "McpEndpointSpec（JSON 对象字符串）"),
			fBool("override-existing", "overrideExisting", "是否覆盖已存在版本"),
			fBool("latest", "latest", "是否设为最新版本"),
		).
		examples("nacos-admin mcp update --mcp-name my-mcp --server-specification @server.json")
	del := cmd("delete", "删除 MCP 服务", "4.5").
		flag(fStr("mcp-name", "mcpName", "MCP 名称"), fStr("mcp-id", "mcpId", "MCP ID"), fStr("version", "version", "版本号")).
		examples("nacos-admin mcp delete --mcp-name my-mcp --dry-run")
	versionList := cmd("list", "查询 MCP 生命周期版本列表（分页）", "4.6").paged(0, 0).
		flag(req(fStr("mcp-name", "mcpName", "MCP 名称")), fStr("status", "status", "按版本状态过滤")).
		examples("nacos-admin mcp version list --mcp-name my-mcp")
	versionGet := cmd("get", "查询 MCP 生命周期版本详情", "4.7").
		flag(req(fStr("mcp-name", "mcpName", "MCP 名称")), req(fStr("version", "version", "版本号"))).
		examples("nacos-admin mcp version get --mcp-name my-mcp --version 1.0.0")
	draftCreate := cmd("create", "创建 MCP 草稿", "4.8").
		flag(
			req(fStr("mcp-name", "mcpName", "MCP 名称")),
			req(fStr("version", "version", "版本号")),
			req(fJSON("server-specification", "serverSpecification", "McpServerBasicInfo（JSON 对象字符串）")),
			fJSON("tool-specification", "toolSpecification", "McpToolSpecification（JSON 对象字符串）"),
			fJSON("resource-specification", "resourceSpecification", "McpResourceSpecification（JSON 对象字符串）"),
			fJSON("endpoint-specification", "endpointSpecification", "McpEndpointSpec（JSON 对象字符串）"),
		).
		examples("nacos-admin mcp draft create --mcp-name my-mcp --version 1.1.0 --server-specification @server.json")
	draftUpdate := cmd("update", "更新 MCP 草稿", "4.9").
		flag(
			req(fStr("mcp-name", "mcpName", "MCP 名称")),
			req(fStr("version", "version", "版本号")),
			req(fJSON("server-specification", "serverSpecification", "McpServerBasicInfo（JSON 对象字符串）")),
			fJSON("tool-specification", "toolSpecification", "McpToolSpecification（JSON 对象字符串）"),
			fJSON("resource-specification", "resourceSpecification", "McpResourceSpecification（JSON 对象字符串）"),
			fJSON("endpoint-specification", "endpointSpecification", "McpEndpointSpec（JSON 对象字符串）"),
		).
		examples("nacos-admin mcp draft update --mcp-name my-mcp --version 1.1.0 --server-specification @server.json")
	draftDelete := cmd("delete", "删除 MCP 草稿", "4.10").
		flag(req(fStr("mcp-name", "mcpName", "MCP 名称")), req(fStr("version", "version", "版本号"))).
		examples("nacos-admin mcp draft delete --mcp-name my-mcp --version 1.1.0 --dry-run")
	lifecycle := func(name, short, chapter string) *CommandSpec {
		return cmd(name, short, chapter).
			flag(req(fStr("mcp-name", "mcpName", "MCP 名称")), req(fStr("version", "version", "版本号"))).
			examples("nacos-admin mcp " + name + " --mcp-name my-mcp --version 1.1.0")
	}
	labelsSet := cmd("set", "更新 MCP 版本标签", "4.17").
		flag(req(fStr("mcp-name", "mcpName", "MCP 名称")), req(fJSON("labels", "labels", "map<string,string> 标签（JSON 对象字符串）"))).
		examples("nacos-admin mcp labels set --mcp-name my-mcp --labels '{\"latest\":\"1.1.0\"}'")
	enable := cmd("enable", "启用 MCP 服务", "4.18").
		flag(req(fStr("mcp-name", "mcpName", "MCP 名称"))).fixed("enabled", "true").
		examples("nacos-admin mcp enable --mcp-name my-mcp")
	disable := cmd("disable", "禁用 MCP 服务", "4.18").
		flag(req(fStr("mcp-name", "mcpName", "MCP 名称"))).fixed("enabled", "false").
		examples("nacos-admin mcp disable --mcp-name my-mcp")
	scopeSet := cmd("set", "更新 MCP 可见范围", "4.19").
		flag(req(fStr("mcp-name", "mcpName", "MCP 名称")), req(fStr("scope", "scope", "可见范围：PUBLIC|PRIVATE"))).
		examples("nacos-admin mcp scope set --mcp-name my-mcp --scope PUBLIC")
	return group("mcp", "MCP 管理",
		list, get, create, update, del,
		group("version", "MCP 版本", versionList, versionGet),
		group("draft", "MCP 草稿", draftCreate, draftUpdate, draftDelete),
		lifecycle("submit", "提交 MCP 版本", "4.11"),
		lifecycle("publish", "发布 MCP 版本", "4.12"),
		lifecycle("force-publish", "强制发布 MCP 版本", "4.13"),
		lifecycle("redraft", "重新编辑 MCP 版本", "4.14"),
		lifecycle("online", "上线 MCP 版本", "4.15"),
		lifecycle("offline", "下线 MCP 版本", "4.16"),
		group("labels", "版本标签", labelsSet),
		enable, disable,
		group("scope", "可见范围", scopeSet),
	).resource("mcp")
}

func agentcardSpec() *CommandSpec {
	list := cmd("list", "查询 AgentCard 列表（分页）", "5.2").paged(0, 0).
		flag(fStr("agent-name", "agentName", "按 Agent 名称过滤"), req(fStr("search", "search", "搜索模式：blur（模糊）或 accurate（精确）"))).
		table(col("name", "name"), col("version", "version"), col("latestPublishedVersion", "latestPublishedVersion"), col("registrationType", "registrationType"), col("description", "description")).
		examples("nacos-admin agentcard list --search blur --agent-name my-agent")
	get := cmd("get", "查询 AgentCard 详情", "5.3").use("get <agentName>").
		arg("agentName", "agentName", "Agent 名称").
		flag(fStr("version", "version", "版本号"), fStr("registration-type", "registrationType", "注册类型")).
		examples("nacos-admin agentcard get my-agent")
	create := cmd("create", "创建 AgentCard", "5.5").
		flag(req(fJSON("agent-card", "agentCard", "AgentCard 完整对象（JSON 字符串）")), fStr("registration-type", "registrationType", "注册类型")).
		examples("nacos-admin agentcard create --agent-card @agent-card.json")
	update := cmd("update", "更新 AgentCard", "5.4").
		flag(
			req(fJSON("agent-card", "agentCard", "AgentCard 完整对象（JSON 字符串）")),
			fStr("registration-type", "registrationType", "注册类型"),
			fBool("set-as-latest", "setAsLatest", "是否设为最新版本"),
		).
		examples("nacos-admin agentcard update --agent-card @agent-card.json")
	del := cmd("delete", "删除 AgentCard", "5.6").use("delete <agentName>").
		arg("agentName", "agentName", "Agent 名称").
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin agentcard delete my-agent --dry-run")
	versionList := cmd("list", "查询指定 AgentCard 的版本列表", "5.1").use("list <agentName>").
		arg("agentName", "agentName", "Agent 名称").
		examples("nacos-admin agentcard version list my-agent")
	return group("agentcard", "A2A AgentCard 管理",
		list, get, create, update, del,
		group("version", "AgentCard 版本", versionList),
	).resource("agentcard")
}

func pipelineSpec() *CommandSpec {
	list := cmd("list", "查询 Pipeline 执行记录列表（分页）", "9.3").paged(0, 0).
		flag(
			req(fStr("resource-type", "resourceType", "资源类型，如 skill、mcp、prompt、agentspec、agent")),
			fStr("resource-name", "resourceName", "资源名称"),
			fStr("version", "version", "版本号"),
		).
		table(col("executionId", "executionId"), col("resourceType", "resourceType"), col("resourceName", "resourceName"), col("status", "status")).
		examples("nacos-admin pipeline list --resource-type skill", "nacos-admin pipeline list --resource-type skill --resource-name my-skill")
	get := cmd("get", "查询 Pipeline 执行记录详情", "9.4").use("get <pipelineId>").
		arg("pipelineId", "pipelineId", "Pipeline 执行 ID").
		examples("nacos-admin pipeline get <pipelineId>")
	return group("pipeline", "Pipeline 执行记录", list, get).resource("pipeline")
}

func importSpec() *CommandSpec {
	sources := cmd("sources", "查询 AI 资源导入源", "10.1").
		flag(fStr("resource-type", "resourceType", "资源类型")).
		examples("nacos-admin import sources", "nacos-admin import sources --resource-type skill")
	search := cmd("search", "搜索外部 AI 资源（游标分页，原样输出）", "10.2").
		flag(
			req(fStr("resource-type", "resourceType", "资源类型")),
			req(fStr("source-id", "sourceId", "导入源 ID")),
			fStr("query", "query", "搜索关键字"),
			fStr("cursor", "cursor", "游标"),
			fInt("limit", "limit", "每页数量"),
			fJSON("options", "options", "扩展选项（JSON 对象字符串）"),
		).
		examples("nacos-admin import search --resource-type skill --source-id xxx --query redis")
	validate := cmd("validate", "校验 AI 资源导入项", "10.3").
		flag(
			req(fStr("resource-type", "resourceType", "资源类型")),
			req(fStr("source-id", "sourceId", "导入源 ID")),
			req(fJSON("selected-items", "selectedItems", "待校验资源项（JSON 字符串）")),
			fBool("overwrite-existing", "overwriteExisting", "是否覆盖已存在资源"),
			fJSON("options", "options", "扩展选项（JSON 对象字符串）"),
		).
		examples("nacos-admin import validate --resource-type skill --source-id xxx --selected-items @items.json")
	execute := cmd("execute", "执行 AI 资源导入", "10.4").
		flag(
			req(fStr("resource-type", "resourceType", "资源类型")),
			req(fStr("source-id", "sourceId", "导入源 ID")),
			req(fJSON("selected-items", "selectedItems", "待导入资源项（JSON 字符串）")),
			fBool("overwrite-existing", "overwriteExisting", "是否覆盖已存在资源"),
			fBool("skip-invalid", "skipInvalid", "是否跳过无效项"),
			fStr("validation-token", "validationToken", "校验令牌"),
			fJSON("options", "options", "扩展选项（JSON 对象字符串）"),
		).
		examples("nacos-admin import execute --resource-type skill --source-id xxx --selected-items @items.json")
	return group("import", "AI 资源导入", sources, search, validate, execute).resource("import")
}

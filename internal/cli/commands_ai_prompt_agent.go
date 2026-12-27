package cli

func promptSpec() *CommandSpec {
	keyArg := func(cs *CommandSpec) *CommandSpec {
		return cs.arg("promptKey", "promptKey", "Prompt 标识")
	}
	list := cmd("list", "查询 Prompt 列表（分页）", "6.6").paged(1, 10).
		flag(fStr("prompt-key", "promptKey", "按 Prompt 标识过滤"), fStr("search", "search", "搜索模式：blur 或 accurate"), fStr("biz-tags", "bizTags", "按业务标签过滤")).
		table(col("promptKey", "promptKey"), col("description", "description")).
		examples("nacos-admin prompt list", "nacos-admin --format table prompt list --page 1 --page-size 20")
	get := keyArg(cmd("get", "查询 Prompt 详情", "6.3").use("get <promptKey>")).
		flag(fStr("version", "version", "版本号"), fStr("label", "label", "标签")).
		examples("nacos-admin prompt get my-prompt", "nacos-admin prompt get my-prompt --version 1.0.0")
	metaGet := keyArg(cmd("get", "查询 Prompt 元数据", "6.7").use("get <promptKey>")).
		examples("nacos-admin prompt metadata get my-prompt")
	metaSet := keyArg(cmd("set", "更新 Prompt 元数据", "6.8").use("set <promptKey>")).
		flag(fStr("description", "description", "描述"), fJSON("biz-tags", "bizTags", "业务标签列表（JSON 数组字符串）")).
		examples("nacos-admin prompt metadata set my-prompt --description '说明' --biz-tags '[\"ai\"]'")
	descSet := keyArg(cmd("set", "更新 Prompt 描述", "6.11").use("set <promptKey>")).
		flag(req(fStr("description", "description", "描述"))).
		examples("nacos-admin prompt description set my-prompt --description '说明'")
	bizTagsSet := keyArg(cmd("set", "更新 Prompt 业务标签", "6.10").use("set <promptKey>")).
		flag(fJSON("biz-tags", "bizTags", "业务标签列表（JSON 数组字符串）")).
		examples("nacos-admin prompt biz-tags set my-prompt --biz-tags '[\"ai\",\"ops\"]'")
	versionList := keyArg(cmd("list", "查询 Prompt 版本列表（分页）", "6.9").use("list <promptKey>")).paged(1, 10).
		table(col("version", "version"), col("commitMsg", "commitMsg")).
		examples("nacos-admin prompt version list my-prompt")
	versionGet := keyArg(cmd("get", "查询 Prompt 版本详情", "6.23").use("get <promptKey>")).
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin prompt version get my-prompt --version 1.0.0")
	versionDownload := keyArg(cmd("download", "下载 Prompt 版本（需 -o 指定文件）", "6.24").use("download <promptKey>")).binary().
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin prompt version download my-prompt --version 1.0.0 -o prompt.zip")
	draftCreate := keyArg(cmd("create", "创建 Prompt 草稿", "6.12").use("create <promptKey>")).
		flag(
			fStr("based-on-version", "basedOnVersion", "基于哪个版本创建草稿"),
			fStr("target-version", "targetVersion", "目标版本号"),
			fText("template", "template", "Prompt 模板内容（支持 @file 或 - 读 stdin）"),
			fJSON("variables", "variables", "模板变量定义（JSON 数组字符串）"),
			fStr("commit-msg", "commitMsg", "提交说明"),
			fStr("description", "description", "描述"),
			fJSON("biz-tags", "bizTags", "业务标签列表（JSON 数组字符串）"),
		).
		examples("nacos-admin prompt draft create my-prompt --based-on-version 1.0.0 --target-version 1.1.0 --template 'Hello {{name}}'")
	draftUpdate := keyArg(cmd("update", "更新 Prompt 草稿", "6.13").use("update <promptKey>")).
		flag(
			req(fText("template", "template", "Prompt 模板内容（支持 @file 或 - 读 stdin）")),
			fJSON("variables", "variables", "模板变量定义（JSON 数组字符串）"),
			fStr("commit-msg", "commitMsg", "提交说明"),
		).
		examples("nacos-admin prompt draft update my-prompt --template 'Hello {{name}}'")
	draftDelete := keyArg(cmd("delete", "删除 Prompt 草稿", "6.14").use("delete <promptKey>")).
		examples("nacos-admin prompt draft delete my-prompt --dry-run")
	submit := keyArg(cmd("submit", "提交 Prompt 版本审核", "6.22").use("submit <promptKey>")).
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin prompt submit my-prompt --version 1.1.0")
	publish := keyArg(cmd("publish", "发布 Prompt 版本", "6.20").use("publish <promptKey>")).
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin prompt publish my-prompt --version 1.1.0")
	forcePublish := keyArg(cmd("force-publish", "强制发布 Prompt 版本", "6.15").use("force-publish <promptKey>")).
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin prompt force-publish my-prompt --version 1.1.0")
	redraft := keyArg(cmd("redraft", "重新编辑 Prompt 版本", "6.21").use("redraft <promptKey>")).
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin prompt redraft my-prompt --version 1.1.0")
	online := keyArg(cmd("online", "上线 Prompt 版本", "6.19").use("online <promptKey>")).
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin prompt online my-prompt --version 1.1.0")
	offline := keyArg(cmd("offline", "下线 Prompt 版本", "6.18").use("offline <promptKey>")).
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin prompt offline my-prompt --version 1.1.0 --dry-run")
	labelBind := keyArg(cmd("bind", "绑定标签到指定版本", "6.4").use("bind <promptKey>")).
		flag(req(fStr("label", "label", "标签名")), req(fStr("version", "version", "版本号"))).
		examples("nacos-admin prompt label bind my-prompt --label production --version 1.1.0")
	labelUnbind := keyArg(cmd("unbind", "解绑标签", "6.5").use("unbind <promptKey>")).
		flag(req(fStr("label", "label", "标签名"))).
		examples("nacos-admin prompt label unbind my-prompt --label production --dry-run")
	labelsSet := keyArg(cmd("set", "更新 Prompt 标签", "6.17").use("set <promptKey>")).
		flag(req(fJSON("labels", "labels", "标签（JSON 对象字符串）"))).
		examples("nacos-admin prompt labels set my-prompt --labels '{\"production\":\"1.1.0\"}'")
	del := keyArg(cmd("delete", "删除 Prompt", "6.2").use("delete <promptKey>")).
		examples("nacos-admin prompt delete my-prompt --dry-run")
	return group("prompt", "AI Prompt 管理",
		list, get,
		group("metadata", "Prompt 元数据", metaGet, metaSet),
		group("description", "Prompt 描述", descSet),
		group("biz-tags", "Prompt 业务标签", bizTagsSet),
		group("version", "Prompt 版本", versionList, versionGet, versionDownload),
		group("draft", "Prompt 草稿", draftCreate, draftUpdate, draftDelete),
		submit, publish, forcePublish, redraft, online, offline,
		group("label", "标签绑定", labelBind, labelUnbind),
		group("labels", "Prompt 标签", labelsSet),
		del,
	).resource("prompt")
}

func agentSpec() *CommandSpec {
	nameArg := func(cs *CommandSpec) *CommandSpec {
		return cs.arg("agentName", "agentName", "Agent 名称")
	}
	list := cmd("list", "查询 Agent 列表（分页）", "11.17").paged(0, 0).
		flag(
			fStr("agent-name", "agentName", "按 Agent 名称过滤"),
			fStr("order-by", "orderBy", "排序字段"),
			fStr("biz-tag", "bizTag", "按业务标签过滤"),
			fStr("scope", "scope", "按可见范围过滤"),
			fStr("owner", "owner", "按所有者过滤"),
		).
		table(col("agentName", "agentName"), col("displayName", "displayName"), col("status", "status"), col("scope", "scope")).
		examples("nacos-admin agent list", "nacos-admin --format table agent list")
	get := nameArg(cmd("get", "获取 Agent 概览", "11.1").use("get <agentName>")).
		examples("nacos-admin agent get my-agent")
	del := nameArg(cmd("delete", "删除 Agent", "11.3").use("delete <agentName>")).
		examples("nacos-admin agent delete my-agent --dry-run")
	metaUpdate := nameArg(cmd("update", "更新 Agent 元数据", "11.2").use("update <agentName>")).
		flag(
			fStr("display-name", "displayName", "显示名"),
			fStr("description", "description", "描述"),
			fStr("icon-url", "iconUrl", "图标 URL"),
			fJSON("provider", "provider", "AgentProvider（JSON 对象字符串，字段 name/url）"),
			fJSON("tags", "tags", "标签数组（JSON 字符串）"),
			fJSON("extensions", "extensions", "扩展属性（JSON 对象字符串）"),
			req(fStr("status", "status", "状态")),
		).
		examples("nacos-admin agent metadata update my-agent --status PUBLISHED --display-name 'My Agent'")
	versionList := nameArg(cmd("list", "查询 Agent 版本列表（分页）", "11.14").use("list <agentName>")).paged(0, 0).
		flag(fStr("status", "status", "按版本状态过滤")).
		table(col("version", "version"), col("status", "status"), col("author", "author")).
		examples("nacos-admin agent version list my-agent")
	versionGet := nameArg(cmd("get", "获取 Agent 版本", "11.15").use("get <agentName>")).
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin agent version get my-agent --version 1.0.0")
	runtimeEndpoints := nameArg(cmd("runtime-endpoints", "获取 Agent 运行时端点", "11.16").use("runtime-endpoints <agentName>")).
		flag(req(fStr("protocol", "protocol", "协议，如 a2a、mcp")), fStr("version", "version", "版本号")).
		examples("nacos-admin agent runtime-endpoints my-agent --protocol a2a")
	draftCreate := nameArg(cmd("create", "创建 Agent 草稿", "11.6").use("create <agentName>")).
		flag(
			req(fStr("version", "version", "版本号")),
			fStr("display-name", "displayName", "显示名"),
			fStr("description", "description", "描述"),
			fStr("icon-url", "iconUrl", "图标 URL"),
			fJSON("provider", "provider", "AgentProvider（JSON 对象字符串）"),
			fJSON("tags", "tags", "标签数组（JSON 字符串）"),
			fJSON("extensions", "extensions", "扩展属性（JSON 对象字符串）"),
			fJSON("call-interfaces", "callInterfaces", "调用接口数组（JSON 字符串）"),
			fStr("author", "author", "作者"),
			fStr("change-description", "changeDescription", "变更说明"),
			fStr("based-on-version", "basedOnVersion", "基于哪个版本"),
		).
		examples("nacos-admin agent draft create my-agent --version 1.0.0 --display-name 'My Agent' --call-interfaces @interfaces.json")
	draftCreate.ExtraValidate = requireOneOf("call-interfaces", "based-on-version")
	draftUpdate := nameArg(cmd("update", "更新 Agent 草稿", "11.5").use("update <agentName>")).
		flag(
			req(fStr("version", "version", "版本号")),
			req(fJSON("call-interfaces", "callInterfaces", "调用接口数组（JSON 字符串）")),
			fStr("change-description", "changeDescription", "变更说明"),
		).
		examples("nacos-admin agent draft update my-agent --version 1.0.0 --call-interfaces @interfaces.json")
	draftDelete := nameArg(cmd("delete", "删除 Agent 草稿", "11.7").use("delete <agentName>")).
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin agent draft delete my-agent --version 1.0.0 --dry-run")
	lifecycle := func(name, short, chapter string) *CommandSpec {
		return nameArg(cmd(name, short, chapter).use(name + " <agentName>")).
			flag(req(fStr("version", "version", "版本号"))).
			examples("nacos-admin agent " + name + " my-agent --version 1.0.0")
	}
	labelsSet := nameArg(cmd("set", "更新 Agent 标签", "11.4").use("set <agentName>")).
		flag(req(fJSON("labels", "labels", "map<string,string> 标签到版本映射（JSON 对象字符串）"))).
		examples("nacos-admin agent labels set my-agent --labels '{\"production\":\"1.0.0\"}'")
	scopeSet := nameArg(cmd("set", "更新 Agent 可见范围", "11.18").use("set <agentName>")).
		flag(req(fStr("scope", "scope", "可见范围：PUBLIC|PRIVATE"))).
		examples("nacos-admin agent scope set my-agent --scope PUBLIC")
	return group("agent", "Agent 管理",
		list, get, del,
		group("metadata", "Agent 元数据", metaUpdate),
		group("version", "Agent 版本", versionList, versionGet),
		runtimeEndpoints,
		group("draft", "Agent 草稿", draftCreate, draftUpdate, draftDelete),
		lifecycle("submit", "提交 Agent 草稿", "11.8"),
		lifecycle("publish", "发布 Agent 版本", "11.10"),
		lifecycle("force-publish", "强制发布 Agent 版本", "11.13"),
		lifecycle("redraft", "重新草稿化 Agent 版本", "11.9"),
		lifecycle("online", "上线 Agent 版本", "11.11"),
		lifecycle("offline", "下线 Agent 版本", "11.12"),
		group("labels", "Agent 标签", labelsSet),
		group("scope", "可见范围", scopeSet),
	).resource("agent")
}

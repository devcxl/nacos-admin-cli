package cli

func skillSpec() *CommandSpec {
	list := cmd("list", "查询技能列表（分页）", "7.5").paged(0, 0).
		flag(
			fStr("skill-name", "skillName", "按技能名过滤"),
			fStr("search", "search", "搜索模式"),
			fStr("order-by", "orderBy", "排序字段"),
			fStr("owner", "owner", "按所有者过滤"),
			fStr("scope", "scope", "按可见范围过滤"),
			fStr("biz-tag", "bizTag", "按业务标签过滤"),
		).
		table(col("name", "name"), col("description", "description"), col("enable", "enable"), col("labels", "labels")).
		examples("nacos-admin skill list", "nacos-admin --format table skill list")
	get := cmd("get", "获取技能详情", "7.1").use("get <skillName>").
		arg("skillName", "skillName", "技能名称").
		examples("nacos-admin skill get my-skill")
	del := cmd("delete", "删除技能", "7.4").use("delete <skillName>").
		arg("skillName", "skillName", "技能名称").
		examples("nacos-admin skill delete my-skill --dry-run")
	upload := cmd("upload", "从 ZIP 文件上传技能", "7.6").use("upload <zip>").
		fileArg("zip", "file", "技能 ZIP 包").
		flag(
			fBool("overwrite", "overwrite", "是否覆盖已存在技能"),
			fStr("target-version", "targetVersion", "目标版本"),
			fStr("commit-msg", "commitMsg", "提交说明"),
			fStr("upload-action", "uploadAction", "上传动作"),
			fBool("auto-publish-if-new", "autoPublishIfNew", "新技能是否自动发布"),
		).
		examples("nacos-admin skill upload ./my-skill.zip --overwrite")
	uploadBatch := cmd("upload-batch", "批量上传技能 ZIP", "7.20").use("upload-batch <zip>").
		fileArg("zip", "file", "包含多个技能子目录的 ZIP 包").
		flag(fBool("overwrite", "overwrite", "是否覆盖已存在技能")).
		examples("nacos-admin skill upload-batch ./skills.zip")
	uploadPrecheck := cmd("upload-precheck", "预检查技能上传", "7.21").use("upload-precheck <zip>").
		fileArg("zip", "file", "技能 ZIP 包").
		examples("nacos-admin skill upload-precheck ./my-skill.zip")
	versionGet := cmd("get", "查询技能版本详情", "7.11").use("get <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin skill version get my-skill --version 1.0.0")
	versionDownload := cmd("download", "下载技能版本 ZIP（需 -o 指定文件）", "7.12").use("download <skillName>").binary().
		arg("skillName", "skillName", "技能名称").
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin skill version download my-skill --version 1.0.0 -o my-skill.zip")
	draftCreate := cmd("create", "创建技能草稿版本", "7.2").use("create <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(
			fStr("based-on-version", "basedOnVersion", "基于哪个版本创建草稿"),
			fStr("target-version", "targetVersion", "目标版本号"),
			fJSON("skill-card", "skillCard", "SkillCard（JSON 对象字符串）"),
			fStr("commit-msg", "commitMsg", "提交说明"),
		).
		examples("nacos-admin skill draft create my-skill --based-on-version 1.0.0 --target-version 1.1.0")
	draftCreate.ExtraValidate = requireOneOf("based-on-version", "skill-card")
	draftUpdate := cmd("update", "更新技能草稿内容（目标技能由 skillCard 中的名称确定）", "7.3").
		flag(
			req(fJSON("skill-card", "skillCard", "SkillCard（JSON 对象字符串）")),
			fStr("commit-msg", "commitMsg", "提交说明"),
		).
		examples("nacos-admin skill draft update --skill-card @skill-card.json")
	draftDelete := cmd("delete", "删除技能草稿版本", "7.7").use("delete <skillName>").
		arg("skillName", "skillName", "技能名称").
		examples("nacos-admin skill draft delete my-skill --dry-run")
	submit := cmd("submit", "提交技能版本审核", "7.17").use("submit <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin skill submit my-skill --version 1.1.0")
	publish := cmd("publish", "发布技能版本", "7.15").use("publish <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin skill publish my-skill --version 1.1.0")
	forcePublish := cmd("force-publish", "强制发布技能版本", "7.18").use("force-publish <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin skill force-publish my-skill --version 1.1.0")
	redraft := cmd("redraft", "重新编辑技能版本", "7.19").use("redraft <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin skill redraft my-skill --version 1.1.0")
	online := cmd("online", "上线技能版本", "7.14").use("online <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(fStr("scope", "scope", "可见范围"), fStr("version", "version", "版本号")).
		examples("nacos-admin skill online my-skill --version 1.1.0")
	offline := cmd("offline", "下线技能版本", "7.13").use("offline <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(fStr("scope", "scope", "可见范围"), fStr("version", "version", "版本号")).
		examples("nacos-admin skill offline my-skill --version 1.1.0 --dry-run")
	labelsSet := cmd("set", "更新技能版本标签", "7.9").use("set <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(req(fJSON("labels", "labels", "标签（JSON 对象字符串）"))).
		examples("nacos-admin skill labels set my-skill --labels '{\"latest\":\"1.1.0\"}'")
	bizTagsSet := cmd("set", "更新技能业务标签", "7.8").use("set <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(req(fJSON("biz-tags", "bizTags", "业务标签列表（JSON 数组字符串）"))).
		examples("nacos-admin skill biz-tags set my-skill --biz-tags '[\"ai\",\"ops\"]'")
	scopeSet := cmd("set", "更新技能可见范围", "7.16").use("set <skillName>").
		arg("skillName", "skillName", "技能名称").
		flag(req(fStr("scope", "scope", "可见范围"))).
		examples("nacos-admin skill scope set my-skill --scope PUBLIC")
	return group("skill", "AI Skills 管理",
		list, get, del, upload, uploadBatch, uploadPrecheck,
		group("version", "技能版本", versionGet, versionDownload),
		group("draft", "技能草稿", draftCreate, draftUpdate, draftDelete),
		submit, publish, forcePublish, redraft, online, offline,
		group("labels", "版本标签", labelsSet),
		group("biz-tags", "业务标签", bizTagsSet),
		group("scope", "可见范围", scopeSet),
	).resource("skill")
}

func agentspecSpec() *CommandSpec {
	list := cmd("list", "查询 AgentSpec 列表（分页）", "8.8").paged(0, 0).
		flag(
			fStr("agent-spec-name", "agentSpecName", "按名称过滤"),
			fStr("search", "search", "搜索模式"),
			fStr("order-by", "orderBy", "排序字段"),
			fStr("owner", "owner", "按所有者过滤"),
			fStr("scope", "scope", "按可见范围过滤"),
		).
		table(col("name", "name"), col("description", "description"), col("enable", "enable"), col("labels", "labels")).
		examples("nacos-admin agentspec list", "nacos-admin --format table agentspec list")
	get := cmd("get", "查询 AgentSpec", "8.1").use("get <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		examples("nacos-admin agentspec get my-spec")
	del := cmd("delete", "删除 AgentSpec", "8.2").use("delete <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		examples("nacos-admin agentspec delete my-spec --dry-run")
	upload := cmd("upload", "上传 AgentSpec ZIP", "8.14").use("upload <zip>").
		fileArg("zip", "file", "AgentSpec ZIP 包").
		flag(fBool("overwrite", "overwrite", "是否覆盖已存在 AgentSpec")).
		examples("nacos-admin agentspec upload ./my-spec.zip --overwrite")
	versionGet := cmd("get", "查询 AgentSpec 版本", "8.15").use("get <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin agentspec version get my-spec --version 1.0.0")
	versionMeta := cmd("meta", "查询 AgentSpec 版本元数据", "8.18").use("meta <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin agentspec version meta my-spec --version 1.0.0")
	draftCreate := cmd("create", "创建 AgentSpec 草稿版本", "8.4").use("create <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(fStr("based-on-version", "basedOnVersion", "基于哪个版本"), fStr("target-version", "targetVersion", "目标版本号")).
		examples("nacos-admin agentspec draft create my-spec --based-on-version 1.0.0 --target-version 1.1.0")
	draftUpdate := cmd("update", "更新 AgentSpec 草稿内容（目标 AgentSpec 由 agentSpecCard 中的名称确定）", "8.5").
		flag(req(fJSON("agent-spec-card", "agentSpecCard", "AgentSpec 卡片（JSON 对象字符串）"))).
		examples("nacos-admin agentspec draft update --agent-spec-card @spec-card.json")
	draftDelete := cmd("delete", "删除 AgentSpec 草稿版本", "8.6").use("delete <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		examples("nacos-admin agentspec draft delete my-spec --dry-run")
	submit := cmd("submit", "提交 AgentSpec 版本审核", "8.13").use("submit <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(fStr("version", "version", "版本号")).
		examples("nacos-admin agentspec submit my-spec --version 1.1.0")
	publish := cmd("publish", "发布 AgentSpec 版本", "8.11").use("publish <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin agentspec publish my-spec --version 1.1.0")
	forcePublish := cmd("force-publish", "强制发布 AgentSpec 版本", "8.16").use("force-publish <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin agentspec force-publish my-spec --version 1.1.0")
	redraft := cmd("redraft", "重新编辑 AgentSpec 版本", "8.17").use("redraft <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(req(fStr("version", "version", "版本号"))).
		examples("nacos-admin agentspec redraft my-spec --version 1.1.0")
	online := cmd("online", "上线 AgentSpec 版本", "8.10").use("online <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(fStr("scope", "scope", "可见范围"), fStr("version", "version", "版本号")).
		examples("nacos-admin agentspec online my-spec --version 1.1.0")
	offline := cmd("offline", "下线 AgentSpec 版本", "8.9").use("offline <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(fStr("scope", "scope", "可见范围"), fStr("version", "version", "版本号")).
		examples("nacos-admin agentspec offline my-spec --version 1.1.0 --dry-run")
	labelsSet := cmd("set", "更新 AgentSpec 版本标签", "8.7").use("set <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(req(fJSON("labels", "labels", "版本标签（JSON 对象字符串）"))).
		examples("nacos-admin agentspec labels set my-spec --labels '{\"latest\":\"1.1.0\"}'")
	bizTagsSet := cmd("set", "更新 AgentSpec 业务标签", "8.3").use("set <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(req(fJSON("biz-tags", "bizTags", "业务标签列表（JSON 数组字符串）"))).
		examples("nacos-admin agentspec biz-tags set my-spec --biz-tags '[\"ai\",\"agent\"]'")
	scopeSet := cmd("set", "更新 AgentSpec 可见范围", "8.12").use("set <name>").
		arg("name", "agentSpecName", "AgentSpec 名称").
		flag(req(fStr("scope", "scope", "可见范围"))).
		examples("nacos-admin agentspec scope set my-spec --scope PUBLIC")
	return group("agentspec", "AgentSpec 管理",
		list, get, del, upload,
		group("version", "AgentSpec 版本", versionGet, versionMeta),
		group("draft", "AgentSpec 草稿", draftCreate, draftUpdate, draftDelete),
		submit, publish, forcePublish, redraft, online, offline,
		group("labels", "版本标签", labelsSet),
		group("biz-tags", "业务标签", bizTagsSet),
		group("scope", "可见范围", scopeSet),
	).resource("agentspec")
}

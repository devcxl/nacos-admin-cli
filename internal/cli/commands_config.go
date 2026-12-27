package cli

func configSpec() *CommandSpec {
	get := cmd("get", "获取配置内容", "3.1").use("get <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）")).
		examples("nacos-admin config get my-data", "nacos-admin --format json config get my-data --group DEFAULT_GROUP")
	list := cmd("list", "查询指定命名空间下的配置列表", "3.15").
		table(col("dataId", "dataId"), col("groupName", "groupName"), col("type", "type"), col("md5", "md5"), col("appName", "appName")).
		examples("nacos-admin config list", "nacos-admin -n dev config list")
	search := cmd("search", "通过配置内容搜索配置（分页）", "3.6").paged(1, 100).
		flag(
			req(fStr("config-detail", "configDetail", "配置内容关键字")),
			fStr("data-id", "dataId", "按 dataId 过滤"),
			fGroup("groupName", "按分组过滤"),
			fStr("app-name", "appName", "按应用名过滤"),
			fStr("config-tags", "configTags", "按配置标签过滤"),
			fStr("type", "type", "按配置类型过滤"),
			def(fStr("search", "search", "搜索模式：blur 或 accurate"), "blur"),
		).
		table(col("dataId", "dataId"), col("groupName", "groupName"), col("type", "type"), col("md5", "md5"), col("appName", "appName")).
		examples("nacos-admin config search --config-detail 'server.port'", "nacos-admin config search --config-detail 'server.port' --all")
	publish := cmd("publish", "发布配置", "3.2").use("publish <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(
			fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"),
			req(fText("content", "content", "配置内容（支持 @file 或 - 读 stdin）")),
			fStr("type", "type", "配置类型，如 yaml、properties、text"),
			fStr("app-name", "appName", "应用名"),
			fStr("config-tags", "configTags", "配置标签，逗号分隔"),
			fStr("desc", "desc", "配置描述"),
			fStr("use", "use", "配置用途"),
			fStr("effect", "effect", "生效方式"),
			fStr("schema", "schema", "配置 schema"),
			fStr("encrypted-data-key", "encryptedDataKey", "加密数据密钥"),
			fStr("src-user", "srcUser", "来源用户"),
			fStr("tag", "tag", "Beta 标签"),
		).
		examples("nacos-admin config publish my-data --content 'server.port=8080' --type properties", "nacos-admin config publish my-data --content @app.yaml --type yaml")
	del := cmd("delete", "删除配置", "3.3").use("delete <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"), fStr("tag", "tag", "Beta 标签")).
		examples("nacos-admin config delete my-data --dry-run", "nacos-admin config delete my-data --group DEFAULT_GROUP")
	batchDelete := cmd("batch-delete", "批量删除配置", "3.4").
		flag(req(fSlice("ids", "ids", "配置 ID 列表，逗号分隔或重复传入"))).
		examples("nacos-admin config batch-delete --ids 1,2,3 --dry-run")
	listeners := cmd("listeners", "查询配置的监听者", "3.5").use("listeners <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"), fBoolDef("aggregation", "aggregation", "是否聚合返回", true)).
		examples("nacos-admin config listeners my-data --group DEFAULT_GROUP")
	imp := cmd("import", "从 ZIP 包导入并发布配置", "3.9").use("import <zip>").
		fileArg("zip", "file", "导出的配置 ZIP 文件").
		flag(def(fStr("policy", "policy", "冲突策略：ABORT|SKIP|OVERWRITE"), "ABORT"), fStr("src-user", "src_user", "来源用户")).
		examples("nacos-admin config import ./configs.zip --policy ABORT")
	export := cmd("export", "导出配置为 ZIP（需 -o 指定文件）", "3.10").binary().
		flag(
			fSlice("ids", "ids", "配置 ID 列表，逗号分隔或重复传入"),
			fStr("data-id", "dataId", "按 dataId 过滤"),
			fGroup("groupName", "按分组过滤"),
			fStr("app-name", "appName", "按应用名过滤"),
		).
		examples("nacos-admin config export -o configs.zip", "nacos-admin config export --ids 1,2 -o configs.zip")
	clone := cmd("clone", "把配置克隆到目标命名空间", "3.11").
		flag(
			fBody("要克隆的配置标识 JSON 数组，支持内联 JSON、@file.json 或 - 读 stdin"),
			fStr("source-namespace", "sourceNamespaceId", "源命名空间 ID"),
			def(fStr("policy", "policy", "冲突策略：ABORT|SKIP|OVERWRITE"), "ABORT"),
			fStr("src-user", "src_user", "来源用户"),
		).
		examples("nacos-admin -n target config clone --source-namespace public --body '[{\"configId\":1,\"targetGroupName\":\"DEFAULT_GROUP\",\"targetDataId\":\"my-data\"}]'")
	metadataSet := cmd("set", "更新配置元数据", "3.25").use("set <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"), fStr("desc", "desc", "配置描述"), fStr("config-tags", "configTags", "配置标签，逗号分隔")).
		examples("nacos-admin config metadata set my-data --group DEFAULT_GROUP --desc '说明' --config-tags tag1,tag2")
	historyList := cmd("list", "查询配置历史列表（分页）", "3.12").use("list <dataId>").paged(1, 100).
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）")).
		table(col("id", "id"), col("dataId", "dataId"), col("groupName", "groupName"), col("opType", "opType"), col("srcUser", "srcUser"), col("modifyTime", "modifyTime")).
		examples("nacos-admin config history list my-data --group DEFAULT_GROUP")
	historyGet := cmd("get", "查询配置某一历史版本详情", "3.13").use("get <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"), req(fInt("nid", "nid", "历史记录 ID（nid）"))).
		examples("nacos-admin config history get my-data --group DEFAULT_GROUP --nid 123")
	historyPrev := cmd("previous", "查询配置上一版本信息", "3.14").use("previous <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"), req(fInt("id", "id", "当前配置 ID"))).
		examples("nacos-admin config history previous my-data --group DEFAULT_GROUP --id 123")
	grayGet := cmd("get", "查询灰度配置", "3.26").use("get <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"), req(fStr("gray-name", "grayName", "灰度名称"))).
		examples("nacos-admin config gray get my-data --group DEFAULT_GROUP --gray-name beta")
	grayPublish := cmd("publish", "发布灰度配置", "3.27").use("publish <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(
			fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"),
			req(fText("content", "content", "灰度配置内容（支持 @file 或 - 读 stdin）")),
			req(fStr("gray-name", "grayName", "灰度名称")),
			req(fStr("gray-version", "grayVersion", "灰度版本")),
			fStr("gray-type", "grayType", "灰度类型"),
			fStr("gray-match-rule-exp", "grayMatchRuleExp", "灰度匹配规则表达式"),
			fStr("gray-rule-exp", "grayRuleExp", "灰度规则表达式（grayRuleExp 或 grayMatchRuleExp 至少传一个）"),
			fInt("gray-priority", "grayPriority", "灰度优先级"),
			fStr("app-name", "appName", "应用名"),
			fStr("config-tags", "configTags", "配置标签"),
			fStr("desc", "desc", "配置描述"),
			fStr("use", "use", "用途"),
			fStr("effect", "effect", "生效方式"),
			fStr("schema", "schema", "配置 schema"),
			fStr("type", "type", "配置类型"),
			fStr("src-user", "srcUser", "来源用户"),
			fStr("encrypted-data-key", "encryptedDataKey", "加密数据密钥"),
		).
		examples("nacos-admin config gray publish my-data --group DEFAULT_GROUP --content 'server.port=9090' --gray-name beta --gray-version v1 --gray-rule-exp 'beta'")
	grayPublish.ExtraValidate = requireOneOf("gray-rule-exp", "gray-match-rule-exp")
	grayDelete := cmd("delete", "删除灰度配置", "3.28").use("delete <dataId>").
		arg("dataId", "dataId", "配置 ID").
		flag(fGroupDef("groupName", "DEFAULT_GROUP", "配置分组（默认 DEFAULT_GROUP）"), req(fStr("gray-name", "grayName", "灰度名称"))).
		examples("nacos-admin config gray delete my-data --group DEFAULT_GROUP --gray-name beta --dry-run")
	return group("config", "配置中心管理",
		get, list, search, publish, del, batchDelete, listeners, imp, export, clone,
		group("metadata", "配置元数据", metadataSet),
		group("history", "配置历史", historyList, historyGet, historyPrev),
		group("gray", "灰度配置", grayGet, grayPublish, grayDelete),
	).resource("config")
}

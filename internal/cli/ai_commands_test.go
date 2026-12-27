package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillAndAgentspecRequests(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	zip := writeFile(t, t.TempDir(), "skill.zip", "ZIPDATA", 0o644)
	cases := []reqCase{
		{"skill list", []string{"skill", "list", "--page", "2", "--page-size", "10", "--skill-name", "s", "--scope", "public", "--biz-tag", "t"}, "GET", "/nacos/v3/admin/ai/skills/list", map[string]string{"pageNo": "2", "pageSize": "10", "skillName": "s", "scope": "public", "bizTag": "t", "namespaceId": "public"}, nil, "", "", false, true},
		{"skill get", []string{"skill", "get", "my-skill"}, "GET", "/nacos/v3/admin/ai/skills", map[string]string{"skillName": "my-skill", "namespaceId": "public"}, nil, "", "", false, true},
		{"skill delete", []string{"skill", "delete", "my-skill"}, "DELETE", "/nacos/v3/admin/ai/skills", map[string]string{"skillName": "my-skill", "namespaceId": "public"}, nil, "", "", false, true},
		{"skill upload", []string{"skill", "upload", zip, "--overwrite", "--target-version", "1.0.0", "--commit-msg", "m", "--upload-action", "create", "--auto-publish-if-new"}, "POST", "/nacos/v3/admin/ai/skills/upload", map[string]string{"namespaceId": "public", "overwrite": "true", "targetVersion": "1.0.0", "commitMsg": "m", "uploadAction": "create", "autoPublishIfNew": "true"}, nil, "", "skill.zip", true, false},
		{"skill upload-batch", []string{"skill", "upload-batch", zip, "--overwrite"}, "POST", "/nacos/v3/admin/ai/skills/upload/batch", map[string]string{"namespaceId": "public", "overwrite": "true"}, nil, "", "skill.zip", true, false},
		{"skill upload-precheck", []string{"skill", "upload-precheck", zip}, "POST", "/nacos/v3/admin/ai/skills/upload/precheck", map[string]string{"namespaceId": "public"}, nil, "", "skill.zip", true, false},
		{"skill version get", []string{"skill", "version", "get", "my-skill", "--version", "1.0.0"}, "GET", "/nacos/v3/admin/ai/skills/version", map[string]string{"skillName": "my-skill", "version": "1.0.0", "namespaceId": "public"}, nil, "", "", false, true},
		{"skill draft create", []string{"skill", "draft", "create", "my-skill", "--based-on-version", "1.0.0", "--target-version", "1.1.0", "--skill-card", `{"name":"x"}`, "--commit-msg", "m"}, "POST", "/nacos/v3/admin/ai/skills/draft", nil, map[string]string{"namespaceId": "public", "skillName": "my-skill", "basedOnVersion": "1.0.0", "targetVersion": "1.1.0", "skillCard": `{"name":"x"}`, "commitMsg": "m"}, "", "", false, false},
		{"skill draft update", []string{"skill", "draft", "update", "--skill-card", `{"name":"y"}`}, "PUT", "/nacos/v3/admin/ai/skills/draft", nil, map[string]string{"namespaceId": "public", "skillCard": `{"name":"y"}`}, "", "", false, false},
		{"skill draft delete", []string{"skill", "draft", "delete", "my-skill"}, "DELETE", "/nacos/v3/admin/ai/skills/draft", map[string]string{"skillName": "my-skill", "namespaceId": "public"}, nil, "", "", false, true},
		{"skill submit", []string{"skill", "submit", "my-skill", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/skills/submit", nil, map[string]string{"skillName": "my-skill", "version": "1.1.0", "namespaceId": "public"}, "", "", false, false},
		{"skill publish", []string{"skill", "publish", "my-skill", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/skills/publish", nil, map[string]string{"skillName": "my-skill", "version": "1.1.0"}, "", "", false, false},
		{"skill force-publish", []string{"skill", "force-publish", "my-skill", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/skills/force-publish", nil, map[string]string{"skillName": "my-skill", "version": "1.1.0"}, "", "", false, false},
		{"skill redraft", []string{"skill", "redraft", "my-skill", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/skills/redraft", nil, map[string]string{"skillName": "my-skill", "version": "1.1.0"}, "", "", false, false},
		{"skill online", []string{"skill", "online", "my-skill", "--version", "1.1.0", "--scope", "public"}, "POST", "/nacos/v3/admin/ai/skills/online", nil, map[string]string{"skillName": "my-skill", "version": "1.1.0", "scope": "public"}, "", "", false, false},
		{"skill offline", []string{"skill", "offline", "my-skill", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/skills/offline", nil, map[string]string{"skillName": "my-skill", "version": "1.1.0"}, "", "", false, false},
		{"skill labels set", []string{"skill", "labels", "set", "my-skill", "--labels", `{"latest":"1.1.0"}`}, "PUT", "/nacos/v3/admin/ai/skills/labels", nil, map[string]string{"skillName": "my-skill", "labels": `{"latest":"1.1.0"}`}, "", "", false, false},
		{"skill biz-tags set", []string{"skill", "biz-tags", "set", "my-skill", "--biz-tags", `["a","b"]`}, "PUT", "/nacos/v3/admin/ai/skills/biz-tags", nil, map[string]string{"skillName": "my-skill", "bizTags": `["a","b"]`}, "", "", false, false},
		{"skill scope set", []string{"skill", "scope", "set", "my-skill", "--scope", "public"}, "PUT", "/nacos/v3/admin/ai/skills/scope", nil, map[string]string{"skillName": "my-skill", "scope": "public"}, "", "", false, false},
		{"agentspec list", []string{"agentspec", "list", "--page", "1", "--page-size", "5", "--agent-spec-name", "n"}, "GET", "/nacos/v3/admin/ai/agentspecs/list", map[string]string{"pageNo": "1", "pageSize": "5", "agentSpecName": "n", "namespaceId": "public"}, nil, "", "", false, true},
		{"agentspec get", []string{"agentspec", "get", "my-spec"}, "GET", "/nacos/v3/admin/ai/agentspecs", map[string]string{"agentSpecName": "my-spec"}, nil, "", "", false, true},
		{"agentspec delete", []string{"agentspec", "delete", "my-spec"}, "DELETE", "/nacos/v3/admin/ai/agentspecs", map[string]string{"agentSpecName": "my-spec"}, nil, "", "", false, true},
		{"agentspec upload", []string{"agentspec", "upload", zip, "--overwrite"}, "POST", "/nacos/v3/admin/ai/agentspecs/upload", map[string]string{"overwrite": "true", "namespaceId": "public"}, nil, "", "skill.zip", true, false},
		{"agentspec version get", []string{"agentspec", "version", "get", "my-spec", "--version", "1.0.0"}, "GET", "/nacos/v3/admin/ai/agentspecs/version", map[string]string{"agentSpecName": "my-spec", "version": "1.0.0"}, nil, "", "", false, true},
		{"agentspec version meta", []string{"agentspec", "version", "meta", "my-spec", "--version", "1.0.0"}, "GET", "/nacos/v3/admin/ai/agentspecs/version/meta", map[string]string{"agentSpecName": "my-spec", "version": "1.0.0"}, nil, "", "", false, true},
		{"agentspec draft create", []string{"agentspec", "draft", "create", "my-spec", "--based-on-version", "1.0.0", "--target-version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/agentspecs/draft", nil, map[string]string{"agentSpecName": "my-spec", "basedOnVersion": "1.0.0", "targetVersion": "1.1.0"}, "", "", false, false},
		{"agentspec draft update", []string{"agentspec", "draft", "update", "--agent-spec-card", `{"a":1}`}, "PUT", "/nacos/v3/admin/ai/agentspecs/draft", nil, map[string]string{"namespaceId": "public", "agentSpecCard": `{"a":1}`}, "", "", false, false},
		{"agentspec draft delete", []string{"agentspec", "draft", "delete", "my-spec"}, "DELETE", "/nacos/v3/admin/ai/agentspecs/draft", map[string]string{"agentSpecName": "my-spec"}, nil, "", "", false, true},
		{"agentspec submit", []string{"agentspec", "submit", "my-spec", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/agentspecs/submit", nil, map[string]string{"agentSpecName": "my-spec", "version": "1.1.0"}, "", "", false, false},
		{"agentspec publish", []string{"agentspec", "publish", "my-spec", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/agentspecs/publish", nil, map[string]string{"agentSpecName": "my-spec", "version": "1.1.0"}, "", "", false, false},
		{"agentspec force-publish", []string{"agentspec", "force-publish", "my-spec", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/agentspecs/force-publish", nil, map[string]string{"agentSpecName": "my-spec", "version": "1.1.0"}, "", "", false, false},
		{"agentspec redraft", []string{"agentspec", "redraft", "my-spec", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/agentspecs/redraft", nil, map[string]string{"agentSpecName": "my-spec", "version": "1.1.0"}, "", "", false, false},
		{"agentspec online", []string{"agentspec", "online", "my-spec", "--version", "1.1.0", "--scope", "public"}, "POST", "/nacos/v3/admin/ai/agentspecs/online", nil, map[string]string{"agentSpecName": "my-spec", "version": "1.1.0", "scope": "public"}, "", "", false, false},
		{"agentspec offline", []string{"agentspec", "offline", "my-spec", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/agentspecs/offline", nil, map[string]string{"agentSpecName": "my-spec", "version": "1.1.0"}, "", "", false, false},
		{"agentspec labels set", []string{"agentspec", "labels", "set", "my-spec", "--labels", `{"latest":"1.1.0"}`}, "PUT", "/nacos/v3/admin/ai/agentspecs/labels", nil, map[string]string{"agentSpecName": "my-spec", "labels": `{"latest":"1.1.0"}`}, "", "", false, false},
		{"agentspec biz-tags set", []string{"agentspec", "biz-tags", "set", "my-spec", "--biz-tags", `["a"]`}, "PUT", "/nacos/v3/admin/ai/agentspecs/biz-tags", nil, map[string]string{"agentSpecName": "my-spec", "bizTags": `["a"]`}, "", "", false, false},
		{"agentspec scope set", []string{"agentspec", "scope", "set", "my-spec", "--scope", "public"}, "PUT", "/nacos/v3/admin/ai/agentspecs/scope", nil, map[string]string{"agentSpecName": "my-spec", "scope": "public"}, "", "", false, false},
	}
	assertReqCases(t, fake, cases)
}

func TestMCPAgentcardPipelineImportRequests(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	cases := []reqCase{
		{"mcp list", []string{"mcp", "list", "--mcp-name", "m", "--search", "blur", "--page", "1", "--page-size", "10"}, "GET", "/nacos/v3/admin/ai/mcp/list", map[string]string{"mcpName": "m", "search": "blur", "pageNo": "1", "pageSize": "10", "namespaceId": "public"}, nil, "", "", false, true},
		{"mcp get", []string{"mcp", "get", "--mcp-name", "m", "--version", "1.0.0"}, "GET", "/nacos/v3/admin/ai/mcp", map[string]string{"mcpName": "m", "version": "1.0.0", "namespaceId": "public"}, nil, "", "", false, true},
		{"mcp create", []string{"mcp", "create", "--mcp-name", "m", "--server-specification", `{"name":"m"}`}, "POST", "/nacos/v3/admin/ai/mcp", nil, map[string]string{"mcpName": "m", "serverSpecification": `{"name":"m"}`}, "", "", false, false},
		{"mcp update", []string{"mcp", "update", "--mcp-name", "m", "--server-specification", `{"name":"m"}`, "--override-existing", "--latest"}, "PUT", "/nacos/v3/admin/ai/mcp", nil, map[string]string{"mcpName": "m", "serverSpecification": `{"name":"m"}`, "overrideExisting": "true", "latest": "true"}, "", "", false, false},
		{"mcp delete", []string{"mcp", "delete", "--mcp-name", "m", "--version", "1.0.0"}, "DELETE", "/nacos/v3/admin/ai/mcp", map[string]string{"mcpName": "m", "version": "1.0.0"}, nil, "", "", false, true},
		{"mcp version list", []string{"mcp", "version", "list", "--mcp-name", "m", "--status", "online"}, "GET", "/nacos/v3/admin/ai/mcp/versions", map[string]string{"mcpName": "m", "status": "online"}, nil, "", "", false, true},
		{"mcp version get", []string{"mcp", "version", "get", "--mcp-name", "m", "--version", "1.0.0"}, "GET", "/nacos/v3/admin/ai/mcp/version", map[string]string{"mcpName": "m", "version": "1.0.0"}, nil, "", "", false, true},
		{"mcp draft create", []string{"mcp", "draft", "create", "--mcp-name", "m", "--version", "1.1.0", "--server-specification", `{}`}, "POST", "/nacos/v3/admin/ai/mcp/draft", nil, map[string]string{"mcpName": "m", "version": "1.1.0", "serverSpecification": `{}`}, "", "", false, false},
		{"mcp draft update", []string{"mcp", "draft", "update", "--mcp-name", "m", "--version", "1.1.0", "--server-specification", `{}`}, "PUT", "/nacos/v3/admin/ai/mcp/draft", nil, map[string]string{"mcpName": "m", "version": "1.1.0", "serverSpecification": `{}`}, "", "", false, false},
		{"mcp draft delete", []string{"mcp", "draft", "delete", "--mcp-name", "m", "--version", "1.1.0"}, "DELETE", "/nacos/v3/admin/ai/mcp/draft", map[string]string{"mcpName": "m", "version": "1.1.0"}, nil, "", "", false, true},
		{"mcp submit", []string{"mcp", "submit", "--mcp-name", "m", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/mcp/submit", nil, map[string]string{"mcpName": "m", "version": "1.1.0"}, "", "", false, false},
		{"mcp publish", []string{"mcp", "publish", "--mcp-name", "m", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/mcp/publish", nil, map[string]string{"mcpName": "m", "version": "1.1.0"}, "", "", false, false},
		{"mcp force-publish", []string{"mcp", "force-publish", "--mcp-name", "m", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/mcp/force-publish", nil, map[string]string{"mcpName": "m", "version": "1.1.0"}, "", "", false, false},
		{"mcp redraft", []string{"mcp", "redraft", "--mcp-name", "m", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/mcp/redraft", nil, map[string]string{"mcpName": "m", "version": "1.1.0"}, "", "", false, false},
		{"mcp online", []string{"mcp", "online", "--mcp-name", "m", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/mcp/online", nil, map[string]string{"mcpName": "m", "version": "1.1.0"}, "", "", false, false},
		{"mcp offline", []string{"mcp", "offline", "--mcp-name", "m", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/mcp/offline", nil, map[string]string{"mcpName": "m", "version": "1.1.0"}, "", "", false, false},
		{"mcp labels set", []string{"mcp", "labels", "set", "--mcp-name", "m", "--labels", `{"latest":"1.1.0"}`}, "PUT", "/nacos/v3/admin/ai/mcp/labels", nil, map[string]string{"mcpName": "m", "labels": `{"latest":"1.1.0"}`}, "", "", false, false},
		{"mcp enable", []string{"mcp", "enable", "--mcp-name", "m"}, "PUT", "/nacos/v3/admin/ai/mcp/status", nil, map[string]string{"mcpName": "m", "enabled": "true"}, "", "", false, false},
		{"mcp disable", []string{"mcp", "disable", "--mcp-name", "m"}, "PUT", "/nacos/v3/admin/ai/mcp/status", nil, map[string]string{"mcpName": "m", "enabled": "false"}, "", "", false, false},
		{"mcp scope set", []string{"mcp", "scope", "set", "--mcp-name", "m", "--scope", "PUBLIC"}, "PUT", "/nacos/v3/admin/ai/mcp/scope", nil, map[string]string{"mcpName": "m", "scope": "PUBLIC"}, "", "", false, false},
		{"agentcard list", []string{"agentcard", "list", "--search", "blur", "--agent-name", "a", "--page", "1", "--page-size", "5"}, "GET", "/nacos/v3/admin/ai/a2a/list", map[string]string{"search": "blur", "agentName": "a", "pageNo": "1", "pageSize": "5", "namespaceId": "public"}, nil, "", "", false, true},
		{"agentcard get", []string{"agentcard", "get", "my-agent", "--version", "1.0.0", "--registration-type", "URL"}, "GET", "/nacos/v3/admin/ai/a2a", map[string]string{"agentName": "my-agent", "version": "1.0.0", "registrationType": "URL", "namespaceId": "public"}, nil, "", "", false, true},
		{"agentcard create", []string{"agentcard", "create", "--agent-card", `{"name":"a"}`, "--registration-type", "URL"}, "POST", "/nacos/v3/admin/ai/a2a", nil, map[string]string{"agentCard": `{"name":"a"}`, "registrationType": "URL"}, "", "", false, false},
		{"agentcard update", []string{"agentcard", "update", "--agent-card", `{"name":"a"}`, "--set-as-latest"}, "PUT", "/nacos/v3/admin/ai/a2a", nil, map[string]string{"agentCard": `{"name":"a"}`, "setAsLatest": "true"}, "", "", false, false},
		{"agentcard delete", []string{"agentcard", "delete", "my-agent", "--version", "1.0.0"}, "DELETE", "/nacos/v3/admin/ai/a2a", map[string]string{"agentName": "my-agent", "version": "1.0.0"}, nil, "", "", false, true},
		{"agentcard version list", []string{"agentcard", "version", "list", "my-agent"}, "GET", "/nacos/v3/admin/ai/a2a/version/list", map[string]string{"agentName": "my-agent"}, nil, "", "", false, true},
		{"pipeline list", []string{"pipeline", "list", "--resource-type", "skill", "--resource-name", "s", "--version", "1.0.0", "--page", "1", "--page-size", "10"}, "GET", "/nacos/v3/admin/ai/pipelines/list", map[string]string{"resourceType": "skill", "resourceName": "s", "version": "1.0.0", "pageNo": "1", "pageSize": "10", "namespaceId": "public"}, nil, "", "", false, true},
		{"pipeline get", []string{"pipeline", "get", "pipe-1"}, "GET", "/nacos/v3/admin/ai/pipelines/detail", map[string]string{"pipelineId": "pipe-1"}, nil, "", "", false, true},
		{"import sources", []string{"import", "sources", "--resource-type", "skill"}, "GET", "/nacos/v3/admin/ai/import/sources", map[string]string{"resourceType": "skill"}, nil, "", "", false, true},
		{"import search", []string{"import", "search", "--resource-type", "skill", "--source-id", "src", "--query", "q", "--cursor", "c1", "--limit", "20", "--options", `{"a":1}`}, "POST", "/nacos/v3/admin/ai/import/search", nil, map[string]string{"resourceType": "skill", "sourceId": "src", "query": "q", "cursor": "c1", "limit": "20", "options": `{"a":1}`, "namespaceId": "public"}, "", "", false, false},
		{"import validate", []string{"import", "validate", "--resource-type", "skill", "--source-id", "src", "--selected-items", `[{"id":"1"}]`, "--overwrite-existing"}, "POST", "/nacos/v3/admin/ai/import/validate", nil, map[string]string{"resourceType": "skill", "sourceId": "src", "selectedItems": `[{"id":"1"}]`, "overwriteExisting": "true"}, "", "", false, false},
		{"import execute", []string{"import", "execute", "--resource-type", "skill", "--source-id", "src", "--selected-items", `[{"id":"1"}]`, "--skip-invalid", "--validation-token", "vt"}, "POST", "/nacos/v3/admin/ai/import/execute", nil, map[string]string{"resourceType": "skill", "sourceId": "src", "selectedItems": `[{"id":"1"}]`, "skipInvalid": "true", "validationToken": "vt"}, "", "", false, false},
	}
	assertReqCases(t, fake, cases)
}

func TestPromptAndAgentRequests(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	cases := []reqCase{
		{"prompt list defaults", []string{"prompt", "list"}, "GET", "/nacos/v3/admin/ai/prompt/list", map[string]string{"pageNo": "1", "pageSize": "10", "namespaceId": "public"}, nil, "", "", false, true},
		{"prompt list flags", []string{"prompt", "list", "--prompt-key", "p", "--search", "accurate", "--biz-tags", "t", "--page", "2", "--page-size", "5"}, "GET", "/nacos/v3/admin/ai/prompt/list", map[string]string{"pageNo": "2", "pageSize": "5", "promptKey": "p", "search": "accurate", "bizTags": "t"}, nil, "", "", false, true},
		{"prompt get", []string{"prompt", "get", "my-prompt", "--version", "1.0.0", "--label", "prod"}, "GET", "/nacos/v3/admin/ai/prompt/detail", map[string]string{"promptKey": "my-prompt", "version": "1.0.0", "label": "prod", "namespaceId": "public"}, nil, "", "", false, true},
		{"prompt metadata get", []string{"prompt", "metadata", "get", "my-prompt"}, "GET", "/nacos/v3/admin/ai/prompt/metadata", map[string]string{"promptKey": "my-prompt"}, nil, "", "", false, true},
		{"prompt metadata set", []string{"prompt", "metadata", "set", "my-prompt", "--description", "d", "--biz-tags", `["a","b"]`}, "PUT", "/nacos/v3/admin/ai/prompt/metadata", nil, map[string]string{"promptKey": "my-prompt", "description": "d", "bizTags": `["a","b"]`}, "", "", false, false},
		{"prompt description set", []string{"prompt", "description", "set", "my-prompt", "--description", "d"}, "PUT", "/nacos/v3/admin/ai/prompt/description", nil, map[string]string{"promptKey": "my-prompt", "description": "d"}, "", "", false, false},
		{"prompt biz-tags set", []string{"prompt", "biz-tags", "set", "my-prompt", "--biz-tags", `["x"]`}, "PUT", "/nacos/v3/admin/ai/prompt/biz-tags", nil, map[string]string{"promptKey": "my-prompt", "bizTags": `["x"]`}, "", "", false, false},
		{"prompt version list defaults", []string{"prompt", "version", "list", "my-prompt"}, "GET", "/nacos/v3/admin/ai/prompt/versions", map[string]string{"promptKey": "my-prompt", "pageNo": "1", "pageSize": "10"}, nil, "", "", false, true},
		{"prompt version get", []string{"prompt", "version", "get", "my-prompt", "--version", "1.0.0"}, "GET", "/nacos/v3/admin/ai/prompt/version", map[string]string{"promptKey": "my-prompt", "version": "1.0.0"}, nil, "", "", false, true},
		{"prompt draft create", []string{"prompt", "draft", "create", "my-prompt", "--based-on-version", "1.0.0", "--target-version", "1.1.0", "--template", "Hi {{name}}", "--variables", `[{"name":"name"}]`, "--commit-msg", "m", "--description", "d", "--biz-tags", `["t"]`}, "POST", "/nacos/v3/admin/ai/prompt/draft", nil, map[string]string{"promptKey": "my-prompt", "basedOnVersion": "1.0.0", "targetVersion": "1.1.0", "template": "Hi {{name}}", "variables": `[{"name":"name"}]`, "commitMsg": "m", "description": "d", "bizTags": `["t"]`}, "", "", false, false},
		{"prompt draft update", []string{"prompt", "draft", "update", "my-prompt", "--template", "Hi", "--variables", `[]`}, "PUT", "/nacos/v3/admin/ai/prompt/draft", nil, map[string]string{"promptKey": "my-prompt", "template": "Hi", "variables": `[]`}, "", "", false, false},
		{"prompt draft delete", []string{"prompt", "draft", "delete", "my-prompt"}, "DELETE", "/nacos/v3/admin/ai/prompt/draft", map[string]string{"promptKey": "my-prompt"}, nil, "", "", false, true},
		{"prompt submit", []string{"prompt", "submit", "my-prompt", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/prompt/submit", nil, map[string]string{"promptKey": "my-prompt", "version": "1.1.0"}, "", "", false, false},
		{"prompt publish", []string{"prompt", "publish", "my-prompt", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/prompt/publish", nil, map[string]string{"promptKey": "my-prompt", "version": "1.1.0"}, "", "", false, false},
		{"prompt force-publish", []string{"prompt", "force-publish", "my-prompt", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/prompt/force-publish", nil, map[string]string{"promptKey": "my-prompt", "version": "1.1.0"}, "", "", false, false},
		{"prompt redraft", []string{"prompt", "redraft", "my-prompt", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/prompt/redraft", nil, map[string]string{"promptKey": "my-prompt", "version": "1.1.0"}, "", "", false, false},
		{"prompt online", []string{"prompt", "online", "my-prompt", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/prompt/online", nil, map[string]string{"promptKey": "my-prompt", "version": "1.1.0"}, "", "", false, false},
		{"prompt offline", []string{"prompt", "offline", "my-prompt", "--version", "1.1.0"}, "POST", "/nacos/v3/admin/ai/prompt/offline", nil, map[string]string{"promptKey": "my-prompt", "version": "1.1.0"}, "", "", false, false},
		{"prompt label bind", []string{"prompt", "label", "bind", "my-prompt", "--label", "production", "--version", "1.1.0"}, "PUT", "/nacos/v3/admin/ai/prompt/label", nil, map[string]string{"promptKey": "my-prompt", "label": "production", "version": "1.1.0"}, "", "", false, false},
		{"prompt label unbind", []string{"prompt", "label", "unbind", "my-prompt", "--label", "production"}, "DELETE", "/nacos/v3/admin/ai/prompt/label", map[string]string{"promptKey": "my-prompt", "label": "production"}, nil, "", "", false, true},
		{"prompt labels set", []string{"prompt", "labels", "set", "my-prompt", "--labels", `{"latest":"1.1.0"}`}, "PUT", "/nacos/v3/admin/ai/prompt/labels", nil, map[string]string{"promptKey": "my-prompt", "labels": `{"latest":"1.1.0"}`}, "", "", false, false},
		{"prompt delete", []string{"prompt", "delete", "my-prompt"}, "DELETE", "/nacos/v3/admin/ai/prompt", map[string]string{"promptKey": "my-prompt"}, nil, "", "", false, true},
		{"agent list", []string{"agent", "list", "--agent-name", "a", "--page", "1", "--page-size", "10", "--order-by", "name", "--biz-tag", "t", "--scope", "public", "--owner", "u"}, "GET", "/nacos/v3/admin/ai/agents/list", map[string]string{"agentName": "a", "pageNo": "1", "pageSize": "10", "orderBy": "name", "bizTag": "t", "scope": "public", "owner": "u", "namespaceId": "public"}, nil, "", "", false, true},
		{"agent get", []string{"agent", "get", "my-agent"}, "GET", "/nacos/v3/admin/ai/agents", map[string]string{"agentName": "my-agent", "namespaceId": "public"}, nil, "", "", false, true},
		{"agent delete", []string{"agent", "delete", "my-agent"}, "DELETE", "/nacos/v3/admin/ai/agents", map[string]string{"agentName": "my-agent"}, nil, "", "", false, true},
		{"agent metadata update", []string{"agent", "metadata", "update", "my-agent", "--status", "PUBLISHED", "--display-name", "A", "--provider", `{"name":"p"}`, "--tags", `["t1"]`, "--extensions", `{"a":1}`}, "PUT", "/nacos/v3/admin/ai/agents", nil, map[string]string{"agentName": "my-agent", "status": "PUBLISHED", "displayName": "A", "provider": `{"name":"p"}`, "tags": `["t1"]`, "extensions": `{"a":1}`}, "", "", false, false},
		{"agent version list", []string{"agent", "version", "list", "my-agent", "--status", "PUBLISHED", "--page", "1", "--page-size", "5"}, "GET", "/nacos/v3/admin/ai/agents/versions", map[string]string{"agentName": "my-agent", "status": "PUBLISHED", "pageNo": "1", "pageSize": "5"}, nil, "", "", false, true},
		{"agent version get", []string{"agent", "version", "get", "my-agent", "--version", "1.0.0"}, "GET", "/nacos/v3/admin/ai/agents/version", map[string]string{"agentName": "my-agent", "version": "1.0.0"}, nil, "", "", false, true},
		{"agent runtime-endpoints", []string{"agent", "runtime-endpoints", "my-agent", "--protocol", "a2a", "--version", "1.0.0"}, "GET", "/nacos/v3/admin/ai/agents/runtime-endpoints", map[string]string{"agentName": "my-agent", "protocol": "a2a", "version": "1.0.0"}, nil, "", "", false, true},
		{"agent draft create", []string{"agent", "draft", "create", "my-agent", "--version", "1.0.0", "--display-name", "A", "--call-interfaces", `[{"type":"http"}]`, "--based-on-version", "0.9.0", "--author", "me"}, "POST", "/nacos/v3/admin/ai/agents/draft", nil, map[string]string{"agentName": "my-agent", "version": "1.0.0", "displayName": "A", "callInterfaces": `[{"type":"http"}]`, "basedOnVersion": "0.9.0", "author": "me"}, "", "", false, false},
		{"agent draft update", []string{"agent", "draft", "update", "my-agent", "--version", "1.0.0", "--call-interfaces", `[]`, "--change-description", "c"}, "PUT", "/nacos/v3/admin/ai/agents/draft", nil, map[string]string{"agentName": "my-agent", "version": "1.0.0", "callInterfaces": `[]`, "changeDescription": "c"}, "", "", false, false},
		{"agent draft delete", []string{"agent", "draft", "delete", "my-agent", "--version", "1.0.0"}, "DELETE", "/nacos/v3/admin/ai/agents/draft", map[string]string{"agentName": "my-agent", "version": "1.0.0"}, nil, "", "", false, true},
		{"agent submit", []string{"agent", "submit", "my-agent", "--version", "1.0.0"}, "POST", "/nacos/v3/admin/ai/agents/submit", nil, map[string]string{"agentName": "my-agent", "version": "1.0.0"}, "", "", false, false},
		{"agent publish", []string{"agent", "publish", "my-agent", "--version", "1.0.0"}, "POST", "/nacos/v3/admin/ai/agents/publish", nil, map[string]string{"agentName": "my-agent", "version": "1.0.0"}, "", "", false, false},
		{"agent force-publish", []string{"agent", "force-publish", "my-agent", "--version", "1.0.0"}, "POST", "/nacos/v3/admin/ai/agents/force-publish", nil, map[string]string{"agentName": "my-agent", "version": "1.0.0"}, "", "", false, false},
		{"agent redraft", []string{"agent", "redraft", "my-agent", "--version", "1.0.0"}, "POST", "/nacos/v3/admin/ai/agents/redraft", nil, map[string]string{"agentName": "my-agent", "version": "1.0.0"}, "", "", false, false},
		{"agent online", []string{"agent", "online", "my-agent", "--version", "1.0.0"}, "POST", "/nacos/v3/admin/ai/agents/online", nil, map[string]string{"agentName": "my-agent", "version": "1.0.0"}, "", "", false, false},
		{"agent offline", []string{"agent", "offline", "my-agent", "--version", "1.0.0"}, "POST", "/nacos/v3/admin/ai/agents/offline", nil, map[string]string{"agentName": "my-agent", "version": "1.0.0"}, "", "", false, false},
		{"agent labels set", []string{"agent", "labels", "set", "my-agent", "--labels", `{"production":"1.0.0"}`}, "PUT", "/nacos/v3/admin/ai/agents/labels", nil, map[string]string{"agentName": "my-agent", "labels": `{"production":"1.0.0"}`}, "", "", false, false},
		{"agent scope set", []string{"agent", "scope", "set", "my-agent", "--scope", "PUBLIC"}, "PUT", "/nacos/v3/admin/ai/agents/scope", nil, map[string]string{"agentName": "my-agent", "scope": "PUBLIC"}, "", "", false, false},
	}
	assertReqCases(t, fake, cases)
}

func TestAIDownloadsAndTables(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/nacos/v3/admin/ai/skills/version/download", "/nacos/v3/admin/ai/prompt/version/download":
			w.Header().Set("Content-Type", "application/zip")
			_, _ = w.Write([]byte("BINARYZIP"))
		case "/nacos/v3/admin/ai/skills/list":
			okData(w, `{"totalCount":1,"pageNumber":1,"pagesAvailable":1,"pageItems":[{"name":"s1","description":"d","enable":true}]}`)
		case "/nacos/v3/admin/ai/mcp/list":
			okData(w, `{"totalCount":1,"pageNumber":1,"pagesAvailable":1,"pageItems":[{"name":"m1","protocol":"stdio","enabled":true,"description":"d"}]}`)
		case "/nacos/v3/admin/ai/a2a/list":
			okData(w, `{"totalCount":1,"pageNumber":1,"pagesAvailable":1,"pageItems":[{"name":"a1","version":"1.0.0","registrationType":"URL","description":"d"}]}`)
		case "/nacos/v3/admin/ai/pipelines/list":
			okData(w, `{"totalCount":1,"pageNumber":1,"pagesAvailable":1,"pageItems":[{"executionId":"e1","resourceType":"skill","resourceName":"s","status":"SUCCESS"}]}`)
		case "/nacos/v3/admin/ai/prompt/list":
			okData(w, `{"totalCount":1,"pageNumber":1,"pagesAvailable":1,"pageItems":[{"promptKey":"p1","description":"d"}]}`)
		case "/nacos/v3/admin/ai/agents/list":
			okData(w, `{"totalCount":1,"pageNumber":1,"pagesAvailable":1,"pageItems":[{"agentName":"a1","displayName":"A","status":"PUBLISHED","scope":"public"}]}`)
		default:
			okData(w, `{}`)
		}
	})
	for _, tc := range []struct {
		args []string
		path string
		out  string
	}{
		{[]string{"skill", "version", "download", "my-skill", "--version", "1.0.0", "-o", filepath.Join(t.TempDir(), "s.zip")}, "/nacos/v3/admin/ai/skills/version/download", "BINARYZIP"},
		{[]string{"prompt", "version", "download", "my-prompt", "--version", "1.0.0", "-o", filepath.Join(t.TempDir(), "p.zip")}, "/nacos/v3/admin/ai/prompt/version/download", "BINARYZIP"},
	} {
		out := tc.args[len(tc.args)-1]
		res := runCLI(t, append([]string{"--server", serverURL(fake)}, tc.args...))
		if res.code != 0 {
			t.Fatalf("%v exit=%d stderr=%s", tc.args, res.code, res.stderr)
		}
		if strings.TrimSpace(res.stdout) != out {
			t.Errorf("%v stdout = %q", tc.args, res.stdout)
		}
		data, err := os.ReadFile(out)
		if err != nil || string(data) != tc.out {
			t.Errorf("%v file = %q err=%v", tc.args, data, err)
		}
		req := fake.last()
		if req.Path != tc.path || !strings.Contains(req.Query, "skillName=my-skill") && !strings.Contains(req.Query, "promptKey=my-prompt") {
			t.Errorf("%v request = %s %s?%s", tc.args, req.Method, req.Path, req.Query)
		}
	}
	// downloads require -o
	for _, args := range [][]string{
		{"skill", "version", "download", "my-skill"},
		{"prompt", "version", "download", "my-prompt"},
	} {
		res := runCLI(t, append([]string{"--server", serverURL(fake)}, args...))
		if res.code != 2 || !strings.Contains(res.stderr, "binary response requires -o/--output") {
			t.Errorf("%v without -o: code=%d stderr=%q", args, res.code, res.stderr)
		}
	}
	// table columns for the required list commands
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"--format", "table", "skill", "list"}, []string{"name", "description", "enable", "s1"}},
		{[]string{"--format", "table", "mcp", "list"}, []string{"name", "protocol", "enabled", "m1"}},
		{[]string{"--format", "table", "agentcard", "list", "--search", "x"}, []string{"name", "version", "registrationType", "a1"}},
		{[]string{"--format", "table", "pipeline", "list", "--resource-type", "skill"}, []string{"executionId", "resourceType", "status", "e1"}},
		{[]string{"--format", "table", "prompt", "list"}, []string{"promptKey", "description", "p1"}},
		{[]string{"--format", "table", "agent", "list"}, []string{"agentName", "displayName", "status", "a1"}},
	} {
		res := runCLI(t, append([]string{"--server", serverURL(fake)}, tc.args...))
		if res.code != 0 {
			t.Fatalf("%v exit=%d stderr=%s", tc.args, res.code, res.stderr)
		}
		for _, w := range tc.want {
			if !strings.Contains(res.stdout, w) {
				t.Errorf("%v table missing %q: %q", tc.args, w, res.stdout)
			}
		}
	}
}

func TestAIDryRunAndHints(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	before := len(fake.reqs())
	for _, args := range [][]string{
		{"skill", "delete", "s", "--dry-run"},
		{"skill", "offline", "s", "--version", "1.0.0", "--dry-run"},
		{"prompt", "delete", "p", "--dry-run"},
		{"prompt", "offline", "p", "--version", "1.0.0", "--dry-run"},
		{"agent", "delete", "a", "--dry-run"},
		{"mcp", "delete", "--mcp-name", "m", "--dry-run"},
		{"agentcard", "delete", "a", "--dry-run"},
	} {
		res := runCLI(t, append([]string{"--server", serverURL(fake)}, args...))
		if res.code != 0 || !strings.Contains(res.stdout, "method:") {
			t.Errorf("dry-run %v: code=%d stdout=%q stderr=%q", args, res.code, res.stdout, res.stderr)
		}
	}
	if len(fake.reqs()) != before {
		t.Errorf("dry-run sent requests")
	}
	// Access tags in help: offline is delete, online is write
	res := runCLI(t, []string{"skill", "offline", "--help"})
	if res.code != 0 || !strings.Contains(res.stdout, "[delete]") || !strings.Contains(res.stdout, "7.13 POST /v3/admin/ai/skills/offline") {
		t.Errorf("offline help = %q", res.stdout)
	}
	res = runCLI(t, []string{"skill", "online", "--help"})
	if res.code != 0 || !strings.Contains(res.stdout, "[write]") {
		t.Errorf("online help = %q", res.stdout)
	}
	// invalid JSON for a JSON flag
	res = runCLI(t, []string{"--server", serverURL(fake), "prompt", "labels", "set", "p", "--labels", "not-json"})
	if res.code != 2 || !strings.Contains(res.stderr, "invalid JSON for --labels") {
		t.Errorf("invalid json: code=%d stderr=%q", res.code, res.stderr)
	}
}

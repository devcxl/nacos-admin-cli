package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCoreCommandsRequests(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	cases := []reqCase{
		{"namespace list", []string{"namespace", "list"}, "GET", "/nacos/v3/admin/core/namespace/list", nil, nil, "", "", false, true},
		{"namespace get", []string{"namespace", "get", "dev"}, "GET", "/nacos/v3/admin/core/namespace", map[string]string{"namespaceId": "dev"}, nil, "", "", false, true},
		{"namespace create", []string{"namespace", "create", "--id", "dev", "--name", "Dev", "--desc", "D"}, "POST", "/nacos/v3/admin/core/namespace", nil, map[string]string{"namespaceId": "dev", "namespaceName": "Dev", "namespaceDesc": "D"}, "", "", false, false},
		{"namespace update", []string{"namespace", "update", "--id", "dev", "--name", "Dev"}, "PUT", "/nacos/v3/admin/core/namespace", nil, map[string]string{"namespaceId": "dev", "namespaceName": "Dev"}, "", "", false, false},
		{"namespace delete", []string{"namespace", "delete", "dev"}, "DELETE", "/nacos/v3/admin/core/namespace", map[string]string{"namespaceId": "dev"}, nil, "", "", false, true},
		{"namespace exists", []string{"namespace", "exists", "dev"}, "GET", "/nacos/v3/admin/core/namespace/check", map[string]string{"namespaceId": "dev"}, nil, "", "", false, true},
		{"plugin list", []string{"plugin", "list", "--plugin-type", "auth"}, "GET", "/nacos/v3/admin/core/plugin/list", map[string]string{"pluginType": "auth"}, nil, "", "", false, true},
		{"plugin get", []string{"plugin", "get", "auth", "nacos"}, "GET", "/nacos/v3/admin/core/plugin/detail", map[string]string{"pluginType": "auth", "pluginName": "nacos"}, nil, "", "", false, true},
		{"plugin enable", []string{"plugin", "enable", "auth", "nacos", "--local-only"}, "PUT", "/nacos/v3/admin/core/plugin/status", nil, map[string]string{"pluginType": "auth", "pluginName": "nacos", "enabled": "true", "localOnly": "true"}, "", "", false, false},
		{"plugin disable", []string{"plugin", "disable", "auth", "nacos"}, "PUT", "/nacos/v3/admin/core/plugin/status", nil, map[string]string{"pluginType": "auth", "pluginName": "nacos", "enabled": "false"}, "", "", false, false},
		{"plugin config set", []string{"plugin", "config", "set", "auth", "nacos", "--plugin-config", `{"a":1}`}, "PUT", "/nacos/v3/admin/core/plugin/config", nil, map[string]string{"pluginType": "auth", "pluginName": "nacos", "config": `{"a":1}`}, "", "", false, false},
		{"node list", []string{"node", "list", "--address", "127.0.0.1:8848", "--state", "UP"}, "GET", "/nacos/v3/admin/core/cluster/node/list", map[string]string{"address": "127.0.0.1:8848", "state": "UP"}, nil, "", "", false, true},
		{"node self", []string{"node", "self"}, "GET", "/nacos/v3/admin/core/cluster/node/self", nil, nil, "", "", false, true},
	}
	assertReqCases(t, fake, cases)
}

func TestConfigCommandsRequests(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	zipPath := writeFile(t, t.TempDir(), "configs.zip", "ZIPDATA", 0o644)
	cases := []reqCase{
		{"get", []string{"-n", "dev", "config", "get", "my-data", "--group", "G"}, "GET", "/nacos/v3/admin/cs/config", map[string]string{"namespaceId": "dev", "groupName": "G", "dataId": "my-data"}, nil, "", "", false, true},
		{"list", []string{"-n", "dev", "config", "list"}, "GET", "/nacos/v3/admin/cs/history/configs", map[string]string{"namespaceId": "dev"}, nil, "", "", false, true},
		{"search", []string{"config", "search", "--config-detail", "abc", "--search", "accurate", "--page", "2", "--page-size", "5", "--group", "G"}, "GET", "/nacos/v3/admin/cs/config/list", map[string]string{"configDetail": "abc", "search": "accurate", "pageNo": "2", "pageSize": "5", "groupName": "G", "namespaceId": "public"}, nil, "", "", false, true},
		{"search default pages", []string{"config", "search", "--config-detail", "abc"}, "GET", "/nacos/v3/admin/cs/config/list", map[string]string{"pageNo": "1", "pageSize": "100"}, nil, "", "", false, true},
		{"publish", []string{"config", "publish", "my-data", "--group", "G", "--content", "x=1", "--type", "properties"}, "POST", "/nacos/v3/admin/cs/config", nil, map[string]string{"namespaceId": "public", "groupName": "G", "dataId": "my-data", "content": "x=1", "type": "properties"}, "", "", false, false},
		{"delete", []string{"config", "delete", "my-data", "--group", "G", "--tag", "beta"}, "DELETE", "/nacos/v3/admin/cs/config", map[string]string{"namespaceId": "public", "groupName": "G", "dataId": "my-data", "tag": "beta"}, nil, "", "", false, true},
		{"batch-delete", []string{"config", "batch-delete", "--ids", "1,2,3"}, "DELETE", "/nacos/v3/admin/cs/config/batch", map[string]string{"ids": "1,2,3", "namespaceId": "public"}, nil, "", "", false, true},
		{"listeners", []string{"config", "listeners", "my-data", "--group", "G", "--aggregation=false"}, "GET", "/nacos/v3/admin/cs/config/listener", map[string]string{"namespaceId": "public", "dataId": "my-data", "groupName": "G", "aggregation": "false"}, nil, "", "", false, true},
		{"import", []string{"config", "import", zipPath, "--policy", "SKIP", "--src-user", "u"}, "POST", "/nacos/v3/admin/cs/config/import", map[string]string{"namespaceId": "public", "policy": "SKIP", "src_user": "u"}, nil, "", "configs.zip", true, false},
		{"clone", []string{"-n", "target", "config", "clone", "--source-namespace", "public", "--policy", "OVERWRITE", "--body", `[{"configId":1,"targetGroupName":"G","targetDataId":"d"}]`}, "POST", "/nacos/v3/admin/cs/config/clone", map[string]string{"namespaceId": "target", "sourceNamespaceId": "public", "policy": "OVERWRITE"}, nil, `[{"configId":1,"targetGroupName":"G","targetDataId":"d"}]`, "", false, false},
		{"metadata set", []string{"config", "metadata", "set", "my-data", "--group", "G", "--desc", "D", "--config-tags", "t1,t2"}, "PUT", "/nacos/v3/admin/cs/config/metadata", nil, map[string]string{"dataId": "my-data", "groupName": "G", "namespaceId": "public", "desc": "D", "configTags": "t1,t2"}, "", "", false, false},
		{"history list", []string{"config", "history", "list", "my-data", "--group", "G"}, "GET", "/nacos/v3/admin/cs/history/list", map[string]string{"namespaceId": "public", "groupName": "G", "dataId": "my-data", "pageNo": "1", "pageSize": "100"}, nil, "", "", false, true},
		{"history get", []string{"config", "history", "get", "my-data", "--group", "G", "--nid", "5"}, "GET", "/nacos/v3/admin/cs/history", map[string]string{"namespaceId": "public", "groupName": "G", "dataId": "my-data", "nid": "5"}, nil, "", "", false, true},
		{"history previous", []string{"config", "history", "previous", "my-data", "--group", "G", "--id", "7"}, "GET", "/nacos/v3/admin/cs/history/previous", map[string]string{"namespaceId": "public", "groupName": "G", "dataId": "my-data", "id": "7"}, nil, "", "", false, true},
		{"gray get", []string{"config", "gray", "get", "my-data", "--group", "G", "--gray-name", "beta"}, "GET", "/nacos/v3/admin/cs/config/gray", map[string]string{"namespaceId": "public", "groupName": "G", "dataId": "my-data", "grayName": "beta"}, nil, "", "", false, true},
		{"gray publish", []string{"config", "gray", "publish", "my-data", "--group", "G", "--content", "C", "--gray-name", "beta", "--gray-version", "v1", "--gray-priority", "2", "--gray-rule-exp", "beta"}, "POST", "/nacos/v3/admin/cs/config/gray", nil, map[string]string{"namespaceId": "public", "groupName": "G", "dataId": "my-data", "content": "C", "grayName": "beta", "grayVersion": "v1", "grayPriority": "2", "grayRuleExp": "beta"}, "", "", false, false},
		{"gray delete", []string{"config", "gray", "delete", "my-data", "--group", "G", "--gray-name", "beta"}, "DELETE", "/nacos/v3/admin/cs/config/gray", map[string]string{"namespaceId": "public", "groupName": "G", "dataId": "my-data", "grayName": "beta"}, nil, "", "", false, true},
	}
	assertReqCases(t, fake, cases)
}

func TestConfigExportAndTable(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/nacos/v3/admin/cs/config/export":
			w.Header().Set("Content-Type", "application/octet-stream")
			_, _ = w.Write([]byte("ZIPDATA"))
		case "/nacos/v3/admin/cs/history/configs":
			okData(w, `[{"dataId":"a","groupName":"G","type":"yaml","md5":"m1","appName":"app"},{"dataId":"b","groupName":"G2","type":"text","md5":"m2","appName":""}]`)
		default:
			okData(w, `{}`)
		}
	})
	outFile := filepath.Join(t.TempDir(), "out.zip")
	res := runCLI(t, []string{"--server", serverURL(fake), "config", "export", "--ids", "1,2", "--group", "G", "-o", outFile})
	if res.code != 0 {
		t.Fatalf("export exit=%d stderr=%s", res.code, res.stderr)
	}
	if strings.TrimSpace(res.stdout) != outFile {
		t.Errorf("stdout = %q, want path %q", res.stdout, outFile)
	}
	data, err := os.ReadFile(outFile)
	if err != nil || string(data) != "ZIPDATA" {
		t.Errorf("file = %q, err=%v", data, err)
	}
	req := fake.last()
	if req.Method != "GET" || req.Path != "/nacos/v3/admin/cs/config/export" {
		t.Errorf("request = %s %s", req.Method, req.Path)
	}
	if !strings.Contains(req.Query, "ids=1%2C2") || !strings.Contains(req.Query, "groupName=G") || !strings.Contains(req.Query, "namespaceId=public") {
		t.Errorf("query = %q", req.Query)
	}

	// binary without -o is a usage error and sends no request
	before := len(fake.reqs())
	res = runCLI(t, []string{"--server", serverURL(fake), "config", "export"})
	if res.code != 2 || !strings.Contains(res.stderr, "binary response requires -o/--output") {
		t.Errorf("export without -o: code=%d stderr=%q", res.code, res.stderr)
	}
	if len(fake.reqs()) != before {
		t.Errorf("export without -o should not send a request")
	}

	// table columns
	res = runCLI(t, []string{"--server", serverURL(fake), "config", "list", "--format", "table"})
	if res.code != 0 {
		t.Fatalf("table exit=%d stderr=%s", res.code, res.stderr)
	}
	lines := strings.Split(strings.TrimSpace(res.stdout), "\n")
	if len(lines) != 3 {
		t.Fatalf("table lines = %q", res.stdout)
	}
	for _, h := range []string{"dataId", "groupName", "type", "md5", "appName"} {
		if !strings.Contains(lines[0], h) {
			t.Errorf("header %q missing %q", lines[0], h)
		}
	}
	if !strings.Contains(lines[1], "a") || !strings.Contains(lines[1], "yaml") || !strings.Contains(lines[2], "G2") {
		t.Errorf("table rows = %q", res.stdout)
	}
}

func TestNamingCommandsRequests(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	cases := []reqCase{
		{"service list", []string{"service", "list", "--page", "1", "--page-size", "20", "--group-name-param", "g"}, "GET", "/nacos/v3/admin/ns/service/list", map[string]string{"pageNo": "1", "pageSize": "20", "groupNameParam": "g", "namespaceId": "public"}, nil, "", "", false, true},
		{"service get", []string{"service", "get", "svc", "--group", "G"}, "GET", "/nacos/v3/admin/ns/service", map[string]string{"serviceName": "svc", "groupName": "G", "namespaceId": "public"}, nil, "", "", false, true},
		{"service create", []string{"service", "create", "svc", "--group", "G", "--metadata", `{"a":"b"}`, "--protect-threshold", "0.5", "--ephemeral"}, "POST", "/nacos/v3/admin/ns/service", nil, map[string]string{"namespaceId": "public", "groupName": "G", "serviceName": "svc", "metadata": `{"a":"b"}`, "protectThreshold": "0.5", "ephemeral": "true"}, "", "", false, false},
		{"service update", []string{"service", "update", "svc", "--group", "G", "--selector", `{"type":"none"}`}, "PUT", "/nacos/v3/admin/ns/service", nil, map[string]string{"serviceName": "svc", "groupName": "G", "selector": `{"type":"none"}`}, "", "", false, false},
		{"service delete", []string{"service", "delete", "svc", "--group", "G"}, "DELETE", "/nacos/v3/admin/ns/service", map[string]string{"serviceName": "svc", "groupName": "G", "namespaceId": "public"}, nil, "", "", false, true},
		{"service subscribers", []string{"service", "subscribers", "svc", "--group", "G", "--aggregation=false"}, "GET", "/nacos/v3/admin/ns/service/subscribers", map[string]string{"serviceName": "svc", "groupName": "G", "aggregation": "false", "namespaceId": "public"}, nil, "", "", false, true},
		{"instance list", []string{"instance", "list", "svc", "--group", "G", "--cluster-name", "c1", "--healthy-only"}, "GET", "/nacos/v3/admin/ns/instance/list", map[string]string{"serviceName": "svc", "groupName": "G", "clusterName": "c1", "healthyOnly": "true", "namespaceId": "public"}, nil, "", "", false, true},
		{"instance get", []string{"instance", "get", "svc", "1.2.3.4", "8080", "--group", "G"}, "GET", "/nacos/v3/admin/ns/instance", map[string]string{"serviceName": "svc", "ip": "1.2.3.4", "port": "8080", "groupName": "G", "namespaceId": "public"}, nil, "", "", false, true},
		{"instance register", []string{"instance", "register", "svc", "1.2.3.4", "8080", "--group", "G", "--weight", "2", "--metadata", `{"k":"v"}`}, "POST", "/nacos/v3/admin/ns/instance", nil, map[string]string{"serviceName": "svc", "ip": "1.2.3.4", "port": "8080", "groupName": "G", "weight": "2", "metadata": `{"k":"v"}`, "namespaceId": "public"}, "", "", false, false},
		{"instance deregister", []string{"instance", "deregister", "svc", "1.2.3.4", "8080", "--group", "G"}, "DELETE", "/nacos/v3/admin/ns/instance", map[string]string{"serviceName": "svc", "ip": "1.2.3.4", "port": "8080", "groupName": "G", "namespaceId": "public"}, nil, "", "", false, true},
		{"instance update", []string{"instance", "update", "svc", "1.2.3.4", "8080", "--healthy=false"}, "PUT", "/nacos/v3/admin/ns/instance", nil, map[string]string{"serviceName": "svc", "ip": "1.2.3.4", "port": "8080", "healthy": "false"}, "", "", false, false},
		{"instance partial-update", []string{"instance", "partial-update", "svc", "1.2.3.4", "8080", "--weight", "3"}, "PUT", "/nacos/v3/admin/ns/instance/partial", nil, map[string]string{"serviceName": "svc", "ip": "1.2.3.4", "port": "8080", "weight": "3"}, "", "", false, false},
		{"instance update-metadata", []string{"instance", "update-metadata", "svc", "--group", "G", "--metadata", `{"k":"v"}`, "--instances", `[{"ip":"1.2.3.4","port":8080}]`}, "PUT", "/nacos/v3/admin/ns/instance/metadata/batch", nil, map[string]string{"serviceName": "svc", "groupName": "G", "metadata": `{"k":"v"}`, "instances": `[{"ip":"1.2.3.4","port":8080}]`}, "", "", false, false},
		{"instance delete-metadata", []string{"instance", "delete-metadata", "svc", "--group", "G", "--metadata", `{"k":"v"}`}, "DELETE", "/nacos/v3/admin/ns/instance/metadata/batch", map[string]string{"serviceName": "svc", "groupName": "G", "metadata": `{"k":"v"}`}, nil, "", "", false, true},
		{"client list", []string{"client", "list"}, "GET", "/nacos/v3/admin/ns/client/list", nil, nil, "", "", false, true},
		{"client get", []string{"client", "get", "cid"}, "GET", "/nacos/v3/admin/ns/client", map[string]string{"clientId": "cid"}, nil, "", "", false, true},
	}
	assertReqCases(t, fake, cases)
}

func TestNamingTableAndDryRun(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/nacos/v3/admin/ns/client/list":
			okData(w, `["c1","c2"]`)
		case "/nacos/v3/admin/ns/instance/list":
			okData(w, `[{"ip":"1.1.1.1","port":80,"clusterName":"DEFAULT","healthy":true,"enabled":true,"weight":1,"serviceName":"svc"}]`)
		default:
			okData(w, `{}`)
		}
	})
	res := runCLI(t, []string{"--server", serverURL(fake), "--format", "table", "client", "list"})
	if res.code != 0 || !strings.Contains(res.stdout, "clientId") || !strings.Contains(res.stdout, "c1") || !strings.Contains(res.stdout, "c2") {
		t.Errorf("client table = %q (code %d, stderr %s)", res.stdout, res.code, res.stderr)
	}
	res = runCLI(t, []string{"--server", serverURL(fake), "--format", "table", "instance", "list", "svc"})
	if res.code != 0 {
		t.Fatalf("instance table exit=%d stderr=%s", res.code, res.stderr)
	}
	for _, want := range []string{"ip", "port", "clusterName", "healthy", "enabled", "weight", "1.1.1.1"} {
		if !strings.Contains(res.stdout, want) {
			t.Errorf("instance table missing %q: %q", want, res.stdout)
		}
	}
	// delete commands support --dry-run and do not send requests
	before := len(fake.reqs())
	for _, args := range [][]string{
		{"namespace", "delete", "dev", "--dry-run"},
		{"config", "delete", "my-data", "--group", "G", "--dry-run"},
		{"config", "batch-delete", "--ids", "1,2", "--dry-run"},
		{"config", "gray", "delete", "my-data", "--group", "G", "--gray-name", "b", "--dry-run"},
		{"service", "delete", "svc", "--dry-run"},
		{"instance", "deregister", "svc", "1.2.3.4", "8080", "--dry-run"},
		{"instance", "delete-metadata", "svc", "--metadata", `{}`, "--dry-run"},
	} {
		res := runCLI(t, append([]string{"--server", serverURL(fake)}, args...))
		if res.code != 0 || !strings.Contains(res.stdout, "method:") {
			t.Errorf("dry-run %v: code=%d stdout=%q stderr=%q", args, res.code, res.stdout, res.stderr)
		}
	}
	if len(fake.reqs()) != before {
		t.Errorf("dry-run commands sent %d requests", len(fake.reqs())-before)
	}
}

func TestPaginationAll(t *testing.T) {
	pages := map[string]string{
		"1": `{"totalCount":5,"pageNumber":1,"pagesAvailable":3,"pageItems":[{"name":"a"},{"name":"b"}]}`,
		"2": `{"totalCount":5,"pageNumber":2,"pagesAvailable":3,"pageItems":[{"name":"c"},{"name":"d"}]}`,
		"3": `{"totalCount":5,"pageNumber":3,"pagesAvailable":3,"pageItems":[{"name":"e"}]}`,
	}
	var pageRequests []string
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		switch r.URL.Path {
		case "/nacos/v3/admin/ns/service/list":
			p := r.URL.Query().Get("pageNo")
			pageRequests = append(pageRequests, p+"|"+r.URL.Query().Get("pageSize"))
			okData(w, pages[p])
		case "/nacos/v3/admin/cs/config/list":
			okData(w, `{"totalCount":1,"pageNumber":1,"pagesAvailable":1,"pageItems":[{"dataId":"d1"}]}`)
		default:
			okData(w, `{}`)
		}
	})
	res := runCLI(t, []string{"--server", serverURL(fake), "service", "list", "--all", "--page-size", "2", "--format", "json"})
	if res.code != 0 {
		t.Fatalf("--all exit=%d stderr=%s", res.code, res.stderr)
	}
	if strings.TrimSpace(res.stdout) != `[{"name":"a"},{"name":"b"},{"name":"c"},{"name":"d"},{"name":"e"}]` {
		t.Errorf("merged = %q", res.stdout)
	}
	if len(pageRequests) != 3 || pageRequests[0] != "1|2" || pageRequests[1] != "2|2" || pageRequests[2] != "3|2" {
		t.Errorf("page requests = %v", pageRequests)
	}
	// --all with --page is a usage error
	res = runCLI(t, []string{"--server", serverURL(fake), "service", "list", "--all", "--page", "2"})
	if res.code != 2 || !strings.Contains(res.stderr, "--all cannot be combined with --page") {
		t.Errorf("--all --page: code=%d stderr=%q", res.code, res.stderr)
	}
	// single page still outputs the Page object unchanged
	res = runCLI(t, []string{"--server", serverURL(fake), "config", "search", "--config-detail", "x", "--format", "json"})
	if res.code != 0 || !strings.Contains(res.stdout, `"pageItems":[{"dataId":"d1"}]`) || !strings.Contains(res.stdout, `"totalCount":1`) {
		t.Errorf("single page = %q (code %d, stderr %s)", res.stdout, res.code, res.stderr)
	}
	// --all default page size
	pageRequests = nil
	res = runCLI(t, []string{"--server", serverURL(fake), "service", "list", "--all", "--format", "json"})
	if res.code != 0 {
		t.Fatalf("--all default exit=%d stderr=%s", res.code, res.stderr)
	}
	if len(pageRequests) != 3 || pageRequests[0] != "1|100" {
		t.Errorf("default page size requests = %v", pageRequests)
	}
}

func TestJSONFlagFileAndStdin(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) { okData(w, `{}`) })
	dir := t.TempDir()
	writeFile(t, dir, "meta.json", "{\n  \"version\": \"1.0\"\n}\n", 0o644)
	// @file relative to App.Dir
	res := runCLI(t, []string{"--server", serverURL(fake), "service", "update", "svc", "--metadata", "@meta.json"}, runOpts{dir: dir})
	if res.code != 0 {
		t.Fatalf("@file exit=%d stderr=%s", res.code, res.stderr)
	}
	body := fake.last().Body
	if !strings.Contains(body, `metadata=%7B%22version%22%3A%221.0%22%7D`) && !strings.Contains(body, `metadata={"version":"1.0"}`) {
		t.Errorf("form body = %q", body)
	}
	// - reads stdin
	res = runCLI(t, []string{"--server", serverURL(fake), "service", "update", "svc", "--metadata", "-"}, runOpts{stdin: `{"k": 1}`})
	if res.code != 0 {
		t.Fatalf("stdin exit=%d stderr=%s", res.code, res.stderr)
	}
	if !strings.Contains(fake.last().Body, `metadata=%7B%22k%22%3A1%7D`) {
		t.Errorf("form body = %q", fake.last().Body)
	}
	// invalid JSON -> usage error, no request
	before := len(fake.reqs())
	res = runCLI(t, []string{"--server", serverURL(fake), "service", "update", "svc", "--metadata", "{bad"})
	if res.code != 2 || !strings.Contains(res.stderr, "invalid JSON for --metadata") {
		t.Errorf("invalid json: code=%d stderr=%q", res.code, res.stderr)
	}
	res = runCLI(t, []string{"--server", serverURL(fake), "service", "update", "svc", "--metadata", "@missing.json"})
	if res.code != 2 || !strings.Contains(res.stderr, "cannot read JSON for --metadata") {
		t.Errorf("missing json file: code=%d stderr=%q", res.code, res.stderr)
	}
	if len(fake.reqs()) != before {
		t.Errorf("invalid JSON flags should not send requests")
	}
}

func TestNotFoundHint(t *testing.T) {
	fake := newFakeNacos(t, func(w http.ResponseWriter, r *http.Request, body []byte) {
		writeJSON(w, 200, `{"code":20004,"message":"config data not exist","data":null}`)
	})
	res := runCLI(t, []string{"--server", serverURL(fake), "config", "get", "nope", "--group", "G"})
	if res.code != 1 || !strings.Contains(res.stderr, "error: business: config data not exist") {
		t.Fatalf("code=%d stderr=%q", res.code, res.stderr)
	}
	if !strings.Contains(res.stderr, "nacos-admin config list") {
		t.Errorf("missing list hint: %q", res.stderr)
	}
}

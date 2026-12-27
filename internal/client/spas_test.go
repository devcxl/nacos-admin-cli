package client

import (
	"net/url"
	"testing"
)

func TestSignData(t *testing.T) {
	cases := []struct {
		tenant, group, ts, want string
	}{
		{"tenant", "group", "1", "tenant+group+1"},
		{"tenant", "", "1", "tenant+1"},
		{"", "group", "1", "group+1"},
		{"", "", "1", "1"},
		{"public", "DEFAULT_GROUP", "1700000000000", "DEFAULT_GROUP+1700000000000"},
		{"public", "", "1", "1"},
	}
	for _, c := range cases {
		if got := SignData(c.tenant, c.group, c.ts); got != c.want {
			t.Errorf("SignData(%q,%q,%q) = %q, want %q", c.tenant, c.group, c.ts, got, c.want)
		}
	}
}

func TestSignSpas(t *testing.T) {
	cases := []struct{ secret, data, want string }{
		{"secret", "DEFAULT_GROUP+1700000000000", "pIO4HpuG2n9bvX2yxNA9giMR79E="},
		{"sk", "tenant+group+1", "GumjzWS1tTHl8sUx3KTLGG8IlIo="},
		{"sk", "tenant+1", "GAbRdiSUOh7oyUi0qnRR5EH1tec="},
	}
	for _, c := range cases {
		if got := SignSpas(c.secret, c.data); got != c.want {
			t.Errorf("SignSpas(%q,%q) = %q, want %q", c.secret, c.data, got, c.want)
		}
	}
}

func TestSpasSignTarget(t *testing.T) {
	q := url.Values{}
	q.Set("namespaceId", "dev")
	q.Set("groupName", "G")
	if tenant, group := SpasSignTarget("/v3/admin/cs/config", q, "public"); tenant != "dev" || group != "G" {
		t.Errorf("config target = %q,%q", tenant, group)
	}
	q = url.Values{}
	if tenant, group := SpasSignTarget("/v3/admin/ai/skills", q, "public"); tenant != "public" || group != "DEFAULT_GROUP" {
		t.Errorf("ai target = %q,%q", tenant, group)
	}
	q = url.Values{}
	q.Set("namespaceId", "prod")
	if tenant, group := SpasSignTarget("/v3/admin/ai/skills", q, "public"); tenant != "prod" || group != "DEFAULT_GROUP" {
		t.Errorf("ai target with ns = %q,%q", tenant, group)
	}
	if tenant, group := SpasSignTarget("/v3/admin/core/namespace/list", url.Values{}, "public"); tenant != "public" || group != "" {
		t.Errorf("general target = %q,%q", tenant, group)
	}
}

func TestSpasHeaders(t *testing.T) {
	h := SpasHeaders("ak", "secret", "sts", "public", "DEFAULT_GROUP", 1700000000000)
	if h["timeStamp"] != "1700000000000" || h["Spas-AccessKey"] != "ak" || h["Spas-SecurityToken"] != "sts" {
		t.Errorf("headers = %v", h)
	}
	if h["Spas-Signature"] != "pIO4HpuG2n9bvX2yxNA9giMR79E=" {
		t.Errorf("signature = %q", h["Spas-Signature"])
	}
	h = SpasHeaders("ak", "sk", "", "t", "g", 1)
	if _, ok := h["Spas-SecurityToken"]; ok {
		t.Errorf("security token should be omitted: %v", h)
	}
}

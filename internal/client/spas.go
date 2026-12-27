package client

import (
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"
)

// SignData builds the SPAS signData string:
//
//	tenant + "+" + group + "+" + timeStamp  (both non-empty)
//	tenant + "+" + timeStamp                 (only tenant)
//	group + "+" + timeStamp                  (only group)
//	timeStamp                                (neither)
//
// "public" namespace is normalized to an empty tenant.
func SignData(tenant, group, timeStamp string) string {
	if tenant == "public" {
		tenant = ""
	}
	switch {
	case tenant != "" && group != "":
		return tenant + "+" + group + "+" + timeStamp
	case tenant != "":
		return tenant + "+" + timeStamp
	case group != "":
		return group + "+" + timeStamp
	default:
		return timeStamp
	}
}

// SignSpas computes Base64(HMAC-SHA1(secretKey, signData)).
func SignSpas(secretKey, signData string) string {
	mac := hmac.New(sha1.New, []byte(secretKey))
	mac.Write([]byte(signData))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

// SpasSignTarget returns the tenant and group used to sign a request.
//
// Rules (see docs/research/auth-facts.md):
//   - /v3/admin/cs/config*: tenant=namespaceId, group=groupName
//   - /v3/admin/ai/*: tenant=namespaceId (public normalized to empty),
//     group=DEFAULT_GROUP
//   - other /v3/admin/* paths: tenant=namespaceId, group=groupName when
//     present. This last rule is an inference: MSE's server-side verification
//     for non-AI/non-config Admin paths is not publicly documented and must be
//     confirmed against a real MSE instance.
func SpasSignTarget(path string, query url.Values, defaultNamespace string) (tenant, group string) {
	tenant = query.Get("namespaceId")
	if tenant == "" {
		tenant = defaultNamespace
	}
	switch {
	case strings.HasPrefix(path, "/v3/admin/cs/config"):
		group = query.Get("groupName")
	case strings.HasPrefix(path, "/v3/admin/ai/"):
		group = "DEFAULT_GROUP"
	default:
		group = query.Get("groupName")
	}
	return tenant, group
}

// SpasHeaders returns the headers for one signed request.
func SpasHeaders(accessKey, secretKey, securityToken, tenant, group string, timeStampMs int64) map[string]string {
	ts := strconv.FormatInt(timeStampMs, 10)
	h := map[string]string{
		"timeStamp":      ts,
		"Spas-AccessKey": accessKey,
		"Spas-Signature": SignSpas(secretKey, SignData(tenant, group, ts)),
	}
	if securityToken != "" {
		h["Spas-SecurityToken"] = securityToken
	}
	return h
}

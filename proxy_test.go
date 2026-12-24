package main

// proxy_test.go — CDP 透传 query 剥离单元测试

import (
	"net/http"
	"testing"
)

func TestStripTokenQuery(t *testing.T) {
	// 带 token 与其他 query：token 剥离，其余参数保留
	req, _ := http.NewRequest("GET", "/agent-1/devtools/page/ABC?token=secret&foo=bar", nil)
	stripTokenQuery(req)
	if got := req.URL.Query().Get("token"); got != "" {
		t.Errorf("token not stripped: %q", got)
	}
	if got := req.URL.Query().Get("foo"); got != "bar" {
		t.Errorf("other query lost: foo=%q", got)
	}
	if got := req.URL.RawQuery; got != "foo=bar" {
		t.Errorf("RawQuery=%q, want foo=bar", got)
	}

	// 无 query：不 panic、保持空
	req2, _ := http.NewRequest("GET", "/agent-1/json/list", nil)
	stripTokenQuery(req2)
	if req2.URL.RawQuery != "" {
		t.Errorf("expected empty RawQuery, got %q", req2.URL.RawQuery)
	}

	// 仅 token：剥离后 RawQuery 为空
	req3, _ := http.NewRequest("GET", "/agent-1/devtools/page/ABC?token=secret", nil)
	stripTokenQuery(req3)
	if req3.URL.RawQuery != "" {
		t.Errorf("expected empty RawQuery after sole token, got %q", req3.URL.RawQuery)
	}
}

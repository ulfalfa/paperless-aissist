package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func newProxy(t *testing.T, group string) *ProxyConfig {
	t.Helper()
	p, err := ParseProxyConfig("Remote-User", "Remote-Groups", group, "10.0.0.0/8, 192.168.1.5")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func do(p *ProxyConfig, path, remote string, headers map[string]string) int {
	h := p.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }))
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = remote
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code
}

func TestParseProxyConfigErrors(t *testing.T) {
	cases := []struct{ user, groups, group, proxies string }{
		{"", "Remote-Groups", "", "10.0.0.1"},
		{"Remote-User", "", "", ""},
		{"Remote-User", "", "", "not-an-ip"},
		{"Remote-User", "", "admins", "10.0.0.1"},
	}
	for _, c := range cases {
		if _, err := ParseProxyConfig(c.user, c.groups, c.group, c.proxies); err == nil {
			t.Errorf("want error for %+v", c)
		}
	}
}

func TestProxyMiddleware(t *testing.T) {
	user := map[string]string{"Remote-User": "ulf"}
	cases := []struct {
		name    string
		group   string
		path    string
		remote  string
		headers map[string]string
		want    int
	}{
		{"trusted with user", "", "/chat", "10.1.2.3:5555", user, 200},
		{"trusted single IP", "", "/chat", "192.168.1.5:1", user, 200},
		{"untrusted peer with forged header", "", "/chat", "203.0.113.9:1", user, 403},
		{"trusted without user", "", "/chat", "10.1.2.3:1", nil, 401},
		{"group required, missing", "admins", "/chat", "10.1.2.3:1", user, 403},
		{"group required, present", "admins", "/chat", "10.1.2.3:1", map[string]string{"Remote-User": "ulf", "Remote-Groups": "users, admins"}, 200},
		{"mcp exempt", "", "/mcp", "203.0.113.9:1", nil, 200},
		{"mcp subpath exempt", "", "/mcp/x", "203.0.113.9:1", nil, 200},
		{"files exempt", "", "/files/abc", "203.0.113.9:1", nil, 200},
		{"webhook exempt", "", "/api/webhook", "203.0.113.9:1", nil, 200},
		{"login page not exempt", "", "/login", "203.0.113.9:1", nil, 403},
	}
	for _, c := range cases {
		if got := do(newProxy(t, c.group), c.path, c.remote, c.headers); got != c.want {
			t.Errorf("%s: got %d, want %d", c.name, got, c.want)
		}
	}
}

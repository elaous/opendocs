//go:build !(js && wasm)

package nginxconf

import (
	"os"
	"strings"
	"testing"
)

func TestMatchFollowsNginxPrecedence(t *testing.T) {
	src, err := os.ReadFile("../../nginx.conf")
	if err != nil {
		t.Fatal(err)
	}
	c, err := Parse(string(src))
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{
		"/main.wasm":    `\.wasm$`,
		"/app.js":       `\.(js|css|gz)$`,
		"/main.wasm.gz": `\.(js|css|gz)$`,
		"/":             "/",
		"/index.html":   "/",
		"/d/report":     "/",
		"/sandbox.html": `(^|/)sandbox\.html$`,
		"/static/a.css": `\.(js|css|gz)$`,
	} {
		l := c.Match(path)
		if l == nil || l.Pattern != want {
			t.Errorf("%s matched %+v; want %q", path, l, want)
		}
	}
}

func TestParseReadsHeadersAndSkipsComments(t *testing.T) {
	c, err := Parse(`server {
  location / {
    # add_header X-Hidden "no";
    add_header Content-Security-Policy "script-src 'self'" always;
    types { text/plain txt; }
    add_header Cache-Control "no-cache";
  }
  location ^~ /api/ { add_header X-A "a \"b\""; }
}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Match("/").Header("content-security-policy"); got != "script-src 'self'" {
		t.Errorf("csp = %q", got)
	}
	if got := c.Match("/").Header("X-Hidden"); got != "" {
		t.Errorf("a commented header was read: %q", got)
	}
	if got := c.Match("/api/x").Header("X-A"); got != `a "b"` {
		t.Errorf("escaped quotes: %q", got)
	}
	if _, err := Parse("server {\n  location / {\n"); err == nil || !strings.Contains(err.Error(), "not closed") {
		t.Errorf("unclosed block: %v", err)
	}
	if _, err := Parse("server {\n  location / {\n    add_header X-A 'a';\n  }\n}"); err == nil || !strings.Contains(err.Error(), "add_header") {
		t.Errorf("an unquoted header was accepted: %v", err)
	}
	if _, err := Parse("server {\n}"); err == nil {
		t.Error("no locations was accepted")
	}
}

func TestEveryLocationOfNginxConfCarriesAPolicy(t *testing.T) {
	src, _ := os.ReadFile("../../nginx.conf")
	c, err := Parse(string(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range c.Locations {
		if strings.Contains(l.Pattern, "sandbox") {
			continue
		}
		if !strings.Contains(l.Header("Content-Security-Policy"), "script-src") {
			t.Errorf("%s has no script-src", l.Pattern)
		}
	}
}

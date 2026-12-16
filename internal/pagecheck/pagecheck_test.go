package pagecheck

import (
	"encoding/json"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
)

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestBaseHrefStaysOnTheOrigin(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node is not installed")
	}
	html := read(t, "../../cmd/opendocs/index.html")
	script := regexp.MustCompile(`(?s)<script>(.*?document\.write.*?)</script>`).FindStringSubmatch(html)
	if script == nil {
		t.Fatal("no inline script with document.write in index.html")
	}
	paths := []string{"/", "/d/x", "/d/x/", "//evil.example/d/x", "///evil.example/d/x", "//evil.example/", "/app/f/x", "//evil.example/app/d/x/"}
	in, _ := json.Marshal(map[string]any{"body": script[1], "paths": paths})
	harness := `const {body, paths} = JSON.parse(require("fs").readFileSync(0, "utf8"));
const out = paths.map((p) => { let w = ""; new Function("location", "document", body)({pathname: p}, {write: (s) => { w += s; }}); return w; });
console.log(JSON.stringify(out));`
	cmd := exec.Command(node, "-e", harness)
	cmd.Stdin = strings.NewReader(string(in))
	raw, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"/": "/", "/d/x": "/", "/d/x/": "/", "/app/f/x": "/app/",
		"//evil.example/d/x": "/evil.example/", "///evil.example/d/x": "/evil.example/",
		"//evil.example/": "/evil.example/", "//evil.example/app/d/x/": "/evil.example/app/",
	}
	for i, p := range paths {
		if exp := `<base href="` + want[p] + `">`; got[i] != exp {
			t.Errorf("path %q wrote %q; want %q", p, got[i], exp)
		}
	}
}

func TestNginxSendsSecurityHeadersFromEveryLocation(t *testing.T) {
	conf := read(t, "../../nginx.conf")
	if !strings.Contains(conf, "server_tokens off;") {
		t.Error("server_tokens is not off")
	}
	blocks := regexp.MustCompile(`(?m)^  location [^\n]*\{\n(?s:.*?)^  \}`).FindAllString(conf, -1)
	if len(blocks) < 3 {
		t.Fatalf("found %d location blocks", len(blocks))
	}
	for _, b := range blocks {
		name := strings.SplitN(b, "\n", 2)[0]
		if strings.Contains(name, `sandbox\.html`) {
			continue
		}
		if !strings.Contains(b, "# Hosted voice runtime") || !strings.Contains(b, "#   script-src 'self' https://voices.example.com ") {
			t.Errorf("%s lacks the commented script-src example", name)
		}
		b = regexp.MustCompile(`(?m)^\s*#.*\n`).ReplaceAllString(b, "")
		for _, need := range []string{
			"add_header Content-Security-Policy ", "script-src 'self' 'sha256-", "base-uri 'self'",
			"object-src 'none'", "frame-ancestors 'none'", `add_header X-Content-Type-Options "nosniff" always`,
			"add_header Referrer-Policy ", `add_header Cache-Control "no-cache"`,
		} {
			if !strings.Contains(b, need) {
				t.Errorf("%s lacks %s", name, need)
			}
		}
		if strings.Contains(b, "unsafe-eval'") && !strings.Contains(b, "wasm-unsafe-eval'") {
			t.Errorf("%s allows unsafe-eval", name)
		}
	}
}

func TestSandboxFrameHasItsOwnPolicyAndGuard(t *testing.T) {
	conf := read(t, "../../nginx.conf")
	loc := regexp.MustCompile(`(?m)^  location [^\n]*sandbox[^\n]*\{\n(?s:.*?)^  \}`).FindString(conf)
	if loc == "" {
		t.Fatal("nginx.conf has no sandbox.html location")
	}
	for _, need := range []string{
		`add_header Content-Security-Policy "sandbox allow-scripts; default-src 'none'; script-src 'unsafe-inline'; form-action 'none'; base-uri 'none'; frame-ancestors 'self'`,
		`add_header X-Content-Type-Options "nosniff" always`, "add_header Referrer-Policy ", `add_header Cache-Control "no-cache"`,
	} {
		if !strings.Contains(loc, need) {
			t.Errorf("the sandbox location lacks %s", need)
		}
	}
	page := read(t, "../../cmd/opendocs/static/sandbox.html")
	for _, need := range []string{`self.origin!=="null"||parent===self`, `content="default-src 'none'; script-src 'unsafe-inline'; form-action 'none'; base-uri 'none'"`, `op:"ready"`} {
		if !strings.Contains(page, need) {
			t.Errorf("sandbox.html lacks %s", need)
		}
	}
	if strings.Count(read(t, "../../Makefile"), "wasmdist -shell sandbox.html,boot.js") != 2 || !strings.Contains(read(t, "../../Dockerfile"), "wasmdist -brotli off -shell sandbox.html,boot.js") {
		t.Error("make dist, make serve and the Dockerfile must keep sandbox.html and boot.js in the service worker")
	}
}

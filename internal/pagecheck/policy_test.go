package pagecheck

import (
	"crypto/sha256"
	"encoding/base64"
	"flag"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/elaous/opendocs/encstore"
	"github.com/elaous/opendocs/internal/nginxconf"
	"golang.org/x/net/html"
)

var update = flag.Bool("update", false, "rewrite the script-src hashes in nginx.conf")

var headerPolicy = regexp.MustCompile(`(add_header Content-Security-Policy ")script-src 'self'[^;"]*'wasm-unsafe-eval'`)

func sha256Source(text string) string {
	sum := sha256.Sum256([]byte(text))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

func inlineScriptTexts(t *testing.T, page, name string) []string {
	t.Helper()
	var out []string
	z := html.NewTokenizer(strings.NewReader(page))
	inline := false
	for {
		switch z.Next() {
		case html.ErrorToken:
			return out
		case html.StartTagToken, html.SelfClosingTagToken:
			tok := z.Token()
			inline = false
			for _, a := range tok.Attr {
				if strings.HasPrefix(a.Key, "on") {
					t.Errorf("%s: <%s> has the event-handler attribute %s, which the page policy blocks", name, tok.Data, a.Key)
				}
				if strings.HasPrefix(strings.ToLower(strings.TrimSpace(a.Val)), "javascript:") {
					t.Errorf("%s: <%s %s> holds a javascript: URL, which the page policy blocks", name, tok.Data, a.Key)
				}
			}
			if tok.Data == "script" {
				inline = true
				for _, a := range tok.Attr {
					if a.Key == "src" {
						inline = false
					}
				}
			}
		case html.TextToken:
			if inline {
				out = append(out, string(z.Raw()))
				inline = false
			}
		case html.EndTagToken:
			inline = false
		}
	}
}

func expectedScriptSrc(t *testing.T) string {
	t.Helper()
	index := inlineScriptTexts(t, read(t, "../../cmd/opendocs/index.html"), "index.html")
	sheet := inlineScriptTexts(t, string(encstore.RecoverySheet(encstore.SheetText{}, "label", "secret", "fingerprint")), "the recovery sheet")
	if len(index) != 1 || len(sheet) != 1 {
		t.Fatalf("expected one inline script in index.html and one in the recovery sheet; found %d and %d", len(index), len(sheet))
	}
	return "script-src 'self' " + sha256Source(index[0]) + " " + sha256Source(sheet[0]) + " 'wasm-unsafe-eval'"
}

func TestPagePolicyHashesMatchTheInlineScripts(t *testing.T) {
	want := expectedScriptSrc(t)
	if *update {
		conf := headerPolicy.ReplaceAllString(read(t, "../../nginx.conf"), `${1}`+want)
		if err := os.WriteFile("../../nginx.conf", []byte(conf), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	conf, err := nginxconf.Parse(read(t, "../../nginx.conf"))
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for _, l := range conf.Locations {
		if strings.Contains(l.Pattern, "sandbox") {
			continue
		}
		checked++
		policy := l.Header("Content-Security-Policy")
		if !strings.HasPrefix(policy, want+";") {
			t.Errorf("%s sends %q; want it to start with %q (go test ./internal/pagecheck -update)", l.Pattern, policy, want)
		}
		if strings.Contains(policy, "unsafe-inline") {
			t.Errorf("%s allows 'unsafe-inline'", l.Pattern)
		}
	}
	if checked < 3 {
		t.Errorf("checked %d page locations; want at least 3", checked)
	}
}

func TestInlineScriptCheckSeesEveryForm(t *testing.T) {
	for _, page := range []string{`<SCRIPT>a()</SCRIPT><script>b()</script>`, `<script data-src="x">a()</script><script>b()</script>`} {
		if got := inlineScriptTexts(t, page, "page"); len(got) != 2 {
			t.Errorf("%q: found %d inline scripts; want 2", page, len(got))
		}
	}
}

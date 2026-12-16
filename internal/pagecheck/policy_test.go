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
)

var update = flag.Bool("update", false, "rewrite the script-src hashes in nginx.conf")

var (
	inlineScript  = regexp.MustCompile(`(?s)<script([^>]*)>(.*?)</script>`)
	eventHandler  = regexp.MustCompile(`(?i)\son[a-z]+\s*=`)
	headerPolicy  = regexp.MustCompile(`(add_header Content-Security-Policy ")script-src 'self'[^;"]*'wasm-unsafe-eval'`)
	commentedLine = regexp.MustCompile(`(?m)^\s*#.*\n`)
)

func sha256Source(text string) string {
	sum := sha256.Sum256([]byte(text))
	return "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
}

func inlineScriptTexts(t *testing.T, page, name string) []string {
	t.Helper()
	var out []string
	for _, m := range inlineScript.FindAllStringSubmatch(page, -1) {
		if !strings.Contains(m[1], "src=") {
			out = append(out, m[2])
		}
	}
	if eventHandler.MatchString(page) {
		t.Errorf("%s has an inline event-handler attribute, which the page policy blocks", name)
	}
	return out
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
	conf := read(t, "../../nginx.conf")
	if *update {
		conf = headerPolicy.ReplaceAllString(conf, `${1}`+want)
		if err := os.WriteFile("../../nginx.conf", []byte(conf), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	blocks := regexp.MustCompile(`(?m)^  location [^\n]*\{\n(?s:.*?)^  \}`).FindAllString(conf, -1)
	checked := 0
	for _, b := range blocks {
		name := strings.SplitN(b, "\n", 2)[0]
		if strings.Contains(name, `sandbox\.html`) {
			continue
		}
		checked++
		b = commentedLine.ReplaceAllString(b, "")
		if !strings.Contains(b, `"`+want+";") {
			t.Errorf("%s does not send %q; run go test ./internal/pagecheck -update", name, want)
		}
		if strings.Contains(b, "unsafe-inline") {
			t.Errorf("%s allows 'unsafe-inline'", name)
		}
	}
	if checked < 3 {
		t.Errorf("checked %d page locations; want at least 3", checked)
	}
}

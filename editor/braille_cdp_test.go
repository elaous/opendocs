//go:build cdp

package editor

// braille_cdp_test.go is the chromedp port of e2e/verify_braille.ts --
// see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestBrailleEndToEndCDP mirrors verify_braille.ts: with no Braille
// backend configured, File > Export > Braille explains why instead of
// attempting anything; with a (mocked) backend configured, the real
// download comes back as document.brf with the mocked backend's own
// translated content, and the request sent to it carries the
// document's own plain text.
func TestBrailleEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")

	// --- With no backend configured, File > Export > Braille explains
	// why instead of attempting anything. ---
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-export-btn", chromedp.ByID),
		chromedp.Click("#file-menu-export-brf", chromedp.ByID),
		chromedp.Sleep(200*time.Millisecond),
	); err != nil {
		t.Fatalf("exporting Braille with no backend configured: %v", err)
	}
	msg := ed.lastDialogMessage()
	checkCDP(t, strings.Contains(msg, "Braille backend"), "expected a nudge to configure a Braille backend, got %q", msg)

	// --- Configure a (mocked) gojiberry/brailleserver. ---
	type translateReq struct {
		Text string `json:"text"`
	}
	var requests []translateReq
	var mu sync.Mutex
	routeFuncCDP(t, ed, "*fakebrailleserver.test/translate*", func(method, _, postData string) (routeResponseCDP, bool) {
		if method == "POST" {
			var req translateReq
			if err := json.Unmarshal([]byte(postData), &req); err == nil {
				mu.Lock()
				requests = append(requests, req)
				mu.Unlock()
			}
		}
		return routeResponseCDP{Status: 200, ContentType: "application/json", Body: `{"braille": ",hello world"}`}, true
	})

	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	setInputValueCDP(t, ed, "#settings-braille-backend-url", "https://fakebrailleserver.test")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}

	enableDownloadsCDP(t, ed)
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-export-btn", chromedp.ByID),
		chromedp.Click("#file-menu-export-brf", chromedp.ByID),
	); err != nil {
		t.Fatalf("exporting Braille: %v", err)
	}
	dl := awaitDownloadCDP(t, ed, 15*time.Second)

	checkCDP(t, dl.SuggestedFilename == "document.brf", "suggestedFilename = %q, want document.brf", dl.SuggestedFilename)
	content, err := os.ReadFile(dl.Path)
	if err != nil {
		t.Fatalf("reading downloaded file %s: %v", dl.Path, err)
	}
	checkCDP(t, string(content) == ",hello world", "downloaded .brf content = %q, want the mocked backend's own translated braille verbatim", string(content))

	mu.Lock()
	n := len(requests)
	var got string
	if n > 0 {
		got = requests[0].Text
	}
	mu.Unlock()
	checkCDP(t, n == 1, "expected exactly one /translate request, got %d", n)
	checkCDP(t, strings.TrimSpace(got) == "hello world",
		`expected the request's own text to be the document's plain text "hello world" (ExportText's own trailing newline aside), got %q`, got)

	// --- Reset the backend URL back to unconfigured. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	setInputValueCDP(t, ed, "#settings-braille-backend-url", "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("resetting Settings: %v", err)
	}

	reportCDP(t, ed)
}

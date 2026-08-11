//go:build cdp

package editor

// print_cdp_test.go is the chromedp port of e2e/verify_print.ts -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestPrintEndToEndCDP mirrors verify_print.ts: types content, stubs
// window.open the same way the original script does (headless
// Chromium can't actually spawn a popup tab), triggers File > Print,
// and confirms the captured URL is a blob: URL whose own content
// starts with the %PDF- magic bytes.
func TestPrintEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")

	b := canvasBoxCDP(t, ed)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Printable content")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("settling after typing: %v", err)
	}

	stubJS := `window.__printedURL = null; window.open = (url) => { window.__printedURL = String(url); return null; };`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(stubJS, nil)); err != nil {
		t.Fatalf("stubbing window.open: %v", err)
	}

	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-print", chromedp.ByID),
	); err != nil {
		t.Fatalf("File > Print: %v", err)
	}

	var ready bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(`window.__printedURL !== null`, &ready, chromedp.WithPollingTimeout(10*time.Second))); err != nil {
		t.Fatalf("waiting for window.open to be called: %v", err)
	}

	var url string
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`window.__printedURL`, &url)); err != nil {
		t.Fatalf("reading __printedURL: %v", err)
	}
	checkCDP(t, strings.HasPrefix(url, "blob:"), "Print should open a blob: object URL, got %q", url)

	var isPDF bool
	pdfCheckJS := `(async () => {
		const resp = await fetch(` + "`" + `${window.__printedURL}` + "`" + `);
		const buf = await resp.arrayBuffer();
		return new TextDecoder().decode(new Uint8Array(buf.slice(0, 5))) === '%PDF-';
	})()`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(pdfCheckJS, &isPDF, awaitPromise)); err != nil {
		t.Fatalf("fetching/checking the printed blob: %v", err)
	}
	checkCDP(t, isPDF, "the opened blob should be a real PDF (starts with the %%PDF- magic bytes)")

	reportCDP(t, ed)
}

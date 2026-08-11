//go:build cdp

package editor

// selfhostedfonts_cdp_test.go is the chromedp port of
// e2e/verify_selfhostedfonts.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestSelfHostedFontsEndToEndCDP mirrors verify_selfhostedfonts.ts: no
// request to fonts.googleapis.com/fonts.gstatic.com ever fires (the
// one default-on third-party network call task #173 removed), every
// vendored font file under assets/fonts/ is actually served with real
// content, and a real toolbar icon glyph renders with a nonzero width
// -- removing the leak shouldn't mean silently breaking the icons.
//
// launchEditorCDP's own network-request capture (ed.snapshotRequests,
// via the Network domain, enabled unconditionally for every test) is
// exactly what this needs: unlike verify_selfhostedfonts.ts's own
// doc comment, which explains why testkit.ts's launchEditor can't be
// used here (it navigates internally, too late to attach a request
// listener beforehand), this harness's own listener is always
// attached before navigation for every *_cdp_test.go test already, so
// no special-cased launch sequence is needed here at all.
func TestSelfHostedFontsEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")

	var googleRequests []string
	for _, u := range ed.snapshotRequests() {
		if strings.Contains(u, "fonts.googleapis.com") || strings.Contains(u, "fonts.gstatic.com") {
			googleRequests = append(googleRequests, u)
		}
	}
	checkCDP(t, len(googleRequests) == 0, "expected zero requests to Google's font CDN, got %v", googleRequests)

	// --- Every vendored font file is actually served, not a 404 or an
	// empty file. ---
	vendoredFonts := []string{
		"assets/fonts/lora-normal-400-700-latin.woff2",
		"assets/fonts/lora-normal-400-700-latin-ext.woff2",
		"assets/fonts/lora-italic-400-latin.woff2",
		"assets/fonts/lora-italic-400-latin-ext.woff2",
		"assets/fonts/material-symbols-outlined.woff2",
	}
	for _, path := range vendoredFonts {
		js := `(async () => {
			const resp = await fetch(` + "`" + path + "`" + `);
			if (!resp.ok) return -1;
			return (await resp.arrayBuffer()).byteLength;
		})()`
		var size int
		if err := chromedp.Run(ed.ctx, chromedp.Evaluate(js, &size, awaitPromise)); err != nil {
			t.Fatalf("fetching %s: %v", path, err)
		}
		checkCDP(t, size > 0, "expected %s to be served with real content, got byteLength %d", path, size)
	}

	// --- A real toolbar icon renders with a nonzero width. ---
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(800*time.Millisecond)); err != nil {
		t.Fatalf("waiting for fonts to settle: %v", err)
	}
	iconBox := boundingBoxCDP(t, ed, "#toolbar-file-btn .material-symbols-outlined")
	checkCDP(t, iconBox != nil && iconBox.W > 0, "expected the File-menu button's own icon to render with a nonzero width, got %+v", iconBox)

	reportCDP(t, ed)
}

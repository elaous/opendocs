//go:build cdp

package editor

// signing_cdp_test.go is the chromedp port of e2e/verify_signing.ts --
// see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// TestSigningEndToEndCDP mirrors verify_signing.ts: signing a document
// through the real File menu and panel dialog (a native prompt())
// really appends a verifiable signature, editing the document
// afterward flips it to Tampered (re-verified live, not a separate
// dirty flag), a cancelled prompt signs nothing, and Remove (after
// confirming the browser dialog it raises) deletes it.
func TestSigningEndToEndCDP(t *testing.T) {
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
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	typeTextCDP(t, ed, "This is a contract.")

	openSigningPanel := func() {
		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-file-btn", chromedp.ByID),
			chromedp.Click("#file-menu-signing", chromedp.ByID),
			chromedp.WaitVisible(`#signing-panel:not(.hidden)`),
		); err != nil {
			t.Fatalf("opening the Signing panel: %v", err)
		}
	}

	openSigningPanel()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".signing-empty")); err != nil {
		t.Fatalf("waiting for the empty state: %v", err)
	}
	empty := textContentCDP(t, ed, ".signing-empty")
	checkCDP(t, strings.Contains(empty, "No signatures"), "an unsigned document should say so, not show a blank list, got %q", empty)
	fingerprint1 := textContentCDP(t, ed, "#signing-fingerprint")
	checkCDP(t, strings.Contains(fingerprint1, "fingerprint"), "the panel should show the document's own current content fingerprint, got %q", fingerprint1)

	// Sign the document, through the real window.prompt() dialog.
	ed.setNextDialog(true, "Alice")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#signing-sign-now", chromedp.ByID), chromedp.WaitVisible(".signing-item")); err != nil {
		t.Fatalf("signing: %v", err)
	}
	n := countCDP(t, ed, ".signing-item")
	checkCDP(t, n == 1, "expected 1 signature after signing, got %d", n)
	label := nthTextContentCDP(t, ed, ".signing-item-label", 0)
	checkCDP(t, label == "Alice", "the signature should show the name entered in the prompt, got %q", label)
	validCount := countCDP(t, ed, ".signing-item-status-valid")
	checkCDP(t, validCount == 1, "a fresh, unmodified signature should show as Verified")

	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "signatures") == "1/valid", "expected signatures=1/valid, got %s", field(state, "signatures"))

	// A cancelled prompt signs nothing.
	ed.setNextDialog(false, "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#signing-sign-now", chromedp.ByID), chromedp.Sleep(200*time.Millisecond)); err != nil {
		t.Fatalf("cancelling the sign prompt: %v", err)
	}
	n = countCDP(t, ed, ".signing-item")
	checkCDP(t, n == 1, "a cancelled sign prompt should not add a signature, got %d items", n)

	// Editing the document after signing flips the existing signature
	// to Tampered -- re-verified live, not a separate flag.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#signing-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the panel: %v", err)
	}
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	pressKey(t, ed, kb.End)
	typeTextCDP(t, ed, " Amended.")

	openSigningPanel()
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible(".signing-item")); err != nil {
		t.Fatalf("waiting for the signature item: %v", err)
	}
	invalidCount := countCDP(t, ed, ".signing-item-status-invalid")
	checkCDP(t, invalidCount == 1, "editing the document after signing should show the existing signature as Tampered")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "signatures") == "1/invalid", "expected signatures=1/invalid after editing, got %s", field(state, "signatures"))

	fingerprint2 := textContentCDP(t, ed, "#signing-fingerprint")
	checkCDP(t, fingerprint2 != fingerprint1, "the content fingerprint should change once the document's own content changes")

	// Remove (after confirming the browser dialog it raises) deletes it.
	ed.setNextDialog(true, "")
	if err := chromedp.Run(ed.ctx, chromedp.Click(".signing-item button"), chromedp.WaitVisible(".signing-empty")); err != nil {
		t.Fatalf("removing the signature: %v", err)
	}
	n = countCDP(t, ed, ".signing-item")
	checkCDP(t, n == 0, "Remove should delete the signature entirely, got %d items left", n)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "signatures") == "", "expected no signatures= field once every signature is removed, got %q", field(state, "signatures"))

	reportCDP(t, ed)
}

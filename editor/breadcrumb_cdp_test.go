//go:build cdp

package editor

// breadcrumb_cdp_test.go is the browser-driven counterpart of
// model/breadcrumb_test.go's pure-logic coverage: confirms
// #breadcrumb-bar (breadcrumb.go's updateBreadcrumb) actually renders
// the right text in a real page, not just that Document.Breadcrumb()
// returns the right data.
import (
	"testing"

	"github.com/chromedp/chromedp/kb"
)

func TestBreadcrumbEndToEndCDP(t *testing.T) {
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

	// #breadcrumb-bar always keeps its own fixed height (empty text
	// rather than display:none) precisely so the canvas below it never
	// shifts position as headings come in and out of the cursor's own
	// ancestor path -- see app.css's own doc comment on why a
	// collapsing bar was a real bug, not just cosmetic.
	checkCDP(t, isVisibleCDP(t, ed, "#breadcrumb-bar"), "expected #breadcrumb-bar to always stay laid out, even empty")
	checkCDP(t, textContentCDP(t, ed, "#breadcrumb-bar") == "", "expected #breadcrumb-bar empty on an empty document")

	typeTextCDP(t, ed, "# How to Write")
	text := textContentCDP(t, ed, "#breadcrumb-bar")
	checkCDP(t, text == "How to Write", `expected the path to be just the one heading the cursor sits in, got %q`, text)

	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "## Writing Prologue")
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "some body text")

	text = textContentCDP(t, ed, "#breadcrumb-bar")
	checkCDP(t, text == "How to Write > Writing Prologue",
		`expected the full ancestor path, got %q`, text)

	// A sibling H2 should replace (not nest under) the first one.
	pressKey(t, ed, kb.Enter)
	typeTextCDP(t, ed, "## Writing Chapter One")
	text = textContentCDP(t, ed, "#breadcrumb-bar")
	checkCDP(t, text == "How to Write > Writing Chapter One",
		`expected the path to reflect the new sibling H2, got %q`, text)

	reportCDP(t, ed)
}

//go:build cdp

package editor

// debuglog_cdp_test.go is the chromedp port of e2e/verify_debuglog.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// countDebugStateLines returns how many of ed's own captured console
// messages contain "[doc-state]".
func countDebugStateLines(ed *cdpEditor) int {
	n := 0
	for _, l := range ed.snapshotLogs() {
		if strings.Contains(l, "[doc-state]") {
			n++
		}
	}
	return n
}

// TestDebugLogEndToEndCDP mirrors verify_debuglog.ts: without ?debug=1,
// no [doc-state] console lines ever appear; with it, real, change-
// gated lines appear (one per real state transition, not a per-frame
// spam) reflecting the real typed text, and idle time with no state
// change adds no new lines.
func TestDebugLogEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	port := newFileServerCDP(t, ".")

	// --- Without ?debug=1: no [doc-state] console output at all. ---
	{
		ed := launchEditorCDP(t, port, "")
		b := canvasBoxCDP(t, ed)
		clickCanvasCDP(t, ed, b.X+10, b.Y+10)
		typeTextCDP(t, ed, "typing with no debug flag")
		if err := chromedp.Run(ed.ctx, chromedp.Sleep(300*time.Millisecond)); err != nil {
			t.Fatalf("settling after typing: %v", err)
		}
		n := countDebugStateLines(ed)
		checkCDP(t, n == 0, "no ?debug=1 should mean zero [doc-state] console lines, got %d", n)
	}

	// --- With ?debug=1: real, changing lines that reflect real state,
	// and no spam while idle. ---
	{
		ed := launchEditorCDP(t, port, "?debug=1")
		b := canvasBoxCDP(t, ed)

		afterLoad := countDebugStateLines(ed)

		clickCanvasCDP(t, ed, b.X+10, b.Y+10)
		typeTextCDP(t, ed, "typing with debug enabled")
		if err := chromedp.Run(ed.ctx, chromedp.Sleep(300*time.Millisecond)); err != nil {
			t.Fatalf("settling after typing: %v", err)
		}

		afterType := countDebugStateLines(ed)
		checkCDP(t, afterType > afterLoad, "typing should have produced new [doc-state] lines, got %d -> %d", afterLoad, afterType)

		var last string
		for _, l := range ed.snapshotLogs() {
			if strings.Contains(l, "[doc-state]") {
				last = l
			}
		}
		checkCDP(t, strings.Contains(last, "text=typing with debug enabled"),
			"the most recent [doc-state] line should reflect the real typed text, got: %s", last)

		// Idle, no further edits: no new lines.
		beforeIdle := countDebugStateLines(ed)
		if err := chromedp.Run(ed.ctx, chromedp.Sleep(1*time.Second)); err != nil {
			t.Fatalf("waiting idle: %v", err)
		}
		afterIdle := countDebugStateLines(ed)
		checkCDP(t, afterIdle == beforeIdle, "idle time with no state change shouldn't add lines, got %d -> %d", beforeIdle, afterIdle)

		reportCDP(t, ed)
	}
}

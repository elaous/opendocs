//go:build cdp

package editor

// sync_cdp_test.go is the chromedp port of
// e2e/verify_sync.ts/TestSyncEndToEnd (sync_e2e_test.go) -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp/kb"
	"github.com/elaous/gojiberry/crdt"
	"github.com/elaous/gojiberry/syncserver"
)

// waitForFieldCDP polls ed's own #doc-state (the sync tick runs on its
// own 1.2s timer inside the page, not something a test action can
// force to completion) until field(state, name) satisfies want, or
// fails the test once timeout elapses. 20s, matching
// verify_sync.ts's own waitForField default: each real convergence
// needs at least one full push+pull round trip on both replicas (up to
// four real HTTP requests through the relay).
func waitForFieldCDP(t *testing.T, ed *cdpEditor, name string, want func(string) bool, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var last string
	for {
		last = field(docStateCDP(t, ed), name)
		if want(last) {
			return last
		}
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s, last value: %q", name, last)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// TestSyncEndToEndCDP mirrors TestSyncEndToEnd: two separate,
// storage-isolated Chromium instances (two independent chromedp
// launches, each its own subprocess with its own temp profile --
// strictly more isolated than Playwright's same-process browser
// contexts, but the same storage-isolation guarantee this test cares
// about) open the same editor URL with the same ?sync= param, and
// confirm an edit in one appears in the other purely through
// gojiberry/syncserver's POST/GET relay: a plain text edit, a
// concurrent edit merging in alongside it, a Markdown-shortcut
// block-kind conversion, and collaborator presence (task #92).
func TestSyncEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	filePort := newFileServerCDP(t, ".")

	relay := syncserver.NewServer(syncserver.Config{Region: "test", Strategy: crdt.MergeCharCRDT})
	syncSrv := httptest.NewServer(relay.Handler())
	t.Cleanup(syncSrv.Close)

	querySuffix := "?sync=" + syncSrv.URL
	edA := launchEditorCDP(t, filePort, querySuffix)
	edB := launchEditorCDP(t, filePort, querySuffix)

	// Both start blank -- loadDocument skips the demo welcome text
	// whenever ?sync= is set.
	checkCDP(t, field(docStateCDP(t, edA), "text") == "", "page A starts blank (no welcome text) with sync enabled")
	checkCDP(t, field(docStateCDP(t, edB), "text") == "", "page B starts blank (no welcome text) with sync enabled")

	// --- An edit in A appears in B, purely via the relay ---
	boxA := canvasBoxCDP(t, edA)
	clickCanvasCDP(t, edA, boxA.X+10, boxA.Y+10)
	typeTextCDP(t, edA, "hello from A")

	bText := waitForFieldCDP(t, edB, "text", func(v string) bool { return v == "hello from A" }, 20*time.Second)
	checkCDP(t, bText == "hello from A", "B received A's edit through the sync relay, got: %q", bText)

	// --- B's own edit (a new line) merges in alongside A's, not over it ---
	boxB := canvasBoxCDP(t, edB)
	clickCanvasCDP(t, edB, boxB.X+10, boxB.Y+10)
	pressKey(t, edB, kb.End)
	pressKey(t, edB, kb.Enter)
	typeTextCDP(t, edB, "hello from B")

	aText := waitForFieldCDP(t, edA, "text", func(v string) bool { return v == "hello from A\nhello from B" }, 20*time.Second)
	checkCDP(t, aText == "hello from A\nhello from B", "A received B's new line, both edits survived, got: %q", aText)

	// --- A Markdown-shortcut block-kind conversion on one side syncs to the other ---
	pressKey(t, edA, "a", input.ModifierCtrl)
	pressKey(t, edA, kb.Backspace)
	typeTextCDP(t, edA, "# Shared Heading")

	bBlocks := waitForFieldCDP(t, edB, "blocks", func(v string) bool { return v == "heading1" }, 20*time.Second)
	checkCDP(t, bBlocks == "heading1", `B saw A's "# " Markdown-shortcut conversion to heading1, got blocks=%s`, bBlocks)
	bText2 := waitForFieldCDP(t, edB, "text", func(v string) bool { return v == "Shared Heading" }, 20*time.Second)
	checkCDP(t, bText2 == "Shared Heading", "B saw the heading's text (trigger consumed), got: %q", bText2)

	// --- Collaborator presence (task #92): each side's own cursor shows
	// up as a peer on the other, through the same relay's own separate
	// POST/GET /presence channel -- never itself, always the other one.
	pressKey(t, edB, kb.Home)
	aPeerCount := waitForFieldCDP(t, edA, "peerCount", func(v string) bool { return v == "1" }, 20*time.Second)
	checkCDP(t, aPeerCount == "1", "A sees exactly one peer (B), got peerCount=%s", aPeerCount)
	aPeerNames := waitForFieldCDP(t, edA, "peerNames", func(v string) bool { return v == "Anonymous" }, 20*time.Second)
	checkCDP(t, aPeerNames == "Anonymous", "A's one peer is labeled Anonymous (nobody signed in), got peerNames=%s", aPeerNames)

	bPeerCount := waitForFieldCDP(t, edB, "peerCount", func(v string) bool { return v == "1" }, 20*time.Second)
	checkCDP(t, bPeerCount == "1", "B sees exactly one peer (A), got peerCount=%s", bPeerCount)

	reportCDP(t, edA)
	reportCDP(t, edB)
}

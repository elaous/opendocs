package editor

// dictation_cdp_test.go is the chromedp port of e2e/verify_dictation.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestDictationEndToEndCDP mirrors verify_dictation.ts: with no Voice
// backend configured, the toolbar toggle nudges via a native dialog
// instead of silently doing nothing; once a (mocked) backend is
// configured, starting dictation flips the toolbar to its own
// recording state, and stopping it transcribes the captured (fake)
// audio through the mocked /transcribe endpoint, inserting the result
// at the cursor.
func TestDictationEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	// --- With no backend configured, the toolbar button explains why
	// instead of silently doing nothing. ---
	clearDocCDP(t, ed, b)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-dictate", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Dictate with no backend configured: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(200*time.Millisecond)); err != nil {
		t.Fatalf("waiting for the dialog: %v", err)
	}
	msg := ed.lastDialogMessage()
	checkCDP(t, strings.Contains(msg, "Voice backend"), "expected a nudge to configure a Voice backend, got %q", msg)

	// --- Configure a (mocked) backend. ---
	calls := routeCDP(t, ed, "*fakevoiceserver.test/transcribe*", 200, "application/json", `{"text": "hello from dictation"}`)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.SetValue("#settings-voice-backend-url", "https://fakevoiceserver.test", chromedp.ByID)); err != nil {
		t.Fatalf("setting the voice backend URL: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}

	// --- Start dictation: the toolbar button flips to its own
	// "recording" state. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-dictate", chromedp.ByID)); err != nil {
		t.Fatalf("starting dictation: %v", err)
	}
	var recording bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('toolbar-dictate').classList.contains('active')`,
		&recording, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the recording state: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#toolbar-dictate-icon") == "stop", `the toolbar icon should swap to "stop" while recording`)

	// Let the fake device's own synthetic track feed a few
	// onaudioprocess callbacks before stopping.
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(500*time.Millisecond)); err != nil {
		t.Fatalf("waiting for capture: %v", err)
	}

	// --- Stop: the toolbar reverts immediately, and the mocked
	// transcription lands at the cursor a moment later. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-dictate", chromedp.ByID)); err != nil {
		t.Fatalf("stopping dictation: %v", err)
	}
	var stopped bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`!document.getElementById('toolbar-dictate').classList.contains('active')`,
		&stopped, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the recording state to clear: %v", err)
	}
	checkCDP(t, textContentCDP(t, ed, "#toolbar-dictate-icon") == "mic", "the toolbar icon should revert once stopped")

	var transcribed bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(document.getElementById('doc-state').textContent || '').includes('text=hello from dictation')`,
		&transcribed, chromedp.WithPollingTimeout(15*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the transcription to land: %v", err)
	}
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello from dictation", "expected the mocked transcription inserted at the cursor, got %q", field(state, "text"))
	checkCDP(t, calls.Load() == 1, "expected exactly one /transcribe call, got %d", calls.Load())

	reportCDP(t, ed)
}

//go:build cdp

package editor

// voiceover_cdp_test.go is the chromedp port of e2e/verify_voiceover.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"encoding/binary"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// silentWavBytesCDP builds a minimal-but-real 16-bit PCM mono WAV: 1
// second of silence at 8000Hz, so the mocked /speak response gives
// the <audio> element real duration to play (and be stopped
// mid-playback) rather than a zero-length clip that could fire
// "ended" the instant play() starts.
func silentWavBytesCDP(seconds, sampleRate int) []byte {
	dataSize := seconds * sampleRate * 2
	buf := make([]byte, 44+dataSize) // PCM data left zeroed -- silence
	copy(buf[0:], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:], uint32(36+dataSize))
	copy(buf[8:], "WAVE")
	copy(buf[12:], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:], 16)
	binary.LittleEndian.PutUint16(buf[20:], 1)
	binary.LittleEndian.PutUint16(buf[22:], 1)
	binary.LittleEndian.PutUint32(buf[24:], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:], uint32(sampleRate*2))
	binary.LittleEndian.PutUint16(buf[32:], 2)
	binary.LittleEndian.PutUint16(buf[34:], 16)
	copy(buf[36:], "data")
	binary.LittleEndian.PutUint32(buf[40:], uint32(dataSize))
	return buf
}

// TestVoiceoverEndToEndCDP mirrors verify_voiceover.ts: with no Voice
// backend configured, the toolbar toggle nudges via a real dialog
// instead of silently doing nothing; once configured (mocked via
// routeFuncCDP, the real Piper-backed gojiberry/voiceserver isn't
// reachable here), it reads the whole document when there's no
// selection, swaps the toolbar icon/active state while playing,
// clicking again mid-playback stops it (really pausing the <audio>
// element, not just the toolbar UI), and with a selection only the
// selection is read.
func TestVoiceoverEndToEndCDP(t *testing.T) {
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
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Hello world")
	ed.setNextDialog(true, "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-readaloud", chromedp.ByID), chromedp.Sleep(200*time.Millisecond)); err != nil {
		t.Fatalf("clicking Read Aloud with no backend configured: %v", err)
	}
	dialogMessage := ed.lastDialogMessage()
	checkCDP(t, strings.Contains(dialogMessage, "Voice backend"), "expected a nudge to configure a Voice backend, got %q", dialogMessage)

	// --- Configure a (mocked) backend. ---
	var speakRequests []string
	var mu sync.Mutex
	wavBody := string(silentWavBytesCDP(1, 8000))
	routeFuncCDP(t, ed, "*fakevoiceserver.test/speak*", func(_, _, postData string) (routeResponseCDP, bool) {
		var body struct {
			Text string `json:"text"`
		}
		if err := json.Unmarshal([]byte(postData), &body); err == nil {
			mu.Lock()
			speakRequests = append(speakRequests, body.Text)
			mu.Unlock()
		}
		return routeResponseCDP{Status: 200, ContentType: "audio/wav", Body: wavBody}, true
	})
	snapshotSpeakRequests := func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), speakRequests...)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	setInputValueCDP(t, ed, "#settings-voice-backend-url", "https://fakevoiceserver.test")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}

	// --- No selection: reads the whole document. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-readaloud", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Read Aloud: %v", err)
	}
	var playing bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`document.getElementById('voiceover-audio').src.startsWith('blob:')`,
		&playing, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for playback to start: %v", err)
	}
	reqs := snapshotSpeakRequests()
	checkCDP(t, len(reqs) == 1 && reqs[0] == "Hello world",
		"expected /speak called once with the whole document text, got %v", reqs)
	checkCDP(t, hasClassCDP(t, ed, "toolbar-readaloud", "active"), `the toolbar button should show its own "playing" state once speech starts`)
	icon := textContentCDP(t, ed, "#toolbar-readaloud-icon")
	checkCDP(t, icon == "stop", `the toolbar icon should swap to "stop" while playing, got %q`, icon)

	// --- Clicking again mid-playback stops it. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-readaloud", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("clicking Read Aloud again to stop: %v", err)
	}
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-readaloud", "active"), `the toolbar button should drop its own "playing" state once stopped`)
	icon = textContentCDP(t, ed, "#toolbar-readaloud-icon")
	checkCDP(t, icon == "record_voice_over", "expected the toolbar icon to revert once stopped, got %q", icon)
	var paused bool
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`document.getElementById('voiceover-audio').paused`, &paused)); err != nil {
		t.Fatalf("checking whether the audio element is paused: %v", err)
	}
	checkCDP(t, paused, "the audio element should actually be paused, not just the toolbar UI")

	// --- With a selection, only the selection is read. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "Hello world")
	pressKey(t, ed, kb.Home)
	for range len("Hello") {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-readaloud", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Read Aloud with a selection: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for len(snapshotSpeakRequests()) < 2 && time.Now().Before(deadline) {
		time.Sleep(100 * time.Millisecond)
	}
	reqs = snapshotSpeakRequests()
	checkCDP(t, len(reqs) == 2 && reqs[1] == "Hello",
		`expected /speak's second call to carry just the selection "Hello", got %v`, reqs)

	reportCDP(t, ed)
}

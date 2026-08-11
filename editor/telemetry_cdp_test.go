//go:build cdp

package editor

// telemetry_cdp_test.go is the chromedp port of e2e/verify_telemetry.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
)

// TestTelemetryEndToEndCDP mirrors verify_telemetry.ts: configuring a
// collector URL alone (checkbox left unchecked) never sends anything
// -- the checkbox itself is the real opt-in, not just the URL being
// set; once actually opted in, firing Ctrl+B twice and Ctrl+Z once and
// waiting past one flush interval produces exactly the
// {commands: {bold: 2, undo: 1}} shape and nothing else, proving the
// hard allowlist (editor/telemetry.Commands), not just caller
// discipline, is what keeps document content out of the wire bytes.
func TestTelemetryEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	var requests []map[string]any
	var mu sync.Mutex
	routeFuncCDP(t, ed, "*telemetrycollector.test/telemetry*", func(method, _, postData string) (routeResponseCDP, bool) {
		if method == "POST" {
			var payload map[string]any
			if err := json.Unmarshal([]byte(postData), &payload); err == nil {
				mu.Lock()
				requests = append(requests, payload)
				mu.Unlock()
			}
		}
		return routeResponseCDP{Status: 200, ContentType: "application/json", Body: "{}"}, true
	})
	snapshot := func() []map[string]any {
		mu.Lock()
		defer mu.Unlock()
		return append([]map[string]any(nil), requests...)
	}

	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "a very secret sentence nobody should ever see leave this browser")
	resetScrollCDP(t, ed, b)

	// --- Configure a collector URL but leave the opt-in checkbox
	// unchecked -- a real command should produce zero requests, not
	// just eventually-zero after some wait. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	setInputValueCDP(t, ed, "#settings-telemetry-backend-url", "https://telemetrycollector.test")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}
	refocusCDP(t, ed)

	pressKey(t, ed, "b", input.ModifierCtrl)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(500*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Ctrl+B: %v", err)
	}
	checkCDP(t, len(snapshot()) == 0, "expected zero telemetry requests with the checkbox unchecked, got %d", len(snapshot()))

	// --- Now actually opt in. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings: %v", err)
	}
	setCheckboxCDP(t, ed, "#settings-telemetry-enabled", true)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings after opting in: %v", err)
	}
	refocusCDP(t, ed)

	// Ctrl+B twice (bold on, bold off) and one Ctrl+Z (undo) -- three
	// command firings total, two distinct identifiers.
	pressKey(t, ed, "b", input.ModifierCtrl)
	pressKey(t, ed, "b", input.ModifierCtrl)
	pressKey(t, ed, "z", input.ModifierCtrl)

	// telemetryFlushIntervalMs (telemetry_wiring.go) is 20s -- wait
	// comfortably past it for the self-rescheduling timer to fire.
	deadline := time.Now().Add(25 * time.Second)
	for len(snapshot()) < 1 && time.Now().Before(deadline) {
		time.Sleep(250 * time.Millisecond)
	}
	reqs := snapshot()
	checkCDP(t, len(reqs) >= 1, "expected at least one telemetry request after the flush interval, got %d", len(reqs))

	payload := reqs[0]
	commands, ok := payload["commands"].(map[string]any)
	checkCDP(t, ok, "expected payload.commands to be an object, got %v", payload)
	bold, _ := commands["bold"].(float64)
	undo, _ := commands["undo"].(float64)
	checkCDP(t, bold == 2, "expected payload.commands.bold === 2, got %v", commands)
	checkCDP(t, undo == 1, "expected payload.commands.undo === 1, got %v", commands)
	_, hasStart := payload["intervalStart"].(string)
	_, hasEnd := payload["intervalEnd"].(string)
	checkCDP(t, hasStart && hasEnd, "expected string intervalStart/intervalEnd, got %v", payload)

	// --- The hard allowlist, not caller discipline, is what keeps
	// content out. ---
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("re-marshaling the payload: %v", err)
	}
	checkCDP(t, !strings.Contains(string(raw), "secret sentence"), "telemetry payload leaked document content: %s", raw)
	for _, forbidden := range []string{"documentId", "docId", "text", "selection", "user"} {
		_, present := payload[forbidden]
		checkCDP(t, !present, "telemetry payload had a field beyond intervalStart/intervalEnd/commands: %s", raw)
	}
	keys := make([]string, 0, len(payload))
	for k := range payload {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	checkCDP(t, strings.Join(keys, ",") == "commands,intervalEnd,intervalStart",
		"expected payload's only top-level keys to be commands/intervalEnd/intervalStart, got %s", raw)

	// --- Reset to leave global config as found. ---
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("reopening Settings to reset: %v", err)
	}
	setCheckboxCDP(t, ed, "#settings-telemetry-enabled", false)
	setInputValueCDP(t, ed, "#settings-telemetry-backend-url", "")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("resetting Settings: %v", err)
	}

	reportCDP(t, ed)
}

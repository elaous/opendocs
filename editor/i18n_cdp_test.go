//go:build cdp

package editor

// i18n_cdp_test.go is the chromedp port of e2e/verify_i18n.ts -- see
// cdptestkit_test.go's own doc comment for why this exists alongside
// (not instead of) the Playwright version.
import (
	"strconv"
	"testing"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp/kb"
)

// TestI18nEndToEndCDP mirrors verify_i18n.ts: CJK/Korean/Cyrillic/Greek
// round-trip correctly through the per-character layout model, and
// Left/Right (plus Ctrl+Left/Right) cursor movement treats a Thai base
// consonant plus its own combining marks as one atomic step rather
// than landing mid-cluster.
func TestI18nEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	// --- CJK, Korean, Cyrillic, Greek: no shaping needed. ---
	clearDocCDP(t, ed, b)
	mixed := "你好世界 こんにちは 안녕하세요 Привет Γειά σου"
	typeTextCDP(t, ed, mixed)
	state := docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == mixed, "expected the CJK/Korean/Cyrillic/Greek text to round-trip exactly, got %q", field(state, "text"))
	checkCDP(t, field(state, "cursor") == strconv.Itoa(len([]rune(mixed))),
		"expected the cursor after typing at the end (rune count %d), got cursor=%s", len([]rune(mixed)), field(state, "cursor"))

	// --- Thai: a base consonant (ก) plus a combining vowel sign (ี)
	// and combining tone mark (่) form one visual cluster, followed by
	// a plain "x" for an unambiguous fourth position. ---
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "กี่x")
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "กี่x", `expected the Thai cluster plus "x" to round-trip exactly, got %q`, field(state, "text"))
	checkCDP(t, field(state, "cursor") == "4", "expected the cursor at the end after typing, got cursor=%s", field(state, "cursor"))

	// ArrowLeft from the end steps past "x" first, then past the whole
	// Thai cluster in one further step.
	pressKey(t, ed, kb.ArrowLeft)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "3", `ArrowLeft past "x" should land at 3, got cursor=%s`, field(state, "cursor"))
	pressKey(t, ed, kb.ArrowLeft)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "0", "ArrowLeft past the whole Thai cluster should land at 0 in one step, not mid-cluster, got cursor=%s", field(state, "cursor"))

	// ArrowRight mirrors it back: past the cluster, then past "x".
	pressKey(t, ed, kb.ArrowRight)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "3", "ArrowRight past the whole Thai cluster should land at 3 in one step, got cursor=%s", field(state, "cursor"))
	pressKey(t, ed, kb.ArrowRight)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "4", `ArrowRight past "x" should land at 4, got cursor=%s`, field(state, "cursor"))

	// Ctrl+Left from the end jumps the whole cluster+"x" word in one step.
	pressKey(t, ed, kb.ArrowLeft, input.ModifierCtrl)
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "cursor") == "0", `Ctrl+ArrowLeft should jump the whole cluster+"x" word in one step, got cursor=%s`, field(state, "cursor"))

	reportCDP(t, ed)
}

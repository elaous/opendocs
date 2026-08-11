//go:build cdp

package editor

// pluginexamples_cdp_test.go is the chromedp port of
// e2e/verify_pluginexamples.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// TestPluginExamplesEndToEndCDP mirrors verify_pluginexamples.ts:
// loads each shipped example plugin's own real file contents (not a
// copy pasted into this test) through the real Plugins panel, runs
// the command it registers, and asserts on what that command actually
// did -- word-stats.js's read-only word count, straighten-quotes.js's
// findReplace-based normalization, and clippy.js's fun tip log. Also
// covers task #245's multi-plugin support: all three stay
// simultaneously loaded, an earlier plugin's own command still works
// after later ones load, and unloading one leaves the others intact.
func TestPluginExamplesEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)

	readPlugin := func(name string) string {
		data, err := os.ReadFile("examples/plugins/" + name)
		if err != nil {
			t.Fatalf("reading examples/plugins/%s: %v", name, err)
		}
		return string(data)
	}
	loadPlugin := func(source string) {
		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-plugins", chromedp.ByID),
			chromedp.WaitVisible(`#plugins-panel:not(.hidden)`),
		); err != nil {
			t.Fatalf("opening the Plugins panel: %v", err)
		}
		setInputValueCDP(t, ed, "#plugins-source", source)
		if err := chromedp.Run(ed.ctx, chromedp.Click("#plugins-load", chromedp.ByID)); err != nil {
			t.Fatalf("clicking Load: %v", err)
		}
		var loaded bool
		if err := chromedp.Run(ed.ctx, chromedp.Poll(
			`(document.querySelector('#plugins-log')?.textContent || '').includes('plugin loaded')`,
			&loaded, chromedp.WithPollingTimeout(5*time.Second),
		)); err != nil {
			t.Fatalf("waiting for the plugin to load: %v", err)
		}
	}
	runCommand := func(label string) {
		xpath := `//div[@id="plugins-commands"]//button[contains(text(),"Run: ` + label + `")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(xpath)); err != nil {
			t.Fatalf("clicking Run: %s: %v", label, err)
		}
	}

	// --- word-stats.js: getText()-only, reports word/char counts. ---
	typeTextCDP(t, ed, "one two three four five")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	loadPlugin(readPlugin("word-stats.js"))
	runCommand("Word & Reading Time Stats")
	var wordStatsReady bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`/\d+ words, \d+ characters/.test(document.querySelector('#plugins-log')?.textContent || '')`,
		&wordStatsReady, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the word-stats log: %v", err)
	}
	logText := textContentCDP(t, ed, "#plugins-log")
	checkCDP(t, strings.Contains(logText, "5 words"), `expected the log to report "5 words", got %q`, logText)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#plugins-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Plugins panel: %v", err)
	}

	// --- straighten-quotes.js: findReplace-based, normalizes curly
	// quotes/dashes to their plain ASCII equivalents. ---
	clearDocCDP(t, ed, b)
	const curly = "“Hello” — it’s a test…"
	typeTextCDP(t, ed, curly)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing curly punctuation: %v", err)
	}
	loadPlugin(readPlugin("straighten-quotes.js"))
	runCommand("Straighten Quotes & Dashes")
	var straightened bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`/Straightened \d+ character/.test(document.querySelector('#plugins-log')?.textContent || '')`,
		&straightened, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the straighten-quotes log: %v", err)
	}
	state := docStateCDP(t, ed)
	text := field(state, "text")
	checkCDP(t, strings.Contains(text, `"Hello" -- it's a test...`), "expected straightened quotes/dashes in the document, got %q", text)
	checkCDP(t, !strings.Contains(text, "“") && !strings.Contains(text, "’") && !strings.Contains(text, "—"),
		"expected no curly quotes/em dashes left, got %q", text)
	if err := chromedp.Run(ed.ctx, chromedp.Click("#plugins-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Plugins panel: %v", err)
	}

	// --- clippy.js: registers a command that logs a random tip, no
	// document effect. ---
	clearDocCDP(t, ed, b)
	loadPlugin(readPlugin("clippy.js"))
	runCommand("Ask Clippy for a Tip")
	var clippyReady bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(document.querySelector('#plugins-log')?.textContent || '').includes('\u{1F4CE}')`,
		&clippyReady, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the clippy log: %v", err)
	}
	logText = textContentCDP(t, ed, "#plugins-log")
	checkCDP(t, strings.Contains(logText, "\U0001F4CE"), "expected a Clippy-style tip in the log, got %q", logText)

	// --- Task #245: all three plugins loaded above should still be
	// live at once. ---
	groupCount := countCDP(t, ed, ".plugin-group")
	checkCDP(t, groupCount == 3, "expected 3 loaded plugins (word-stats, straighten-quotes, clippy) still running at once, got %d", groupCount)

	// word-stats.js was loaded first; its own command should still be
	// runnable after two more plugins loaded afterward.
	if err := chromedp.Run(ed.ctx, chromedp.Click("#plugins-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Plugins panel: %v", err)
	}
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "one two three")
	if err := chromedp.Run(ed.ctx,
		chromedp.Sleep(150*time.Millisecond),
		chromedp.Click("#toolbar-plugins", chromedp.ByID),
	); err != nil {
		t.Fatalf("reopening the Plugins panel: %v", err)
	}
	runCommand("Word & Reading Time Stats")
	var threeWordsReady bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(document.querySelector('#plugins-log')?.textContent || '').includes('3 words')`,
		&threeWordsReady, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting for the re-run word-stats log: %v", err)
	}
	logText = textContentCDP(t, ed, "#plugins-log")
	checkCDP(t, strings.Contains(logText, "3 words"), "expected the first-loaded plugin's own command to still work, got %q", logText)

	// Unloading one plugin should leave the other two's own
	// groups/commands intact.
	if err := chromedp.Run(ed.ctx, chromedp.Click(`(//div[@class="plugin-group"])[1]//button[contains(text(),"Unload")]`)); err != nil {
		t.Fatalf("unloading the first plugin group: %v", err)
	}
	remainingCount := countCDP(t, ed, ".plugin-group")
	checkCDP(t, remainingCount == 2, "expected 2 plugin groups left after unloading one, got %d", remainingCount)
	var clippyStillThere int
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(
		`document.evaluate('//div[@id="plugins-commands"]//button[contains(text(),"Run: Ask Clippy for a Tip")]', document, null, XPathResult.ORDERED_NODE_SNAPSHOT_TYPE, null).snapshotLength`,
		&clippyStillThere)); err != nil {
		t.Fatalf("counting the surviving clippy command button: %v", err)
	}
	checkCDP(t, clippyStillThere == 1, "expected clippy.js's own command button to survive unloading a different plugin")

	reportCDP(t, ed)
}

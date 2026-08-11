//go:build cdp

package editor

// spellcheck_cdp_test.go is the chromedp port of e2e/verify_spellcheck.ts
// -- see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// waitForLanguageDownloadCDP waits for ensureLanguageLoaded(lang)'s
// own real network fetch to actually be issued (urlSubstr recorded in
// countRequestsCDP), then for #doc-state to reflect the finished load
// -- config.SpellCheckLanguage (langpack.go's saveLanguagePanel)
// updates synchronously, well before ensureLanguageLoaded's own
// goroutine is even scheduled, so polling #doc-state's own
// "spellLanguage=<lang> && spellLanguageLoading=false" alone can
// trivially satisfy itself the instant Save's synchronous half
// returns: spellLanguageLoading's zero-value is already false, and
// (found the hard way, tracing through main.gox.go's own
// updateDebugState/redraw wiring) #doc-state itself is never flushed
// mid-download at all -- the goroutine's own redraw() only fires
// once, in its deferred cleanup, after loading finishes, so there's
// no "true" state to even wait for there in the first place. A
// two-phase #doc-state-only wait (waiting for "loading=true" first)
// was tried and always timed out for exactly that reason. Network
// domain observation has no such blind spot: it can only ever
// transition 0 -> 1 for a genuine reason, so gating on that first
// removes the false-positive window entirely -- once the real fetch
// is confirmed issued, the very next #doc-state condition-poll is
// trustworthy, since the goroutine's own deferred redraw() is
// unconditional and will flush the true end state once the real
// download+decompress+parse finishes. Only meaningful for a selection
// that actually triggers a real network fetch (not already cached in
// IndexedDB or model.LanguageDicts) -- callers proving a cache-hit
// case use a plain settle sleep + single condition poll instead,
// never this.
// Returns the exact #doc-state string that satisfied the wait,
// captured atomically by the same poll that confirmed it -- callers
// read fields off *that* string rather than issuing a fresh, separate
// docStateCDP call afterward, which would reopen a (rarer, but still
// real -- caught once in a 41-test full-suite run under heavier CPU
// contention) window for something to shift between "poll succeeded"
// and "the caller's own re-read" even after the fix above.
func waitForLanguageDownloadCDP(t *testing.T, ed *cdpEditor, lang, urlSubstr string) string {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for countRequestsCDP(ed, urlSubstr) == 0 {
		if time.Now().After(deadline) {
			t.Fatalf("waitForLanguageDownloadCDP: no request matching %q recorded within 15s", urlSubstr)
		}
		time.Sleep(20 * time.Millisecond)
	}
	var state string
	js := `(() => { const s = document.getElementById('doc-state').textContent || ''; return (/spellLanguage=` + lang + `/.test(s) && /spellLanguageLoading=false/.test(s)) ? s : ''; })()`
	if err := chromedp.Run(ed.ctx, chromedp.Poll(js, &state, chromedp.WithPollingTimeout(15*time.Second))); err != nil {
		t.Fatalf("waitForLanguageDownloadCDP(%q): %v", lang, err)
	}
	return state
}

// openLanguagePanelCDP opens #language-panel through its own real
// entry point -- the File menu's "Language…" item -- rather than
// reaching into the DOM directly, so this test also proves that entry
// point itself actually works.
func openLanguagePanelCDP(t *testing.T, ed *cdpEditor) {
	t.Helper()
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-language", chromedp.ByID),
	); err != nil {
		t.Fatalf("opening File > Language…: %v", err)
	}
}

// TestSpellCheckEndToEndCDP mirrors verify_spellcheck.ts: Tab-autocomplete
// (3+ letters completes to a real dictionary word, below that or with
// no match or a selection active it falls through to its prior
// meaning, and it's Edit-mode only) and the Settings panel's own
// "Spell check language" picker (downloads a language pack over the
// network the first time it's selected, caches it in IndexedDB so
// re-selecting -- even after a full reload -- never re-downloads it).
func TestSpellCheckEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)

	// Each browser launch already gets its own fresh, ephemeral
	// profile, but the network-request-counting assertions below are
	// only meaningful against a *known-empty* dict cache -- explicitly
	// deleting it removes any dependency on that assumption rather
	// than trusting it silently.
	deleteDictCacheJS := `new Promise((resolve) => {
		const req = indexedDB.deleteDatabase('opendocs-dictcache');
		req.onsuccess = () => resolve();
		req.onerror = () => resolve();
		req.onblocked = () => resolve();
	})`
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(deleteDictCacheJS, nil, awaitPromise)); err != nil {
		t.Fatalf("deleting the dict cache: %v", err)
	}

	// --- Tab-autocomplete: 3+ letters completes to a real dictionary
	// word, preserving the letters already typed and only inserting
	// the missing suffix. ---
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hel")
	pressKey(t, ed, kb.Tab)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Tab: %v", err)
	}
	state := docStateCDP(t, ed)
	text := field(state, "text")
	checkCDP(t, len(text) > 3 && text[:3] == "hel", `expected Tab to complete "hel" to a longer real word, got %q`, text)

	// Below the 3-letter threshold, Tab does not autocomplete at all.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "he")
	pressKey(t, ed, kb.Tab)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Tab: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "he", "Tab should not autocomplete below 3 letters, got %q", field(state, "text"))

	// No dictionary match: Tab falls through to its prior meaning
	// (bullet-level indent) -- a no-op outside a bullet list item, so
	// the text stays unchanged either way.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "zzxxqqbaddd")
	pressKey(t, ed, kb.Tab)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Tab: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "zzxxqqbaddd", "Tab with no dictionary match should not change the text, got %q", field(state, "text"))

	// With a selection active, Tab never autocompletes (there's no
	// single well-defined "word before the cursor") -- falls through
	// to bullet indent, again a no-op outside a list.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hello world")
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift)
	}
	pressKey(t, ed, kb.Tab)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Tab: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hello world", "Tab with a selection active should not autocomplete, got %q", field(state, "text"))

	// Autocomplete is Edit-mode only, same as every other mutating Tab
	// behavior.
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hel")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("entering View mode: %v", err)
	}
	refocusCDP(t, ed)
	pressKey(t, ed, kb.Tab)
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after Tab in View mode: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "text") == "hel", "Tab-autocomplete should be a no-op in View mode, got %q", field(state, "text"))
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-viewmode", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("leaving View mode: %v", err)
	}

	// --- Settings: the "Spell check language" picker downloads a
	// language pack over the network the first time it's selected,
	// and caches it in IndexedDB so re-selecting it later -- even
	// after a full page reload -- never re-downloads it. Counting real
	// network requests (not just trusting the UI) is the only way to
	// actually prove the "cacheable" half of this, not just the
	// "downloadable" half. countRequestsCDP (Network-domain
	// observation, always on since launch), not routeFuncCDP
	// (Fetch-domain interception, armed only from here) -- the latter
	// raced against the very next request this section triggers and
	// lost often enough to flake (see its own doc comment).
	openLanguagePanelCDP(t, ed)
	checkCDP(t, inputValueCDP(t, ed, "#settings-spellcheck-language") == "en", "spell check language starts on English, the default")
	selectOptionCDP(t, ed, "#settings-spellcheck-language", "es")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-spellcheck-save", chromedp.ByID)); err != nil {
		t.Fatalf("clicking Save on the Language panel: %v", err)
	}
	checkCDP(t, hasClassCDP(t, ed, "language-panel", "hidden"), "Save closed the Language panel")

	state = waitForLanguageDownloadCDP(t, ed, "es", "dict/es.txt.gz")
	checkCDP(t, field(state, "spellLanguage") == "es", "expected the active language to switch to es, got %s", field(state, "spellLanguage"))
	checkCDP(t, field(state, "spellLanguageLoading") == "false", "the Spanish pack should have finished downloading")
	checkCDP(t, countRequestsCDP(ed, "dict/es.txt.gz") == 1, "expected exactly one network fetch for the Spanish pack, got %d", countRequestsCDP(ed, "dict/es.txt.gz"))

	// Spanish is now the active dictionary: "hello" (not a Spanish
	// word) should be flagged, "hola" (a real Spanish word) should
	// not.
	refocusCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)
	typeTextCDP(t, ed, "hola hello")
	if err := chromedp.Run(ed.ctx, chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("waiting after typing: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "spellRanges") == "5-10", `expected only "hello" (indices 5-10) flagged under the Spanish dictionary, got spellRanges=%s`, field(state, "spellRanges"))

	// Switching to English and back to Spanish within the same page
	// session reuses the in-memory dictionary -- still no new fetch.
	openLanguagePanelCDP(t, ed)
	selectOptionCDP(t, ed, "#settings-spellcheck-language", "en")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-spellcheck-save", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("switching to English: %v", err)
	}
	openLanguagePanelCDP(t, ed)
	selectOptionCDP(t, ed, "#settings-spellcheck-language", "es")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-spellcheck-save", chromedp.ByID), chromedp.Sleep(300*time.Millisecond)); err != nil {
		t.Fatalf("switching back to Spanish: %v", err)
	}
	checkCDP(t, countRequestsCDP(ed, "dict/es.txt.gz") == 1, "re-selecting an already-loaded language should not re-fetch it, got %d total fetches", countRequestsCDP(ed, "dict/es.txt.gz"))

	// A full page reload starts a brand new wasm instance with an
	// empty in-memory languageDicts cache -- config.SpellCheckLanguage="es"
	// (persisted via LocalStorage) makes main()'s own startup call
	// ensureLanguageLoaded("es") again, which should find IndexedDB's
	// own cached copy and skip the network entirely.
	if err := chromedp.Run(ed.ctx, chromedp.Reload()); err != nil {
		t.Fatalf("reloading the page: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.WaitVisible("#editor-canvas", chromedp.ByID)); err != nil {
		t.Fatalf("waiting for the editor canvas after reload: %v", err)
	}
	// A plain single-shot poll here, not waitForLanguageDownloadCDP:
	// this load is an IndexedDB cache hit, no network request to gate
	// on at all. Not racy the way the very first, real-network load
	// above was: the request-count assertion below only cares that
	// the cumulative total is still 1 once things settle, which holds
	// regardless of whether this specific reload's own load has
	// finished by the time it's checked (no new request happens
	// either way).
	waitForConditionCDP(t, ed,
		`(() => { const s = document.getElementById('doc-state').textContent || ''; return /spellLanguage=es/.test(s) && /spellLanguageLoading=false/.test(s); })()`,
		15*time.Second)
	checkCDP(t, countRequestsCDP(ed, "dict/es.txt.gz") == 1, "reloading should load the Spanish pack from IndexedDB, not refetch it, got %d total fetches", countRequestsCDP(ed, "dict/es.txt.gz"))

	// Reset back to English for cleanliness.
	openLanguagePanelCDP(t, ed)
	selectOptionCDP(t, ed, "#settings-spellcheck-language", "en")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-spellcheck-save", chromedp.ByID), chromedp.Sleep(150*time.Millisecond)); err != nil {
		t.Fatalf("resetting to English: %v", err)
	}
	state = docStateCDP(t, ed)
	checkCDP(t, field(state, "spellLanguage") == "en", "settings reset back to English for cleanliness")

	reportCDP(t, ed)
}

//go:build js && wasm

// grammarcheck.go is the browser-side half of the grammar checker
// (task #115): model/grammar.go's own pattern-based rules are pure
// logic with no js/wasm build tag (the same "pure logic gets a plain
// native unit test" split spellcheck.go's own doc comment establishes
// for spell.go) -- this file caches per-redraw grammar issues for
// main.gox's redrawImpl (the squiggle-drawing loop itself lives there,
// right after spellcheck's own squiggle, reusing that loop's own
// per-character geometry) and wires the canvas context menu's own
// single "Fix" item per flagged range (canvascontextmenu.go calls into
// grammarIssueAt/applyGrammarFix below) -- deliberately no "Ignore"/
// "Add to Dictionary" equivalent: unlike a misspelled word, a grammar
// issue isn't a fixed token that can be remembered and skipped forever
// afterward, it's a property of the surrounding text that changes as
// that text does.
package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/grammarllm"
	"github.com/elaous/opendocs/editor/model"
)

// grammarLLMDebounceMs is how long scheduleGrammarLLMCheck waits,
// after the most recent call, before actually firing a request --
// longer than save()'s own defaultAutosaveDelayMs (1500ms): an LLM
// call is far slower and more expensive than a local write, so it's
// worth waiting longer for typing to actually pause before spending
// one, the same reasoning docs/ROADMAP.md's own "local LLM" entry
// gives for why this needs its own debounce design at all.
const grammarLLMDebounceMs = 2000

// grammarIssues returns the current document's grammar issues:
// model.GrammarCheckRanges' own three offline pattern rules, always,
// plus whatever the configured LLM backend (GrammarBackendURL) last
// returned for this exact text, if any. The offline half is
// recomputed only when the document's own text has changed since the
// last call -- the same "avoid paying rule-scan cost on every one of
// redrawImpl's own blink-timer redraws for an unchanged document"
// cache spellRanges' own doc comment explains (spellcheck.go); a text
// change also (re)starts the LLM debounce (scheduleGrammarLLMCheck).
// Returns nil without recomputing anything once grammar checking is
// turned off in Settings.
func (ed *editor) grammarIssues() []model.GrammarIssue {
	if !ed.config.GrammarCheckEnabled {
		return nil
	}
	text := ed.doc.String()
	if text != ed.grammarCacheText {
		ed.grammarCacheIssues = model.GrammarCheckRanges(text)
		ed.grammarCacheText = text
		ed.scheduleGrammarLLMCheck(text)
	}
	issues := ed.grammarCacheIssues
	// ed.grammarLLMIssuesText must match text exactly -- a debounced
	// response that resolves after the text has since changed further
	// is stale (runGrammarLLMCheck's own doc comment) and must not be
	// shown against text it was never actually computed for.
	if ed.config.GrammarBackendURL != "" && ed.grammarLLMIssuesText == text && len(ed.grammarLLMIssues) > 0 {
		issues = append(append([]model.GrammarIssue(nil), issues...), ed.grammarLLMIssues...)
	}
	return issues
}

// scheduleGrammarLLMCheck (re)starts the LLM grammar-check debounce
// timer for text -- the same restart-on-every-call shape save()'s own
// autosave debounce uses (main.gox), so a burst of typing keeps
// pushing the actual request out until typing actually stops, rather
// than firing one LLM call per keystroke pause. A no-op with no
// backend configured.
func (ed *editor) scheduleGrammarLLMCheck(text string) {
	if ed.config.GrammarBackendURL == "" {
		return
	}
	window := browser.Window()
	if ed.grammarLLMTimerActive {
		window.ClearTimeout(ed.grammarLLMTimerID)
	}
	ed.grammarLLMTimerActive = true
	ed.grammarLLMTimerID = window.SetTimeout(func() {
		ed.grammarLLMTimerActive = false
		ed.runGrammarLLMCheck(text)
	}, grammarLLMDebounceMs)
}

// runGrammarLLMCheck actually calls the configured LLM backend for
// text, in its own goroutine (grammarllm.Fetch blocks on a real JS
// Promise, the same rule every other blocking network call in this
// app follows) guarded by tryBeginAsync/endAsync (guard.go, task
// #164) so a second debounced fire can't overlap a still-in-flight
// one. Drops the result outright if the document's own text has
// already changed by the time the response lands -- grammarIssues'
// own ed.grammarLLMIssuesText == text check would catch this too, but
// checking here as well avoids briefly storing (and redrawing with)
// issues against text that's already stale.
func (ed *editor) runGrammarLLMCheck(text string) {
	if !ed.tryBeginAsync("grammar-llm") {
		return
	}
	backend := ed.config.GrammarBackendURL
	llmModel := model.EffectiveGrammarBackendModel(ed.config)
	go func() {
		defer ed.endAsync("grammar-llm")
		llmIssues, err := grammarllm.Fetch(backend, llmModel, text)
		if err != nil || ed.doc.String() != text {
			return
		}
		issues := make([]model.GrammarIssue, len(llmIssues))
		for i, iss := range llmIssues {
			issues[i] = model.GrammarIssue{Range: [2]int{iss.Lo, iss.Hi}, Message: iss.Message, Suggestion: iss.Suggestion}
		}
		ed.grammarLLMIssues = issues
		ed.grammarLLMIssuesText = text
		ed.redraw()
	}()
}

// grammarIssueAt returns the grammar issue whose range contains pos,
// if any -- the canvas context menu's own "did this right-click land
// on a flagged span" check, bounds inclusive of both ends the same way
// spellRangeAt's own doc comment explains (a click right at a span's
// own edge can round either way).
func (ed *editor) grammarIssueAt(pos int) (model.GrammarIssue, bool) {
	for _, iss := range ed.grammarIssues() {
		if pos >= iss.Range[0] && pos <= iss.Range[1] {
			return iss, true
		}
	}
	return model.GrammarIssue{}, false
}

// describeGrammarFix is the context menu's own tooltip text for a
// "Fix" item -- an empty Suggestion (repeatedWordIssues' own shape)
// means deleting the flagged span outright, worth spelling out rather
// than showing a title that trails off into nothing.
func describeGrammarFix(iss model.GrammarIssue) string {
	if iss.Suggestion == "" {
		return "nothing (removes the repeated text)"
	}
	return "\"" + iss.Suggestion + "\""
}

// applyGrammarFix replaces iss's own Range with its Suggestion -- the
// context menu's own "Fix" action -- then invalidates grammarIssues'
// own cache (the document's text is about to change, so the next call
// must recompute rather than serve the stale cached issue list) and
// redraws/saves.
func (ed *editor) applyGrammarFix(iss model.GrammarIssue) {
	ed.doc.ReplaceRange(iss.Range[0], iss.Range[1], iss.Suggestion)
	ed.grammarCacheText = ""
	ed.redraw()
	ed.save()
}

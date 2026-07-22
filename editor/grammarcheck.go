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

import "github.com/elaous/OnDesign/editor/model"

// grammarIssues returns the current document's grammar issues,
// recomputed only when the document's own text has changed since the
// last call -- the same "avoid paying rule-scan cost on every one of
// redrawImpl's own blink-timer redraws for an unchanged document" cache
// spellRanges' own doc comment explains (spellcheck.go). Returns nil
// without recomputing anything once grammar checking is turned off in
// Settings.
func (ed *editor) grammarIssues() []model.GrammarIssue {
	if !ed.config.GrammarCheckEnabled {
		return nil
	}
	text := ed.doc.String()
	if text == ed.grammarCacheText {
		return ed.grammarCacheIssues
	}
	issues := model.GrammarCheckRanges(text)
	ed.grammarCacheText = text
	ed.grammarCacheIssues = issues
	return issues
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

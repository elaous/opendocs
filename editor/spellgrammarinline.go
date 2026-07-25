//go:build js && wasm

// spellgrammarinline.go is task #160's own "inline squiggle
// interaction, well beyond today's right-click-for-suggestions
// baseline" slice: a hover tooltip over a flagged span (spellRangeAt/
// grammarIssueAt, the same right-click checks canvascontextmenu.go
// already makes, reused here for a third parallel OnMouseMove overlay
// alongside showLinkPreview/showCommentPreview), and Tab, with the
// cursor on a flagged span, applying its own top suggestion directly
// -- slotted in right after tryAutocomplete in OnKeyDown's own Tab
// case (main.gox), the precedence docs/ROADMAP.md's own entry names
// as the natural spot: autocompletion targets an unflagged partial
// word being typed, a flagged span is a different, essentially non-
// overlapping case.
//
// Deliberately not attempted here: a plain click anywhere on a
// flagged span silently applying its own top suggestion (the
// ROADMAP's own further-out sketch) -- overriding what an ordinary
// click into a misspelled word already does today (place the cursor
// there, e.g. to fix one character by hand) with a silent auto-
// replace is a real behavior change with no visible affordance, not
// an honest "layer a new capability on top of the read-only baseline"
// addition the way a hover tooltip or an explicit Tab press both are.
// Also not attempted: showing this same tooltip when the cursor lands
// on a flagged span via *keyboard* navigation, not just the mouse --
// unlike Link/Comment preview, which are themselves mouse-hover-only
// precedents, that would need translating a document position back
// into on-screen client coordinates, a conversion nothing in this
// codebase does today (the inverse, client-to-document, is
// canvasLocal's own whole job).
package editor

import "github.com/elaous/OnDesign/editor/model"

// showSpellGrammarPreview positions #spellgrammar-preview just below-
// right of the pointer, the same clientX/clientY positioning
// showLinkPreview/showCommentPreview already use (all three share one
// CSS rule in index.html).
func (ed *editor) showSpellGrammarPreview(text string, x, y float64) {
	el := ed.element("spellgrammar-preview")
	el.SetTextContent(text)
	el.Style().Set("left", itoa(int(x))+"px")
	el.Style().Set("top", itoa(int(y)+16)+"px")
	el.ClassListRemove("hidden")
}

// hideSpellGrammarPreview hides the hover tooltip -- called whenever
// the pointer moves off a flagged span, or off the canvas entirely.
func (ed *editor) hideSpellGrammarPreview() {
	ed.element("spellgrammar-preview").ClassListAdd("hidden")
}

// spellGrammarPreviewAt returns the tooltip text for whatever's
// flagged at idx, if anything -- a misspelled word's own top
// suggestion (spelling has several candidates; hover shows only the
// first, the same one Tab would apply), or a grammar issue's own
// message plus suggestion. Spelling is checked first: the same
// left-to-right priority spellRangeAt/grammarIssueAt's own callers
// already give it everywhere else (e.g. the context menu builds
// spelling items before the grammar "Fix" item).
func (ed *editor) spellGrammarPreviewAt(idx int) (string, bool) {
	if lo, hi, ok := ed.spellRangeAt(idx); ok {
		if dict, ok := ed.activeSpellDict(); ok {
			word := ed.doc.TextRange(lo, hi)
			if suggestions := model.SpellSuggestions(word, dict, ed.customSpellWords(), 1); len(suggestions) > 0 {
				return "Misspelled -- did you mean \"" + suggestions[0] + "\"? (Tab to fix)", true
			}
		}
		return "Misspelled", true
	}
	if iss, ok := ed.grammarIssueAt(idx); ok {
		return iss.Message + " -- " + describeGrammarFix(iss) + " (Tab to fix)", true
	}
	return "", false
}

// trySpellGrammarFix applies the primary cursor's own flagged span's
// top suggestion (a misspelled word's own first SpellSuggestions
// candidate, or a grammar issue's own single Suggestion) -- Tab's own
// case in OnKeyDown (main.gox), right after tryAutocomplete. Reports
// whether it actually did anything, the same bool-return shape
// tryAutocomplete/TableTab already use so OnKeyDown's own Tab case can
// chain them. A no-op with a real selection or extra cursors live
// (there's no single well-defined span to fix against either), the
// same guard tryAutocomplete's own doc comment explains.
func (ed *editor) trySpellGrammarFix() bool {
	if ed.doc.HasSelection() || len(ed.doc.ExtraCursors) > 0 {
		return false
	}
	pos := ed.doc.Cursor
	if lo, hi, ok := ed.spellRangeAt(pos); ok {
		dict, ok := ed.activeSpellDict()
		if !ok {
			return false
		}
		word := ed.doc.TextRange(lo, hi)
		suggestions := model.SpellSuggestions(word, dict, ed.customSpellWords(), 1)
		if len(suggestions) == 0 {
			return false
		}
		ed.doc.ReplaceRange(lo, hi, suggestions[0])
		ed.redraw()
		ed.save()
		return true
	}
	if iss, ok := ed.grammarIssueAt(pos); ok {
		ed.applyGrammarFix(iss)
		return true
	}
	return false
}

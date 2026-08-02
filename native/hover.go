// hover.go is native's own real pointer-move (hover, no button held)
// tracking (task #107, Phase 50) -- the one real gap Phase 39's own
// Comments UI, Phase 100/101's own link preview, and task #160's own
// spellcheck/grammar inline tooltip all disclosed identically: every
// one of those hover affordances needs real position tracking while
// the pointer moves with no button pressed, which interact.go's own
// gesture.Drag-driven loop never delivers (Drag only ever reports
// Press-to-Release sequences; a real hover, by definition, has no
// button down at all). Phase 50 closed that gap for Comments
// specifically (task #139's own hover tooltip) via a real
// pointer.Move filter registered on canvas, alongside the key filters
// HandleDocumentInput already registers; Phase 58 wires the other two
// this file's own doc comment used to name as future work --
// updateLinkHover/updateSpellGrammarHover, mirroring
// editor/main.gox.go's own OnMouseMove exactly (LinkAt/CommentAt both
// checked against idx-1, spellGrammarPreviewAt against idx itself --
// see pointerNearChar's own doc comment for why) -- through the
// identical mechanism, not a new one.
//
// commentPreviewState/updateCommentHover (and now updateLinkHover/
// updateSpellGrammarHover) live here rather than in interact.go itself
// to keep that file's own already-large pointer/keyboard dispatch
// focused -- the same "one file per real concern" split canvas.go
// (drawing) vs. interact.go (input) vs. design.go (Design-mode
// geometry) already establishes in this package.
package native

import (
	"github.com/elaous/OnDesign/editor/model"
)

// commentPreviewState is a real hover tooltip's own current session --
// native's counterpart to editor/comment.go's own #comment-preview DOM
// element (position/text/hidden-class all toggled imperatively there),
// reused unmodified for all three real hover tooltips this package has
// (Comments, Link, spell/grammar -- canvasInput's own commentPreview/
// linkPreview/spellGrammarPreview fields), since all three share the
// identical shape editor/main.gox.go's own three #<x>-preview DOM
// elements already do. Here it's plain data read back by
// render_document.go's own drawHoverTooltip every frame, the same "no
// live DOM, redraw fresh each frame" posture every other real overlay
// in this package already takes. X/Y are in the document's own real
// absolute coordinate space (already offset by scrollY the same way
// every other position in this file's own caller already is), not raw
// pointer/local-viewport coordinates -- drawHoverTooltip subtracts
// scrollY back out at draw time, the identical convention
// drawPeerCursors' own Y math already establishes.
type commentPreviewState struct {
	Visible bool
	Text    string
	X, Y    float64
}

// pointerNearChar mirrors editor/main.gox.go's own (*editor).
// pointerNearChar exactly: idx's own row (found by scanning every
// CharLayout sharing its Line) must actually contain (lx, docY) within
// a real per-row vertical tolerance (d.RowHeightAt) and a fixed 20px
// horizontal pad -- the same real proximity gate that function's own
// doc comment explains was needed (task #222) so a hover/click-based
// tooltip only ever appears near the actual word/character it
// describes, not from anywhere on a mostly-empty canvas the way
// HitTest's own always-snaps-somewhere idx would otherwise imply.
func pointerNearChar(lay *model.Layout, d *model.Document, idx int, lx, docY float64) bool {
	if idx < 0 || idx >= len(lay.Chars) {
		return false
	}
	cl := lay.Chars[idx]
	if model.Abs(docY-cl.Y) > d.RowHeightAt(idx) {
		return false
	}
	rowMinX, rowMaxX := cl.X, cl.X
	for _, other := range lay.Chars {
		if other.Line != cl.Line {
			continue
		}
		if other.X < rowMinX {
			rowMinX = other.X
		}
		if other.X > rowMaxX {
			rowMaxX = other.X
		}
	}
	const pad = 20.0
	return lx >= rowMinX-pad && lx <= rowMaxX+pad
}

// updateCommentHover mirrors OnMouseMove's own real Comments-tooltip
// half exactly (editor/main.gox.go's own `!ed.dragging` branch, the
// `ed.doc.CommentAt(idx)`/`pointerNearChar(..., idx-1, ...)`/
// `commentTextByID` sequence): hit-tests (lx, docY) the same way an
// ordinary click already does, and shows the real hovered comment's
// own text if the pointer is both over commented text and genuinely
// close to it -- hides the preview otherwise (no comment there, or a
// stale CommentIndex lookup, the same "shouldn't happen from a live
// CommentAt result, guarded anyway" posture commentTextByID's own doc
// comment already accepts).
func updateCommentHover(canvas *GioCanvas, d *model.Document, lay *model.Layout, lx, docY float64) {
	page := d.PageAt(docY)
	idx := model.HitTest(lay, page, lx, docY)
	if id, ok := d.CommentAt(idx); ok && pointerNearChar(lay, d, idx-1, lx, docY) {
		if i := d.CommentIndex(id); i >= 0 {
			canvas.input.commentPreview = commentPreviewState{Visible: true, Text: d.Comments[i].Text, X: lx, Y: docY}
			return
		}
	}
	canvas.input.commentPreview.Visible = false
}

// updateLinkHover mirrors OnMouseMove's own real Link-tooltip half
// exactly (editor/link.go's own showLinkPreview/hideLinkPreview,
// gated the identical `d.LinkAt(idx)`/`pointerNearChar(..., idx-1,
// ...)` way updateCommentHover's own doc comment already describes for
// Comments -- LinkAt and CommentAt share the same "the character
// immediately before pos" convention, per model.Document.LinkAt's own
// doc comment): shows the hovered link's own href as the tooltip text
// when the pointer is both over a real Link-styled run and genuinely
// close to it, hides it otherwise.
func updateLinkHover(canvas *GioCanvas, d *model.Document, lay *model.Layout, lx, docY float64) {
	page := d.PageAt(docY)
	idx := model.HitTest(lay, page, lx, docY)
	if href, ok := d.LinkAt(idx); ok && pointerNearChar(lay, d, idx-1, lx, docY) {
		canvas.input.linkPreview = commentPreviewState{Visible: true, Text: href, X: lx, Y: docY}
		return
	}
	canvas.input.linkPreview.Visible = false
}

// spellRangeAt mirrors editor/spellcheck.go's own spellRangeAt exactly
// -- the canvas hover tooltip's own "does pos land on a misspelled
// word" check -- against native's own canvas.spell state (populated by
// SetSpellCheck/SpellDictFor, canvas.go's own doc comments) rather than
// *editor's ed.config, since model.SpellCheckRanges itself is already
// portable, pure logic with no js/wasm build tag of its own. Bounds
// are inclusive of both ends, the same reasoning spellRangeAt's own
// original doc comment gives (a hover right at a word's own edge can
// round either way). Reports ok=false outright with spellcheck off
// (canvas.spell.dict == nil), rather than needlessly recomputing
// model.SpellCheckRanges against a nil dict every hovered frame.
func spellRangeAt(canvas *GioCanvas, d *model.Document, pos int) (lo, hi int, ok bool) {
	if canvas.spell.dict == nil {
		return 0, 0, false
	}
	for _, r := range model.SpellCheckRanges(d.String(), canvas.spell.dict, canvas.spell.custom) {
		if pos >= r[0] && pos <= r[1] {
			return r[0], r[1], true
		}
	}
	return 0, 0, false
}

// grammarIssueAt mirrors editor/grammarcheck.go's own grammarIssueAt
// exactly, against canvas.grammar (canvasGrammarCheck's own doc
// comment already explains its enabled/llmIssues split) rather than
// *editor's own grammarIssues() cache -- the identical "offline rules
// plus whatever real LLM result already landed" combine
// render_document.go's own squiggle-pass block already performs, just
// exposed here as its own lookup too since the squiggle pass itself
// doesn't return anything a caller elsewhere could reuse.
func grammarIssueAt(canvas *GioCanvas, d *model.Document, pos int) (model.GrammarIssue, bool) {
	var issues []model.GrammarIssue
	if canvas.grammar.enabled {
		issues = model.GrammarCheckRanges(d.String())
	}
	issues = append(issues, canvas.grammar.llmIssues...)
	for _, iss := range issues {
		if pos >= iss.Range[0] && pos <= iss.Range[1] {
			return iss, true
		}
	}
	return model.GrammarIssue{}, false
}

// describeGrammarFix mirrors editor/grammarcheck.go's own
// describeGrammarFix exactly -- an empty Suggestion (repeatedWordIssues'
// own shape) means deleting the flagged span outright, worth spelling
// out rather than showing a tooltip that trails off into nothing.
func describeGrammarFix(iss model.GrammarIssue) string {
	if iss.Suggestion == "" {
		return "nothing (removes the repeated text)"
	}
	return "\"" + iss.Suggestion + "\""
}

// spellGrammarPreviewAt mirrors editor/spellgrammarinline.go's own
// spellGrammarPreviewAt, minus its own trailing "(Tab to fix)" --
// task #160's own real Tab-to-fix-the-flagged-span-under-the-cursor
// action (trySpellGrammarFix) has no native counterpart yet, so
// advertising a keyboard shortcut that doesn't actually do anything
// here would be actively misleading, not a harmless simplification.
// Spelling is checked first, the same left-to-right priority the
// original gives (misspelled-word suggestions before a grammar
// issue's own message).
func spellGrammarPreviewAt(canvas *GioCanvas, d *model.Document, idx int) (string, bool) {
	if lo, hi, ok := spellRangeAt(canvas, d, idx); ok {
		word := d.TextRange(lo, hi)
		if suggestions := model.SpellSuggestions(word, canvas.spell.dict, canvas.spell.custom, 1); len(suggestions) > 0 {
			return "Misspelled -- did you mean \"" + suggestions[0] + "\"?", true
		}
		return "Misspelled", true
	}
	if iss, ok := grammarIssueAt(canvas, d, idx); ok {
		return iss.Message + " -- " + describeGrammarFix(iss), true
	}
	return "", false
}

// updateSpellGrammarHover mirrors OnMouseMove's own real spell/grammar
// tooltip half exactly (editor/spellgrammarinline.go's own
// showSpellGrammarPreview/hideSpellGrammarPreview, gated the identical
// `spellGrammarPreviewAt(idx)`/`pointerNearChar(..., idx, ...)` way --
// idx itself, not idx-1: spellGrammarPreviewAt checks idx directly
// against a [lo, hi] span rather than LinkAt/CommentAt's own
// "immediately before pos" convention, the same distinction
// editor/main.gox.go's own OnMouseMove comment already draws).
func updateSpellGrammarHover(canvas *GioCanvas, d *model.Document, lay *model.Layout, lx, docY float64) {
	page := d.PageAt(docY)
	idx := model.HitTest(lay, page, lx, docY)
	if text, ok := spellGrammarPreviewAt(canvas, d, idx); ok && pointerNearChar(lay, d, idx, lx, docY) {
		canvas.input.spellGrammarPreview = commentPreviewState{Visible: true, Text: text, X: lx, Y: docY}
		return
	}
	canvas.input.spellGrammarPreview.Visible = false
}

//go:build js && wasm

// findreplace.go is the browser-side half of Find & Replace
// (#find-panel in index.html): search-as-you-type highlighting across
// the whole document, next/prev navigation between matches (wrapping
// at either end), and replace-one/replace-all, all built on
// findreplacemodel.go's pure findMatches/document methods. Distinct
// from the scripting API's own document.findReplace (pluginapi.go,
// an always-case-sensitive whole-document replace-all with no notion
// of individual match positions -- a plugin's call has no cursor of
// its own to step through matches with).
//
// Unlike the style editor/settings/plugins panels (full-viewport
// modal overlays), #find-panel is a floating bar with no backdrop --
// see its own CSS comment in index.html for why: search-as-you-type
// highlighting only matters if the document underneath stays visible
// while typing.
package main

import "github.com/elaous/gojiberry/domrt/html"

// recomputeFindMatches re-runs findMatches against the document's
// current text and the panel's current query/options, then lands
// findCurrent on whichever match is at or after the cursor's own
// position (0 if none is, i.e. every match is behind the cursor) --
// so opening the panel with the cursor already inside or just before
// a match starts there, rather than always jumping back to the first
// match in the whole document.
func (ed *editor) recomputeFindMatches() {
	query := ed.document.GetElementByID("find-query").GetValue()
	matchCase := ed.document.GetElementByID("find-match-case").AsInput().Checked()
	wholeWord := ed.document.GetElementByID("find-whole-word").AsInput().Checked()
	ed.findMatches = ed.doc.findAll(query, matchCase, wholeWord)
	ed.findCurrent = -1
	if len(ed.findMatches) > 0 {
		ed.findCurrent = 0
		for i, m := range ed.findMatches {
			if m.Start >= ed.doc.Cursor {
				ed.findCurrent = i
				break
			}
		}
	}
	ed.updateFindCount()
}

// updateFindCount writes "current/total" (1-based) into #find-count,
// "0/0" with nothing to search for.
func (ed *editor) updateFindCount() {
	total := len(ed.findMatches)
	current := 0
	if ed.findCurrent >= 0 {
		current = ed.findCurrent + 1
	}
	ed.document.GetElementByID("find-count").SetTextContent(itoa(current) + "/" + itoa(total))
}

// gotoFindCurrent selects findMatches[findCurrent] (document.
// selectMatch's own doc comment) and scrolls it into view via the
// ordinary redraw/scrollToCursor path -- called after every
// navigation/recompute so the panel and the document stay in sync.
func (ed *editor) gotoFindCurrent() {
	if ed.findCurrent < 0 || ed.findCurrent >= len(ed.findMatches) {
		ed.redraw()
		return
	}
	ed.doc.selectMatch(ed.findMatches[ed.findCurrent])
	ed.redraw()
}

// findNext/findPrev step findCurrent, wrapping around at either end
// so repeatedly pressing Enter/Shift+Enter (or the panel's own
// arrow buttons) cycles through every match forever rather than
// stopping dead at the last/first.
func (ed *editor) findNext() {
	if len(ed.findMatches) == 0 {
		return
	}
	ed.findCurrent = (ed.findCurrent + 1) % len(ed.findMatches)
	ed.updateFindCount()
	ed.gotoFindCurrent()
}

func (ed *editor) findPrev() {
	if len(ed.findMatches) == 0 {
		return
	}
	ed.findCurrent = (ed.findCurrent - 1 + len(ed.findMatches)) % len(ed.findMatches)
	ed.updateFindCount()
	ed.gotoFindCurrent()
}

// replaceCurrentMatch replaces just findMatches[findCurrent], then
// recomputes -- a fresh findAll, not just splicing the one match out
// of the old slice, since the replacement text may itself introduce
// (or remove) matches elsewhere. The cursor lands right after the
// replacement, so repeatedly clicking Replace steps forward through
// the document the same way a real word processor's own Replace
// button does.
func (ed *editor) replaceCurrentMatch() {
	if ed.findCurrent < 0 || ed.findCurrent >= len(ed.findMatches) {
		return
	}
	m := ed.findMatches[ed.findCurrent]
	newText := ed.document.GetElementByID("find-replacement").GetValue()
	ed.doc.replaceMatch(m, newText)
	ed.doc.Cursor = m.Start + len([]rune(newText))
	ed.doc.Anchor = ed.doc.Cursor
	ed.recomputeFindMatches()
	ed.redraw()
	ed.save()
}

// replaceAll replaces every current match, then recomputes rather than
// assuming zero matches remain -- a non-idempotent replacement (e.g.
// "a" -> "aa") can leave fresh matches behind, and recomputing reports
// that honestly instead of the counter silently going stale.
func (ed *editor) replaceAll() {
	if len(ed.findMatches) == 0 {
		return
	}
	newText := ed.document.GetElementByID("find-replacement").GetValue()
	ed.doc.replaceAllMatches(ed.findMatches, newText)
	ed.recomputeFindMatches()
	ed.redraw()
	ed.save()
}

// openFindPanel shows the panel, focuses the query field, and
// recomputes fresh in case the document changed since it was last
// open (or this is the first time).
func (ed *editor) openFindPanel() {
	ed.document.GetElementByID("find-panel").ClassListRemove("hidden")
	ed.document.GetElementByID("find-query").Focus()
	ed.recomputeFindMatches()
	ed.gotoFindCurrent()
}

// closeFindPanel hides the panel, clears its matches (so
// drawFindHighlights has nothing left to paint), and returns focus to
// the hidden capture input so typing resumes editing immediately.
func (ed *editor) closeFindPanel() {
	ed.document.GetElementByID("find-panel").ClassListAdd("hidden")
	ed.findMatches = nil
	ed.findCurrent = -1
	ed.hidden.Focus()
	ed.redraw()
}

// wireFindReplace hooks up the toolbar's Find button and every
// control inside #find-panel. Ctrl+F itself is handled in main.gox's
// central OnKeyDown switch (the hidden input owns keyboard capture
// while editing), not here.
func (ed *editor) wireFindReplace() {
	ed.document.GetElementByID("toolbar-find").AddEventListener("click", jsFuncOf(func() {
		ed.openFindPanel()
	}))
	ed.document.GetElementByID("find-close").AddEventListener("click", jsFuncOf(func() {
		ed.closeFindPanel()
	}))

	query := ed.document.GetElementByID("find-query")
	query.AddEventListener("input", jsFuncOf(func() {
		ed.recomputeFindMatches()
		ed.gotoFindCurrent()
	}))
	query.OnKeyDown(func(e html.KeyEvent) {
		switch e.Key {
		case "Enter":
			e.PreventDefault()
			if e.ShiftKey {
				ed.findPrev()
			} else {
				ed.findNext()
			}
		case "Escape":
			e.PreventDefault()
			ed.closeFindPanel()
		default:
			return
		}
	})

	ed.document.GetElementByID("find-match-case").AddEventListener("change", jsFuncOf(func() {
		ed.recomputeFindMatches()
		ed.gotoFindCurrent()
	}))
	ed.document.GetElementByID("find-whole-word").AddEventListener("change", jsFuncOf(func() {
		ed.recomputeFindMatches()
		ed.gotoFindCurrent()
	}))
	ed.document.GetElementByID("find-next").AddEventListener("click", jsFuncOf(func() {
		ed.findNext()
	}))
	ed.document.GetElementByID("find-prev").AddEventListener("click", jsFuncOf(func() {
		ed.findPrev()
	}))
	ed.document.GetElementByID("find-replace-one").AddEventListener("click", jsFuncOf(func() {
		ed.replaceCurrentMatch()
	}))
	ed.document.GetElementByID("find-replace-all").AddEventListener("click", jsFuncOf(func() {
		ed.replaceAll()
	}))
}

// drawFindHighlights paints a translucent rectangle behind every live
// match (the current one in a stronger color), the same
// per-character rect-painting technique redrawImpl's own
// selection-highlight loop uses: walking m.Start..m.End per match
// (rather than one O(document length) sweep) is fine since the number
// of matches, and their lengths, stay small in practice.
func (ed *editor) drawFindHighlights(lay *layout, rowHeightOfLine func(int) float64) {
	for idx, m := range ed.findMatches {
		color := "rgba(250, 204, 21, 0.45)" // amber -- every match
		if idx == ed.findCurrent {
			color = "rgba(249, 115, 22, 0.65)" // stronger orange -- the current one
		}
		ed.ctx.SetFillStyle(color)
		lineOfChar := ed.doc.lineOf(m.Start)
		for i := m.Start; i < m.End; i++ {
			if ed.doc.runeAt(i) == '\n' {
				lineOfChar++
				continue
			}
			cl, next := lay.Chars[i], lay.Chars[i+1]
			width := next.X - cl.X
			if next.Line != cl.Line || width <= 0 {
				width = 8
			}
			rh := rowHeightOfLine(lineOfChar)
			ed.ctx.FillRect(cl.X, rowBoxTop(cl.Y, rh)-ed.scrollY, width, rh)
		}
	}
}

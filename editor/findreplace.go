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

// recomputeFindMatches re-runs findMatches (or, in regex mode,
// findMatchesRegex) against the document's current text and the
// panel's current query/options, then lands findCurrent on whichever
// match is at or after the cursor's own position (0 if none is, i.e.
// every match is behind the cursor) -- so opening the panel with the
// cursor already inside or just before a match starts there, rather
// than always jumping back to the first match in the whole document.
// "Search within selection" (findScoped) is applied last, as a plain
// filter (scopeMatches) over the otherwise-identical whole-document
// match list -- see that function's own doc comment for why that's
// simpler and safer than re-deriving matches from a narrowed
// substring.
func (ed *editor) recomputeFindMatches() {
	query := ed.document.GetElementByID("find-query").GetValue()
	matchCase := ed.document.GetElementByID("find-match-case").ClassListContains("active")
	regex := ed.document.GetElementByID("find-regex").ClassListContains("active")

	var matches []findMatch
	if regex {
		m, err := ed.doc.findAllRegex(query, matchCase)
		ed.findRegexErr = err
		matches = m
	} else {
		wholeWord := ed.document.GetElementByID("find-whole-word").ClassListContains("active")
		ed.findRegexErr = nil
		matches = ed.doc.findAll(query, matchCase, wholeWord)
	}
	if ed.findScoped {
		matches = scopeMatches(matches, ed.findScopeLo, ed.findScopeHi)
	}

	ed.findMatches = matches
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
// "0/0" with nothing to search for -- or, when the current query
// fails to compile as a regex, the compile error into #find-error in
// place of a count, "--" standing in for "no meaningful count exists
// right now" (distinct from "0/0", which means the pattern compiled
// fine but genuinely matched nothing).
func (ed *editor) updateFindCount() {
	if ed.findRegexErr != nil {
		ed.document.GetElementByID("find-count").SetTextContent("--")
		ed.document.GetElementByID("find-error").SetTextContent(ed.findRegexErr.Error())
		return
	}
	ed.document.GetElementByID("find-error").SetTextContent("")
	total := len(ed.findMatches)
	current := 0
	if ed.findCurrent >= 0 {
		current = ed.findCurrent + 1
	}
	ed.document.GetElementByID("find-count").SetTextContent(itoa(current) + "/" + itoa(total))
}

// toggleFindToggle flips the on/off ("active" class) state of a plain
// find option button (Match Case, Whole Word) and recomputes -- shared
// by both that button's own click handler and the query field's
// Alt+C/Alt+W keyboard shortcuts (VSCode's own bindings for the same
// two options), so clicking and pressing the shortcut behave
// identically.
func (ed *editor) toggleFindToggle(id string) {
	ed.document.GetElementByID(id).ClassListToggle("active")
	ed.recomputeFindMatches()
	ed.gotoFindCurrent()
}

// toggleFindRegex flips regex mode specifically: turning it on also
// disables (and deactivates) the Whole Word button, since a regex
// pattern's own \b is how a user expresses that in regex mode -- see
// findMatchesRegex's own doc comment for why there's no automatic
// composition of the two.
func (ed *editor) toggleFindRegex() {
	el := ed.document.GetElementByID("find-regex")
	nowActive := el.ClassListToggle("active")
	wholeWordBtn := ed.document.GetElementByID("find-whole-word")
	wholeWordBtn.AsButton().SetDisabled(nowActive)
	if nowActive {
		wholeWordBtn.ClassListRemove("active")
	}
	ed.recomputeFindMatches()
	ed.gotoFindCurrent()
}

// toggleFindScope flips "search within selection" specifically:
// turning it on captures the current selection's own bounds once --
// not re-read live on every recompute, since editing/navigating while
// the panel stays open would otherwise silently move the scope out
// from under a search the user already started -- and does nothing if
// there's no selection to capture (there's nothing meaningful to
// scope to).
func (ed *editor) toggleFindScope() {
	el := ed.document.GetElementByID("find-scope-selection")
	if el.ClassListContains("active") {
		el.ClassListRemove("active")
		ed.findScoped = false
	} else if ed.doc.hasSelection() {
		lo, hi := ed.doc.selection()
		ed.findScopeLo, ed.findScopeHi = lo, hi
		ed.findScoped = true
		el.ClassListAdd("active")
	}
	ed.recomputeFindMatches()
	ed.gotoFindCurrent()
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
// "Search within selection" is reset here too (unlike Match Case/
// Whole Word/Regex, which persist between opens, matching VSCode's own
// find widget): a frozen scope range tied to a selection that may no
// longer even exist by the next time the panel opens would silently
// search the wrong text with no visible reason why.
func (ed *editor) closeFindPanel() {
	ed.document.GetElementByID("find-panel").ClassListAdd("hidden")
	ed.findMatches = nil
	ed.findCurrent = -1
	ed.findScoped = false
	ed.document.GetElementByID("find-scope-selection").ClassListRemove("active")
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
		case "c", "C":
			if e.AltKey {
				e.PreventDefault()
				ed.toggleFindToggle("find-match-case")
			} else {
				return
			}
		case "w", "W":
			if e.AltKey {
				e.PreventDefault()
				ed.toggleFindToggle("find-whole-word")
			} else {
				return
			}
		case "r", "R":
			if e.AltKey {
				e.PreventDefault()
				ed.toggleFindRegex()
			} else {
				return
			}
		default:
			return
		}
	})

	ed.document.GetElementByID("find-match-case").AddEventListener("click", jsFuncOf(func() {
		ed.toggleFindToggle("find-match-case")
	}))
	ed.document.GetElementByID("find-whole-word").AddEventListener("click", jsFuncOf(func() {
		ed.toggleFindToggle("find-whole-word")
	}))
	ed.document.GetElementByID("find-regex").AddEventListener("click", jsFuncOf(func() {
		ed.toggleFindRegex()
	}))
	ed.document.GetElementByID("find-scope-selection").AddEventListener("click", jsFuncOf(func() {
		ed.toggleFindScope()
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

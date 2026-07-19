//go:build js && wasm

// spellcheck.go is the browser-side half of the spell checker (task
// #79): spellmodel.go's own dictionary/tokenizer/suggestion engine is
// pure logic with no js/wasm build tag (the same "pure logic gets a
// plain native unit test" split layoutmodel.go/configmodel.go already
// establish) -- this file caches per-redraw misspelled-word ranges for
// main.gox's redrawImpl (the squiggle-drawing loop itself lives there,
// right after Strikethrough, reusing that loop's own per-character
// geometry) and wires the canvas context menu's own suggestion items
// plus "Add to Dictionary" (canvascontextmenu.go calls into
// spellRangeAt/addToDictionary below).
package main

import "strings"

// spellRanges returns the current document's misspelled-word ranges,
// recomputed only when the document's own text has changed since the
// last call -- redrawImpl calls this on every redraw, including the
// blink-timer's own periodic caret-toggle redraws (main.gox), so
// paying dictionary-lookup cost on every one of those for a document
// that hasn't changed at all would be wasted work. Returns nil without
// recomputing anything once spellcheck is turned off in Settings.
func (ed *editor) spellRanges() [][2]int {
	if !ed.config.SpellCheckEnabled {
		return nil
	}
	text := ed.doc.String()
	if text == ed.spellCacheText {
		return ed.spellCacheRanges
	}
	ranges := spellCheckRanges(text, loadSpellDictionary(), ed.customSpellWords())
	ed.spellCacheText = text
	ed.spellCacheRanges = ranges
	return ranges
}

// customSpellWords builds the per-user "Add to Dictionary" set from
// ed.config.SpellCheckCustomWords -- rebuilt on every call rather than
// cached, since that list only ever holds a handful of words, nowhere
// near loadSpellDictionary's own 370k-entry cost.
func (ed *editor) customSpellWords() map[string]struct{} {
	set := make(map[string]struct{}, len(ed.config.SpellCheckCustomWords))
	for _, w := range ed.config.SpellCheckCustomWords {
		set[strings.ToLower(w)] = struct{}{}
	}
	return set
}

// spellRangeAt returns the misspelled-word range containing pos, if
// any -- the canvas context menu's own "did this right-click land on
// a misspelled word" check. Bounds are inclusive of both ends so a
// click right at a word's own edge (openCanvasContextMenu's own
// hitTest can round either way) still counts.
func (ed *editor) spellRangeAt(pos int) (lo, hi int, ok bool) {
	for _, r := range ed.spellRanges() {
		if pos >= r[0] && pos <= r[1] {
			return r[0], r[1], true
		}
	}
	return 0, 0, false
}

// addToDictionary appends word (lowercased) to
// ed.config.SpellCheckCustomWords -- a no-op if it's already there,
// which in practice never happens from the context menu itself (a
// word already in the custom dictionary would never have shown up as
// misspelled, so its own "Add to Dictionary" item would never have
// been offered) but keeps this safe to call from anywhere else too.
// Persists the change, then invalidates spellRanges' own text cache
// (the document's text hasn't changed, but the word set behind the
// cached ranges just did) and redraws so the squiggle disappears
// immediately.
func (ed *editor) addToDictionary(word string) {
	lower := strings.ToLower(word)
	for _, w := range ed.config.SpellCheckCustomWords {
		if w == lower {
			return
		}
	}
	ed.config.SpellCheckCustomWords = append(ed.config.SpellCheckCustomWords, lower)
	ed.saveConfig()
	ed.spellCacheText = ""
	ed.redraw()
}

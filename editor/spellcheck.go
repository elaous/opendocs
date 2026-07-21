//go:build js && wasm

// spellcheck.go is the browser-side half of the spell checker (task
// #79) and Tab-autocomplete: spellmodel.go's own dictionary/tokenizer/
// suggestion engine is pure logic with no js/wasm build tag (the same
// "pure logic gets a plain native unit test" split layoutmodel.go/
// configmodel.go already establish) -- this file caches per-redraw
// misspelled-word ranges for main.gox's redrawImpl (the squiggle-
// drawing loop itself lives there, right after Strikethrough, reusing
// that loop's own per-character geometry), wires the canvas context
// menu's own suggestion items plus "Add to Dictionary"
// (canvascontextmenu.go calls into spellRangeAt/addToDictionary
// below), and implements Tab-autocomplete (main.gox's OnKeyDown Tab
// case calls tryAutocomplete before falling through to its prior
// meaning, bullet-level indent). langpack.go is the "download and
// cache a non-English dictionary" layer this file's activeSpellDict
// draws on.
package editor

import (
	"strings"

	"github.com/elaous/OnDesign/editor/model"
)

// activeSpellDict returns the dictionary for ed.config.SpellCheckLanguage
// and whether it's currently available -- spellRanges/tryAutocomplete's
// shared "which word set do we check against right now" lookup. False
// with a language that's never been selected before, is still
// downloading, or whose download failed (langpack.go's
// ensureLanguageLoaded) -- callers treat that the same as spellcheck
// being off, rather than silently falling back to a different
// language's dictionary.
func (ed *editor) activeSpellDict() (map[string]struct{}, bool) {
	return model.DictFor(ed.config.SpellCheckLanguage)
}

// spellRanges returns the current document's misspelled-word ranges,
// recomputed only when the document's own text or active language has
// changed since the last call -- redrawImpl calls this on every
// redraw, including the blink-timer's own periodic caret-toggle
// redraws (main.gox), so paying dictionary-lookup cost on every one of
// those for an unchanged document would be wasted work. Returns nil
// without recomputing anything once spellcheck is turned off in
// Settings, or while the active language's dictionary isn't loaded
// yet.
func (ed *editor) spellRanges() [][2]int {
	if !ed.config.SpellCheckEnabled {
		return nil
	}
	dict, ok := ed.activeSpellDict()
	if !ok {
		return nil
	}
	text := ed.doc.String()
	if text == ed.spellCacheText && ed.config.SpellCheckLanguage == ed.spellCacheLang {
		return ed.spellCacheRanges
	}
	ranges := model.SpellCheckRanges(text, dict, ed.customSpellWords())
	ed.spellCacheText = text
	ed.spellCacheLang = ed.config.SpellCheckLanguage
	ed.spellCacheRanges = ranges
	return ranges
}

// customSpellWords builds the per-user "Add to Dictionary" set from
// ed.config.SpellCheckCustomWords -- rebuilt on every call rather than
// cached, since that list only ever holds a handful of words, nowhere
// near a full dictionary's own hundreds-of-thousands-of-entries cost.
// Shared across every language -- a word added while spell-checking in
// one language stays recognized if the active language is later
// switched, rather than needing its own per-language list.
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
// Persists the change, then invalidates spellRanges' own cache (the
// document's text hasn't changed, but the word set behind the cached
// ranges just did -- clearing spellCacheLang too, not just
// spellCacheText, guarantees the next spellRanges call recomputes even
// for an empty document) and redraws so the squiggle disappears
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
	ed.spellCacheLang = ""
	ed.redraw()
}

// tryAutocomplete completes the word immediately before the primary
// cursor if it's at least autocompleteMinPrefix letters and the active
// language's dictionary has a well-defined completion for it -- Tab's
// own autocomplete behavior, layered in front of Tab's prior meaning
// (bullet-level indent via IncreaseBulletLevel/DecreaseBulletLevel)
// rather than replacing it: with an active selection, more than one
// live cursor, spellcheck off or its dictionary not loaded yet, fewer
// than autocompleteMinPrefix letters typed, or no dictionary match,
// this returns false and OnKeyDown's own Tab case falls through to the
// bullet-level behavior exactly as before. Only ever inserts the
// missing *suffix* at the cursor (not a full word replacing what's
// already typed), so it preserves whatever casing the user already
// typed -- completing "Wor" against the dictionary's own lowercase
// "world" appends "ld", giving "World", not "world".
func (ed *editor) tryAutocomplete() bool {
	if !ed.config.SpellCheckEnabled || ed.doc.HasSelection() || len(ed.doc.ExtraCursors) > 0 {
		return false
	}
	dict, ok := ed.activeSpellDict()
	if !ok {
		return false
	}
	text := []rune(ed.doc.String())
	_, word, ok := model.WordBeforeCursor(text, ed.doc.Cursor)
	if !ok || len(word) < model.AutocompleteMinPrefix {
		return false
	}
	completion, ok := model.CompletionFor(word, dict, ed.customSpellWords())
	if !ok {
		return false
	}
	ed.doc.Insert(completion[len(word):])
	ed.redraw()
	ed.save()
	return true
}

// refreshSpellLanguageStatus updates #settings-spellcheck-language-status
// with the active language's current load state -- called from
// openSettingsPanel (so the panel never shows a stale value) and from
// langpack.go's ensureLanguageLoaded as a download starts/finishes, so
// the panel updates live if it happens to be open while one is in
// progress. Safe to call whether or not the panel is actually open --
// SetTextContent on a hidden element is harmless.
func (ed *editor) refreshSpellLanguageStatus() {
	ed.element("settings-spellcheck-language-status").SetTextContent(ed.spellLanguageStatusText())
}

// spellLanguageStatusText is refreshSpellLanguageStatus's own message.
func (ed *editor) spellLanguageStatusText() string {
	lang := ed.config.SpellCheckLanguage
	if lang == "" || lang == "en" {
		return "Ready (built in)"
	}
	if ed.spellLanguageLoading {
		return "Downloading…"
	}
	if ed.spellLanguageError != "" {
		return ed.spellLanguageError
	}
	if _, ok := model.DictFor(lang); ok {
		return "Ready (downloaded)"
	}
	return "Not downloaded yet"
}

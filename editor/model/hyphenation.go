// hyphenation.go holds task #97's pure, dependency-free geometry
// logic -- the always-present half, regardless of whether this build
// includes the actual hyph-en-us pattern data (see
// hyphenation_patterns.go/hyphenation_patterns_stub.go, task #181's
// build-time feature config for that heavier half). editor/layout.go
// (wasm-only) is the thin integration on top: it spots a word (one
// CharFormat.Hyphenatable marked, see document.go's own doc comment
// for that field -- set on-request, scoped to whatever text the user
// selected when they asked for it, via the canvas context menu's own
// "Hyphenate" action, not a single always-on document-wide toggle)
// that won't fit its row as a whole, calls HyphenatePositions/
// HyphenationBreak here to decide whether (and where) to break it,
// and -- if so -- records a HyphenMark on the resulting Layout for
// main.gox's redraw to actually paint.
//
// Unlike a real word processor's own permanent, typed hyphen, this is
// a *soft* hyphen: nothing about *where* to break is ever inserted
// into the document's own buffer -- only that a word is eligible at
// all. layoutDocument recomputes every HyphenMark from scratch on
// every redraw, the same way it recomputes every word-wrap decision
// already -- reflowing the document (a font-size change, a resize, an
// edit earlier in the paragraph) naturally moves or removes a
// hyphenation point along with it, with nothing to clean up.
package model

import "unicode"

// IsHyphenWordChar reports whether r can be part of a word
// layoutDocument's own lookahead should consider hyphenating --
// letters plus an internal apostrophe (so a contraction like
// "wouldn't" hyphenates as one word, not two word-chars either side of
// a boundary the apostrophe would otherwise create). Matches
// hyph-en-us's own pattern data, which is Latin-letter-only -- a
// non-Latin word simply never matches any pattern and HyphenatePositions
// returns no candidates, the same graceful "hyphenation found nothing
// useful" outcome an ordinary short word gets.
func IsHyphenWordChar(r rune) bool {
	return unicode.IsLetter(r) || r == '\''
}

// HyphenationBreak picks the latest candidate offset in positions
// (ascending, as HyphenatePositions returns) whose own prefix --
// runeWidths[0:offset] summed, plus hyphenWidth for the inserted glyph
// itself -- still fits within availWidth. Later offsets keep more of
// the word on the fitting row, so "latest that fits" is the same
// "pack as much as actually fits" rule the plain character-level wrap
// this replaces already followed; ok is false when even the earliest
// candidate doesn't fit (the row has essentially no room left), in
// which case the caller should fall back to that same character-level
// wrap exactly as if the word weren't marked Hyphenatable at all.
func HyphenationBreak(runeWidths []float64, positions []int, availWidth, hyphenWidth float64) (offset int, ok bool) {
	limit := availWidth - hyphenWidth
	if limit < 0 {
		return 0, false
	}
	best := -1
	for _, p := range positions {
		if p < 0 || p > len(runeWidths) {
			continue
		}
		w := 0.0
		for _, rw := range runeWidths[:p] {
			w += rw
		}
		if w <= limit && p > best {
			best = p
		}
	}
	if best < 0 {
		return 0, false
	}
	return best, true
}

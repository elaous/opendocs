// hyphenation.go holds task #97's pure logic -- pattern loading and
// the geometry decision of *where* to hyphenate a word -- with no
// js/wasm build tag, the same "pure logic gets a plain native unit
// test" split spell.go/layout.go's own doc comments establish.
// editor/layout.go (wasm-only) is the thin integration on top: it
// spots a word (one CharFormat.Hyphenatable marked, see document.go's
// own doc comment for that field -- set on-request, scoped to
// whatever text the user selected when they asked for it, via the
// canvas context menu's own "Hyphenate" action, not a single
// always-on document-wide toggle) that won't fit its row as a whole,
// calls HyphenatePositions/HyphenationBreak here to decide whether
// (and where) to break it, and -- if so -- records a HyphenMark on the
// resulting Layout for main.gox's redraw to actually paint.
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

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"unicode"

	"github.com/speedata/hyphenation"
)

//go:embed dict/hyph-en-us.txt.gz
var hyphenPatternsGz []byte

// hyphenLang caches the parsed pattern set across calls -- parsing
// ~5,000 TeX-style patterns costs real time not worth paying at
// package init for a document that never triggers a hyphenation
// lookahead (nobody's ever run "Hyphenate" on any of it, or any native
// test unrelated to it).
var hyphenLang *hyphenation.Lang

// loadHyphenationPatterns parses the embedded hyph-en-us pattern file
// (see dict/README.md for its own provenance/license) on first call.
// Leftmin/Rightmin (2 real letters kept whole on each side of any
// break) match hyph-en-us.tex's own documented typesetting minimums --
// without them, the raw Liang algorithm alone happily proposes ugly
// one-letter fragments like "a-larm".
func loadHyphenationPatterns() *hyphenation.Lang {
	if hyphenLang != nil {
		return hyphenLang
	}
	r, err := gzip.NewReader(bytes.NewReader(hyphenPatternsGz))
	if err != nil {
		hyphenLang = &hyphenation.Lang{}
		return hyphenLang
	}
	defer func() { _ = r.Close() }()
	l, err := hyphenation.New(bufio.NewReader(r))
	if err != nil || l == nil {
		hyphenLang = &hyphenation.Lang{}
		return hyphenLang
	}
	l.Leftmin, l.Rightmin = 2, 2
	hyphenLang = l
	return hyphenLang
}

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

// HyphenatePositions returns every rune offset within word (English
// hyph-en-us patterns; see loadHyphenationPatterns) where a
// linguistically valid hyphen could go, ascending. An offset k means
// "word[:k]" (plus an inserted hyphen) may stay on one row and
// "word[k:]" may continue on the next -- exactly speedata/hyphenation's
// own Hyphenate return convention. Every offset already respects
// Leftmin/Rightmin (at least 2 real letters on each side), so a caller
// never needs its own additional "too close to either end" check.
func HyphenatePositions(word string) []int {
	return loadHyphenationPatterns().Hyphenate(word)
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

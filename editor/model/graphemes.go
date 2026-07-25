// graphemes.go is task #134's own first, deliberately scoped slice of
// non-Latin-script support: Left/Right cursor movement (and Ctrl+
// Left/Right word jumps, via isWordChar below) treating a base
// character plus every combining mark stacked on it as one atomic
// step, rather than landing the cursor in the middle of a visual
// cluster the way a plain per-codepoint step would. This matters most
// for Thai (vowel signs and tone marks are always separate codepoints
// from their base consonant -- Thai has no precomposed forms the way
// Vietnamese's Latin-plus-diacritic letters usually do), Devanagari
// and other Indic scripts (vowel signs/virama), and Hebrew niqqud/
// Arabic harakat when present. CJK, Korean, Cyrillic, and Greek need
// no special handling at all here -- see ROADMAP.md's own entry for
// why those are "closer in difficulty to Latin": each of their own
// codepoints is already an independently-positioned glyph the
// existing per-character model measures/draws/hit-tests correctly.
//
// Explicitly NOT attempted here, and still open (see ROADMAP.md):
// real script shaping (Arabic/Hebrew's own positional glyph forms and
// ligatures, Thai/Devanagari's own visual reordering of a vowel sign
// before its base consonant), a paragraph-level RTL mode, and
// preventing layoutDocument's own word-wrap from splitting a
// base+marks cluster across two rows -- each a genuinely separate,
// much larger rendering-engine change from this file's own narrow
// "don't let the cursor split a cluster" scope.
package model

import "unicode"

// IsCombiningMark reports whether r is a Unicode combining mark --
// Nonspacing_Mark (Mn), Spacing_Combining_Mark (Mc), or Enclosing_Mark
// (Me) -- a mark that visually attaches to whatever base character
// immediately precedes it rather than standing as its own
// independently-positioned glyph.
func IsCombiningMark(r rune) bool {
	return unicode.In(r, unicode.Mn, unicode.Mc, unicode.Me)
}

// NextGraphemeBoundary returns the index just past the base character
// at idx plus every combining mark immediately following it --
// ArrowRight's target (main.gox) once a script needs more than one
// codepoint per visual cluster. A no-op (idx unchanged) at idx ==
// d.Len().
func NextGraphemeBoundary(d *Document, idx int) int {
	n := d.Len()
	i := idx
	if i < n {
		i++
	}
	for i < n && IsCombiningMark(d.RuneAt(i)) {
		i++
	}
	return i
}

// PrevGraphemeBoundary is NextGraphemeBoundary's mirror for
// ArrowLeft: steps back over every combining mark immediately before
// idx, then one more step for the base character they attach to. A
// no-op at idx == 0.
func PrevGraphemeBoundary(d *Document, idx int) int {
	i := idx
	for i > 0 && IsCombiningMark(d.RuneAt(i-1)) {
		i--
	}
	if i > 0 {
		i--
	}
	return i
}

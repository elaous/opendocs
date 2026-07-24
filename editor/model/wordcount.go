// wordcount.go holds the word/character count status readout's
// pure logic -- countWords/countCharacters -- with no js/wasm build
// tag, the same "pure logic gets a plain native unit test" split
// undo.go's own doc comment establishes for undo.go. wordcount.go
// (wasm-only) is the thin status-bar wiring on top: which text
// (selection, if any, else the whole document) gets counted, and
// where the result is written.
package model

import "unicode"

// isWordBreakRune reports whether r separates words for counting
// purposes: ordinary whitespace, plus this document's own structural
// separators that aren't part of any word themselves -- '\n' (a
// block/paragraph boundary), SoftLineBreak (Shift+Enter's own forced
// line wrap within a block), and ColumnBreak (Ctrl/Cmd+Shift+Enter's
// forced jump to the next column -- see each one's own doc comment).
// unicode.IsSpace already covers both U+2028/U+2029 on its own (both
// are Unicode White_Space runes), so the explicit checks here are
// belt-and-suspenders documentation of intent, not strictly load-
// bearing -- but CountCharacters below can't rely on IsSpace the same
// way, since an ordinary space must still count there.
func isWordBreakRune(r rune) bool {
	return r == '\n' || r == SoftLineBreak || r == ColumnBreak || unicode.IsSpace(r)
}

// CountWords returns how many words are in s -- the same notion of
// "word" an ordinary word processor's own count uses: a maximal run
// of non-word-break runes, wherever it falls in s.
func CountWords(s string) int {
	n := 0
	inWord := false
	for _, r := range s {
		if isWordBreakRune(r) {
			inWord = false
			continue
		}
		if !inWord {
			n++
			inWord = true
		}
	}
	return n
}

// CountCharacters returns how many visible characters are in s --
// every rune except the structural separators isWordBreakRune's own
// doc comment already excludes from being a word themselves ('\n',
// SoftLineBreak, ColumnBreak). Plain spaces still count, matching
// Google Docs'/Word's own "characters" (not "characters, no spaces")
// count.
func CountCharacters(s string) int {
	n := 0
	for _, r := range s {
		if r == '\n' || r == SoftLineBreak || r == ColumnBreak {
			continue
		}
		n++
	}
	return n
}

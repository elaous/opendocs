// wordcountmodel.go holds the word/character count status readout's
// pure logic -- countWords/countCharacters -- with no js/wasm build
// tag, the same "pure logic gets a plain native unit test" split
// undomodel.go's own doc comment establishes for undo.go. wordcount.go
// (wasm-only) is the thin status-bar wiring on top: which text
// (selection, if any, else the whole document) gets counted, and
// where the result is written.
package editor

import "unicode"

// isWordBreakRune reports whether r separates words for counting
// purposes: ordinary whitespace, plus this document's own two
// structural separators that aren't part of any word themselves --
// '\n' (a block/paragraph boundary) and softLineBreak (Shift+Enter's
// own forced line wrap within a block -- see its own doc comment).
func isWordBreakRune(r rune) bool {
	return r == '\n' || r == softLineBreak || unicode.IsSpace(r)
}

// countWords returns how many words are in s -- the same notion of
// "word" an ordinary word processor's own count uses: a maximal run
// of non-word-break runes, wherever it falls in s.
func countWords(s string) int {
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

// countCharacters returns how many visible characters are in s --
// every rune except the two structural separators isWordBreakRune's
// own doc comment already excludes from being a word themselves
// ('\n', softLineBreak). Plain spaces still count, matching Google
// Docs'/Word's own "characters" (not "characters, no spaces") count.
func countCharacters(s string) int {
	n := 0
	for _, r := range s {
		if r == '\n' || r == softLineBreak {
			continue
		}
		n++
	}
	return n
}

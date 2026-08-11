//go:build opendocs_no_hyphenation

// hyphenation_patterns_stub.go is hyphenation_patterns.go's excluded-
// build counterpart -- task #181's build-time feature config. Built
// with `-tags opendocs_no_hyphenation`, HyphenatePositions always
// returns no candidates, so github.com/speedata/hyphenation and the
// embedded hyph-en-us pattern data become unreachable and the WASM
// linker drops them from main.wasm. Harmless at the call site:
// layout.go's own hyphenation lookahead already treats "no candidate
// positions" as "fall back to the ordinary character-level wrap,
// exactly as if the word weren't marked Hyphenatable at all" (see
// HyphenationBreak's own doc comment in hyphenation.go), so a
// hyphenation-less build just never offers a soft break -- no crash,
// no special-casing needed anywhere else.
//
// Measured (GOOS=js GOARCH=wasm go build -o main.wasm ./cmd/opendocs,
// with vs. without -tags opendocs_no_hyphenation): shrinks main.wasm
// by 35,299 bytes (~34.5KB, ~0.25% of the full build) -- real, but
// modest next to opendocs_no_docx's own ~1.41MB, since the embedded
// hyph-en-us pattern file and speedata/hyphenation are both small
// next to a real XML/zip office-document library.
package model

// HyphenatePositions is unavailable in this build
// (opendocs_no_hyphenation): always reports no hyphenation candidates.
func HyphenatePositions(word string) []int {
	return nil
}

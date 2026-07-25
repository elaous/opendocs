//go:build !ondesign_no_hyphenation

// hyphenation_patterns.go holds HyphenatePositions's own real
// implementation -- the embedded hyph-en-us pattern data (see
// dict/README.md for its own provenance/license) and
// github.com/speedata/hyphenation, the one real third-party
// dependency task #97's own hyphenation logic needs. Split out of
// hyphenation.go (which keeps the always-present, dependency-free
// geometry half) so both the embedded dictionary and the library can
// be excluded from a constrained-deployment build entirely -- task
// #181's build-time feature config. See
// hyphenation_patterns_stub.go's own doc comment for the matching
// excluded-build stub and the measured size this actually saves.
package model

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"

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
// on first call. Leftmin/Rightmin (2 real letters kept whole on each
// side of any break) match hyph-en-us.tex's own documented
// typesetting minimums -- without them, the raw Liang algorithm alone
// happily proposes ugly one-letter fragments like "a-larm".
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

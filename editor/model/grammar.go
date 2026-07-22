// grammar.go holds the grammar checker's pure logic -- pattern-based
// checks over the raw document text, no dictionary or network call
// needed -- with no js/wasm build tag, the same "pure logic gets a
// plain native unit test" split spell.go/layout.go already establish.
// grammarcheck.go (wasm-only) is the thin caching/rendering/context-
// menu wiring on top, mirroring spellcheck.go almost exactly.
//
// v1 scope: three purely mechanical checks (repeated word, doubled
// space, missing capitalization after a sentence-ending .!?) rather
// than anything that needs real language understanding (subject-verb
// agreement, tense, word choice) -- docs/ROADMAP.md's own "Language
// Hub" entry already calls out LanguageTool as the realistic path for
// that; hand-rolling it, or shipping a rule engine at that scale
// inside this wasm binary, isn't attempted here. Each rule below
// trades a known, documented false-positive/negative gap for staying
// simple and mechanical rather than guessing at English grammar -- see
// each rule function's own doc comment for what it accepts.
package model

import (
	"sort"
	"strings"
	"unicode"
)

// GrammarIssue is one flagged span plus its own single suggested fix
// -- unlike spell checking's several *candidate* corrections
// (SpellSuggestions), a grammar rule here always knows exactly what it
// wants to replace the flagged range with, so there's only ever one
// button to offer ("Fix", not a list of alternatives) in the context
// menu.
type GrammarIssue struct {
	Range      [2]int // rune-index [lo, hi) into the checked text
	Message    string // short human-readable description, e.g. "Repeated word"
	Suggestion string // replacement text for Range
}

// GrammarCheckRanges runs every offline rule against text and returns
// every flagged issue, ordered by Range[0] ascending -- the three
// rules below never flag overlapping spans (each looks for a
// different class of thing), so a plain sort by start is enough to
// give a stable, left-to-right order with no merge step needed.
func GrammarCheckRanges(text string) []GrammarIssue {
	runes := []rune(text)
	var issues []GrammarIssue
	issues = append(issues, repeatedWordIssues(runes)...)
	issues = append(issues, doubleSpaceIssues(runes)...)
	issues = append(issues, missingCapitalizationIssues(runes)...)
	sort.Slice(issues, func(i, j int) bool { return issues[i].Range[0] < issues[j].Range[0] })
	return issues
}

// wordSpan is one contiguous run of unicode letters -- grammar.go's
// own word tokenization, deliberately simpler than spell.go's
// isSpellWordRune-based one (no apostrophe/contraction handling): the
// rules below only ever need to know where a "word" starts and ends,
// not whether it's a real one.
type wordSpan struct{ lo, hi int }

func wordSpans(runes []rune) []wordSpan {
	var spans []wordSpan
	n := len(runes)
	i := 0
	for i < n {
		if !unicode.IsLetter(runes[i]) {
			i++
			continue
		}
		start := i
		for i < n && unicode.IsLetter(runes[i]) {
			i++
		}
		spans = append(spans, wordSpan{start, i})
	}
	return spans
}

// onlyPlainSpaces reports whether runes is non-empty and every rune in
// it is a plain space or tab -- never a newline, so a check built on
// this never spans a paragraph break.
func onlyPlainSpaces(runes []rune) bool {
	if len(runes) == 0 {
		return false
	}
	for _, r := range runes {
		if r != ' ' && r != '\t' {
			return false
		}
	}
	return true
}

// repeatedWordIssues flags a word immediately repeated (case-
// insensitive) with nothing but plain spaces/tabs between the two
// occurrences -- "the the", not "the them" or a word repeated across a
// paragraph break. Punctuation between the two occurrences blocks this
// rule entirely ("wait, wait" is intentional emphasis, not a mistake).
// The flagged range covers the SECOND occurrence plus its own leading
// whitespace, so applying its suggestion (always "") collapses
// "the the" to "the" cleanly rather than leaving a stray double space
// behind.
func repeatedWordIssues(runes []rune) []GrammarIssue {
	spans := wordSpans(runes)
	var issues []GrammarIssue
	for i := 1; i < len(spans); i++ {
		prev, cur := spans[i-1], spans[i]
		if !strings.EqualFold(string(runes[prev.lo:prev.hi]), string(runes[cur.lo:cur.hi])) {
			continue
		}
		if !onlyPlainSpaces(runes[prev.hi:cur.lo]) {
			continue
		}
		issues = append(issues, GrammarIssue{
			Range:      [2]int{prev.hi, cur.hi},
			Message:    "Repeated word",
			Suggestion: "",
		})
	}
	return issues
}

// doubleSpaceIssues flags a run of two or more consecutive plain
// spaces -- never tabs, and never crossing a '\n' (a run of spaces is
// always within a single line by construction, since '\n' itself
// isn't a space). Typing never produces this on its own, but pasted
// text or a document edited elsewhere often does.
func doubleSpaceIssues(runes []rune) []GrammarIssue {
	var issues []GrammarIssue
	n := len(runes)
	i := 0
	for i < n {
		if runes[i] != ' ' {
			i++
			continue
		}
		start := i
		for i < n && runes[i] == ' ' {
			i++
		}
		if i-start > 1 {
			issues = append(issues, GrammarIssue{
				Range:      [2]int{start, i},
				Message:    "Extra spaces",
				Suggestion: " ",
			})
		}
	}
	return issues
}

// missingCapitalizationIssues flags a lowercase letter that starts a
// new sentence -- immediately after a '.'/'!'/'?' plus one or more
// spaces. A known, deliberate false-positive source: a one- or two-
// letter "word" immediately before the punctuation (e.g. "e.g.",
// "Mr.") is skipped, on the heuristic that abbreviations are usually
// that short and an actual sentence-ending word almost never is --
// this catches most real abbreviations ("e.g. hello" isn't flagged)
// but not all ("etc. hello", "vs. reality" still are, wrongly) -- a
// real abbreviation dictionary is future work, not attempted here (see
// this file's own doc comment).
func missingCapitalizationIssues(runes []rune) []GrammarIssue {
	spans := wordSpans(runes)
	var issues []GrammarIssue
	for _, sp := range spans {
		if sp.hi >= len(runes) {
			continue
		}
		if runes[sp.hi] != '.' && runes[sp.hi] != '!' && runes[sp.hi] != '?' {
			continue
		}
		if sp.hi-sp.lo <= 2 {
			continue // short "word" right before the punctuation -- likely an abbreviation
		}
		j := sp.hi + 1
		spaceCount := 0
		for j < len(runes) && runes[j] == ' ' {
			j++
			spaceCount++
		}
		if spaceCount == 0 || j >= len(runes) {
			continue
		}
		r := runes[j]
		if !unicode.IsLower(r) {
			continue
		}
		issues = append(issues, GrammarIssue{
			Range:      [2]int{j, j + 1},
			Message:    "Sentence should start with a capital letter",
			Suggestion: string(unicode.ToUpper(r)),
		})
	}
	return issues
}

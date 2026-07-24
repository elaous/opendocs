// findreplace.go holds Find & Replace's pure data model --
// findMatch, findMatches, and the document methods that find/replace
// against it -- with no js/wasm build tag, the same "pure logic gets a
// plain native unit test" split undo.go's own doc comment
// establishes for undo.go. findreplace.go (wasm-only) is the panel UI
// and canvas-highlight rendering on top.
//
// This is a distinct code path from pluginapi.go's own findReplace:
// that one is a whole-document, always-case-sensitive replace-all with
// no notion of individual match positions, built for a plugin script
// that has no cursor of its own. The panel needs to highlight and step
// between individual matches (next/prev, replace-one), so it needs
// their positions kept around between redraws -- hence a distinct
// findMatch/findMatches pair here rather than reusing that function.
package model

import (
	"regexp"
	"unicode"
	"unicode/utf8"
)

// FindMatch is one match's rune-index range in the document's flat
// text (document.String()), half-open like every other range in this
// codebase: [Start, End).
type FindMatch struct {
	Start, End int
}

// FindMatches returns every non-overlapping match of query in text, in
// left-to-right order. matchCase off (the default) compares
// case-insensitively; wholeWord on additionally requires a non-word
// rune (or the text boundary) on both sides of the match, the same
// notion of a "word" isWordRune defines. An empty query matches
// nothing, the same "nothing to do" posture pluginapi.go's findReplace
// already takes for an empty old string.
func FindMatches(text, query []rune, matchCase, wholeWord bool) []FindMatch {
	if len(query) == 0 {
		return nil
	}
	hay, needle := text, query
	if !matchCase {
		hay = toLowerRunes(text)
		needle = toLowerRunes(query)
	}
	var matches []FindMatch
	for from := 0; ; {
		idx := indexRunes(hay, needle, from)
		if idx < 0 {
			break
		}
		end := idx + len(needle)
		if !wholeWord || isWholeWordMatch(text, idx, end) {
			matches = append(matches, FindMatch{Start: idx, End: end})
		}
		from = idx + len(needle)
	}
	return matches
}

func toLowerRunes(rs []rune) []rune {
	out := make([]rune, len(rs))
	for i, r := range rs {
		out[i] = unicode.ToLower(r)
	}
	return out
}

// isWholeWordMatch reports whether text[start:end] is bordered by a
// non-word rune (or the text's own start/end) on both sides -- a
// match's own casing is irrelevant here since letter-vs-not doesn't
// depend on case.
func isWholeWordMatch(text []rune, start, end int) bool {
	if start > 0 && isWordRune(text[start-1]) {
		return false
	}
	if end < len(text) && isWordRune(text[end]) {
		return false
	}
	return true
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

// FindAll returns every match of query against d's current text.
func (d *Document) FindAll(query string, matchCase, wholeWord bool) []FindMatch {
	return FindMatches([]rune(d.String()), []rune(query), matchCase, wholeWord)
}

// FindMatchesRegex is findMatches' regex-mode counterpart: pattern is
// a Go regular expression (RE2 syntax) rather than a literal
// substring, matched against text's own string form. matchCase off
// prepends "(?i)", Go's own inline case-insensitivity flag, rather
// than lowercasing text/pattern the way findMatches does -- regexp
// character classes and quantifiers don't survive a plain lowercase
// transform the way a literal string does. There's no wholeWord
// parameter: a regex author writes their own boundary with `\b`
// directly, so the find panel disables that checkbox in regex mode
// rather than trying to compose it automatically. regexp.Compile, not
// MustCompile: an invalid pattern is an expected state while a user is
// still mid-edit of it, not a programmer error -- the returned error
// is what the find panel shows in place of a match count. Byte
// offsets from Go's own regexp package are converted to rune offsets
// since every other range in this file (and findMatch itself) indexes
// by rune, not byte.
func FindMatchesRegex(text []rune, pattern string, matchCase bool) ([]FindMatch, error) {
	if pattern == "" {
		return nil, nil
	}
	if !matchCase {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	s := string(text)
	pairs := re.FindAllStringIndex(s, -1)
	matches := make([]FindMatch, 0, len(pairs))
	for _, p := range pairs {
		start := utf8.RuneCountInString(s[:p[0]])
		matches = append(matches, FindMatch{Start: start, End: start + utf8.RuneCountInString(s[p[0]:p[1]])})
	}
	return matches, nil
}

// FindAllRegex is findMatchesRegex applied to d's current text, the
// regex-mode counterpart to findAll.
func (d *Document) FindAllRegex(pattern string, matchCase bool) ([]FindMatch, error) {
	return FindMatchesRegex([]rune(d.String()), pattern, matchCase)
}

// ScopeMatches filters matches down to just those entirely within
// [lo, hi) -- the find panel's own "search within selection" toggle,
// applied as a plain filter over whole-document matches rather than
// re-deriving them against a narrowed substring, so every surviving
// match's Start/End stays in whole-document coordinates exactly as
// replaceMatch/selectMatch already expect, with no rebasing needed. A
// match straddling the boundary (starting inside the scope but ending
// past it, or vice versa) is excluded entirely rather than clipped --
// a partial match is not a match a user searching "within this
// selection" asked for.
func ScopeMatches(matches []FindMatch, lo, hi int) []FindMatch {
	var out []FindMatch
	for _, m := range matches {
		if m.Start >= lo && m.End <= hi {
			out = append(out, m)
		}
	}
	return out
}

// ReplaceMatch replaces exactly the text at m with newText, rebasing
// every live cursor the same way pluginapi.go's own findReplace does
// per match. m must be valid against the document's *current* text --
// callers replacing more than one match at a time (replaceAllMatches)
// must apply them highest-position-first so an earlier replace's
// length change never invalidates a later one's still-pending
// position.
func (d *Document) ReplaceMatch(m FindMatch, newText string) {
	newRunes := []rune(newText)
	f := d.FmtAt(m.Start)
	items := make([]Char, len(newRunes))
	for i, r := range newRunes {
		items[i] = Char{Rune: r, Fmt: f}
	}
	cs := d.Cursors()
	d.deleteRange(m.Start, m.End)
	d.buf.InsertAt(m.Start, items...)
	for i := range cs {
		cs[i].Pos = rebasePosition(cs[i].Pos, m.Start, m.End-m.Start, len(newRunes))
		cs[i].Anchor = rebasePosition(cs[i].Anchor, m.Start, m.End-m.Start, len(newRunes))
	}
	d.setCursors(cs)
}

// SelectMatch collapses to a single cursor selecting exactly m -- the
// same collapse-to-primary posture document.selectAll uses -- so the
// find panel's navigation/replace always act on one unambiguous
// target regardless of how many cursors happened to be live when the
// panel opened.
//
//nolint:unused // called from main.gox (js/wasm-only); invisible to a native-only lint pass, see ../.golangci.yml
func (d *Document) SelectMatch(m FindMatch) {
	d.Anchor, d.Cursor = m.Start, m.End
	d.ExtraCursors = nil
}

// ReplaceAllMatches replaces every match in matches with newText,
// applying highest-position-first (replaceMatch's own doc comment) so
// they can be a plain snapshot taken once up front rather than
// recomputed between each replace. Returns how many were replaced.
func (d *Document) ReplaceAllMatches(matches []FindMatch, newText string) int {
	for i := len(matches) - 1; i >= 0; i-- {
		d.ReplaceMatch(matches[i], newText)
	}
	return len(matches)
}

// wordRangeAt returns the [start, end) range of the word touching
// position idx -- the word containing idx if idx sits inside or right
// against one, or the next word after idx if idx sits in whitespace/
// punctuation with no word touching it at all (start == end if there
// is no word anywhere at or after idx either). Walking backward from
// idx and forward from idx independently, rather than first deciding
// "which word is this," correctly handles idx sitting at either edge
// of a word (immediately before its first letter or immediately after
// its last) as well as squarely inside one.
func (d *Document) wordRangeAt(idx int) (int, int) {
	n := d.Len()
	start, end := idx, idx
	for start > 0 && isWordRune(d.RuneAt(start-1)) {
		start--
	}
	for end < n && isWordRune(d.RuneAt(end)) {
		end++
	}
	if start != end {
		return start, end
	}
	for end < n && !isWordRune(d.RuneAt(end)) {
		end++
	}
	start = end
	for end < n && isWordRune(d.RuneAt(end)) {
		end++
	}
	return start, end
}

// SelectNextOccurrence is VSCode's own Ctrl+D ("Add Selection to Next
// Find Match", task #156): with no selection, selects the word
// touching the primary cursor first -- the same "nothing selected
// yet" bootstrap VSCode's own Ctrl+D takes, so the very first press
// has something to search for. With a selection already live, finds
// the next occurrence of that selection's own text (a literal,
// case-sensitive substring match -- not whole-word-only, so selecting
// part of a word and repeating still matches that substring inside
// longer words too, the same posture VSCode's own Ctrl+D takes) and
// adds it as a new cursor alongside every cursor already live, rather
// than replacing them -- repeated presses build up one more
// occurrence at a time. Search starts just past the primary
// selection's own end and wraps to the document's start once it runs
// off the end; occurrences some other live cursor already covers are
// skipped, so this always either adds a genuinely new one or, once
// every occurrence is already selected, is a no-op.
func (d *Document) SelectNextOccurrence() {
	if !d.HasSelection() {
		start, end := d.wordRangeAt(d.Cursor)
		if start == end {
			return
		}
		d.Anchor, d.Cursor = start, end
		return
	}
	lo, hi := d.Selection()
	query := d.TextRange(lo, hi)
	if query == "" {
		return
	}
	matches := d.FindAll(query, true, false)
	if len(matches) == 0 {
		return
	}

	selected := make(map[[2]int]bool, len(d.Cursors()))
	for _, c := range d.Cursors() {
		clo, chi := c.Anchor, c.Pos
		if clo > chi {
			clo, chi = chi, clo
		}
		selected[[2]int{clo, chi}] = true
	}
	pick := func(from int) (FindMatch, bool) {
		for _, m := range matches {
			if m.Start >= from && !selected[[2]int{m.Start, m.End}] {
				return m, true
			}
		}
		return FindMatch{}, false
	}
	next, ok := pick(hi)
	if !ok {
		next, ok = pick(0)
	}
	if !ok {
		return
	}
	d.setCursors(append(d.Cursors(), Cursor{Pos: next.End, Anchor: next.Start}))
}

// SelectAllOccurrences is VSCode's own Ctrl+Alt+L ("Select All
// Occurrences of Find Match", task #156 -- Ctrl+Shift+L in VSCode
// itself, already this app's own CommandLowercase default so it can't
// be reused here without breaking that existing shortcut). Same
// no-selection bootstrap SelectNextOccurrence's own doc comment
// describes, then selects every occurrence of the resulting
// selection's own text at once -- replacing whatever cursor(s) were
// live beforehand, unlike SelectNextOccurrence's own incremental add.
func (d *Document) SelectAllOccurrences() {
	if !d.HasSelection() {
		start, end := d.wordRangeAt(d.Cursor)
		if start == end {
			return
		}
		d.Anchor, d.Cursor = start, end
	}
	lo, hi := d.Selection()
	query := d.TextRange(lo, hi)
	if query == "" {
		return
	}
	matches := d.FindAll(query, true, false)
	if len(matches) == 0 {
		return
	}
	cs := make([]Cursor, len(matches))
	for i, m := range matches {
		cs[i] = Cursor{Pos: m.End, Anchor: m.Start}
	}
	d.setCursors(cs)
}

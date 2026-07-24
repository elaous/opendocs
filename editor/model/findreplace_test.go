package model

import "testing"

func matchRanges(matches []FindMatch) [][2]int {
	out := make([][2]int, len(matches))
	for i, m := range matches {
		out[i] = [2]int{m.Start, m.End}
	}
	return out
}

func TestFindMatchesEmptyQueryMatchesNothing(t *testing.T) {
	got := FindMatches([]rune("hello world"), []rune(""), false, false)
	if got != nil {
		t.Fatalf("findMatches(empty query) = %v, want nil", got)
	}
}

func TestFindMatchesCaseInsensitiveByDefault(t *testing.T) {
	got := FindMatches([]rune("Hello hello HELLO"), []rune("hello"), false, false)
	want := [][2]int{{0, 5}, {6, 11}, {12, 17}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(case-insensitive) = %v, want %v", got2, want)
	}
}

func TestFindMatchesCaseSensitive(t *testing.T) {
	got := FindMatches([]rune("Hello hello HELLO"), []rune("hello"), true, false)
	want := [][2]int{{6, 11}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(case-sensitive) = %v, want %v", got2, want)
	}
}

func TestFindMatchesNonOverlapping(t *testing.T) {
	// "aaaa" searched for "aa" -- overlapping would find 3 matches
	// (0-2, 1-3, 2-4); non-overlapping (this codebase's convention,
	// matching pluginapi.go's own findReplace) finds 2.
	got := FindMatches([]rune("aaaa"), []rune("aa"), true, false)
	want := [][2]int{{0, 2}, {2, 4}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(overlapping input) = %v, want %v", got2, want)
	}
}

func TestFindMatchesWholeWordExcludesSubstringHits(t *testing.T) {
	got := FindMatches([]rune("cat catalog concatenate cat"), []rune("cat"), true, true)
	want := [][2]int{{0, 3}, {24, 27}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(whole word) = %v, want %v (only the standalone \"cat\"s)", got2, want)
	}
}

func TestFindMatchesWholeWordAtTextBoundaries(t *testing.T) {
	got := FindMatches([]rune("cat"), []rune("cat"), true, true)
	want := [][2]int{{0, 3}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(whole word, whole text is the match) = %v, want %v", got2, want)
	}
}

func TestFindMatchesNoMatchReturnsNil(t *testing.T) {
	got := FindMatches([]rune("hello world"), []rune("xyz"), false, false)
	if len(got) != 0 {
		t.Fatalf("findMatches(no match) = %v, want empty", got)
	}
}

func equalRanges(got, want [][2]int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestFindMatchesRegexEmptyPatternMatchesNothing(t *testing.T) {
	got, err := FindMatchesRegex([]rune("hello world"), "", false)
	if err != nil {
		t.Fatalf("findMatchesRegex(empty pattern) error = %v, want nil", err)
	}
	if got != nil {
		t.Fatalf("findMatchesRegex(empty pattern) = %v, want nil", got)
	}
}

func TestFindMatchesRegexBasicPattern(t *testing.T) {
	got, err := FindMatchesRegex([]rune("cat1 cat22 cat"), `cat\d*`, true)
	if err != nil {
		t.Fatalf("findMatchesRegex: unexpected error %v", err)
	}
	want := [][2]int{{0, 4}, {5, 10}, {11, 14}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatchesRegex(cat\\d*) = %v, want %v", got2, want)
	}
}

func TestFindMatchesRegexCaseInsensitiveByDefault(t *testing.T) {
	got, err := FindMatchesRegex([]rune("Hello hello HELLO"), "hello", false)
	if err != nil {
		t.Fatalf("findMatchesRegex: unexpected error %v", err)
	}
	want := [][2]int{{0, 5}, {6, 11}, {12, 17}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatchesRegex(case-insensitive) = %v, want %v", got2, want)
	}
}

func TestFindMatchesRegexCaseSensitive(t *testing.T) {
	got, err := FindMatchesRegex([]rune("Hello hello HELLO"), "hello", true)
	if err != nil {
		t.Fatalf("findMatchesRegex: unexpected error %v", err)
	}
	want := [][2]int{{6, 11}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatchesRegex(case-sensitive) = %v, want %v", got2, want)
	}
}

func TestFindMatchesRegexInvalidPatternReturnsError(t *testing.T) {
	got, err := FindMatchesRegex([]rune("hello"), "(unclosed", false)
	if err == nil {
		t.Fatalf("findMatchesRegex(invalid pattern) error = nil, want a compile error")
	}
	if got != nil {
		t.Fatalf("findMatchesRegex(invalid pattern) = %v, want nil", got)
	}
}

func TestFindMatchesRegexConvertsByteOffsetsToRuneOffsets(t *testing.T) {
	// "café" has a multi-byte 'é' -- a byte offset used directly (Go's
	// own regexp.FindAllStringIndex return value) would land one past
	// where the rune offset actually should, since 'é' is 2 bytes but
	// 1 rune. "bar" starts at rune index 5 ("café "), not byte index 6.
	got, err := FindMatchesRegex([]rune("café bar"), "bar", true)
	if err != nil {
		t.Fatalf("findMatchesRegex: unexpected error %v", err)
	}
	want := [][2]int{{5, 8}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatchesRegex(multi-byte prefix) = %v, want %v (rune offsets, not byte offsets)", got2, want)
	}
}

func TestScopeMatchesKeepsOnlyFullyContainedMatches(t *testing.T) {
	matches := []FindMatch{{Start: 0, End: 3}, {Start: 5, End: 8}, {Start: 10, End: 13}}
	got := ScopeMatches(matches, 4, 9)
	want := [][2]int{{5, 8}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("scopeMatches([4,9)) = %v, want %v", got2, want)
	}
}

func TestScopeMatchesExcludesStraddlingMatches(t *testing.T) {
	// A match starting inside the scope but ending past it (or vice
	// versa) is excluded entirely, not clipped -- scopeMatches' own
	// doc comment.
	matches := []FindMatch{{Start: 2, End: 6}}
	if got := ScopeMatches(matches, 4, 10); len(got) != 0 {
		t.Fatalf("scopeMatches(straddling match) = %v, want empty", got)
	}
}

func TestDocumentFindAllUsesCurrentText(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("foo bar foo")
	got := matchRanges(d.FindAll("foo", true, false))
	want := [][2]int{{0, 3}, {8, 11}}
	if !equalRanges(got, want) {
		t.Fatalf("d.findAll(\"foo\") = %v, want %v", got, want)
	}
}

func TestDocumentFindAllRegexUsesCurrentText(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("foo1 bar foo22")
	got, err := d.FindAllRegex(`foo\d+`, true)
	if err != nil {
		t.Fatalf("d.findAllRegex: unexpected error %v", err)
	}
	want := [][2]int{{0, 4}, {9, 14}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("d.findAllRegex(\"foo\\\\d+\") = %v, want %v", got2, want)
	}
}

func TestDocumentReplaceMatchRebasesCursor(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("foo bar")
	d.Cursor = d.Len() // cursor sitting after "bar"
	d.Anchor = d.Cursor

	d.ReplaceMatch(FindMatch{Start: 0, End: 3}, "hello")
	if got := d.String(); got != "hello bar" {
		t.Fatalf("d.String() after replaceMatch = %q, want %q", got, "hello bar")
	}
	// "hello" (5 runes) is 2 longer than "foo" (3 runes), so the
	// cursor sitting after the replaced text shifts right by 2.
	if d.Cursor != len("hello bar") {
		t.Fatalf("d.Cursor after replaceMatch = %d, want %d (rebased past the replacement)", d.Cursor, len("hello bar"))
	}
}

func TestDocumentReplaceAllMatchesAppliesHighestPositionFirst(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("foo bar foo baz foo")
	matches := d.FindAll("foo", true, false)
	if len(matches) != 3 {
		t.Fatalf("findAll(\"foo\") = %d matches, want 3", len(matches))
	}
	n := d.ReplaceAllMatches(matches, "X")
	if n != 3 {
		t.Fatalf("replaceAllMatches returned %d, want 3", n)
	}
	if got := d.String(); got != "X bar X baz X" {
		t.Fatalf("d.String() after replaceAllMatches = %q, want %q", got, "X bar X baz X")
	}
}

func cursorRanges(cs []Cursor) [][2]int {
	out := make([][2]int, len(cs))
	for i, c := range cs {
		lo, hi := c.Anchor, c.Pos
		if lo > hi {
			lo, hi = hi, lo
		}
		out[i] = [2]int{lo, hi}
	}
	return out
}

func TestWordRangeAtInsideWord(t *testing.T) {
	d := newTestDoc("hello world")
	if start, end := d.wordRangeAt(2); start != 0 || end != 5 {
		t.Fatalf("wordRangeAt(2) = (%d, %d), want (0, 5)", start, end)
	}
}

func TestWordRangeAtBeforeWord(t *testing.T) {
	d := newTestDoc("hello world")
	if start, end := d.wordRangeAt(0); start != 0 || end != 5 {
		t.Fatalf("wordRangeAt(0) = (%d, %d), want (0, 5)", start, end)
	}
}

func TestWordRangeAtAfterWord(t *testing.T) {
	d := newTestDoc("hello world")
	if start, end := d.wordRangeAt(5); start != 0 || end != 5 {
		t.Fatalf("wordRangeAt(5) = (%d, %d), want (0, 5) (touching \"hello\"'s own end)", start, end)
	}
}

func TestWordRangeAtInWhitespaceFindsNextWord(t *testing.T) {
	d := newTestDoc("hello   world")
	if start, end := d.wordRangeAt(6); start != 8 || end != 13 {
		t.Fatalf("wordRangeAt(6) = (%d, %d), want (8, 13) (\"world\")", start, end)
	}
}

func TestWordRangeAtNoWordAnywhereAfter(t *testing.T) {
	d := newTestDoc("hello   ")
	if start, end := d.wordRangeAt(6); start != end {
		t.Fatalf("wordRangeAt(6) = (%d, %d), want start == end (no word left)", start, end)
	}
}

func TestSelectNextOccurrenceBootstrapsFromWordAtCursor(t *testing.T) {
	d := newTestDoc("cat dog cat")
	d.Cursor, d.Anchor = 1, 1 // inside "cat"

	d.SelectNextOccurrence()

	if d.Anchor != 0 || d.Cursor != 3 {
		t.Fatalf("Anchor/Cursor = %d/%d, want 0/3 (\"cat\" selected)", d.Anchor, d.Cursor)
	}
}

func TestSelectNextOccurrenceAddsNextMatchAsNewCursor(t *testing.T) {
	d := newTestDoc("cat dog cat")
	d.Anchor, d.Cursor = 0, 3 // "cat" selected

	d.SelectNextOccurrence()

	cursors := d.Cursors()
	if len(cursors) != 2 {
		t.Fatalf("len(Cursors()) = %d, want 2, got %+v", len(cursors), cursors)
	}
	got := cursorRanges(cursors)
	want := [][2]int{{0, 3}, {8, 11}}
	if got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("cursor ranges = %v, want %v", got, want)
	}
}

func TestSelectNextOccurrenceWrapsAroundToStart(t *testing.T) {
	d := newTestDoc("cat dog cat")
	d.Anchor, d.Cursor = 8, 11 // the second "cat" already selected

	d.SelectNextOccurrence()

	cursors := d.Cursors()
	if len(cursors) != 2 {
		t.Fatalf("len(Cursors()) = %d, want 2, got %+v", len(cursors), cursors)
	}
	got := cursorRanges(cursors)
	want := [][2]int{{0, 3}, {8, 11}}
	if got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("cursor ranges = %v, want %v (wrapped around to the first \"cat\")", got, want)
	}
}

func TestSelectNextOccurrenceNoOpWhenEveryOccurrenceAlreadySelected(t *testing.T) {
	d := newTestDoc("cat dog")
	d.Anchor, d.Cursor = 0, 3 // "cat" -- only one occurrence in the whole document

	d.SelectNextOccurrence()

	if len(d.ExtraCursors) != 0 {
		t.Fatalf("ExtraCursors = %+v, want none (the only occurrence is already selected)", d.ExtraCursors)
	}
}

func TestSelectNextOccurrenceMatchesSubstringInsideLongerWords(t *testing.T) {
	d := newTestDoc("cat category")
	d.Anchor, d.Cursor = 0, 3 // "cat"

	d.SelectNextOccurrence()

	cursors := d.Cursors()
	got := cursorRanges(cursors)
	want := [][2]int{{0, 3}, {4, 7}}
	if len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("cursor ranges = %v, want %v (matches \"cat\" inside \"category\" too, not whole-word-only)", got, want)
	}
}

func TestSelectAllOccurrencesBootstrapsFromWordAtCursor(t *testing.T) {
	d := newTestDoc("cat dog cat bird cat")
	d.Cursor, d.Anchor = 1, 1 // inside the first "cat", no selection yet

	d.SelectAllOccurrences()

	cursors := d.Cursors()
	got := cursorRanges(cursors)
	want := [][2]int{{0, 3}, {8, 11}, {17, 20}}
	if len(got) != len(want) {
		t.Fatalf("len(Cursors()) = %d, want %d, got %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cursor %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestSelectAllOccurrencesReplacesExistingCursors(t *testing.T) {
	d := newTestDoc("cat dog cat")
	d.Anchor, d.Cursor = 0, 3                      // "cat" selected
	d.ExtraCursors = []Cursor{{Pos: 5, Anchor: 5}} // an unrelated extra cursor

	d.SelectAllOccurrences()

	cursors := d.Cursors()
	got := cursorRanges(cursors)
	want := [][2]int{{0, 3}, {8, 11}}
	if len(got) != len(want) {
		t.Fatalf("len(Cursors()) = %d, want %d, got %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("cursor %d = %v, want %v (the unrelated extra cursor should be gone)", i, got[i], want[i])
		}
	}
}

func TestSelectAllOccurrencesNoOpWithNoWordAtCursorAndNoSelection(t *testing.T) {
	d := newTestDoc("   ")
	d.Cursor, d.Anchor = 1, 1

	d.SelectAllOccurrences()

	if len(d.ExtraCursors) != 0 || d.HasSelection() {
		t.Fatalf("expected a no-op with no word to bootstrap from, got cursor=%d anchor=%d extra=%+v", d.Cursor, d.Anchor, d.ExtraCursors)
	}
}

func TestIsWordRune(t *testing.T) {
	for _, r := range []rune{'a', 'Z', '0', '_'} {
		if !isWordRune(r) {
			t.Fatalf("isWordRune(%q) = false, want true", r)
		}
	}
	for _, r := range []rune{' ', '.', '-', '\n'} {
		if isWordRune(r) {
			t.Fatalf("isWordRune(%q) = true, want false", r)
		}
	}
}

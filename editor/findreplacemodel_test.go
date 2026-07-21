package editor

import "testing"

func matchRanges(matches []findMatch) [][2]int {
	out := make([][2]int, len(matches))
	for i, m := range matches {
		out[i] = [2]int{m.Start, m.End}
	}
	return out
}

func TestFindMatchesEmptyQueryMatchesNothing(t *testing.T) {
	got := findMatches([]rune("hello world"), []rune(""), false, false)
	if got != nil {
		t.Fatalf("findMatches(empty query) = %v, want nil", got)
	}
}

func TestFindMatchesCaseInsensitiveByDefault(t *testing.T) {
	got := findMatches([]rune("Hello hello HELLO"), []rune("hello"), false, false)
	want := [][2]int{{0, 5}, {6, 11}, {12, 17}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(case-insensitive) = %v, want %v", got2, want)
	}
}

func TestFindMatchesCaseSensitive(t *testing.T) {
	got := findMatches([]rune("Hello hello HELLO"), []rune("hello"), true, false)
	want := [][2]int{{6, 11}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(case-sensitive) = %v, want %v", got2, want)
	}
}

func TestFindMatchesNonOverlapping(t *testing.T) {
	// "aaaa" searched for "aa" -- overlapping would find 3 matches
	// (0-2, 1-3, 2-4); non-overlapping (this codebase's convention,
	// matching pluginapi.go's own findReplace) finds 2.
	got := findMatches([]rune("aaaa"), []rune("aa"), true, false)
	want := [][2]int{{0, 2}, {2, 4}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(overlapping input) = %v, want %v", got2, want)
	}
}

func TestFindMatchesWholeWordExcludesSubstringHits(t *testing.T) {
	got := findMatches([]rune("cat catalog concatenate cat"), []rune("cat"), true, true)
	want := [][2]int{{0, 3}, {24, 27}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(whole word) = %v, want %v (only the standalone \"cat\"s)", got2, want)
	}
}

func TestFindMatchesWholeWordAtTextBoundaries(t *testing.T) {
	got := findMatches([]rune("cat"), []rune("cat"), true, true)
	want := [][2]int{{0, 3}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatches(whole word, whole text is the match) = %v, want %v", got2, want)
	}
}

func TestFindMatchesNoMatchReturnsNil(t *testing.T) {
	got := findMatches([]rune("hello world"), []rune("xyz"), false, false)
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
	got, err := findMatchesRegex([]rune("hello world"), "", false)
	if err != nil {
		t.Fatalf("findMatchesRegex(empty pattern) error = %v, want nil", err)
	}
	if got != nil {
		t.Fatalf("findMatchesRegex(empty pattern) = %v, want nil", got)
	}
}

func TestFindMatchesRegexBasicPattern(t *testing.T) {
	got, err := findMatchesRegex([]rune("cat1 cat22 cat"), `cat\d*`, true)
	if err != nil {
		t.Fatalf("findMatchesRegex: unexpected error %v", err)
	}
	want := [][2]int{{0, 4}, {5, 10}, {11, 14}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatchesRegex(cat\\d*) = %v, want %v", got2, want)
	}
}

func TestFindMatchesRegexCaseInsensitiveByDefault(t *testing.T) {
	got, err := findMatchesRegex([]rune("Hello hello HELLO"), "hello", false)
	if err != nil {
		t.Fatalf("findMatchesRegex: unexpected error %v", err)
	}
	want := [][2]int{{0, 5}, {6, 11}, {12, 17}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatchesRegex(case-insensitive) = %v, want %v", got2, want)
	}
}

func TestFindMatchesRegexCaseSensitive(t *testing.T) {
	got, err := findMatchesRegex([]rune("Hello hello HELLO"), "hello", true)
	if err != nil {
		t.Fatalf("findMatchesRegex: unexpected error %v", err)
	}
	want := [][2]int{{6, 11}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatchesRegex(case-sensitive) = %v, want %v", got2, want)
	}
}

func TestFindMatchesRegexInvalidPatternReturnsError(t *testing.T) {
	got, err := findMatchesRegex([]rune("hello"), "(unclosed", false)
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
	got, err := findMatchesRegex([]rune("café bar"), "bar", true)
	if err != nil {
		t.Fatalf("findMatchesRegex: unexpected error %v", err)
	}
	want := [][2]int{{5, 8}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("findMatchesRegex(multi-byte prefix) = %v, want %v (rune offsets, not byte offsets)", got2, want)
	}
}

func TestScopeMatchesKeepsOnlyFullyContainedMatches(t *testing.T) {
	matches := []findMatch{{Start: 0, End: 3}, {Start: 5, End: 8}, {Start: 10, End: 13}}
	got := scopeMatches(matches, 4, 9)
	want := [][2]int{{5, 8}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("scopeMatches([4,9)) = %v, want %v", got2, want)
	}
}

func TestScopeMatchesExcludesStraddlingMatches(t *testing.T) {
	// A match starting inside the scope but ending past it (or vice
	// versa) is excluded entirely, not clipped -- scopeMatches' own
	// doc comment.
	matches := []findMatch{{Start: 2, End: 6}}
	if got := scopeMatches(matches, 4, 10); len(got) != 0 {
		t.Fatalf("scopeMatches(straddling match) = %v, want empty", got)
	}
}

func TestDocumentFindAllUsesCurrentText(t *testing.T) {
	d := newDocumentWithReplica("r1")
	d.insert("foo bar foo")
	got := matchRanges(d.findAll("foo", true, false))
	want := [][2]int{{0, 3}, {8, 11}}
	if !equalRanges(got, want) {
		t.Fatalf("d.findAll(\"foo\") = %v, want %v", got, want)
	}
}

func TestDocumentFindAllRegexUsesCurrentText(t *testing.T) {
	d := newDocumentWithReplica("r1")
	d.insert("foo1 bar foo22")
	got, err := d.findAllRegex(`foo\d+`, true)
	if err != nil {
		t.Fatalf("d.findAllRegex: unexpected error %v", err)
	}
	want := [][2]int{{0, 4}, {9, 14}}
	if got2 := matchRanges(got); !equalRanges(got2, want) {
		t.Fatalf("d.findAllRegex(\"foo\\\\d+\") = %v, want %v", got2, want)
	}
}

func TestDocumentReplaceMatchRebasesCursor(t *testing.T) {
	d := newDocumentWithReplica("r1")
	d.insert("foo bar")
	d.Cursor = d.Len() // cursor sitting after "bar"
	d.Anchor = d.Cursor

	d.replaceMatch(findMatch{Start: 0, End: 3}, "hello")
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
	d := newDocumentWithReplica("r1")
	d.insert("foo bar foo baz foo")
	matches := d.findAll("foo", true, false)
	if len(matches) != 3 {
		t.Fatalf("findAll(\"foo\") = %d matches, want 3", len(matches))
	}
	n := d.replaceAllMatches(matches, "X")
	if n != 3 {
		t.Fatalf("replaceAllMatches returned %d, want 3", n)
	}
	if got := d.String(); got != "X bar X baz X" {
		t.Fatalf("d.String() after replaceAllMatches = %q, want %q", got, "X bar X baz X")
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

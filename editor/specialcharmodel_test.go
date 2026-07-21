package editor

import (
	"strings"
	"testing"
)

func TestFilterSpecialCharsEmptyQueryReturnsFullTable(t *testing.T) {
	got := FilterSpecialChars("")
	if len(got) != len(SpecialChars) {
		t.Fatalf("filterSpecialChars(\"\") returned %d entries, want the full table (%d)", len(got), len(SpecialChars))
	}
}

func TestFilterSpecialCharsWhitespaceOnlyQueryReturnsFullTable(t *testing.T) {
	got := FilterSpecialChars("   ")
	if len(got) != len(SpecialChars) {
		t.Fatalf("filterSpecialChars(whitespace) returned %d entries, want the full table (%d)", len(got), len(SpecialChars))
	}
}

func TestFilterSpecialCharsMatchesCaseInsensitively(t *testing.T) {
	got := FilterSpecialChars("EM DASH")
	if len(got) != 1 || got[0].Char != "—" {
		t.Fatalf("filterSpecialChars(\"EM DASH\") = %v, want just the em dash entry", got)
	}
}

func TestFilterSpecialCharsMatchesSubstring(t *testing.T) {
	got := FilterSpecialChars("arrow")
	if len(got) == 0 {
		t.Fatalf("filterSpecialChars(\"arrow\") = empty, want every arrow entry")
	}
	for _, sc := range got {
		if !strings.Contains(strings.ToLower(sc.Name), "arrow") {
			t.Fatalf("filterSpecialChars(\"arrow\") included %+v, whose Name doesn't contain \"arrow\"", sc)
		}
	}
}

func TestFilterSpecialCharsNoMatchReturnsEmpty(t *testing.T) {
	got := FilterSpecialChars("xyzzy-not-a-real-symbol-name")
	if len(got) != 0 {
		t.Fatalf("filterSpecialChars(no match) = %v, want empty", got)
	}
}

func TestExpandSymbolRangesFlattensToIndividualEntries(t *testing.T) {
	entries, truncated := ExpandSymbolRanges([]SymbolRange{{Lo: 0x41, Hi: 0x43}, {Lo: 0x2014, Hi: 0x2014}}, 100)
	if truncated != 0 {
		t.Fatalf("truncated = %d, want 0 (well under the cap)", truncated)
	}
	want := []SpecialChar{
		{Char: "A", Name: "U+0041"},
		{Char: "B", Name: "U+0042"},
		{Char: "C", Name: "U+0043"},
		{Char: "—", Name: "U+2014"},
	}
	if len(entries) != len(want) {
		t.Fatalf("expandSymbolRanges = %+v, want %+v", entries, want)
	}
	for i := range want {
		if entries[i] != want[i] {
			t.Fatalf("entries[%d] = %+v, want %+v", i, entries[i], want[i])
		}
	}
}

func TestExpandSymbolRangesRespectsCapAndReportsTruncation(t *testing.T) {
	entries, truncated := ExpandSymbolRanges([]SymbolRange{{Lo: 0x41, Hi: 0x5A}}, 5) // 26 letters, cap 5
	if len(entries) != 5 {
		t.Fatalf("len(entries) = %d, want the 5-entry cap", len(entries))
	}
	if truncated != 21 {
		t.Fatalf("truncated = %d, want 21 (26 total - 5 shown)", truncated)
	}
}

func TestExpandSymbolRangesSkipsInvertedRange(t *testing.T) {
	// Hi < Lo shouldn't happen from a well-formed fontserver response,
	// but a malformed one shouldn't spin an unbounded/negative loop
	// either -- it's just skipped.
	entries, truncated := ExpandSymbolRanges([]SymbolRange{{Lo: 10, Hi: 5}}, 100)
	if len(entries) != 0 || truncated != 0 {
		t.Fatalf("expandSymbolRanges(inverted range) = entries=%v truncated=%d, want both empty/zero", entries, truncated)
	}
}

func TestExpandSymbolRangesEmptyInput(t *testing.T) {
	entries, truncated := ExpandSymbolRanges(nil, 100)
	if entries != nil || truncated != 0 {
		t.Fatalf("expandSymbolRanges(nil) = entries=%v truncated=%d, want nil/0", entries, truncated)
	}
}

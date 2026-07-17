package main

import (
	"strings"
	"testing"
)

func TestFilterSpecialCharsEmptyQueryReturnsFullTable(t *testing.T) {
	got := filterSpecialChars("")
	if len(got) != len(specialChars) {
		t.Fatalf("filterSpecialChars(\"\") returned %d entries, want the full table (%d)", len(got), len(specialChars))
	}
}

func TestFilterSpecialCharsWhitespaceOnlyQueryReturnsFullTable(t *testing.T) {
	got := filterSpecialChars("   ")
	if len(got) != len(specialChars) {
		t.Fatalf("filterSpecialChars(whitespace) returned %d entries, want the full table (%d)", len(got), len(specialChars))
	}
}

func TestFilterSpecialCharsMatchesCaseInsensitively(t *testing.T) {
	got := filterSpecialChars("EM DASH")
	if len(got) != 1 || got[0].Char != "—" {
		t.Fatalf("filterSpecialChars(\"EM DASH\") = %v, want just the em dash entry", got)
	}
}

func TestFilterSpecialCharsMatchesSubstring(t *testing.T) {
	got := filterSpecialChars("arrow")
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
	got := filterSpecialChars("xyzzy-not-a-real-symbol-name")
	if len(got) != 0 {
		t.Fatalf("filterSpecialChars(no match) = %v, want empty", got)
	}
}

package model

import (
	"strings"
	"testing"
)

func TestMarkForIndexIsANoOpWithAnEmptyTerm(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.MarkForIndex(0, "")
	if len(d.IndexMarks) != 0 {
		t.Fatalf("IndexMarks after MarkForIndex(0, \"\") = %v, want none", d.IndexMarks)
	}
}

func TestMarkForIndexAppendsAMark(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("some text")
	d.MarkForIndex(3, "example")
	if len(d.IndexMarks) != 1 {
		t.Fatalf("IndexMarks after one MarkForIndex = %v, want 1 entry", d.IndexMarks)
	}
	if got := d.IndexMarks[0]; got.Term != "example" || got.Pos != 3 {
		t.Fatalf("IndexMarks[0] = %+v, want {Term: example, Pos: 3}", got)
	}
}

func TestRemoveIndexMarkRemovesByIndexAndIgnoresOutOfRange(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.MarkForIndex(0, "one")
	d.MarkForIndex(1, "two")
	d.RemoveIndexMark(0)
	if len(d.IndexMarks) != 1 || d.IndexMarks[0].Term != "two" {
		t.Fatalf("IndexMarks after removing index 0 = %v, want just {two, 1}", d.IndexMarks)
	}
	d.RemoveIndexMark(5) // out of range, must not panic or mutate
	if len(d.IndexMarks) != 1 {
		t.Fatalf("IndexMarks after an out-of-range RemoveIndexMark = %v, want unchanged", d.IndexMarks)
	}
	d.RemoveIndexMark(-1)
	if len(d.IndexMarks) != 1 {
		t.Fatalf("IndexMarks after a negative RemoveIndexMark = %v, want unchanged", d.IndexMarks)
	}
}

func TestGenerateIndexEmptyWithNoMarks(t *testing.T) {
	if got := GenerateIndex(nil, func(int) int { return 0 }); got != "" {
		t.Fatalf("GenerateIndex(nil) = %q, want \"\"", got)
	}
}

func TestGenerateIndexSortsAlphabeticallyAndDedupesPages(t *testing.T) {
	marks := []IndexMark{
		{Term: "Zebra", Pos: 10},
		{Term: "Apple", Pos: 1},
		{Term: "apple", Pos: 40}, // case-insensitive merge with "Apple"
		{Term: "Apple", Pos: 41}, // same page as the previous mark once through pageOf -- deduped
	}
	pageOf := func(pos int) int {
		switch {
		case pos == 10:
			return 4 // page 5
		case pos == 1:
			return 0 // page 1
		case pos == 40, pos == 41:
			return 2 // page 3, twice
		}
		return 0
	}
	got := GenerateIndex(marks, pageOf)
	lines := strings.Split(got, "\n")
	if len(lines) != 2 {
		t.Fatalf("GenerateIndex = %q, want 2 lines (Apple, Zebra merged/sorted), got %d", got, len(lines))
	}
	if !strings.HasPrefix(lines[0], "Apple") {
		t.Fatalf("line 0 = %q, want to start with Apple (alphabetically first, and the first-seen casing)", lines[0])
	}
	if !strings.HasSuffix(lines[0], "1, 3") {
		t.Fatalf("line 0 = %q, want pages \"1, 3\" (sorted, deduped -- two Apple marks share page 3)", lines[0])
	}
	if !strings.HasPrefix(lines[1], "Zebra") || !strings.HasSuffix(lines[1], "5") {
		t.Fatalf("line 1 = %q, want \"Zebra ... 5\"", lines[1])
	}
}

func TestGenerateIndexSkipsBlankTerms(t *testing.T) {
	marks := []IndexMark{{Term: "  ", Pos: 0}, {Term: "real", Pos: 1}}
	got := GenerateIndex(marks, func(int) int { return 0 })
	if got != "real  1" {
		t.Fatalf("GenerateIndex(with a blank term) = %q, want just the real entry", got)
	}
}

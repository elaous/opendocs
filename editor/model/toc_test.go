package model

import (
	"strings"
	"testing"
)

func TestGenerateTableOfContentsEmptyWithNoHeadings(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("just a plain paragraph, no headings")
	if got := GenerateTableOfContents(d.Outline(), func(int) int { return 0 }); got != "" {
		t.Fatalf("GenerateTableOfContents(no headings) = %q, want \"\"", got)
	}
}

func TestGenerateTableOfContentsListsHeadingsWithIndentAndPageNumbers(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.NewlineSmart()
	d.Insert("intro text")
	d.NewlineSmart()
	d.Insert("Section")
	d.Blocks[2].Kind = BlockHeading2
	d.NewlineSmart()
	d.Insert("more text")

	entries := d.Outline()
	if len(entries) != 2 {
		t.Fatalf("d.Outline() = %v, want 2 entries", entries)
	}
	titlePos, sectionPos := entries[0].Pos, entries[1].Pos
	pageOf := func(pos int) int {
		if pos == titlePos {
			return 0 // "Title" lands on page 1 (0-indexed page 0)
		}
		if pos == sectionPos {
			return 2 // "Section" lands on page 3 (0-indexed page 2)
		}
		t.Fatalf("pageOf called with unexpected pos %d", pos)
		return 0
	}
	got := GenerateTableOfContents(entries, pageOf)

	lines := strings.Split(got, "\n")
	if len(lines) != 2 {
		t.Fatalf("GenerateTableOfContents = %q, want 2 lines, got %d", got, len(lines))
	}
	if !strings.HasPrefix(lines[0], "Title") {
		t.Fatalf("line 0 = %q, want to start with the unindented Level-1 heading text", lines[0])
	}
	if !strings.HasSuffix(lines[0], "1") {
		t.Fatalf("line 0 = %q, want to end with page 1", lines[0])
	}
	if !strings.HasPrefix(lines[1], "  Section") {
		t.Fatalf("line 1 = %q, want to start with a 2-space-indented Level-2 heading text", lines[1])
	}
	if !strings.HasSuffix(lines[1], "3") {
		t.Fatalf("line 1 = %q, want to end with page 3", lines[1])
	}
	if !strings.Contains(lines[0], ".") {
		t.Fatalf("line 0 = %q, want leader dots between the label and the page number", lines[0])
	}
}

func TestGenerateTableOfContentsLongLabelStillGetsAMinimumLeader(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	longTitle := "A heading whose own text alone is already longer than the target line width"
	d.Insert(longTitle)
	d.Blocks[0].Kind = BlockHeading1

	got := GenerateTableOfContents(d.Outline(), func(int) int { return 41 }) // page 42
	if !strings.HasPrefix(got, longTitle) {
		t.Fatalf("GenerateTableOfContents(long label) = %q, want to start with the full label text", got)
	}
	if !strings.HasSuffix(got, "42") {
		t.Fatalf("GenerateTableOfContents(long label) = %q, want to end with page 42", got)
	}
	if !strings.Contains(got, ".") {
		t.Fatalf("GenerateTableOfContents(long label) = %q, want at least a minimal leader even when the label overruns the target width", got)
	}
}

package editor

import "testing"

func TestOutlineEmptyDocumentHasNoEntries(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	if entries := d.Outline(); len(entries) != 0 {
		t.Fatalf("outline() on an empty (paragraph-only) document = %v, want empty", entries)
	}
}

func TestOutlineListsHeadingsInOrderWithCorrectLevels(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.newlineSmart()
	d.Insert("intro text")
	d.newlineSmart()
	d.Insert("Section")
	d.Blocks[2].Kind = BlockHeading2
	d.newlineSmart()
	d.Insert("more text")

	entries := d.Outline()
	if len(entries) != 2 {
		t.Fatalf("outline() = %v, want 2 entries (the two headings, not the plain paragraphs)", entries)
	}
	if entries[0].Level != 1 || entries[0].Text != "Title" {
		t.Fatalf("entries[0] = %+v, want Level=1 Text=Title", entries[0])
	}
	if entries[1].Level != 2 || entries[1].Text != "Section" {
		t.Fatalf("entries[1] = %+v, want Level=2 Text=Section", entries[1])
	}
}

func TestOutlineEntryPosPointsAtTheHeadingsOwnStart(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("first")
	d.newlineSmart()
	d.Insert("Heading")
	d.Blocks[1].Kind = BlockHeading1

	entries := d.Outline()
	if len(entries) != 1 {
		t.Fatalf("outline() = %v, want 1 entry", entries)
	}
	lines := d.LogicalLines()
	want := lines[1].Start // the second logical line, where "Heading" starts
	if entries[0].Pos != want {
		t.Fatalf("entries[0].Pos = %d, want %d", entries[0].Pos, want)
	}
}

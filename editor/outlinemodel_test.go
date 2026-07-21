package editor

import "testing"

func TestOutlineEmptyDocumentHasNoEntries(t *testing.T) {
	d := newDocumentWithReplica("r1")
	if entries := d.outline(); len(entries) != 0 {
		t.Fatalf("outline() on an empty (paragraph-only) document = %v, want empty", entries)
	}
}

func TestOutlineListsHeadingsInOrderWithCorrectLevels(t *testing.T) {
	d := newDocumentWithReplica("r1")
	d.insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.newlineSmart()
	d.insert("intro text")
	d.newlineSmart()
	d.insert("Section")
	d.Blocks[2].Kind = BlockHeading2
	d.newlineSmart()
	d.insert("more text")

	entries := d.outline()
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
	d := newDocumentWithReplica("r1")
	d.insert("first")
	d.newlineSmart()
	d.insert("Heading")
	d.Blocks[1].Kind = BlockHeading1

	entries := d.outline()
	if len(entries) != 1 {
		t.Fatalf("outline() = %v, want 1 entry", entries)
	}
	lines := d.logicalLines()
	want := lines[1].Start // the second logical line, where "Heading" starts
	if entries[0].Pos != want {
		t.Fatalf("entries[0].Pos = %d, want %d", entries[0].Pos, want)
	}
}

package model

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
	d.NewlineSmart()
	d.Insert("intro text")
	d.NewlineSmart()
	d.Insert("Section")
	d.Blocks[2].Kind = BlockHeading2
	d.NewlineSmart()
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

// TestOutlineIncludesStyleOnlyHeadingLevels covers Heading 4-6: real
// built-in styles (styles.go's own builtinStyles), but with no
// BlockKind of their own -- a block styled "Heading 5" via StyleName
// alone (Kind staying BlockParagraph) must still show up in Outline(),
// since detection is purely style-driven now.
func TestOutlineIncludesStyleOnlyHeadingLevels(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("Deep heading")
	d.Blocks[0].StyleName = "Heading 5"

	entries := d.Outline()
	if len(entries) != 1 {
		t.Fatalf("outline() = %v, want 1 entry", entries)
	}
	if entries[0].Level != 5 || entries[0].Text != "Deep heading" {
		t.Fatalf("entries[0] = %+v, want Level=5 Text=\"Deep heading\"", entries[0])
	}
}

// TestOutlineReflectsAddingAndRemovingAStylesOutlineLevel is the
// literal "rebuild the outline/TOC when I add or remove styles used to
// build it" scenario: a wholly custom style starts with no
// OutlineLevel (invisible to Outline()), gets one assigned (now
// included), then has it cleared again (excluded again) -- all without
// touching the block itself, only the style it references.
func TestOutlineReflectsAddingAndRemovingAStylesOutlineLevel(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("Section Title")
	d.SetStyle("Custom Section", Style{Name: "Custom Section", FontSizeMultiplier: 1, LineHeightMultiplier: 1})
	d.Blocks[0].StyleName = "Custom Section"

	if entries := d.Outline(); len(entries) != 0 {
		t.Fatalf("outline() with a custom style that has no OutlineLevel = %v, want empty", entries)
	}

	d.SetStyle("Custom Section", Style{Name: "Custom Section", FontSizeMultiplier: 1, LineHeightMultiplier: 1, OutlineLevel: 2})
	entries := d.Outline()
	if len(entries) != 1 || entries[0].Level != 2 || entries[0].Text != "Section Title" {
		t.Fatalf("outline() after assigning OutlineLevel: 2 = %v, want [{Level:2 Text:\"Section Title\" ...}]", entries)
	}

	d.SetStyle("Custom Section", Style{Name: "Custom Section", FontSizeMultiplier: 1, LineHeightMultiplier: 1, OutlineLevel: 0})
	if entries := d.Outline(); len(entries) != 0 {
		t.Fatalf("outline() after clearing OutlineLevel back to 0 = %v, want empty again", entries)
	}
}

func TestOutlineEntryPosPointsAtTheHeadingsOwnStart(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("first")
	d.NewlineSmart()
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

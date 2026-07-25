package model

import (
	"testing"

	"github.com/elaous/OnDesign/editor/export"
)

func TestImportSnapshotPlainParagraph(t *testing.T) {
	d := newDocument()
	d.ImportSnapshot(export.Snapshot{Blocks: []export.Block{
		{Kind: export.Paragraph, Segments: []export.Segment{{Text: "hello world"}}},
	}})

	if got, want := d.String(), "hello world"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if len(d.Blocks) != 1 || d.Blocks[0].Kind != BlockParagraph {
		t.Fatalf("Blocks = %+v, want a single BlockParagraph", d.Blocks)
	}
}

func TestImportSnapshotMultipleBlocksAndKinds(t *testing.T) {
	d := newDocument()
	d.ImportSnapshot(export.Snapshot{Blocks: []export.Block{
		{Kind: export.Heading1, Segments: []export.Segment{{Text: "Title"}}},
		{Kind: export.Quote, Segments: []export.Segment{{Text: "a quote"}}},
		{Kind: export.BulletItem, Level: 1, Segments: []export.Segment{{Text: "nested bullet"}}},
	}})

	if got, want := d.String(), "Title\na quote\nnested bullet"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if len(d.Blocks) != 3 {
		t.Fatalf("len(Blocks) = %d, want 3", len(d.Blocks))
	}
	if d.Blocks[0].Kind != BlockHeading1 {
		t.Fatalf("Blocks[0].Kind = %v, want BlockHeading1", d.Blocks[0].Kind)
	}
	if d.Blocks[1].Kind != BlockQuote {
		t.Fatalf("Blocks[1].Kind = %v, want BlockQuote", d.Blocks[1].Kind)
	}
	if d.Blocks[2].Kind != BlockBulletItem || d.Blocks[2].Level != 1 {
		t.Fatalf("Blocks[2] = %+v, want BlockBulletItem at level 1", d.Blocks[2])
	}
}

func TestImportSnapshotInlineFormatting(t *testing.T) {
	d := newDocument()
	d.ImportSnapshot(export.Snapshot{Blocks: []export.Block{
		{Kind: export.Paragraph, Segments: []export.Segment{
			{Text: "bold", Format: export.Format{Bold: true}},
			{Text: "plain"},
		}},
	}})

	if got, want := d.String(), "boldplain"; got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
	if f := d.FmtAt(0); !f.Bold {
		t.Fatalf("FmtAt(0).Bold = false, want true (inside \"bold\")")
	}
	if f := d.FmtAt(3); !f.Bold {
		t.Fatalf("FmtAt(3).Bold = false, want true (still inside \"bold\")")
	}
	if f := d.FmtAt(4); f.Bold {
		t.Fatalf("FmtAt(4).Bold = true, want false (inside \"plain\")")
	}
}

func TestImportSnapshotLink(t *testing.T) {
	d := newDocument()
	d.ImportSnapshot(export.Snapshot{Blocks: []export.Block{
		{Kind: export.Paragraph, Segments: []export.Segment{
			{Text: "gojiberry", Format: export.Format{Href: "https://github.com/elaous/gojiberry"}},
		}},
	}})

	href, ok := d.LinkAt(1)
	if !ok {
		t.Fatalf("LinkAt(1) ok = false, want true")
	}
	if href != "https://github.com/elaous/gojiberry" {
		t.Fatalf("LinkAt(1) href = %q, want %q", href, "https://github.com/elaous/gojiberry")
	}
}

func TestImportSnapshotSoftBreakWithinABlock(t *testing.T) {
	d := newDocument()
	d.ImportSnapshot(export.Snapshot{Blocks: []export.Block{
		{Kind: export.Paragraph, Segments: []export.Segment{
			{Text: "line one"},
			{SoftBreak: true},
			{Text: "line two"},
		}},
	}})

	if len(d.Blocks) != 1 {
		t.Fatalf("len(Blocks) = %d, want 1 (a soft break stays within one block)", len(d.Blocks))
	}
	want := "line one" + string(SoftLineBreak) + "line two"
	if got := d.String(); got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}

func TestImportSnapshotEmptyResetsCursorToStart(t *testing.T) {
	d := newDocument()
	d.ImportSnapshot(export.Snapshot{Blocks: []export.Block{
		{Kind: export.Paragraph, Segments: []export.Segment{{Text: "hello"}}},
	}})

	if d.Cursor != 0 || d.Anchor != 0 {
		t.Fatalf("Cursor/Anchor = %d/%d, want 0/0 after import", d.Cursor, d.Anchor)
	}
}

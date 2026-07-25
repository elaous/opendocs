package docximport

import (
	"bytes"
	"testing"

	"github.com/elaous/OnDesign/editor/export"
	"github.com/gomutex/godocx"
	"github.com/gomutex/godocx/docx"
	"github.com/gomutex/godocx/wml/ctypes"
)

// docxRoundTrip exports snap to real .docx bytes (editor/export's own
// DOCX{}.Export, already covered by exportdocx_test.go) then imports
// those bytes right back -- exercising this package against a real
// OOXML zip package produced by a real (if different) implementation
// of the same format, not a hand-rolled fixture that might only ever
// happen to match this package's own assumptions about the shape.
func docxRoundTrip(t *testing.T, snap export.Snapshot) export.Snapshot {
	t.Helper()
	data, err := export.DOCX{}.Export(snap)
	if err != nil {
		t.Fatalf("export.DOCX{}.Export() error = %v", err)
	}
	got, err := FromBytes(data)
	if err != nil {
		t.Fatalf("FromBytes() error = %v", err)
	}
	return got
}

func TestFromBytesPlainParagraph(t *testing.T) {
	snap := export.Snapshot{Blocks: []export.Block{
		{Kind: export.Paragraph, Segments: []export.Segment{{Text: "hello world"}}},
	}}
	got := docxRoundTrip(t, snap)

	if len(got.Blocks) != 1 {
		t.Fatalf("len(Blocks) = %d, want 1", len(got.Blocks))
	}
	if got.Blocks[0].Kind != export.Paragraph {
		t.Fatalf("Kind = %v, want Paragraph", got.Blocks[0].Kind)
	}
	if text := segmentsText(got.Blocks[0].Segments); text != "hello world" {
		t.Fatalf("text = %q, want %q", text, "hello world")
	}
}

func TestFromBytesHeadings(t *testing.T) {
	snap := export.Snapshot{Blocks: []export.Block{
		{Kind: export.Heading1, Segments: []export.Segment{{Text: "Title"}}},
		{Kind: export.Heading2, Segments: []export.Segment{{Text: "Subtitle"}}},
		{Kind: export.Heading3, Segments: []export.Segment{{Text: "Sub-subtitle"}}},
	}}
	got := docxRoundTrip(t, snap)

	if len(got.Blocks) != 3 {
		t.Fatalf("len(Blocks) = %d, want 3", len(got.Blocks))
	}
	wantKinds := []export.BlockKind{export.Heading1, export.Heading2, export.Heading3}
	for i, want := range wantKinds {
		if got.Blocks[i].Kind != want {
			t.Fatalf("Blocks[%d].Kind = %v, want %v", i, got.Blocks[i].Kind, want)
		}
	}
}

func TestFromBytesInlineFormatting(t *testing.T) {
	snap := export.Snapshot{Blocks: []export.Block{
		{Kind: export.Paragraph, Segments: []export.Segment{
			{Text: "bold", Format: export.Format{Bold: true}},
			{Text: " "},
			{Text: "italic", Format: export.Format{Italic: true}},
			{Text: " "},
			{Text: "underline", Format: export.Format{Underline: true}},
			{Text: " "},
			{Text: "strike", Format: export.Format{Strikethrough: true}},
		}},
	}}
	got := docxRoundTrip(t, snap)

	if len(got.Blocks) != 1 {
		t.Fatalf("len(Blocks) = %d, want 1", len(got.Blocks))
	}
	segs := got.Blocks[0].Segments
	find := func(text string) export.Format {
		for _, s := range segs {
			if s.Text == text {
				return s.Format
			}
		}
		t.Fatalf("no segment with text %q among %+v", text, segs)
		return export.Format{}
	}
	if f := find("bold"); !f.Bold {
		t.Fatalf("expected %q to be bold, got %+v", "bold", f)
	}
	if f := find("italic"); !f.Italic {
		t.Fatalf("expected %q to be italic, got %+v", "italic", f)
	}
	if f := find("underline"); !f.Underline {
		t.Fatalf("expected %q to be underlined, got %+v", "underline", f)
	}
	if f := find("strike"); !f.Strikethrough {
		t.Fatalf("expected %q to be struck through, got %+v", "strike", f)
	}
}

func TestFromBytesQuoteAndListItems(t *testing.T) {
	snap := export.Snapshot{Blocks: []export.Block{
		{Kind: export.Quote, Segments: []export.Segment{{Text: "a quote"}}},
		{Kind: export.BulletItem, Segments: []export.Segment{{Text: "bullet one"}}},
		{Kind: export.NumberedItem, NumberedIndex: 1, Segments: []export.Segment{{Text: "numbered one"}}},
	}}
	got := docxRoundTrip(t, snap)

	if len(got.Blocks) != 3 {
		t.Fatalf("len(Blocks) = %d, want 3", len(got.Blocks))
	}
	if got.Blocks[0].Kind != export.Quote {
		t.Fatalf("Blocks[0].Kind = %v, want Quote", got.Blocks[0].Kind)
	}
	// Numbered-vs-bulleted distinction isn't attempted (see this
	// package's own doc comment) -- both import as BulletItem.
	if got.Blocks[1].Kind != export.BulletItem {
		t.Fatalf("Blocks[1].Kind = %v, want BulletItem", got.Blocks[1].Kind)
	}
	if got.Blocks[2].Kind != export.BulletItem {
		t.Fatalf("Blocks[2].Kind = %v, want BulletItem", got.Blocks[2].Kind)
	}
}

// hyperlinkParagraph builds a *docx.Paragraph containing a real
// <w:hyperlink> the way a real Word or Google Docs export actually
// writes one -- via GetCT(), which exposes a mutable pointer to a
// Paragraph's own underlying complex type, since godocx's own public
// AddText/AddRun API has no way to add a hyperlink at all (see
// editor/export/docx.go's own doc comment: Paragraph.AddLink is dead
// code in this version). Shared by the two tests below, which check
// two different things: whether the import logic itself handles a
// hyperlink correctly (it does), and whether a real round trip
// through this library's own XML encoder/decoder actually delivers
// one to that logic at all (it doesn't -- see the second test's own
// doc comment).
func hyperlinkParagraph(root *docx.RootDoc) *docx.Paragraph {
	p := root.AddEmptyParagraph()
	p.GetCT().Children = []ctypes.ParagraphChild{
		{Link: &ctypes.Hyperlink{
			ID: "rIdTest1",
			Children: []ctypes.ParagraphChild{
				{Run: &ctypes.Run{Children: []ctypes.RunChild{
					{Text: &ctypes.Text{Text: "gojiberry"}},
				}}},
			},
		}},
	}
	root.Document.DocRels.Relationships = append(root.Document.DocRels.Relationships, &docx.Relationship{
		ID:     "rIdTest1",
		Type:   "http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink",
		Target: "https://github.com/elaous/gojiberry",
	})
	return p
}

// TestImportParagraphHyperlink calls this package's own importParagraph
// directly against a *docx.Paragraph built in memory (hyperlinkParagraph,
// above) -- bypassing godocx's own Write-then-Unpack round trip
// entirely, unlike every other test in this file, precisely because
// that round trip can't currently deliver a real hyperlink at all (see
// TestRealHyperlinkRoundTripLosesItsOwnText below). Proves the
// import logic itself -- resolveRelationshipTarget, the Link branch in
// importParagraphChild -- is correct and ready the moment that
// separate library bug is fixed, without this test depending on the
// bug being fixed to pass.
func TestImportParagraphHyperlink(t *testing.T) {
	doc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("godocx.NewDocument() error = %v", err)
	}
	p := hyperlinkParagraph(doc)

	block := importParagraph(doc, p)
	if len(block.Segments) == 0 {
		t.Fatalf("expected at least one segment, got %+v", block)
	}
	seg := block.Segments[0]
	if seg.Text != "gojiberry" {
		t.Fatalf("Text = %q, want %q", seg.Text, "gojiberry")
	}
	if seg.Format.Href != "https://github.com/elaous/gojiberry" {
		t.Fatalf("Href = %q, want %q", seg.Format.Href, "https://github.com/elaous/gojiberry")
	}
}

// TestRealHyperlinkRoundTripLosesItsOwnText documents a confirmed bug
// in github.com/gomutex/godocx v0.1.5 itself, found while building
// this importer: ctypes.Paragraph.UnmarshalXML's own token loop
// (wml/ctypes/para.go) only recognizes "r" (a Run) and "pPr" -- there
// is no case for "hyperlink" at all, so it falls into the default
// branch's d.Skip(), which discards the *entire* subtree, including
// the run(s) carrying the link's own visible text, not just the href.
// A real .docx containing a hyperlink -- exactly what a real Word or
// Google Docs export produces -- silently loses that text on import
// today, through no fault of this package's own logic (confirmed
// separately by TestImportParagraphHyperlink above, which proves the
// logic itself is correct once it's actually handed a Hyperlink).
//
// Kept as a canary, not a TODO comment: if a future godocx upgrade
// fixes UnmarshalXML, this test starts failing (segments no longer
// empty) rather than the regression -- an import silently losing less
// data than before -- going unnoticed.
func TestRealHyperlinkRoundTripLosesItsOwnText(t *testing.T) {
	doc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("godocx.NewDocument() error = %v", err)
	}
	hyperlinkParagraph(doc)

	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		t.Fatalf("doc.Write() error = %v", err)
	}

	got, err := FromBytes(buf.Bytes())
	if err != nil {
		t.Fatalf("FromBytes() error = %v", err)
	}
	if len(got.Blocks) != 1 {
		t.Fatalf("len(Blocks) = %d, want 1", len(got.Blocks))
	}
	if len(got.Blocks[0].Segments) != 0 {
		t.Fatalf("expected the hyperlink's own text to be lost (godocx v0.1.5's own UnmarshalXML gap -- see this test's own doc comment), got %+v -- if this now passes, a godocx upgrade may have fixed the underlying bug; update TestImportParagraphHyperlink's own doc comment and consider deleting this test", got.Blocks[0].Segments)
	}
}

func TestFromBytesTableBecomesPlaceholderBlock(t *testing.T) {
	snap := export.Snapshot{Blocks: []export.Block{
		{Kind: export.Paragraph, Segments: []export.Segment{{Text: "before"}}},
		{Kind: export.TableCell, TableRow: 0, TableCol: 0},
		{Kind: export.Paragraph, Segments: []export.Segment{{Text: "after"}}},
	}}
	got := docxRoundTrip(t, snap)

	// export.DOCX renders only one placeholder paragraph for the whole
	// table (its own TableCell case, first cell only), so 3 blocks in
	// means "before"/"[Table]"/"after" -- 3 blocks back out, not one
	// per original TableCell.
	if len(got.Blocks) != 3 {
		t.Fatalf("len(Blocks) = %d, want 3, got %+v", len(got.Blocks), got.Blocks)
	}
	if text := segmentsText(got.Blocks[1].Segments); text != "[Table]" {
		t.Fatalf("Blocks[1] text = %q, want %q", text, "[Table]")
	}
}

func TestFromBytesInvalidDataReturnsError(t *testing.T) {
	if _, err := FromBytes([]byte("not a docx file")); err == nil {
		t.Fatalf("FromBytes(garbage) returned no error, want one")
	}
}

func segmentsText(segs []export.Segment) string {
	var s string
	for _, seg := range segs {
		if seg.SoftBreak {
			s += "\n"
			continue
		}
		s += seg.Text
	}
	return s
}

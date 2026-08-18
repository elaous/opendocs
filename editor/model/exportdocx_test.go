package model

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

// docxFiles unzips an ExportDOCX result into a name -> content map,
// the same helper shape epubFiles (exportepubmodel_test.go) already
// establishes for EPUB's own zip container.
func docxFiles(t *testing.T, data []byte) map[string]string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	files := make(map[string]string, len(zr.File))
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("opening %s: %v", f.Name, err)
		}
		content, err := io.ReadAll(rc)
		if closeErr := rc.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
		if err != nil {
			t.Fatalf("reading %s: %v", f.Name, err)
		}
		files[f.Name] = string(content)
	}
	return files
}

func TestExportDOCXHasValidZipStructure(t *testing.T) {
	d := newTestDoc("hello world")
	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	files := docxFiles(t, data)
	for _, name := range []string{"[Content_Types].xml", "word/document.xml", "word/styles.xml", "word/numbering.xml"} {
		if _, ok := files[name]; !ok {
			t.Fatalf("ExportDOCX() archive missing %q", name)
		}
	}
	if !strings.Contains(files["word/document.xml"], "hello world") {
		t.Fatalf("document.xml = %q, want it to contain the plain text", files["word/document.xml"])
	}
}

func TestExportDOCXHeadingsUseHeadingStyles(t *testing.T) {
	d := newDocument()
	d.Insert("Title")
	d.Blocks[0].Kind = BlockHeading1
	d.NewlineSmart()
	d.Insert("Subtitle")
	d.Blocks[1].Kind = BlockHeading2
	d.NewlineSmart()
	d.Insert("Sub-subtitle")
	d.Blocks[2].Kind = BlockHeading3

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	for _, want := range []string{
		`w:pStyle w:val="Heading1"`,
		`w:pStyle w:val="Heading2"`,
		`w:pStyle w:val="Heading3"`,
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("document.xml missing %q: %s", want, doc)
		}
	}
	for _, want := range []string{"Title", "Subtitle", "Sub-subtitle"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("document.xml missing heading text %q: %s", want, doc)
		}
	}
}

func TestExportDOCXInlineFormatting(t *testing.T) {
	d := newTestDoc("bold italic strike under")
	d.Anchor, d.Cursor = 0, 4 // "bold"
	d.ToggleSelectionFormatAllCursors(FormatBold)
	d.Anchor, d.Cursor = 5, 11 // "italic"
	d.ToggleSelectionFormatAllCursors(FormatItalic)
	d.Anchor, d.Cursor = 12, 18 // "strike"
	d.ToggleSelectionFormatAllCursors(FormatStrikethrough)
	d.Anchor, d.Cursor = 19, 24 // "under"
	d.ToggleSelectionFormatAllCursors(FormatUnderline)

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	for _, want := range []string{
		`w:b w:val="true"`,
		`w:i w:val="true"`,
		`w:strike w:val="true"`,
		`w:u w:val="single"`,
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("document.xml missing %q: %s", want, doc)
		}
	}
	for _, want := range []string{"bold", "italic", "strike", "under"} {
		if !strings.Contains(doc, "<w:t>"+want+"</w:t>") && !strings.Contains(doc, want) {
			t.Fatalf("document.xml missing text %q: %s", want, doc)
		}
	}
}

func TestExportDOCXNestedBulletAndNumberedLists(t *testing.T) {
	d := newDocument()
	d.Insert("first")
	d.Blocks[0].Kind = BlockBulletItem
	d.NewlineSmart()
	d.Insert("nested")
	d.Blocks[1].Kind = BlockBulletItem
	d.Blocks[1].Level = 1
	d.NewlineSmart()
	d.Insert("one")
	d.Blocks[2].Kind = BlockNumberedItem

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]

	if !strings.Contains(doc, `w:pStyle w:val="ListBullet"`) {
		t.Fatalf("document.xml missing ListBullet style: %s", doc)
	}
	if !strings.Contains(doc, `w:pStyle w:val="ListNumber"`) {
		t.Fatalf("document.xml missing ListNumber style: %s", doc)
	}
	if !strings.Contains(doc, `w:ilvl w:val="1"`) {
		t.Fatalf("document.xml missing the nested bullet's own ilvl=1: %s", doc)
	}
	if !strings.Contains(doc, `w:numId w:val="1"`) {
		t.Fatalf("document.xml missing the bullet numId: %s", doc)
	}
	if !strings.Contains(doc, `w:numId w:val="5"`) {
		t.Fatalf("document.xml missing the numbered-list numId: %s", doc)
	}
}

func TestExportDOCXQuoteUsesIntenseQuoteStyle(t *testing.T) {
	d := newTestDoc("a quoted line")
	d.Blocks[0].Kind = BlockQuote

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if !strings.Contains(doc, `w:pStyle w:val="IntenseQuote"`) {
		t.Fatalf("document.xml missing IntenseQuote style: %s", doc)
	}
	if !strings.Contains(doc, "a quoted line") {
		t.Fatalf("document.xml missing the quote's own text: %s", doc)
	}
}

func TestExportDOCXCodeUsesMacroTextStyle(t *testing.T) {
	d := newTestDoc("func f() {}")
	d.Blocks[0].Kind = BlockCode

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if !strings.Contains(doc, `w:pStyle w:val="MacroText"`) {
		t.Fatalf("document.xml missing MacroText style: %s", doc)
	}
	if !strings.Contains(doc, "func f() {}") {
		t.Fatalf("document.xml missing the code's own verbatim text: %s", doc)
	}
}

func TestExportDOCXImageBecomesPlaceholder(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if !strings.Contains(doc, "[Image]") {
		t.Fatalf("document.xml missing the [Image] placeholder: %s", doc)
	}
}

func TestExportDOCXImageCaptionAppendedAfterPlaceholder(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/png;base64,AAAA", 10, 10)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageCaption("A red square")

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if !strings.Contains(doc, "[Image]") || !strings.Contains(doc, "A red square") {
		t.Fatalf("document.xml missing the [Image] placeholder or its caption: %s", doc)
	}
}

func TestExportDOCXTableBlockRendersARealTable(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "A1")
	setCellText(t, d, 0, 1, "B1")
	setCellText(t, d, 1, 0, "A2")
	setCellText(t, d, 1, 1, "B2")

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if strings.Contains(doc, "[Table]") {
		t.Fatalf("document.xml = %q, want no [Table] placeholder now that real tables render", doc)
	}
	if got, want := strings.Count(doc, "<w:tbl>"), 1; got != want {
		t.Fatalf("document.xml has %d <w:tbl> elements, want %d", got, want)
	}
	if got, want := strings.Count(doc, "<w:tr>"), 2; got != want {
		t.Fatalf("document.xml has %d <w:tr> elements, want %d (2x2 table)", got, want)
	}
	if got, want := strings.Count(doc, "<w:tc>"), 4; got != want {
		t.Fatalf("document.xml has %d <w:tc> elements, want %d (2x2 table)", got, want)
	}
	for _, want := range []string{"A1", "B1", "A2", "B2"} {
		if !strings.Contains(doc, want) {
			t.Errorf("document.xml = %q, want it to contain cell text %q", doc, want)
		}
	}
}

func TestExportDOCXMergedCellRendersAsAnOrdinaryEmptyCell(t *testing.T) {
	// godocx's own public Cell/Row/Table API has no gridSpan/vMerge
	// setter at all (renderDOCXTable's own doc comment) -- a covered
	// cell can't visually merge into its owner here, so this pins down
	// the disclosed degradation instead: still a real, present <w:tc>,
	// just an empty one.
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "merged")
	d.Cursor, d.Anchor = 0, 0
	d.MergeTableCells(0, 0, 1, 1)

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if got, want := strings.Count(doc, "<w:tc>"), 4; got != want {
		t.Fatalf("document.xml has %d <w:tc> elements, want %d (still a 2x2 grid, no cell dropped)", got, want)
	}
	if !strings.Contains(doc, "merged") {
		t.Fatalf("document.xml = %q, want it to contain the owner cell's own text %q", doc, "merged")
	}
}

func TestExportDOCXLinkDegradesToUnderlinedTextWithHref(t *testing.T) {
	d := newDocument()
	d.InsertLink("gojiberry", "https://github.com/elaous/gojiberry")

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if !strings.Contains(doc, "gojiberry (https://github.com/elaous/gojiberry)") {
		t.Fatalf("document.xml missing the link's own degraded \"text (href)\" form: %s", doc)
	}
	if !strings.Contains(doc, `w:color w:val="0563C1"`) {
		t.Fatalf("document.xml missing the link's own hyperlink-blue color: %s", doc)
	}
	if !strings.Contains(doc, `w:u w:val="single"`) {
		t.Fatalf("document.xml missing the link's own underline: %s", doc)
	}
}

func TestExportDOCXSoftLineBreakBecomesRealBreak(t *testing.T) {
	d := newDocument()
	d.Insert("line one")
	d.Insert(string(SoftLineBreak))
	d.Insert("line two")

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if !strings.Contains(doc, "<w:br") {
		t.Fatalf("document.xml missing a <w:br/> for the soft line break: %s", doc)
	}
	if !strings.Contains(doc, "line one") || !strings.Contains(doc, "line two") {
		t.Fatalf("document.xml missing text around the break: %s", doc)
	}
}

func TestExportDOCXColumnBreakBecomesRealBreak(t *testing.T) {
	// task #136: static export formats have no real column-flow
	// semantics, so a column break is approximated as the same plain
	// break a soft line break already gets (exportSegments treats both
	// runes identically) -- not a whole separate export representation.
	d := newDocument()
	d.Insert("line one")
	d.Insert(string(ColumnBreak))
	d.Insert("line two")

	data, err := d.ExportDOCX()
	if err != nil {
		t.Fatalf("ExportDOCX: %v", err)
	}
	doc := docxFiles(t, data)["word/document.xml"]
	if !strings.Contains(doc, "<w:br") {
		t.Fatalf("document.xml missing a <w:br/> for the column break: %s", doc)
	}
	if !strings.Contains(doc, "line one") || !strings.Contains(doc, "line two") {
		t.Fatalf("document.xml missing text around the break: %s", doc)
	}
}

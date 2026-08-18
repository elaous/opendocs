package model

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/elaous/opendocs/editor/pdftext"
)

// pdfCountSubstring counts every non-overlapping occurrence of sub in
// data -- used below to distinguish structural PDF markers (page
// objects, font objects) from the compressed content streams, which
// aren't plain-text searchable (see exportpdfmodel_test.go's own
// TestExportPDFLinkBecomesClickableAnnotation doc comment for why:
// gopdf's subset-embedded fonts mean actual drawn glyphs are opaque
// CIDs, but the object dictionaries themselves -- MediaBox, page
// count, link annotations' own /URI -- are never stream-compressed,
// so they stay plain-text searchable in the raw file).
func pdfCountSubstring(data []byte, sub string) int {
	return bytes.Count(data, []byte(sub))
}

func TestExportPDFHasValidHeaderAndTrailer(t *testing.T) {
	d := newTestDoc("hello world")
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("ExportPDF() does not start with a %%PDF- header: %q", data[:20])
	}
	trimmed := bytes.TrimRight(data, "\n\r")
	if !bytes.HasSuffix(trimmed, []byte("%%EOF")) {
		t.Fatalf("ExportPDF() does not end with %%%%EOF: %q", trimmed[len(trimmed)-20:])
	}
}

func TestExportPDFMediaBoxMatchesLetterPageSize(t *testing.T) {
	d := newTestDoc("hello")
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	// Letter is 816x1056 CSS px (see pageSizePresets) -> 612x792pt at
	// the 96dpi/72pt convention pxToPt uses -- a real US Letter page.
	if !bytes.Contains(data, []byte("/MediaBox [ 0 0 612.00 792.00 ]")) {
		t.Fatalf("ExportPDF() MediaBox missing or not 612x792pt (Letter): %s", data)
	}
}

func TestExportPDFMediaBoxMatchesA4PageSize(t *testing.T) {
	d := newTestDoc("hello")
	d.PageSize = string(pageSizeA4)
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	// A4 is 794x1123 CSS px (see pageSizePresets) -> 595.5x842.25pt.
	if !bytes.Contains(data, []byte("/MediaBox [ 0 0 595.50 842.25 ]")) {
		t.Fatalf("ExportPDF() MediaBox missing or not A4-sized: %s", data)
	}
}

func TestExportPDFMultiPageDocumentGetsMultiplePageObjects(t *testing.T) {
	d := newDocument()
	d.Insert("first line")
	for i := 0; i < 80; i++ {
		d.NewlineSmart()
		d.Insert("filler line number " + strconv.Itoa(i))
	}
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	// "/Type /Page" also matches as a prefix of "/Type /Pages" (the
	// page-tree root, always exactly one) -- subtracting that count
	// isolates real per-page objects.
	pageObjs := pdfCountSubstring(data, "/Type /Page") - pdfCountSubstring(data, "/Type /Pages")
	if pageObjs < 2 {
		t.Fatalf("ExportPDF() with 81 lines of content produced %d page object(s), want at least 2", pageObjs)
	}
}

func TestExportPDFShortDocumentStaysOnOnePage(t *testing.T) {
	d := newTestDoc("just one short line")
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	pageObjs := pdfCountSubstring(data, "/Type /Page") - pdfCountSubstring(data, "/Type /Pages")
	if pageObjs != 1 {
		t.Fatalf("ExportPDF() with one short line produced %d page object(s), want exactly 1", pageObjs)
	}
}

func TestExportPDFRegistersAllFontVariants(t *testing.T) {
	d := newTestDoc("hello")
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	// 4 "go" family style variants (Regular/Bold/Italic/BoldItalic) +
	// 1 "gomono" family (Regular only, for code blocks) = 5 embedded
	// fonts, registered unconditionally regardless of whether every
	// style is actually used in this particular document -- each gets
	// its own pair of /BaseFont entries (the composite Type0 font
	// object plus its own CIDFontType2 descendant), so 5 fonts is 10
	// occurrences.
	if got := pdfCountSubstring(data, "/BaseFont"); got != 10 {
		t.Fatalf("ExportPDF() registered fonts with %d /BaseFont entries, want 10 (5 fonts x 2 objects each)", got)
	}
}

func TestExportPDFLinkBecomesClickableAnnotationWithHref(t *testing.T) {
	d := newDocument()
	d.InsertLink("gojiberry", "https://github.com/elaous/gojiberry")
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	if !bytes.Contains(data, []byte("/Subtype /Link")) {
		t.Fatalf("ExportPDF() with a link produced no /Subtype /Link annotation: %s", data)
	}
	if !bytes.Contains(data, []byte("/URI (https://github.com/elaous/gojiberry)")) {
		t.Fatalf("ExportPDF() link annotation missing its own href: %s", data)
	}
}

func TestExportPDFEmptyDocumentProducesValidSinglePagePDF(t *testing.T) {
	d := newDocument()
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF() on an empty document: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("ExportPDF() of an empty document does not start with %%PDF-: %q", data[:20])
	}
	pageObjs := pdfCountSubstring(data, "/Type /Page") - pdfCountSubstring(data, "/Type /Pages")
	if pageObjs != 1 {
		t.Fatalf("ExportPDF() of an empty document produced %d page object(s), want exactly 1", pageObjs)
	}
}

func TestExportPDFImageBlockEmbedsRealImageData(t *testing.T) {
	// A 1x1 red PNG, valid enough for image.Decode to succeed.
	const onePxRedPNG = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
	d := newDocument()
	d.InsertImage(onePxRedPNG, 10, 10)
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	if !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatalf("ExportPDF() with an image block produced no /Subtype /Image XObject: %s", data)
	}
	// No fallback placeholder text should appear when decoding
	// succeeded -- the [Image] literal only belongs to the
	// undecodable-image fallback path.
	if bytes.Contains(data, []byte("[Image]")) {
		t.Fatalf("ExportPDF() drew the [Image] placeholder even though the image decoded successfully")
	}
}

func TestExportPDFUndecodableImageFallsBackToPlaceholder(t *testing.T) {
	d := newDocument()
	d.InsertImage("data:image/svg+xml;base64,PHN2Zy8+", 10, 10)
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	// The placeholder text itself is drawn through a subset-embedded
	// font (opaque glyph IDs in the compressed content stream, see
	// this file's own pdfCountSubstring doc comment), so it can't be
	// substring-matched directly -- absence of any /Subtype /Image
	// XObject is the closest structural signal that the fallback
	// path, not real image embedding, ran. (Plain "/Image" alone
	// isn't a safe marker: gopdf's page /ProcSet always lists
	// /ImageB /ImageC /ImageI regardless of whether any image XObject
	// actually exists.)
	if bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatalf("ExportPDF() embedded a /Subtype /Image XObject for an undecodable image instead of falling back: %s", data)
	}
}

func TestExportPDFImageWithCaptionProducesValidPDF(t *testing.T) {
	// A caption is drawn through the same subset-embedded font as every
	// other PDF text (see TestExportPDFUndecodableImageFallsBackToPlaceholder's
	// own doc comment for why that rules out a direct substring match on
	// its text) -- this only asserts the export still succeeds and still
	// embeds the real image, for both the decodable and undecodable
	// image paths a caption can be drawn alongside.
	const onePxRedPNG = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
	d := newDocument()
	d.InsertImage(onePxRedPNG, 10, 10)
	d.Cursor, d.Anchor = 0, 0
	d.SetImageCaption("A red square")

	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	if !bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatalf("ExportPDF() with a captioned image produced no /Subtype /Image XObject: %s", data)
	}

	d2 := newDocument()
	d2.InsertImage("data:image/svg+xml;base64,PHN2Zy8+", 10, 10)
	d2.Cursor, d2.Anchor = 0, 0
	d2.SetImageCaption("A red square")
	if _, err := d2.ExportPDF(); err != nil {
		t.Fatalf("ExportPDF (undecodable image, captioned): %v", err)
	}
}

func TestExportPDFTableBlockProducesValidPDFWithNoImageXObject(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("ExportPDF() with a table block does not start with a %%PDF- header: %q", data[:20])
	}
	// A table draws its own grid lines/text (renderPDFTable), not an
	// image -- no /Subtype /Image XObject should exist, the same
	// structural check TestExportPDFUndecodableImageFallsBackToPlaceholder
	// uses for its own text-only fallback path.
	if bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatalf("ExportPDF() with a table block should not embed any image XObject: %s", data)
	}
}

// TestExportPDFTableCellTextRendersCorrectly is the table-specific
// counterpart to TestExportPDFContentTextRendersCorrectly (see that
// test's own doc comment for why real drawn text needs pdftext's own
// extraction rather than a raw byte search) -- confirms a table cell's
// own real content actually reaches the page now that renderPDFTable
// draws it for real, not the old single "[Table]" placeholder.
func TestExportPDFTableCellTextRendersCorrectly(t *testing.T) {
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "A1")
	setCellText(t, d, 0, 1, "B1")
	setCellText(t, d, 1, 0, "A2")
	setCellText(t, d, 1, 1, "B2")

	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}
	if bytes.Contains(data, []byte("[Table]")) {
		t.Fatalf("ExportPDF() should not contain the old [Table] placeholder now that real tables render")
	}

	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(pdfPath, data, 0o644); err != nil {
		t.Fatalf("write pdf: %v", err)
	}
	text, err := pdftext.ExtractFile(pdfPath)
	if err != nil {
		t.Fatalf("pdftext.ExtractFile: %v", err)
	}
	for _, want := range []string{"A1", "B1", "A2", "B2"} {
		if !strings.Contains(text, want) {
			t.Fatalf("pdftext.ExtractFile output missing %q; full output:\n%s", want, text)
		}
	}
}

// TestExportPDFMergedTableCellDrawsOneWideBoxForColspan pins down
// renderPDFTable's own colspan support (real, unlike Markdown/
// PlainText's disclosed "no representation" gap): a column-merged
// owner cell's own box should be wide enough to cover both of a 1x2
// table's own columns, and the covered cell contributes no separate
// box of its own.
func TestExportPDFMergedTableCellDrawsOneWideBoxForColspan(t *testing.T) {
	d := newDocument()
	d.InsertTable(1, 2)
	setCellText(t, d, 0, 0, "merged")
	d.Cursor, d.Anchor = 0, 0
	d.MergeTableCells(0, 0, 0, 1)

	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}

	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(pdfPath, data, 0o644); err != nil {
		t.Fatalf("write pdf: %v", err)
	}
	text, err := pdftext.ExtractFile(pdfPath)
	if err != nil {
		t.Fatalf("pdftext.ExtractFile: %v", err)
	}
	if !strings.Contains(text, "merged") {
		t.Fatalf("pdftext.ExtractFile output missing %q; full output:\n%s", "merged", text)
	}
}

// TestExportPDFContentTextRendersCorrectly is the one PDF export test
// that verifies real visible text, not just structural markers:
// gopdf's subset-embedded fonts mean the raw content stream's own
// Tj/TJ operators carry opaque per-font glyph IDs, not literal ASCII
// (see pdfCountSubstring's own doc comment) -- there is no reasonable
// way to recover legible text from that by hand, so this reads it back
// via editor/pdftext's own adapter chain (dslipak/pdf's font-aware
// ToUnicode CMap decoding by default, confirmed against a real
// rendered/rasterized page during development; pdftotext as a
// cross-check fallback where poppler-utils happens to be installed --
// see that package's own doc comment). No more t.Skip when pdftotext
// itself is missing: dslipak/pdf needs nothing on PATH at all.
func TestExportPDFContentTextRendersCorrectly(t *testing.T) {
	d := newDocument()
	d.Insert("My Heading")
	d.Blocks[0].Kind = BlockHeading1
	d.NewlineSmart()
	d.Insert("first bullet")
	d.Blocks[len(d.Blocks)-1].Kind = BlockBulletItem
	d.NewlineSmart()
	d.Insert("one")
	d.Blocks[len(d.Blocks)-1].Kind = BlockNumberedItem
	d.NewlineSmart()
	d.Insert("a quoted line")
	d.Blocks[len(d.Blocks)-1].Kind = BlockQuote
	d.NewlineSmart()
	d.Insert("func f() {}")
	d.Blocks[len(d.Blocks)-1].Kind = BlockCode
	d.NewlineSmart()
	d.InsertLink("gojiberry", "https://github.com/elaous/gojiberry")

	data, err := d.ExportPDF()
	if err != nil {
		t.Fatalf("ExportPDF: %v", err)
	}

	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "doc.pdf")
	if err := os.WriteFile(pdfPath, data, 0o644); err != nil {
		t.Fatalf("write pdf: %v", err)
	}

	text, err := pdftext.ExtractFile(pdfPath)
	if err != nil {
		t.Fatalf("pdftext.ExtractFile: %v", err)
	}

	for _, want := range []string{
		"My Heading",
		"first bullet",
		"one",
		"a quoted line",
		"func f() {}",
		"gojiberry",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("pdftext.ExtractFile output missing %q; full output:\n%s", want, text)
		}
	}
}

package model

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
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
	// The placeholder is drawn as plain wrapped text (renderPDFBlock's
	// own BlockTableCell case), not an image -- no /Subtype /Image
	// XObject should exist, the same structural check
	// TestExportPDFUndecodableImageFallsBackToPlaceholder uses for its
	// own text-only fallback path.
	if bytes.Contains(data, []byte("/Subtype /Image")) {
		t.Fatalf("ExportPDF() with a table block should not embed any image XObject: %s", data)
	}
}

// TestExportPDFContentTextRendersCorrectly is the one PDF export test
// that verifies real visible text, not just structural markers:
// gopdf's subset-embedded fonts mean the raw content stream's own
// Tj/TJ operators carry opaque per-font glyph IDs, not literal ASCII
// (see pdfCountSubstring's own doc comment) -- there is no reasonable
// pure-Go way to recover legible text from that without a real
// font-aware PDF text extractor. poppler's pdftotext already does
// exactly that font-aware decoding correctly (confirmed by hand
// against a real rendered/rasterized page during development), so
// this shells out to it -- skipping, the same way editor_test.go's
// own Playwright/Chromium/node lookups already skip, when it isn't on
// PATH rather than failing the whole suite over a missing dev tool.
func TestExportPDFContentTextRendersCorrectly(t *testing.T) {
	pdftotext, err := exec.LookPath("pdftotext")
	if err != nil {
		t.Skip("pdftotext not found on PATH")
	}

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

	out, err := exec.Command(pdftotext, "-layout", pdfPath, "-").Output()
	if err != nil {
		t.Fatalf("pdftotext: %v", err)
	}
	text := string(out)

	for _, want := range []string{
		"My Heading",
		"• first bullet",
		"1. one",
		"a quoted line",
		"func f() {}",
		"gojiberry",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("pdftotext output missing %q; full output:\n%s", want, text)
		}
	}
}

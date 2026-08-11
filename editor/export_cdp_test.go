//go:build cdp

package editor

// export_cdp_test.go is the chromedp port of e2e/verify_export.ts --
// see cdptestkit_test.go's own doc comment for why this exists
// alongside (not instead of) the Playwright version.
import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/chromedp/cdproto/input"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
	"github.com/elaous/opendocs/editor/pdftext"
)

// pdfPlainTextCDP extracts a downloaded PDF's own plain text via
// editor/pdftext's own adapter chain (dslipak/pdf by default,
// pdftotext as a fallback where installed -- see that package's own
// doc comment), failing the test only if every adapter itself errored.
func pdfPlainTextCDP(t *testing.T, path string) string {
	t.Helper()
	text, err := pdftext.ExtractFile(path)
	if err != nil {
		t.Fatalf("pdfPlainTextCDP(%q): %v", path, err)
	}
	return text
}

// exportViaFileMenuCDP drives File > Export > <format> exactly the
// way a real user would (three real clicks, not a shortcut around the
// menu UI) and returns the completed download -- the chromedp
// counterpart of verify_export.ts's own exportViaFileMenu. Callers
// must have already called enableDownloadsCDP once.
func exportViaFileMenuCDP(t *testing.T, ed *cdpEditor, format string) cdpDownload {
	t.Helper()
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-export-btn", chromedp.ByID),
		chromedp.Click("#file-menu-export-"+format, chromedp.ByID),
	); err != nil {
		t.Fatalf("exporting via File > Export > %s: %v", format, err)
	}
	return awaitDownloadCDP(t, ed, 15*time.Second)
}

// TestExportEndToEndCDP mirrors verify_export.ts: a document with a
// heading, bold text, and a bullet item really downloads as
// document.md by default, and File > Export > Text, HTML, RTF, EPUB,
// PDF, and DOCX each come back in their own real format.
func TestExportEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	ed := launchEditorCDP(t, newFileServerCDP(t, "."), "")
	b := canvasBoxCDP(t, ed)
	clickCanvasCDP(t, ed, b.X+10, b.Y+10)
	clearDocCDP(t, ed, b)

	typeTextCDP(t, ed, "# Heading\n")
	// Type the whole line and the bullet below it first, entirely
	// unformatted -- a newly typed character inherits the charFormat
	// of whatever precedes the cursor, so toggling bold *before*
	// typing more text would bleed the format forward into everything
	// typed afterward. Applying Ctrl+B only once, as the very last
	// action before export, avoids that.
	typeTextCDP(t, ed, "some bold text\n- bullet item")
	pressKey(t, ed, kb.ArrowUp)
	pressKey(t, ed, kb.Home)
	for i := 0; i < 5; i++ {
		pressKey(t, ed, kb.ArrowRight) // skip "some "
	}
	for i := 0; i < 4; i++ {
		pressKey(t, ed, kb.ArrowRight, input.ModifierShift) // select "bold"
	}
	pressKey(t, ed, "b", input.ModifierCtrl)

	enableDownloadsCDP(t, ed)

	dl := exportViaFileMenuCDP(t, ed, "md")
	checkCDP(t, dl.SuggestedFilename == "document.md", "suggestedFilename = %q, want document.md", dl.SuggestedFilename)
	content, err := os.ReadFile(dl.Path)
	if err != nil {
		t.Fatalf("reading downloaded file %s: %v", dl.Path, err)
	}
	checkCDP(t, strings.HasPrefix(string(content), "# Heading\n\n"), "content does not start with the heading: %q", content)
	checkCDP(t, strings.Contains(string(content), "some **bold** text"), "content missing bold text: %q", content)
	checkCDP(t, strings.Contains(string(content), "- bullet item"), "content missing bullet item: %q", content)

	txtDl := exportViaFileMenuCDP(t, ed, "txt")
	checkCDP(t, txtDl.SuggestedFilename == "document.txt", "suggestedFilename = %q, want document.txt", txtDl.SuggestedFilename)
	txtContent, err := os.ReadFile(txtDl.Path)
	if err != nil {
		t.Fatalf("reading downloaded file %s: %v", txtDl.Path, err)
	}
	checkCDP(t, strings.HasPrefix(string(txtContent), "Heading\n\n"), "TXT content does not start with the plain heading: %q", txtContent)
	checkCDP(t, strings.Contains(string(txtContent), "some bold text"), "TXT content missing plain bold text: %q", txtContent)
	checkCDP(t, !strings.Contains(string(txtContent), "**"), "TXT content should have no Markdown syntax: %q", txtContent)
	checkCDP(t, strings.Contains(string(txtContent), "bullet item"), "TXT content missing bullet item text: %q", txtContent)

	htmlDl := exportViaFileMenuCDP(t, ed, "html")
	checkCDP(t, htmlDl.SuggestedFilename == "document.html", "suggestedFilename = %q, want document.html", htmlDl.SuggestedFilename)
	htmlContent, err := os.ReadFile(htmlDl.Path)
	if err != nil {
		t.Fatalf("reading downloaded file %s: %v", htmlDl.Path, err)
	}
	checkCDP(t, strings.HasPrefix(string(htmlContent), "<!doctype html>"), "HTML content does not start with <!doctype html>: %q", htmlContent)
	checkCDP(t, strings.Contains(string(htmlContent), "<h1>Heading</h1>"), "HTML content missing the heading tag: %q", htmlContent)
	checkCDP(t, strings.Contains(string(htmlContent), "<strong>bold</strong>"), "HTML content missing the bold tag: %q", htmlContent)
	checkCDP(t, strings.Contains(string(htmlContent), "<li>bullet item</li>"), "HTML content missing the list item tag: %q", htmlContent)

	rtfDl := exportViaFileMenuCDP(t, ed, "rtf")
	checkCDP(t, rtfDl.SuggestedFilename == "document.rtf", "suggestedFilename = %q, want document.rtf", rtfDl.SuggestedFilename)
	rtfContent, err := os.ReadFile(rtfDl.Path)
	if err != nil {
		t.Fatalf("reading downloaded file %s: %v", rtfDl.Path, err)
	}
	checkCDP(t, strings.HasPrefix(string(rtfContent), `{\rtf1\ansi`), `RTF content does not start with the RTF header: %q`, rtfContent)
	checkCDP(t, strings.Contains(string(rtfContent), `\b\fs36 Heading`), `RTF content missing the bold heading: %q`, rtfContent)
	checkCDP(t, strings.Contains(string(rtfContent), `{\b bold}`), `RTF content missing the bold run: %q`, rtfContent)
	checkCDP(t, strings.Contains(string(rtfContent), `\bullet\tab bullet item`), `RTF content missing the bullet list item: %q`, rtfContent)

	epubDl := exportViaFileMenuCDP(t, ed, "epub")
	checkCDP(t, epubDl.SuggestedFilename == "document.epub", "suggestedFilename = %q, want document.epub", epubDl.SuggestedFilename)
	epubListing := runUnzipCDP(t, "-l", epubDl.Path)
	checkCDP(t, strings.Contains(epubListing, "mimetype"), "EPUB archive missing mimetype entry: %s", epubListing)
	checkCDP(t, strings.Contains(epubListing, "META-INF/container.xml"), "EPUB archive missing container.xml: %s", epubListing)
	checkCDP(t, strings.Contains(epubListing, "OEBPS/content.opf"), "EPUB archive missing content.opf: %s", epubListing)
	checkCDP(t, strings.Contains(epubListing, "OEBPS/content.xhtml"), "EPUB archive missing content.xhtml: %s", epubListing)

	epubMimetype := runUnzipCDP(t, "-p", epubDl.Path, "mimetype")
	checkCDP(t, epubMimetype == "application/epub+zip", "EPUB mimetype entry = %q, want %q", epubMimetype, "application/epub+zip")

	epubContent := runUnzipCDP(t, "-p", epubDl.Path, "OEBPS/content.xhtml")
	checkCDP(t, strings.Contains(epubContent, "<h1>Heading</h1>"), "EPUB content.xhtml missing the heading tag: %q", epubContent)
	checkCDP(t, strings.Contains(epubContent, "<strong>bold</strong>"), "EPUB content.xhtml missing the bold tag: %q", epubContent)
	checkCDP(t, strings.Contains(epubContent, "<li>bullet item</li>"), "EPUB content.xhtml missing the list item tag: %q", epubContent)

	pdfDl := exportViaFileMenuCDP(t, ed, "pdf")
	checkCDP(t, pdfDl.SuggestedFilename == "document.pdf", "suggestedFilename = %q, want document.pdf", pdfDl.SuggestedFilename)
	pdfBytes, err := os.ReadFile(pdfDl.Path)
	if err != nil {
		t.Fatalf("reading downloaded file %s: %v", pdfDl.Path, err)
	}
	checkCDP(t, bytes.HasPrefix(pdfBytes, []byte("%PDF-")), "PDF content does not start with a %%PDF- header: %q", pdfBytes[:min(20, len(pdfBytes))])
	pdfText := pdfPlainTextCDP(t, pdfDl.Path)
	checkCDP(t, strings.Contains(pdfText, "Heading"), "PDF text missing the heading: %q", pdfText)
	// "• bullet item", not "•bullet item": verify_export.ts's own
	// assertion assumes pdftotext -layout's inter-glyph whitespace
	// reconstruction, which the default dslipak/pdf adapter doesn't do
	// (see pdftext.DslipakPDF's own doc comment) -- checking the bullet
	// glyph and the word separately keeps this passing under either
	// adapter Extract happens to have picked.
	checkCDP(t, strings.Contains(pdfText, "•") && strings.Contains(pdfText, "bullet item"), "PDF text missing the bullet item: %q", pdfText)

	docxDl := exportViaFileMenuCDP(t, ed, "docx")
	checkCDP(t, docxDl.SuggestedFilename == "document.docx", "suggestedFilename = %q, want document.docx", docxDl.SuggestedFilename)
	docxListing := runUnzipCDP(t, "-l", docxDl.Path)
	checkCDP(t, strings.Contains(docxListing, "word/document.xml"), "DOCX archive missing word/document.xml: %s", docxListing)
	checkCDP(t, strings.Contains(docxListing, "[Content_Types].xml"), "DOCX archive missing [Content_Types].xml: %s", docxListing)

	docxContent := runUnzipCDP(t, "-p", docxDl.Path, "word/document.xml")
	checkCDP(t, strings.Contains(docxContent, `w:pStyle w:val="Heading1"`), "DOCX document.xml missing the Heading1 style: %q", docxContent)
	checkCDP(t, strings.Contains(docxContent, `w:b w:val="true"`), "DOCX document.xml missing the bold run property: %q", docxContent)
	checkCDP(t, strings.Contains(docxContent, `w:pStyle w:val="ListBullet"`), "DOCX document.xml missing the ListBullet style: %q", docxContent)
	checkCDP(t, strings.Contains(docxContent, "bullet item"), "DOCX document.xml missing the bullet item text: %q", docxContent)

	reportCDP(t, ed)
}

// runUnzipCDP shells out to `unzip` the same way verify_export.ts's
// own execFileSync('unzip', ...) does, for both listing an archive's
// entries (-l) and extracting one member's content to stdout (-p).
func runUnzipCDP(t *testing.T, args ...string) string {
	t.Helper()
	out, err := exec.Command("unzip", args...).Output()
	if err != nil {
		t.Fatalf("unzip %v: %v", args, err)
	}
	return string(out)
}

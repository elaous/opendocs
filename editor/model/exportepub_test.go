package model

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
	"testing"
)

// epubFiles unzips an ExportEPUB result into a name -> content map, so
// each test can assert on individual entries without repeating the
// same archive/zip boilerplate.
func epubFiles(t *testing.T, data []byte) map[string]string {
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

func TestExportEPUBMimetypeIsFirstEntryAndStoredUncompressed(t *testing.T) {
	d := newTestDoc("hello world")
	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}

	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	if len(zr.File) == 0 {
		t.Fatal("ExportEPUB() produced an empty archive")
	}
	first := zr.File[0]
	if first.Name != "mimetype" {
		t.Fatalf("first zip entry = %q, want \"mimetype\"", first.Name)
	}
	if first.Method != zip.Store {
		t.Fatalf("mimetype entry Method = %v, want zip.Store (uncompressed)", first.Method)
	}

	rc, err := first.Open()
	if err != nil {
		t.Fatalf("opening mimetype entry: %v", err)
	}
	defer func() { _ = rc.Close() }()
	content, err := io.ReadAll(rc)
	if err != nil {
		t.Fatalf("reading mimetype entry: %v", err)
	}
	if string(content) != "application/epub+zip" {
		t.Fatalf("mimetype entry = %q, want \"application/epub+zip\"", content)
	}
}

func TestExportEPUBContainsRequiredOCFAndOPFFiles(t *testing.T) {
	d := newTestDoc("hello world")
	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	files := epubFiles(t, data)

	for _, name := range []string{
		"mimetype",
		"META-INF/container.xml",
		"OEBPS/content.opf",
		"OEBPS/nav.xhtml",
		"OEBPS/content.xhtml",
	} {
		if _, ok := files[name]; !ok {
			t.Fatalf("ExportEPUB() archive missing %q, got entries %v", name, files)
		}
	}

	if !strings.Contains(files["META-INF/container.xml"], `full-path="OEBPS/content.opf"`) {
		t.Fatalf("container.xml = %q, want it to point at OEBPS/content.opf", files["META-INF/container.xml"])
	}
	if !strings.Contains(files["OEBPS/content.opf"], `<item id="content" href="content.xhtml"`) {
		t.Fatalf("content.opf = %q, want a manifest item for content.xhtml", files["OEBPS/content.opf"])
	}
	if !strings.Contains(files["OEBPS/content.opf"], `<itemref idref="content"/>`) {
		t.Fatalf("content.opf = %q, want a spine itemref for content.xhtml", files["OEBPS/content.opf"])
	}
}

func TestExportEPUBTitleAppearsInOPFAndNav(t *testing.T) {
	d := newTestDoc("My Book")
	d.Blocks[0].Kind = BlockHeading1
	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	files := epubFiles(t, data)

	if !strings.Contains(files["OEBPS/content.opf"], "<dc:title>My Book</dc:title>") {
		t.Fatalf("content.opf = %q, want the document's title as dc:title", files["OEBPS/content.opf"])
	}
	if !strings.Contains(files["OEBPS/nav.xhtml"], "<h1>My Book</h1>") {
		t.Fatalf("nav.xhtml = %q, want the title as its own heading", files["OEBPS/nav.xhtml"])
	}
	if !strings.Contains(files["OEBPS/content.xhtml"], "<title>My Book</title>") {
		t.Fatalf("content.xhtml = %q, want the title in its own <title>", files["OEBPS/content.xhtml"])
	}
}

func TestExportEPUBNestedBulletThenNumberedList(t *testing.T) {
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
	d.NewlineSmart()
	d.Insert("two")
	d.Blocks[3].Kind = BlockNumberedItem

	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	files := epubFiles(t, data)

	want := "<ul>\n<li>first<ul>\n<li>nested</li></ul>\n</li></ul>\n<ol>\n<li>one</li><li>two</li></ol>\n"
	if !strings.Contains(files["OEBPS/content.xhtml"], want) {
		t.Fatalf("content.xhtml = %q, want it to contain properly nested lists %q", files["OEBPS/content.xhtml"], want)
	}
}

func TestExportEPUBVoidElementsSelfClose(t *testing.T) {
	d := newDocument()
	d.Insert("line one")
	d.Insert(string(SoftLineBreak))
	d.Insert("line two")

	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	files := epubFiles(t, data)

	if !strings.Contains(files["OEBPS/content.xhtml"], "line one<br/>\nline two") {
		t.Fatalf("content.xhtml = %q, want a self-closed <br/> for the soft line break", files["OEBPS/content.xhtml"])
	}

	d2 := newDocument()
	d2.InsertImage("data:image/png;base64,AAAA", 10, 10)
	data2, err := d2.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	files2 := epubFiles(t, data2)
	if !strings.Contains(files2["OEBPS/content.xhtml"], `<img src="data:image/png;base64,AAAA" alt=""/>`) {
		t.Fatalf("content.xhtml = %q, want a self-closed <img/>", files2["OEBPS/content.xhtml"])
	}
}

func TestExportEPUBTableRendersARealTable(t *testing.T) {
	// EPUB's own content.xhtml reuses HTML.Export's own renderHTMLDocument
	// (xhtml=true) -- see ExportEPUB's own doc comment -- so a real table
	// (TestExportHTMLTableBlockRendersARealTable, export_test.go) comes
	// along for free, with no separate table-rendering logic here at all.
	d := newDocument()
	d.InsertTable(2, 2)
	setCellText(t, d, 0, 0, "A1")
	setCellText(t, d, 0, 1, "B1")
	setCellText(t, d, 1, 0, "A2")
	setCellText(t, d, 1, 1, "B2")

	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	content := epubFiles(t, data)["OEBPS/content.xhtml"]
	want := "<table>\n<tr><th>A1</th><th>B1</th></tr>\n<tr><td>A2</td><td>B2</td></tr>\n</table>\n"
	if !strings.Contains(content, want) {
		t.Fatalf("content.xhtml = %q, want it to contain %q", content, want)
	}
}

func TestExportEPUBInlineFormattingAndEscaping(t *testing.T) {
	d := newTestDoc("bold & <risky>")
	d.Anchor, d.Cursor = 0, 4 // "bold"
	d.ToggleSelectionFormatAllCursors(FormatBold)

	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	files := epubFiles(t, data)
	if !strings.Contains(files["OEBPS/content.xhtml"], "<strong>bold</strong> &amp; &lt;risky&gt;") {
		t.Fatalf("content.xhtml = %q, want bold wrapped and special characters escaped", files["OEBPS/content.xhtml"])
	}
}

func TestExportEPUBLink(t *testing.T) {
	d := newDocument()
	d.InsertLink("gojiberry", "https://github.com/elaous/gojiberry")

	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	files := epubFiles(t, data)
	if !strings.Contains(files["OEBPS/content.xhtml"], `<a href="https://github.com/elaous/gojiberry">gojiberry</a>`) {
		t.Fatalf("content.xhtml = %q, want an <a> tag", files["OEBPS/content.xhtml"])
	}
}

func TestExportEPUBUniqueIdentifierUsesReplica(t *testing.T) {
	d := NewDocumentWithReplica("test-replica-42")
	d.Insert("hello")

	data, err := d.ExportEPUB()
	if err != nil {
		t.Fatalf("ExportEPUB: %v", err)
	}
	files := epubFiles(t, data)
	if !strings.Contains(files["OEBPS/content.opf"], "urn:opendocs:test-replica-42") {
		t.Fatalf("content.opf = %q, want dc:identifier derived from the document's replica", files["OEBPS/content.opf"])
	}
}

// exportepubmodel.go holds ExportEPUB, task #72's fifth export
// format and the first genuinely binary one: an EPUB file is a zip
// archive with a required internal structure (the OCF container plus
// the OPF package format), not plain text the way Markdown/Text/HTML/
// RTF (exportmodel.go) all are. It still needs no third-party
// dependency, though -- EPUB's own content is just a handful of small
// XML files plus one XHTML chapter, and archive/zip already covers
// the container itself, so this stays inside the Go standard library
// the same as every other ExportX. The document becomes a
// single-chapter book: nav.xhtml (the EPUB3-required table of
// contents) links to content.xhtml, which reuses ExportHTML's own
// block-walking shape (exportmodel.go) adapted for XHTML's stricter
// well-formedness -- self-closing void elements (<br/>, <img/>) where
// plain HTML's own output leaves them open. Unlike every other
// ExportX, this returns raw bytes rather than a string: the caller
// (export.go's exportCurrentDocument) needs its own binary-safe
// download path, since the zip's bytes aren't valid UTF-8 text.
package main

import (
	"archive/zip"
	"bytes"
	"strings"
	"time"
)

// ExportEPUB serializes d to a minimal, valid EPUB3 package.
func (d *document) ExportEPUB() ([]byte, error) {
	title := documentTitle(d)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	// mimetype must be the archive's first entry, stored uncompressed
	// (zip.Store) -- EPUB readers identify the container by reading
	// these exact bytes at a fixed offset, before parsing anything else
	// as XML, so this can't just be Create()'d like the other entries
	// (which zip.Writer would otherwise deflate by default).
	mimetypeWriter, err := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		return nil, err
	}
	if _, err := mimetypeWriter.Write([]byte("application/epub+zip")); err != nil {
		return nil, err
	}

	files := []struct{ name, content string }{
		{"META-INF/container.xml", epubContainerXML},
		{"OEBPS/content.opf", epubContentOPF(d, title)},
		{"OEBPS/nav.xhtml", epubNavXHTML(title)},
		{"OEBPS/content.xhtml", epubContentXHTML(d, title)},
	}
	for _, f := range files {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.content)); err != nil {
			return nil, err
		}
	}

	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// epubContainerXML is OCF's own fixed entry point: every EPUB reader
// opens this first to find the real package document (content.opf) --
// its content never depends on the document being exported, unlike
// every other EPUB file here.
const epubContainerXML = `<?xml version="1.0" encoding="UTF-8"?>
<container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
  <rootfiles>
    <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
  </rootfiles>
</container>
`

// epubContentOPF renders the OPF package document: the metadata
// (identifier/title/language/modified -- all four required by the
// EPUB3 spec) plus the manifest and spine, EPUB's own name for "which
// files exist" and "in what reading order." d.replica -- already a
// unique-per-document-instance identity (see document.replica's own
// doc comment) -- doubles as dc:identifier's value; it doesn't need
// to stay stable across repeated exports of the same document the way
// a library catalog's own identifier might, since each export is
// simply a point-in-time snapshot, not a synced or re-imported EPUB.
func epubContentOPF(d *document, title string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="book-id">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:identifier id="book-id">urn:ondesign:` + d.replica + `</dc:identifier>
    <dc:title>` + escapeHTMLText(title) + `</dc:title>
    <dc:language>en</dc:language>
    <meta property="dcterms:modified">` + time.Now().UTC().Format("2006-01-02T15:04:05Z") + `</meta>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="content" href="content.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine>
    <itemref idref="content"/>
  </spine>
</package>
`
}

// epubNavXHTML renders EPUB3's required nav document -- the table of
// contents every reader's own UI is built from. A single-chapter book
// only ever needs a single entry, pointing at content.xhtml.
func epubNavXHTML(title string) string {
	escaped := escapeHTMLText(title)
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops">
<head><title>` + escaped + `</title></head>
<body>
<nav epub:type="toc" id="toc">
<h1>` + escaped + `</h1>
<ol>
<li><a href="content.xhtml">` + escaped + `</a></li>
</ol>
</nav>
</body>
</html>
`
}

// epubContentXHTML renders the book's single chapter -- the same
// block-walking loop ExportHTML (exportmodel.go) already establishes,
// with two XHTML-specific differences: void elements self-close
// (<br/>, <img .../>, where plain HTML output leaves them unclosed),
// and the root <html> carries the XHTML namespace an EPUB reader's
// own strict XML parser requires.
func epubContentXHTML(d *document, title string) string {
	lines := d.logicalLines()
	var body strings.Builder
	var stack []BlockKind // stack[i] = the list kind (Bullet/Numbered) open at nesting depth i

	closeItem := func() { body.WriteString("</li>") }
	closeList := func() {
		kind := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if kind == BlockNumberedItem {
			body.WriteString("</ol>\n")
		} else {
			body.WriteString("</ul>\n")
		}
	}
	openList := func(kind BlockKind) {
		if kind == BlockNumberedItem {
			body.WriteString("<ol>\n")
		} else {
			body.WriteString("<ul>\n")
		}
		stack = append(stack, kind)
	}
	closeAllLists := func() {
		for len(stack) > 0 {
			closeItem()
			closeList()
		}
	}

	for li, b := range d.Blocks {
		line := lines[li]
		if b.Kind != BlockBulletItem && b.Kind != BlockNumberedItem {
			closeAllLists()
			switch b.Kind {
			case BlockHeading1:
				body.WriteString("<h1>" + exportInlineXHTML(d, line.Start, line.End) + "</h1>\n")
			case BlockHeading2:
				body.WriteString("<h2>" + exportInlineXHTML(d, line.Start, line.End) + "</h2>\n")
			case BlockHeading3:
				body.WriteString("<h3>" + exportInlineXHTML(d, line.Start, line.End) + "</h3>\n")
			case BlockQuote:
				body.WriteString("<blockquote><p>" + exportInlineXHTML(d, line.Start, line.End) + "</p></blockquote>\n")
			case BlockCode:
				body.WriteString("<pre><code>" + escapeHTMLText(d.textRange(line.Start, line.End)) + "</code></pre>\n")
			case BlockImage:
				body.WriteString("<img src=\"" + escapeHTMLAttr(b.ImageSrc) + "\" alt=\"\"/>\n")
			case BlockTableCell:
				// See exportmodel.go's ExportMarkdown's own
				// BlockTableCell case for why this is a single
				// placeholder rather than a real <table>.
				if b.TableRow == 0 && b.TableCol == 0 {
					body.WriteString("<p><em>[Table]</em></p>\n")
				}
			default:
				body.WriteString("<p>" + exportInlineXHTML(d, line.Start, line.End) + "</p>\n")
			}
			continue
		}

		depth := len(stack)
		level := b.Level
		if level >= depth {
			for len(stack) <= level {
				openList(b.Kind)
			}
		} else {
			for len(stack)-1 > level {
				closeItem()
				closeList()
			}
			closeItem()
			if stack[len(stack)-1] != b.Kind {
				closeList()
				openList(b.Kind)
			}
		}
		body.WriteString("<li>" + exportInlineXHTML(d, line.Start, line.End))
	}
	closeAllLists()

	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE html>
<html xmlns="http://www.w3.org/1999/xhtml">
<head><meta charset="utf-8"/><title>` + escapeHTMLText(title) + `</title></head>
<body>
` + body.String() + `</body>
</html>
`
}

// exportInlineXHTML is exportInlineHTML's (exportmodel.go) XHTML
// sibling: identical maximal-charFormat-run grouping and tag wrapping
// (wrapHTMLRun -- independent HTML tags need no XHTML-specific
// changes, unlike the void elements above), except a soft line break
// becomes a self-closed <br/> instead of plain HTML's unclosed <br>.
func exportInlineXHTML(d *document, lo, hi int) string {
	var sb strings.Builder
	i := lo
	for i < hi {
		if d.runeAt(i) == softLineBreak {
			sb.WriteString("<br/>\n")
			i++
			continue
		}
		f := d.fmtAt(i)
		j := i + 1
		for j < hi && d.runeAt(j) != softLineBreak && d.fmtAt(j) == f {
			j++
		}
		sb.WriteString(wrapHTMLRun(escapeHTMLText(d.textRange(i, j)), f))
		i = j
	}
	return sb.String()
}

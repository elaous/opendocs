// exportdocxmodel.go holds ExportDOCX, task #72's seventh and last
// export format. Unlike RTF (exportmodel.go) and EPUB
// (exportepubmodel.go) -- both of which turned out to be plain-text/
// zip-of-small-files formats the standard library already covers --
// DOCX's OOXML schema is real complexity, so this reaches for
// github.com/gomutex/godocx (confirmed to build under both native and
// GOOS=js GOARCH=wasm), a real third-party dependency like PDF's own
// gopdf (exportpdfmodel.go). Unlike gopdf, godocx's own API is
// paragraph/run-oriented, not coordinate-based: a Word reader still
// does its own line-wrapping, so (like RTF/HTML/Markdown, and unlike
// PDF) this needs no wrapping or pagination logic of its own -- one
// call per block, one call per inline run.
//
// Two features RTF/EPUB/PDF all support have no working public API in
// this version of godocx (v0.1.5), confirmed by reading its own
// source rather than assumed: Paragraph.AddLink is commented out
// entirely (dead code, never wired to the addLinkRelation it would
// need), and Paragraph.AddPicture only reads an image from a real
// filesystem path (internal.FileToByte -> os.Open) -- this editor's
// own wasm_exec.js provides no filesystem shim at all (every fs.*
// call is a stubbed ENOSYS), so a path-based read can never succeed
// in the browser this actually runs in. Both degrade rather than
// silently drop content: a link becomes "text (href)" in Word's own
// standard hyperlink blue with an underline (visually reads as a
// link, just not a clickable field), and an image becomes the same
// "[Image]" placeholder RTF/EPUB already use for their own harder
// image-embedding case.
package main

import (
	"bytes"

	"github.com/gomutex/godocx"
	"github.com/gomutex/godocx/docx"
	"github.com/gomutex/godocx/wml/stypes"
)

// docxHyperlinkColor is Word's own standard hyperlink blue (the same
// RRGGBB a fresh Word install renders a real hyperlink field in),
// reused here for the "text (href)" degradation so a link at least
// still *reads* as one despite not being a clickable field.
const docxHyperlinkColor = "0563C1"

// docxLineBreak is stypes.BreakTypeTextWrapping's own address --
// Run.AddBreak takes a *stypes.BreakType, but a typed string constant
// isn't itself addressable, so this exists purely to have something
// to point at.
var docxLineBreak = stypes.BreakTypeTextWrapping

// docxListBulletNumID/docxListNumberNumID are the numbering-part IDs
// godocx's own bundled template (templates/default.docx) already
// wires the built-in "ListBullet"/"ListNumber" paragraph styles to
// (confirmed by inspecting that template's own word/styles.xml and
// word/numbering.xml) -- Paragraph.Numbering(id, level) needs the ID
// explicitly, there's no "just use whatever this style already
// points at" shortcut. Both abstract numbering definitions only
// define an explicit level 0 in this template, so a nested list
// (Level > 0) still gets the right numId/bullet character but no
// distinct per-level indent or glyph the way Markdown/HTML/RTF's own
// hand-rolled nesting gives -- a real, flagged gap in this format
// specifically, not attempted further here since godocx's public API
// gives no way to define a custom multi-level numbering part.
const (
	docxListBulletNumID = 1
	docxListNumberNumID = 5
)

// ExportDOCX serializes d to a DOCX document.
func (d *document) ExportDOCX() ([]byte, error) {
	doc, err := godocx.NewDocument()
	if err != nil {
		return nil, err
	}

	lines := d.logicalLines()
	for li, b := range d.Blocks {
		line := lines[li]
		if err := renderDOCXBlock(doc, d, b, li, line); err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// renderDOCXBlock adds one paragraph for b, picking its own built-in
// Word style by BlockKind (mirroring ExportRTF's own per-Kind switch)
// before delegating the block's own text to exportInlineDOCX.
// BlockImage renders as the "[Image]" placeholder (see this file's
// own doc comment for why real embedding isn't attempted); BlockCode
// is verbatim, unformatted text (styled monospace via "MacroText", a
// built-in Word style backed by Courier -- confirmed in the template's
// own styles.xml), the same "code is content, not markup" treatment
// every other ExportX's own code-block case already takes.
func renderDOCXBlock(doc *docx.RootDoc, d *document, b BlockMeta, li int, line lineRange) error {
	if b.Kind == BlockTableCell {
		// See exportmodel.go's ExportMarkdown's own BlockTableCell case
		// for why this is a single placeholder paragraph rather than
		// the table's real content -- every cell after the first is
		// skipped outright (no empty paragraph added for it either),
		// unlike every other branch here which always adds exactly one.
		if b.TableRow == 0 && b.TableCol == 0 {
			doc.AddEmptyParagraph().AddText("[Table]").Italic(true)
		}
		return nil
	}

	p := doc.AddEmptyParagraph()

	switch b.Kind {
	case BlockHeading1:
		p.Style("Heading1")
	case BlockHeading2:
		p.Style("Heading2")
	case BlockHeading3:
		p.Style("Heading3")
	case BlockQuote:
		p.Style("IntenseQuote")
	case BlockBulletItem:
		p.Style("ListBullet")
		p.Numbering(docxListBulletNumID, b.Level)
	case BlockNumberedItem:
		p.Style("ListNumber")
		p.Numbering(docxListNumberNumID, b.Level)
	case BlockCode:
		p.Style("MacroText")
		p.AddText(d.textRange(line.Start, line.End))
		return nil
	case BlockImage:
		p.AddText("[Image]").Italic(true)
		return nil
	}

	exportInlineDOCX(p, d, line.Start, line.End)
	return nil
}

// exportInlineDOCX adds one Run per maximal charFormat run in d's
// characters over [lo, hi) -- the same grouping
// exportInlineMarkdown/HTML/RTF already establish -- applying each
// run's own Bold/Italic/Underline/Strikethrough via godocx's Run
// methods. A soft line break becomes a real `<w:br/>` (AddBreak),
// Word's own same-paragraph line break, matching RTF's own `\line`.
// Superscript has no public setter on godocx's own Run type (its
// underlying RunProperty.VertAlign field is never exposed) so, like
// PDF's own ExportPDF, it renders as plain same-size text rather than
// an unsupported approximation.
func exportInlineDOCX(p *docx.Paragraph, d *document, lo, hi int) {
	i := lo
	for i < hi {
		if d.runeAt(i) == softLineBreak {
			p.AddText("").AddBreak(&docxLineBreak)
			i++
			continue
		}
		f := d.fmtAt(i)
		j := i + 1
		for j < hi && d.runeAt(j) != softLineBreak && d.fmtAt(j) == f {
			j++
		}
		text := d.textRange(i, j)

		isLink := f.StyleName == "Link" && f.Href != ""
		if isLink {
			text += " (" + f.Href + ")"
		}

		r := p.AddText(text)
		if f.Bold {
			r.Bold(true)
		}
		if f.Italic {
			r.Italic(true)
		}
		if f.Strikethrough {
			r.Strike(true)
		}
		if f.Underline || isLink {
			r.Underline(stypes.UnderlineSingle)
		}
		if isLink {
			r.Color(docxHyperlinkColor)
		}

		i = j
	}
}

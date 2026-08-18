package export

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

// DOCX renders a Snapshot to a DOCX document. Unlike RTF/EPUB -- both
// of which turned out to be plain-text/zip-of-small-files formats the
// standard library already covers -- DOCX's OOXML schema is real
// complexity, so this reaches for github.com/gomutex/godocx, a real
// third-party dependency like PDF's own gopdf. Unlike gopdf, godocx's
// own API is paragraph/run-oriented, not coordinate-based: a Word
// reader still does its own line-wrapping, so (like RTF/HTML/
// Markdown, and unlike PDF) this needs no wrapping or pagination
// logic of its own -- one call per block, one call per inline run.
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
type DOCX struct{}

func (DOCX) Export(snap Snapshot) ([]byte, error) {
	doc, err := godocx.NewDocument()
	if err != nil {
		return nil, err
	}

	for i := 0; i < len(snap.Blocks); i++ {
		b := snap.Blocks[i]
		if b.Kind == TableCell {
			// See Markdown's own TableCell case (markdown.go) for the
			// same "read the whole table out of snap.Blocks[i:i+n] the
			// moment this loop reaches its own first cell" shape --
			// renderDOCXTable's own doc comment has the DOCX-table
			// specifics. Handled directly here (an indexed loop, so it
			// can skip past every cell it just consumed) rather than
			// through renderDOCXBlock's own one-block-at-a-time
			// contract, which has no way to skip ahead.
			if b.TableRow == 0 && b.TableCol == 0 {
				n := b.TableRows * b.TableCols
				if n > 0 && i+n <= len(snap.Blocks) {
					renderDOCXTable(doc, snap.Blocks[i:i+n])
					i += n - 1
				} else {
					doc.AddEmptyParagraph().AddText("[Table]").Italic(true)
				}
			}
			continue
		}
		if err := renderDOCXBlock(doc, b); err != nil {
			return nil, err
		}
	}

	var buf bytes.Buffer
	if err := doc.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// renderDOCXTable adds a real Word table for cells -- one table's own
// full row-major TableRows*TableCols cell slice. "TableGrid" is
// Word's own built-in style giving every cell a visible border by
// default (an AddTable with no style at all renders borderless,
// visually unreadable as a grid) -- the same "pick the built-in style
// godocx's bundled template already wires up" approach
// renderDOCXBlock's own Heading1/ListBullet/... styles already take.
//
// Unlike RTF's own real \clmgf/\clmrg/\clvmgf/\clvmrg cell-merge
// support, godocx's public Cell/Row/Table API (confirmed by reading
// its own source, the same way DOCX's own doc comment already
// discloses for AddLink/AddPicture) exposes no gridSpan/vMerge setter
// at all -- there's no working call to make here even if this
// function wanted to represent a merge. A covered cell therefore
// renders as its own ordinary, empty grid cell rather than visually
// merging into its owner: the same "degrade to a plain grid position,
// don't drop the row/column structure" posture DOCX's own doc comment
// already takes for its other two gaps.
func renderDOCXTable(doc *docx.RootDoc, cells []Block) {
	rows, cols := cells[0].TableRows, cells[0].TableCols
	table := doc.AddTable()
	table.Style("TableGrid")
	for r := 0; r < rows; r++ {
		row := table.AddRow()
		for c := 0; c < cols; c++ {
			cell := cells[r*cols+c]
			tc := row.AddCell()
			if cell.TableCovered {
				tc.AddEmptyPara()
				continue
			}
			docxInline(tc.AddEmptyPara(), cell.Segments)
		}
	}
}

// renderDOCXBlock adds one paragraph for b, picking its own built-in
// Word style by BlockKind (mirroring RTF's own per-Kind switch)
// before delegating the block's own text to docxInline. Image renders
// as the "[Image]" placeholder (see DOCX's own doc comment for why
// real embedding isn't attempted); Code is verbatim, unformatted text
// (styled monospace via "MacroText", a built-in Word style backed by
// Courier), the same "code is content, not markup" treatment every
// other format's own code-block case already takes. Never called with
// a TableCell block -- DOCX.Export intercepts every one of those
// itself (renderDOCXTable), the only Kind this function doesn't
// handle.
func renderDOCXBlock(doc *docx.RootDoc, b Block) error {
	p := doc.AddEmptyParagraph()

	switch b.Kind {
	case Heading1:
		p.Style("Heading1")
	case Heading2:
		p.Style("Heading2")
	case Heading3:
		p.Style("Heading3")
	case Quote:
		p.Style("IntenseQuote")
	case BulletItem:
		p.Style("ListBullet")
		p.Numbering(docxListBulletNumID, b.Level)
	case NumberedItem:
		p.Style("ListNumber")
		p.Numbering(docxListNumberNumID, b.Level)
	case Code:
		p.Style("MacroText")
		p.AddText(rawCodeText(b.Segments))
		return nil
	case Image:
		p.AddText("[Image]").Italic(true)
		if b.ImageCaption != "" {
			p.AddText(" " + b.ImageCaption).Italic(true)
		}
		return nil
	}

	docxInline(p, b.Segments)
	return nil
}

// docxInline adds one Run per segment in segs, applying each run's
// own Bold/Italic/Underline/Strikethrough via godocx's Run methods. A
// soft line break becomes a real `<w:br/>` (AddBreak), Word's own
// same-paragraph line break, matching RTF's own `\line`. Superscript/
// Subscript have no public setter on godocx's own Run type (its
// underlying RunProperty.VertAlign field is never exposed) so, like
// PDF, both render as plain same-size text rather than an unsupported
// approximation.
func docxInline(p *docx.Paragraph, segs []Segment) {
	for _, seg := range segs {
		if seg.SoftBreak {
			p.AddText("").AddBreak(&docxLineBreak)
			continue
		}
		f := seg.Format
		text := seg.Text

		isLink := f.Href != ""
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
	}
}

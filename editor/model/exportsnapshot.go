// exportsnapshot.go is document's own half of task #72's export
// feature: exportSnapshot walks a document exactly once into an
// editor/export.Snapshot -- a plain, format-agnostic data structure
// built entirely from that package's own exported types, with no
// dependency on document's internal representation (a gap buffer plus
// per-character formatting, read via runeAt/fmtAt) at all. The seven
// ExportX methods below are then one-line adapters: build the
// Snapshot, hand it to the matching editor/export.Exporter, unwrap the
// result. All the real format-specific logic -- what Markdown/HTML/
// RTF/EPUB/PDF/DOCX actually look like -- lives in editor/export
// instead, genuinely independent of document and separately
// importable/testable, rather than as a set of methods that could only
// ever live in the same package document itself does.
package model

import "github.com/elaous/opendocs/editor/export"

// exportSnapshot builds a complete, self-contained Snapshot of d's
// current content -- see export.Snapshot's own doc comment for what
// it carries and why. Called once per ExportX call below; nothing
// here is cached, since a Snapshot reflects d at one specific moment
// and every export starts from the live document as it stands right
// now.
func (d *Document) exportSnapshot() export.Snapshot {
	lines := d.LogicalLines()
	w, h := d.PageDimensions()

	blocks := make([]export.Block, len(d.Blocks))
	for li, b := range d.Blocks {
		line := lines[li]
		eb := export.Block{
			Kind:         exportBlockKind(b.Kind),
			Level:        b.Level,
			ImageSrc:     b.ImageSrc,
			ImageW:       b.ImageW,
			ImageH:       b.ImageH,
			ImageCaption: b.ImageCaption,
			TableRow:     b.TableRow,
			TableCol:     b.TableCol,
			TableRows:    b.TableRows,
			TableCols:    b.TableCols,
			TableColSpan: EffectiveTableSpan(b.TableColSpan),
			TableRowSpan: EffectiveTableSpan(b.TableRowSpan),
			TableCovered: b.TableMergeOwner != "",
		}
		if b.Kind != BlockImage && b.Kind != BlockFormField {
			// TableCell used to be excluded here too, back when every
			// Exporter only ever drew a single "[Table]" placeholder for
			// the whole table and never looked at an individual cell's
			// own text at all -- now that real per-format tables render
			// each cell's own content (export.Block's own TableRow/
			// TableCol/TableRows/TableCols/TableColSpan/TableRowSpan/
			// TableCovered fields), a cell needs its own Segments the
			// same way every other Kind already gets them.
			eb.Segments = exportSegments(d, line.Start, line.End)
		}
		if b.Kind == BlockFormField {
			eb.Segments = []export.Segment{{Text: FormFieldExportText(b)}}
		}
		if b.Kind == BlockNumberedItem {
			eb.NumberedIndex = NumberedItemIndex(d.Blocks, li)
		}
		blocks[li] = eb
	}

	return export.Snapshot{
		Title:        DocumentTitle(d),
		ID:           d.Replica,
		Blocks:       blocks,
		PageWidth:    w,
		PageHeight:   h,
		MarginLeft:   d.EffectiveMarginLeft(),
		MarginTop:    d.EffectiveMarginTop(),
		MarginRight:  d.EffectiveMarginRight(),
		MarginBottom: d.EffectiveMarginBottom(),
	}
}

// exportBlockKind translates document's own BlockKind to
// editor/export's independent equivalent -- see export.BlockKind's
// own doc comment for why the two types aren't just aliased.
func exportBlockKind(k BlockKind) export.BlockKind {
	switch k {
	case BlockHeading1:
		return export.Heading1
	case BlockHeading2:
		return export.Heading2
	case BlockHeading3:
		return export.Heading3
	case BlockBulletItem:
		return export.BulletItem
	case BlockNumberedItem:
		return export.NumberedItem
	case BlockQuote:
		return export.Quote
	case BlockCode:
		return export.Code
	case BlockFormula:
		// No dedicated export.BlockKind either -- a formula's own raw
		// expression text, rendered verbatim/monospace the same way a
		// code block already is, is the honest static equivalent (see
		// BlockFormula's own doc comment for why there's no real math
		// typesetting to export in the first place).
		return export.Code
	case BlockImage:
		return export.Image
	case BlockTableCell:
		return export.TableCell
	case BlockFormField:
		// No dedicated export.BlockKind -- FormFieldExportText's own doc
		// comment explains why a static export just renders it as an
		// ordinary paragraph of text.
		return export.Paragraph
	default:
		return export.Paragraph
	}
}

// exportSegments splits d's characters in [lo, hi) into maximal runs
// of identical charFormat, exactly like every ExportX function used
// to do independently before Snapshot existed -- computed once here
// instead of five times, once per format. A soft line break (or a
// column break, approximated the same way -- static export formats
// have no real column-flow semantics to represent a jump-to-next-
// column with, so this is the honest, simplest degradation rather
// than a whole new Segment kind just for that distinction) becomes its
// own SoftBreak segment rather than a character inside a text run, so
// a format-specific Exporter never has to special-case scanning for
// either one itself.
func exportSegments(d *Document, lo, hi int) []export.Segment {
	var segs []export.Segment
	i := lo
	for i < hi {
		if r := d.RuneAt(i); r == SoftLineBreak || r == ColumnBreak {
			segs = append(segs, export.Segment{SoftBreak: true})
			i++
			continue
		}
		f := d.FmtAt(i)
		j := i + 1
		for j < hi && d.RuneAt(j) != SoftLineBreak && d.RuneAt(j) != ColumnBreak && d.FmtAt(j) == f {
			j++
		}
		segs = append(segs, export.Segment{
			Text:   d.TextRange(i, j),
			Format: exportFormat(f),
		})
		i = j
	}
	return segs
}

// exportFormat translates document's own charFormat to
// editor/export's own narrower Format -- only the fields any Exporter
// actually reads (Color/Highlight/FontSize/FontFamily/CommentID have
// no Exporter that renders them -- see export.Format's own doc
// comment). Href is only ever carried across when StyleName is
// "Link", the same condition every Exporter used to check directly
// against charFormat before Snapshot existed.
func exportFormat(f CharFormat) export.Format {
	ef := export.Format{
		Bold:          f.Bold,
		Italic:        f.Italic,
		Underline:     f.Underline,
		Strikethrough: f.Strikethrough,
		Superscript:   f.Superscript,
		Subscript:     f.Subscript,
	}
	if f.StyleName == "Link" {
		ef.Href = f.Href
	}
	return ef
}

// ExportMarkdown serializes d's entire content to Markdown.
func (d *Document) ExportMarkdown() string {
	data, _ := export.Markdown{}.Export(d.exportSnapshot())
	return string(data)
}

// ExportSelectionMarkdown serializes the primary cursor's current
// selection to Markdown -- the canvas context menu's own "Copy as
// Markdown," right alongside plain Copy (clipboard.go's
// copySelectionAsMarkdown). Reuses exactly the same per-block
// rendering ExportMarkdown does for a whole document (export.Markdown
// itself has no notion of "whole document" vs. "partial selection,"
// only a Snapshot's own Blocks), just built from the subset of blocks
// the selection actually touches, with the first/last touched block's
// own Segments clipped to the selected sub-range -- exportSegments
// already takes an arbitrary [lo, hi), the same primitive
// exportSnapshot uses per-block, so no new splitting logic is needed
// here. "" with no selection.
//
// Image/table-cell/form-field blocks are skipped outright when the
// selection spans one: an image has no text of its own to select in
// the first place, and a form field's export text is a static
// placeholder, not real selectable content. A table cell is different
// -- the full exporter (renderMarkdownTable, markdown.go) does render
// real per-cell content now -- but reusing that here would need real
// partial-table-selection support (which rows/columns does a
// selection spanning only *some* of a table's own cells even mean,
// clipped to which sub-range of which cell's own text?), meaningfully
// more than the simple per-block Segments clip this function already
// does for an ordinary paragraph -- not attempted here, so a table
// selection still contributes nothing to a copy-as-Markdown, the same
// as plain Copy's own selectedText already gives for one.
func (d *Document) ExportSelectionMarkdown() string {
	if !d.HasSelection() {
		return ""
	}
	lo, hi := d.Selection()
	lines := d.LogicalLines()

	var blocks []export.Block
	for li, b := range d.Blocks {
		line := lines[li]
		if line.End <= lo || line.Start >= hi {
			continue
		}
		if b.Kind == BlockImage || b.Kind == BlockTableCell || b.Kind == BlockFormField {
			continue
		}
		segLo, segHi := line.Start, line.End
		if segLo < lo {
			segLo = lo
		}
		if segHi > hi {
			segHi = hi
		}
		eb := export.Block{
			Kind:     exportBlockKind(b.Kind),
			Level:    b.Level,
			Segments: exportSegments(d, segLo, segHi),
		}
		if b.Kind == BlockNumberedItem {
			eb.NumberedIndex = NumberedItemIndex(d.Blocks, li)
		}
		blocks = append(blocks, eb)
	}
	if len(blocks) == 0 {
		return ""
	}

	data, _ := export.Markdown{}.Export(export.Snapshot{Blocks: blocks})
	return string(data)
}

// ExportText serializes d's entire content to plain text.
func (d *Document) ExportText() string {
	data, _ := export.PlainText{}.Export(d.exportSnapshot())
	return string(data)
}

// ExportHTML serializes d's entire content to a standalone HTML
// document.
func (d *Document) ExportHTML() string {
	data, _ := export.HTML{}.Export(d.exportSnapshot())
	return string(data)
}

// ExportRTF serializes d's entire content to RTF.
func (d *Document) ExportRTF() string {
	data, _ := export.RTF{}.Export(d.exportSnapshot())
	return string(data)
}

// ExportEPUB serializes d to a minimal, valid EPUB3 package.
func (d *Document) ExportEPUB() ([]byte, error) {
	return export.EPUB{}.Export(d.exportSnapshot())
}

// ExportPDF serializes d to a paginated PDF document.
func (d *Document) ExportPDF() ([]byte, error) {
	return export.PDF{}.Export(d.exportSnapshot())
}

// ExportDOCX is defined in exportsnapshot_docx.go (or, for a
// constrained build excluding it, exportsnapshot_docx_stub.go) --
// task #181's own build-time feature config, split out from the rest
// of this file's own always-present formats since DOCX is the one
// pulling in a real third-party dependency (github.com/gomutex/godocx)
// worth being able to compile out entirely.

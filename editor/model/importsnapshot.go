// importsnapshot.go is task #171's own write half of exportsnapshot.go's
// read one: ImportSnapshot rebuilds a Document's content from an
// editor/export.Snapshot -- the exact reverse direction, and the same
// plain, format-agnostic shape every ExportX method already builds
// going the other way. editor/docximport's own FromBytes is the one
// producer of a Snapshot this method is meant to consume, but nothing
// here depends on docximport specifically -- any future importer
// (a second file format, say) could hand this the same shape.
package model

import "github.com/elaous/opendocs/editor/export"

// ImportSnapshot replaces d's current content with snap's own,
// mirroring ApplyTemplate's own two-pass shape (bulk-insert every
// block's plain text at once via a single Insert call with "\n" as
// the block separator, then walk d.Blocks setting each one's own
// Kind/Level) rather than manipulating the gap buffer directly --
// every safety property Insert/SetFmtAt already have (multi-cursor
// rebasing, undo-history entries) comes along for free, and no new
// low-level buffer-invariant code exists at all. Only ever meant to
// be called on a freshly-created, still-empty Document (the same
// "start a new document, then populate it" shape
// newDocumentFromTemplate already uses for ApplyTemplate) -- calling
// it against a document with real existing content would insert
// snap's own text at the current cursor rather than replacing
// anything, since Insert itself has no "clear first" behavior.
func (d *Document) ImportSnapshot(snap export.Snapshot) {
	texts := make([]string, len(snap.Blocks))
	for i, b := range snap.Blocks {
		texts[i] = importBlockText(b.Segments)
	}
	joined := ""
	for i, t := range texts {
		if i > 0 {
			joined += "\n"
		}
		joined += t
	}
	d.Insert(joined)

	lines := d.LogicalLines()
	for i, b := range snap.Blocks {
		if i >= len(d.Blocks) {
			break
		}
		d.Blocks[i].Kind = importBlockKind(b.Kind)
		d.Blocks[i].Level = b.Level

		line := lines[i]
		pos := line.Start
		for _, seg := range b.Segments {
			if seg.SoftBreak {
				pos++
				continue
			}
			f := importFormat(seg.Format)
			n := len([]rune(seg.Text))
			for j := 0; j < n && pos < line.End; j++ {
				d.SetFmtAt(pos, f)
				pos++
			}
		}
	}
	d.ResetCursorTo(0)
}

// importBlockText joins segs' own text into one block's plain string,
// SoftBreak segments becoming SoftLineBreak -- the same character
// Insert's own embedded-newline splitting doesn't treat as a block
// boundary, so it survives the bulk Insert call untouched, ready for
// ImportSnapshot's own second pass to apply formatting across it like
// any other character.
func importBlockText(segs []export.Segment) string {
	var sb []rune
	for _, seg := range segs {
		if seg.SoftBreak {
			sb = append(sb, SoftLineBreak)
			continue
		}
		sb = append(sb, []rune(seg.Text)...)
	}
	return string(sb)
}

// importBlockKind translates editor/export's own independent
// BlockKind back to document's internal one -- the inverse of
// exportsnapshot.go's own exportBlockKind. TableCell/Image/FormField
// have no meaningful inverse (a Snapshot built by docximport never
// produces those kinds today -- see that package's own doc comment
// for why), so they fall back to Paragraph rather than silently
// corrupting Blocks with a kind nothing populated real content for.
func importBlockKind(k export.BlockKind) BlockKind {
	switch k {
	case export.Heading1:
		return BlockHeading1
	case export.Heading2:
		return BlockHeading2
	case export.Heading3:
		return BlockHeading3
	case export.BulletItem:
		return BlockBulletItem
	case export.NumberedItem:
		return BlockNumberedItem
	case export.Quote:
		return BlockQuote
	case export.Code:
		return BlockCode
	default:
		return BlockParagraph
	}
}

// importFormat translates editor/export's own narrower Format back to
// document's internal charFormat -- the inverse of exportsnapshot.go's
// own exportFormat. A non-empty Href becomes the same "StyleName ==
// Link" convention every other link in this document already uses
// (link.go's InsertLink, main.gox's own paste-a-URL-over-a-selection
// handling), so a link imported from a .docx is indistinguishable
// from one created any other way in this app -- hover preview, Edit
// Link, and Clear Formatting's own "visualFormat only" exclusion all
// already know how to treat it.
func importFormat(f export.Format) CharFormat {
	cf := CharFormat{
		Bold:          f.Bold,
		Italic:        f.Italic,
		Underline:     f.Underline,
		Strikethrough: f.Strikethrough,
	}
	if f.Href != "" {
		cf.StyleName = "Link"
		cf.Href = f.Href
	}
	return cf
}

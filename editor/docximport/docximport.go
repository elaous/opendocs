// Package docximport is task #171's own read half of task #72's
// existing write-only DOCX support (editor/export/docx.go): parses a
// real .docx file's bytes into an editor/export.Snapshot, the same
// plain, format-agnostic shape ExportDOCX/ExportMarkdown/etc. already
// build going the other way. Genuinely independent of editor/model,
// same footing editor/export already stands on -- model.Document's
// own ImportSnapshot (importsnapshot.go) is the only thing that
// consumes this package's own output.
//
// Both Google Docs and Word 365 documents normalize to this same
// .docx (OOXML) interchange format -- a Google Doc via its own File >
// Download > Microsoft Word menu item, Word 365 natively -- so one
// importer covers both sources rather than two bespoke ones; nothing
// here talks to either service's own API.
//
// Scoped deliberately: paragraph text, inline
// bold/italic/underline/strikethrough and hyperlinks, and
// heading/quote/list block-level structure. Not attempted, the same
// limits ExportDOCX's own doc comment already draws in reverse:
// tables (a single "[Table]" placeholder, mirroring how every other
// exporter already treats an *export*, not an import, of a table it
// can't otherwise represent), embedded images (no relationship-to-
// media-part resolution attempted), and numbered vs. bulleted list
// distinction (any list paragraph imports as a bullet item --
// resolving that for real needs parsing word/numbering.xml's own
// abstract numbering definitions, real complexity not attempted
// here, the same gap ExportDOCX's own doc comment already flags for
// custom multi-level numbering going the other direction).
//
// One confirmed bug in github.com/gomutex/godocx v0.1.5 itself, found
// while building this package, not a limitation of the logic here:
// ctypes.Paragraph.UnmarshalXML has no case for a <w:hyperlink>
// element at all, so real parsing (packager.Unpack, what FromBytes
// itself uses) silently discards a hyperlink's *entire* subtree --
// its own visible text included, not just the link -- for any real
// .docx containing one (exactly what a real Word or Google Docs
// export produces whenever the source document has a link in it).
// This package's own hyperlink-handling code (importParagraphChild's
// Link branch, resolveRelationshipTarget) is confirmed correct in
// isolation (docximport_test.go's TestImportParagraphHyperlink calls
// it directly, bypassing the buggy real parse) and will start working
// the moment that upstream bug is fixed, with no changes needed here
// -- docximport_test.go's own TestRealHyperlinkRoundTripLosesItsOwnText
// is a canary for exactly that, not a TODO comment that could rot
// silently.
package docximport

import (
	"github.com/elaous/OnDesign/editor/export"
	"github.com/gomutex/godocx/docx"
	"github.com/gomutex/godocx/packager"
	"github.com/gomutex/godocx/wml/ctypes"
	"github.com/gomutex/godocx/wml/stypes"
)

// FromBytes parses data (a real .docx file's raw bytes -- from a
// dropped/picked File, or fetched over HTTP; never read from a
// filesystem path, since this app runs in a browser with none) into
// an export.Snapshot. packager.Unpack is the same OOXML zip-package
// unpacker godocx.OpenDocument itself wraps around os.ReadFile --
// called directly on the in-memory bytes here since there's no file
// path to read one from in the first place.
func FromBytes(data []byte) (export.Snapshot, error) {
	root, err := packager.Unpack(&data)
	if err != nil {
		return export.Snapshot{}, err
	}

	var blocks []export.Block
	for _, child := range root.Document.Body.Children {
		switch {
		case child.Para != nil:
			blocks = append(blocks, importParagraph(root, child.Para))
		case child.Table != nil:
			blocks = append(blocks, export.Block{Kind: export.TableCell})
		}
	}

	return export.Snapshot{Blocks: blocks}, nil
}

// importParagraph converts one docx.Paragraph into an export.Block --
// FromBytes's own per-child dispatch, factored out since a paragraph
// nested inside a hyperlink or (were tables attempted) a table cell
// would need the exact same conversion.
func importParagraph(root *docx.RootDoc, p *docx.Paragraph) export.Block {
	ct := p.GetCT()
	kind, level := importBlockKind(ct.Property)

	var segs []export.Segment
	for _, child := range ct.Children {
		segs = append(segs, importParagraphChild(root, child, export.Format{})...)
	}

	return export.Block{Kind: kind, Level: level, Segments: segs}
}

// importParagraphChild converts one ctypes.ParagraphChild (a plain
// Run, or a Hyperlink wrapping its own nested Runs) into zero or more
// Segments. linkFormat carries a hyperlink's own Href down into its
// nested runs -- Hyperlink.Children is itself []ParagraphChild, so
// this recurses one level rather than duplicating the Run-walking
// logic for the two cases.
func importParagraphChild(root *docx.RootDoc, child ctypes.ParagraphChild, linkFormat export.Format) []export.Segment {
	if child.Link != nil {
		linkFormat.Href = resolveRelationshipTarget(root, child.Link.ID)
		var segs []export.Segment
		for _, nested := range child.Link.Children {
			segs = append(segs, importParagraphChild(root, nested, linkFormat)...)
		}
		return segs
	}
	if child.Run == nil {
		return nil
	}

	format := importRunFormat(child.Run.Property)
	if linkFormat.Href != "" {
		format.Href = linkFormat.Href
	}

	var segs []export.Segment
	for _, rc := range child.Run.Children {
		switch {
		case rc.Text != nil:
			segs = append(segs, export.Segment{Text: rc.Text.Text, Format: format})
		case rc.Break != nil:
			segs = append(segs, export.Segment{SoftBreak: true})
		}
	}
	return segs
}

// resolveRelationshipTarget looks up relID (a hyperlink's own
// r:id attribute) against the document's own relationship part,
// returning its Target URL -- "" if relID isn't found (an internal
// bookmark link or similar this app has no equivalent for).
func resolveRelationshipTarget(root *docx.RootDoc, relID string) string {
	for _, rel := range root.Document.DocRels.Relationships {
		if rel.ID == relID {
			return rel.Target
		}
	}
	return ""
}

// importRunFormat translates a Run's own RunProperty to
// export.Format -- onOff's own "present with no explicit val means
// true, val=false means false" OOXML rule (see stypes.OnOff's own
// doc) applies to Bold/Italic/Strike; Underline is a value type, not
// on/off, so "present and not explicitly none" is its own condition.
func importRunFormat(rp *ctypes.RunProperty) export.Format {
	if rp == nil {
		return export.Format{}
	}
	return export.Format{
		Bold:          onOff(rp.Bold),
		Italic:        onOff(rp.Italic),
		Underline:     rp.Underline != nil && rp.Underline.Val != stypes.UnderlineNone,
		Strikethrough: onOff(rp.Strike),
	}
}

func onOff(v *ctypes.OnOff) bool {
	return v != nil && (v.Val == nil || *v.Val != stypes.OnOffFalse)
}

// importBlockKind translates a paragraph's own style ID (and, for a
// list item, its NumProp) to export.BlockKind/Level. Word's own
// built-in style IDs (Heading1/2/3, Quote/IntenseQuote) are what a
// real Word or Google Docs export actually writes -- the same IDs
// ExportDOCX's own renderDOCXBlock already picks when writing them,
// confirmed by reading that function directly rather than assumed.
func importBlockKind(prop *ctypes.ParagraphProp) (kind export.BlockKind, level int) {
	if prop == nil {
		return export.Paragraph, 0
	}
	if prop.NumProp != nil {
		if prop.NumProp.ILvl != nil {
			level = prop.NumProp.ILvl.Val
		}
		return export.BulletItem, level
	}
	if prop.Style == nil {
		return export.Paragraph, 0
	}
	switch prop.Style.Val {
	case "Heading1", "Title":
		return export.Heading1, 0
	case "Heading2":
		return export.Heading2, 0
	case "Heading3":
		return export.Heading3, 0
	case "Quote", "IntenseQuote":
		return export.Quote, 0
	default:
		return export.Paragraph, 0
	}
}

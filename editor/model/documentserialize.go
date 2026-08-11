// documentserialize.go holds document.go's own JSON persistence --
// Run (the run-length-encoded wire format), serializedDocument,
// Runs(), MarshalDocument, UnmarshalDocument -- split out of
// document.go alongside documentedit.go/documentformat.go.
package model

import "encoding/json"

// Run is a maximal span of consecutive characters sharing the same
// format -- the unit a document (de)serializes to/from, and the unit
// layout.go measures/draws in one font-switch instead of
// per-character.
type Run struct {
	Text          string  `json:"text"`
	Bold          bool    `json:"bold"`
	Italic        bool    `json:"italic"`
	Underline     bool    `json:"underline"`
	Strikethrough bool    `json:"strikethrough,omitempty"`
	Superscript   bool    `json:"superscript"`
	Subscript     bool    `json:"subscript,omitempty"`
	StyleName     string  `json:"styleName,omitempty"`
	FontSize      float64 `json:"fontSize,omitempty"`
	FontFamily    string  `json:"fontFamily,omitempty"`
	Color         string  `json:"color,omitempty"`
	Highlight     string  `json:"highlight,omitempty"`
	Href          string  `json:"href,omitempty"`
	CommentID     string  `json:"commentId,omitempty"`
	FootnoteID    string  `json:"footnoteId,omitempty"`
	AnchorID      string  `json:"anchorId,omitempty"`
}

// serializedDocument is marshalDocument/unmarshalDocument's wire
// format: the run-length-encoded text plus the per-line block kinds
// (which, since BlockMeta.ColumnCount lives on each block, is also
// where per-block column markers round-trip -- no separate top-level
// field needed for them). ColumnFrames/PageFrames round-trip Design
// mode's frame overrides -- see frames.go's serializedColumnFrame/
// serializedPageFrame for why they need their own wrapper types rather
// than marshaling document's own maps directly (a struct map key, like
// frameKey, isn't valid JSON).
type serializedDocument struct {
	Runs         []Run                   `json:"runs"`
	Blocks       []BlockMeta             `json:"blocks"`
	ColumnFrames []serializedColumnFrame `json:"columnFrames,omitempty"`
	PageFrames   []serializedPageFrame   `json:"pageFrames,omitempty"`
	// Styles holds only user-defined/-modified styles (see styles.go's
	// Style/document.Styles doc comments) -- a document that never
	// touched the built-in defaults has an empty map here, and
	// resolveStyle falls back to the built-in table for any name not
	// present. Unlike ColumnFrames/PageFrames, this needs no wrapper
	// type: it's already keyed by a plain string, valid JSON as-is.
	Styles map[string]Style `json:"styles,omitempty"`
	// BulletSymbols round-trips document.BulletSymbols -- see its own
	// doc comment. Omitted entirely for a document that's never opened
	// the Bullet List Editor, so older saves load unchanged.
	BulletSymbols []string `json:"bulletSymbols,omitempty"`
	// Pageless round-trips the paged-vs-continuous view choice (see
	// document.Pageless) -- omitted entirely for the default paged
	// view, so older saves (and documents that never touched the
	// toggle) load unchanged.
	Pageless bool `json:"pageless,omitempty"`
	// PageSize/PageW/PageH round-trip the page-size choice (see
	// document.PageSize) -- omitted for the default Letter size, so
	// older saves load unchanged.
	PageSize string  `json:"pageSize,omitempty"`
	PageW    float64 `json:"pageW,omitempty"`
	PageH    float64 `json:"pageH,omitempty"`
	// Comments round-trips document.Comments (task #80) -- omitted
	// entirely for a document with none, so older saves load
	// unchanged. Each comment's own anchor range round-trips
	// implicitly, via the CommentID already carried on the relevant
	// Runs entries above -- no separate lo/hi needs saving here.
	Comments []Comment `json:"comments,omitempty"`
	// Footnotes round-trips document.Footnotes (task #84/footnote.go)
	// -- omitted entirely for a document with none, so older saves load
	// unchanged. Each footnote's own reference-mark position round-trips
	// implicitly too, the same way -- via the FootnoteID already carried
	// on the relevant Runs entries above.
	Footnotes []Footnote `json:"footnotes,omitempty"`
	// Anchors round-trips document.Anchors (anchor.go) -- omitted
	// entirely for a document with none, so older saves load unchanged.
	// Each anchor's own range round-trips implicitly, via the AnchorID
	// already carried on the relevant Runs entries above -- the same
	// "no separate lo/hi needs saving here" shape Comments/Footnotes
	// already have.
	Anchors []Anchor `json:"anchors,omitempty"`
	// BackgroundMode/BackgroundImages round-trip document.BackgroundMode/
	// BackgroundImages (task #82) -- omitted entirely for a document
	// that's never opened the background image panel, so older saves
	// load unchanged.
	BackgroundMode   string   `json:"backgroundMode,omitempty"`
	BackgroundImages []string `json:"backgroundImages,omitempty"`
	// Tags round-trips document.Tags (task #83) -- omitted entirely
	// for a document with none, so older saves load unchanged. A
	// block's own Tag round-trips as part of Blocks above, already a
	// direct pass-through (BlockMeta has no separate serialized form
	// the way per-character Runs do) -- no extra wiring needed there.
	Tags []string `json:"tags,omitempty"`
	// Deleted/DeletedAt round-trip document.Deleted/DeletedAt (the
	// soft-delete/trash system) -- both omitted for a document that's
	// never been trashed, so older saves load unchanged.
	Deleted   bool   `json:"deleted,omitempty"`
	DeletedAt string `json:"deletedAt,omitempty"`
	// PageNumberPosition/PageNumberFormat/HeaderText/FooterText
	// round-trip task #84's own page elements -- each omitted for a
	// document that's never touched that particular field, so older
	// saves load unchanged.
	PageNumberPosition string `json:"pageNumberPosition,omitempty"`
	PageNumberFormat   string `json:"pageNumberFormat,omitempty"`
	HeaderText         string `json:"headerText,omitempty"`
	FooterText         string `json:"footerText,omitempty"`
	// MarginLeft/MarginTop/MarginRight/MarginBottom round-trip task
	// #85's own margin overrides -- each omitted for a document that
	// never touched that particular one, so older saves load
	// unchanged.
	MarginLeft   float64 `json:"marginLeft,omitempty"`
	MarginTop    float64 `json:"marginTop,omitempty"`
	MarginRight  float64 `json:"marginRight,omitempty"`
	MarginBottom float64 `json:"marginBottom,omitempty"`
	// Signatures round-trips document.Signatures (task #98) -- omitted
	// entirely for a document that's never been signed, so older saves
	// load unchanged.
	Signatures []Signature `json:"signatures,omitempty"`
	// IndexMarks round-trips document.IndexMarks (task #87) -- omitted
	// entirely for a document with no marked index entries, so older
	// saves load unchanged.
	IndexMarks []IndexMark `json:"indexMarks,omitempty"`
}

// Runs merges d's per-character format into the fewest Runs that
// reproduce it exactly.
func (d *Document) Runs() []Run {
	var out []Run
	n := d.Len()
	for i := 0; i < n; i++ {
		c := d.buf.At(i)
		if m := len(out); m > 0 &&
			out[m-1].Bold == c.Fmt.Bold && out[m-1].Italic == c.Fmt.Italic &&
			out[m-1].Underline == c.Fmt.Underline && out[m-1].Strikethrough == c.Fmt.Strikethrough &&
			out[m-1].Superscript == c.Fmt.Superscript && out[m-1].Subscript == c.Fmt.Subscript &&
			out[m-1].StyleName == c.Fmt.StyleName &&
			out[m-1].FontSize == c.Fmt.FontSize && out[m-1].FontFamily == c.Fmt.FontFamily &&
			out[m-1].Color == c.Fmt.Color && out[m-1].Highlight == c.Fmt.Highlight &&
			out[m-1].Href == c.Fmt.Href && out[m-1].CommentID == c.Fmt.CommentID &&
			out[m-1].FootnoteID == c.Fmt.FootnoteID && out[m-1].AnchorID == c.Fmt.AnchorID {
			out[m-1].Text += string(c.Rune)
			continue
		}
		out = append(out, Run{
			Text: string(c.Rune), Bold: c.Fmt.Bold, Italic: c.Fmt.Italic,
			Underline: c.Fmt.Underline, Strikethrough: c.Fmt.Strikethrough, Superscript: c.Fmt.Superscript,
			Subscript: c.Fmt.Subscript,
			StyleName: c.Fmt.StyleName,
			FontSize:  c.Fmt.FontSize, FontFamily: c.Fmt.FontFamily,
			Color: c.Fmt.Color, Highlight: c.Fmt.Highlight, Href: c.Fmt.Href,
			CommentID:  c.Fmt.CommentID,
			FootnoteID: c.Fmt.FootnoteID,
			AnchorID:   c.Fmt.AnchorID,
		})
	}
	return out
}

// MarshalDocument serializes d to JSON via its run-length encoding
// plus its block kinds. Cursors (beyond the primary, which the caller
// resets on load anyway -- see loadDocument) aren't persisted; a
// reload always starts back at a single cursor.
func MarshalDocument(d *Document) (string, error) {
	b, err := json.Marshal(serializedDocument{
		Runs: d.Runs(), Blocks: d.Blocks,
		ColumnFrames:  serializeColumnFrames(d.ColumnFrames),
		PageFrames:    serializePageFrames(d.PageFrames),
		Styles:        d.Styles,
		BulletSymbols: d.BulletSymbols,
		Pageless:      d.Pageless,
		PageSize:      d.PageSize, PageW: d.PageW, PageH: d.PageH,
		Comments:           d.Comments,
		Footnotes:          d.Footnotes,
		Anchors:            d.Anchors,
		BackgroundMode:     d.BackgroundMode,
		BackgroundImages:   d.BackgroundImages,
		Tags:               d.Tags,
		Deleted:            d.Deleted,
		DeletedAt:          d.DeletedAt,
		PageNumberPosition: d.PageNumberPosition,
		PageNumberFormat:   d.PageNumberFormat,
		HeaderText:         d.HeaderText,
		FooterText:         d.FooterText,
		MarginLeft:         d.MarginLeft,
		MarginTop:          d.MarginTop,
		MarginRight:        d.MarginRight,
		MarginBottom:       d.MarginBottom,
		Signatures:         d.Signatures,
		IndexMarks:         d.IndexMarks,
	})
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// UnmarshalDocument rebuilds a document from marshalDocument's output,
// using replica as the restored document's block-ID/sync identity
// (see newDocumentWithReplica) -- pass a fresh one each reload
// (main.gox does), since reusing a previous session's replica ID
// isn't required for correctness and generating a new one is simpler
// than persisting and restoring the old one.
func UnmarshalDocument(data, replica string) (*Document, error) {
	var sd serializedDocument
	if err := json.Unmarshal([]byte(data), &sd); err != nil {
		return nil, err
	}
	d := NewDocumentWithReplica(replica)
	var items []Char
	for _, r := range sd.Runs {
		for _, ch := range r.Text {
			items = append(items, Char{Rune: ch, Fmt: CharFormat{
				Bold: r.Bold, Italic: r.Italic, Underline: r.Underline, Strikethrough: r.Strikethrough, Superscript: r.Superscript, Subscript: r.Subscript,
				StyleName: r.StyleName, FontSize: r.FontSize, FontFamily: r.FontFamily,
				Color: r.Color, Highlight: r.Highlight, Href: r.Href, CommentID: r.CommentID,
				FootnoteID: r.FootnoteID,
				AnchorID:   r.AnchorID,
			}})
		}
	}
	d.buf.InsertAt(0, items...)
	d.Styles = sd.Styles
	d.BulletSymbols = sd.BulletSymbols
	d.Pageless = sd.Pageless
	d.PageSize, d.PageW, d.PageH = sd.PageSize, sd.PageW, sd.PageH
	d.Comments = sd.Comments
	d.Footnotes = sd.Footnotes
	d.Anchors = sd.Anchors
	d.BackgroundMode = sd.BackgroundMode
	d.BackgroundImages = sd.BackgroundImages
	d.Tags = sd.Tags
	d.Deleted = sd.Deleted
	d.DeletedAt = sd.DeletedAt
	d.PageNumberPosition = sd.PageNumberPosition
	d.PageNumberFormat = sd.PageNumberFormat
	d.HeaderText = sd.HeaderText
	d.FooterText = sd.FooterText
	d.MarginLeft = sd.MarginLeft
	d.MarginTop = sd.MarginTop
	d.MarginRight = sd.MarginRight
	d.MarginBottom = sd.MarginBottom
	d.Signatures = sd.Signatures
	d.IndexMarks = sd.IndexMarks
	if len(sd.Blocks) > 0 {
		d.Blocks = sd.Blocks
	}
	d.ColumnFrames = deserializeColumnFrames(sd.ColumnFrames)
	d.PageFrames = deserializePageFrames(sd.PageFrames)
	// A save from before BlockMeta gained an ID field decodes those
	// entries with the zero value (""); assign each a real one now
	// rather than let an empty ID reach sync.go, which uses ID as a
	// gojiberry/crdt.Block's identity.
	for i := range d.Blocks {
		if d.Blocks[i].ID == "" {
			d.Blocks[i].ID = d.nextBlockID()
		}
	}
	// Guard against a corrupt/truncated save rather than panic on a
	// length mismatch later -- pad or trim Blocks back to invariant.
	want := len(d.LogicalLines())
	for len(d.Blocks) < want {
		d.Blocks = append(d.Blocks, BlockMeta{ID: d.nextBlockID(), Kind: BlockParagraph})
	}
	if len(d.Blocks) > want {
		d.Blocks = d.Blocks[:want]
	}
	return d, nil
}

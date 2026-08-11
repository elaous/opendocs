// blockimages.go holds blocks.go's own BlockImage operations (insert/
// float/wrap/caption/replace/rotate/crop/delete) -- split out of
// blocks.go alongside blockshortcuts.go/blockcolumns.go/blockformat.go/
// blocktables.go.
package model

// InsertImage inserts an image block at the primary cursor: a new
// logical line of Kind BlockImage whose BlockMeta carries src (a data:
// URL) and the image's natural pixel dimensions (see BlockMeta's
// ImageSrc doc comment). The image always gets a line of its own --
// an empty paragraph under the cursor is converted in place (the
// Notion-style "insert into the empty block you're in"), otherwise
// the current line is split around a fresh image line. Either way a
// following line exists afterward and the cursor lands on it, so
// typing continues below the image. Splitting a line's tail into a
// fresh paragraph (rather than carrying the original block's own kind
// forward) matches what splitting a block around a non-text insertion
// does in those same editors. Collapses multi-cursor state first,
// same reasoning as every other single-line structural operation
// here.
func (d *Document) InsertImage(src string, w, h float64) {
	if src == "" || w <= 0 || h <= 0 {
		return
	}
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	if lines[li].Start == lines[li].End && d.Blocks[li].Kind == BlockParagraph {
		d.Blocks[li].Kind = BlockImage
		d.Blocks[li].ImageSrc, d.Blocks[li].ImageW, d.Blocks[li].ImageH = src, w, h
		d.Insert("\n") // a fresh paragraph after the image, where the cursor lands
		return
	}
	d.Insert("\n\n")
	mid := LineContaining(d.LogicalLines(), d.Cursor) - 1 // the empty line between the two breaks
	d.Blocks[mid].Kind = BlockImage
	d.Blocks[mid].ImageSrc, d.Blocks[mid].ImageW, d.Blocks[mid].ImageH = src, w, h
}

// SetImageFloat sets the float placement of the image block the
// primary cursor is on -- the toolbar Float picker's effect. A no-op
// when the cursor's line isn't a BlockImage: float is a property of an
// image, not of text. Collapses multi-cursor state first, same
// reasoning as every other single-line structural operation here.
func (d *Document) SetImageFloat(f ImageFloat) {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageFloat = f
}

// SetImageWrapContour sets whether the image block under the primary
// cursor wraps text around its alpha-channel contour rather than its
// rectangular bounds -- the toolbar Wrap picker's effect, a no-op on
// non-image lines like SetImageFloat.
func (d *Document) SetImageWrapContour(contour bool) {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].WrapContour = contour
}

// SetImageCaption sets the caption/legend text of the image block
// under the primary cursor (task #158) -- the canvas context menu's
// "Edit Caption…" action, a no-op on non-image lines like
// SetImageFloat/SetImageWrapContour. caption is stored verbatim,
// including "" (the same effect ClearImageCaption below has, kept as
// its own named method purely for a clearer call site in the "Clear
// Caption" menu item).
func (d *Document) SetImageCaption(caption string) {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageCaption = caption
}

// ClearImageCaption removes the caption/legend text of the image
// block under the primary cursor -- see SetImageCaption's own doc
// comment.
func (d *Document) ClearImageCaption() {
	d.SetImageCaption("")
}

// ReplaceImageSrc swaps the image block under the primary cursor's
// own ImageSrc/ImageW/ImageH for src/w/h, leaving every other image
// property (ImageFloat, WrapContour, the four ImageClip insets,
// ImageRotation) and the block's own position in the document
// untouched -- the "Replace Image..." context-menu action's own
// effect (task #119): since a browser sandbox can't hand a file to an
// arbitrary external editor and get the result back automatically,
// "editing with an external editor" is this round trip instead --
// download the image (editor/images.go's downloadCurrentImage), edit
// it in whatever app the user likes, then bring the edited file back
// into this exact same block via this method, rather than inserting a
// brand new one the way InsertImage does. A no-op on non-image lines,
// or an invalid src/w/h, like InsertImage's own validation.
func (d *Document) ReplaceImageSrc(src string, w, h float64) {
	d.CollapseCursors()
	if src == "" || w <= 0 || h <= 0 {
		return
	}
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageSrc, d.Blocks[li].ImageW, d.Blocks[li].ImageH = src, w, h
}

// imageRotationSteps is the fixed cycle StepImageRotation walks --
// 90-degree increments only (see BlockMeta.ImageRotation's own doc
// comment for why).
const imageRotationStep = 90

// StepImageRotation rotates the image block under the primary cursor
// by one more 90-degree clockwise step (wrapping 270 -> 0) -- the
// canvas context menu's own Rotate action, a no-op on non-image lines
// like SetImageFloat/SetImageWrapContour.
func (d *Document) StepImageRotation() {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	d.Blocks[li].ImageRotation = (d.Blocks[li].ImageRotation + imageRotationStep) % 360
}

// ImageClipStep is how far a single Crop +/- context-menu click moves
// one crop edge (canvascontextmenu.go) -- a coarse 5% step, matching
// the toolbar's other click-to-step pickers (indent, line spacing)
// rather than needing a dedicated numeric input for v1.
const ImageClipStep = 0.05

// SetImageClip directly sets all four crop insets (each clamped to
// [0, 1], and top+bottom / left+right each clamped to sum to at most
// 1 so opposite edges can't crop the image away to nothing) of the
// image block under the primary cursor -- a no-op on non-image lines
// like SetImageFloat/SetImageWrapContour. The canvas context menu's
// Crop Top/Right/Bottom/Left +/- actions (canvascontextmenu.go) each
// read the block's current insets and call this with one edge
// adjusted by +/-ImageClipStep, rather than exposing this directly.
func (d *Document) SetImageClip(top, right, bottom, left float64) {
	d.CollapseCursors()
	li := LineContaining(d.LogicalLines(), d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	top, bottom = clampOpposingInsets(top, bottom)
	left, right = clampOpposingInsets(left, right)
	d.Blocks[li].ImageClipTop = top
	d.Blocks[li].ImageClipRight = right
	d.Blocks[li].ImageClipBottom = bottom
	d.Blocks[li].ImageClipLeft = left
}

// clampOpposingInsets clamps a and b (a pair of opposing crop edges,
// e.g. top/bottom) each to [0, 1] individually, then -- if their sum
// still exceeds 1, which would crop the image away to zero or negative
// size -- scales both down proportionally so they sum to exactly 1.
func clampOpposingInsets(a, b float64) (float64, float64) {
	if a < 0 {
		a = 0
	}
	if b < 0 {
		b = 0
	}
	if a > 1 {
		a = 1
	}
	if b > 1 {
		b = 1
	}
	if sum := a + b; sum > 1 {
		a, b = a/sum, b/sum
	}
	return a, b
}

// DeleteImageBlock removes the image block the primary cursor is on
// entirely -- the canvas context menu's own Delete Image action, and a
// no-op on non-image lines like SetImageFloat/SetImageWrapContour.
// This can't go through deleteRange: that helper always keeps the
// block containing its lo argument and drops the block(s) after it
// (the same shape backspace/delete's line-merging wants), so it can
// never target the block a deletion *starts* on -- exactly the one
// "Delete Image" needs gone, with its neighbor left untouched. This
// splices d.Blocks directly instead.
// An image block's own line is always empty (Start == End -- see
// InsertImage's own invariant), so there's no content of its own to
// delete: the block disappears only once the buffer's own deletion
// also consumes one adjacent '\n', merging the image's empty line into
// whichever neighbor survives. InsertImage always leaves a fresh
// paragraph *after* the image, so the trailing '\n' is consumed
// whenever one exists; the leading '\n' is the fallback for an image
// block that ended up last (e.g. a later edit removed what followed
// it). An image that's the document's *only* block has no adjacent
// '\n' in either direction -- resetBlockIfEmptyDoc's own "collapse to
// a plain empty paragraph" shape is used directly instead, since the
// block can't disappear without leaving zero blocks, an invariant
// nothing else in this file allows.
func (d *Document) DeleteImageBlock() {
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockImage {
		return
	}
	if len(lines) == 1 {
		d.Blocks[li].Kind = BlockParagraph
		d.Blocks[li].ImageSrc, d.Blocks[li].ImageW, d.Blocks[li].ImageH = "", 0, 0
		return
	}
	line := lines[li]
	var lo, hi int
	if li+1 < len(lines) {
		lo, hi = line.Start, line.End+1
	} else {
		lo, hi = line.Start-1, line.End
	}
	d.buf.DeleteAt(lo, hi-lo)
	d.Blocks = append(d.Blocks[:li], d.Blocks[li+1:]...)
	d.Cursor, d.Anchor = lo, lo
}

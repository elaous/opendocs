// hover.go is native's own real pointer-move (hover, no button held)
// tracking (task #107, Phase 50) -- the one real gap Phase 39's own
// Comments UI, Phase 100/101's own link preview, and task #160's own
// spellcheck/grammar inline tooltip all disclosed identically: every
// one of those hover affordances needs real position tracking while
// the pointer moves with no button pressed, which interact.go's own
// gesture.Drag-driven loop never delivers (Drag only ever reports
// Press-to-Release sequences; a real hover, by definition, has no
// button down at all). This phase closes that gap for Comments
// specifically (task #139's own hover tooltip) -- the identical
// mechanism (a real pointer.Move filter registered on canvas,
// alongside the key filters HandleDocumentInput already registers)
// would let a future phase wire the link-preview/spellcheck-tooltip
// hovers the same way, but only Comments' own is attempted here.
//
// commentPreviewState/updateCommentHover live here rather than in
// interact.go itself to keep that file's own already-large pointer/
// keyboard dispatch focused -- the same "one file per real concern"
// split canvas.go (drawing) vs. interact.go (input) vs. design.go
// (Design-mode geometry) already establishes in this package.
package native

import (
	"github.com/elaous/OnDesign/editor/model"
)

// commentPreviewState is the real hover tooltip's own current session
// -- native's counterpart to editor/comment.go's own #comment-preview
// DOM element (position/text/hidden-class all toggled imperatively
// there); here it's plain data read back by render_document.go's own
// drawCommentPreview every frame, the same "no live DOM, redraw fresh
// each frame" posture every other real overlay in this package
// already takes. X/Y are in the document's own real absolute
// coordinate space (already offset by scrollY the same way every
// other position in this file's own caller already is), not raw
// pointer/local-viewport coordinates -- drawCommentPreview subtracts
// scrollY back out at draw time, the identical convention
// drawPeerCursors' own Y math already establishes.
type commentPreviewState struct {
	Visible bool
	Text    string
	X, Y    float64
}

// pointerNearChar mirrors editor/main.gox.go's own (*editor).
// pointerNearChar exactly: idx's own row (found by scanning every
// CharLayout sharing its Line) must actually contain (lx, docY) within
// a real per-row vertical tolerance (d.RowHeightAt) and a fixed 20px
// horizontal pad -- the same real proximity gate that function's own
// doc comment explains was needed (task #222) so a hover/click-based
// tooltip only ever appears near the actual word/character it
// describes, not from anywhere on a mostly-empty canvas the way
// HitTest's own always-snaps-somewhere idx would otherwise imply.
func pointerNearChar(lay *model.Layout, d *model.Document, idx int, lx, docY float64) bool {
	if idx < 0 || idx >= len(lay.Chars) {
		return false
	}
	cl := lay.Chars[idx]
	if model.Abs(docY-cl.Y) > d.RowHeightAt(idx) {
		return false
	}
	rowMinX, rowMaxX := cl.X, cl.X
	for _, other := range lay.Chars {
		if other.Line != cl.Line {
			continue
		}
		if other.X < rowMinX {
			rowMinX = other.X
		}
		if other.X > rowMaxX {
			rowMaxX = other.X
		}
	}
	const pad = 20.0
	return lx >= rowMinX-pad && lx <= rowMaxX+pad
}

// updateCommentHover mirrors OnMouseMove's own real Comments-tooltip
// half exactly (editor/main.gox.go's own `!ed.dragging` branch, the
// `ed.doc.CommentAt(idx)`/`pointerNearChar(..., idx-1, ...)`/
// `commentTextByID` sequence): hit-tests (lx, docY) the same way an
// ordinary click already does, and shows the real hovered comment's
// own text if the pointer is both over commented text and genuinely
// close to it -- hides the preview otherwise (no comment there, or a
// stale CommentIndex lookup, the same "shouldn't happen from a live
// CommentAt result, guarded anyway" posture commentTextByID's own doc
// comment already accepts). Link preview and the spellcheck/grammar
// inline tooltip are deliberately not ported here -- see this file's
// own package doc comment for why only Comments' own hover is in
// scope this phase.
func updateCommentHover(canvas *GioCanvas, d *model.Document, lay *model.Layout, lx, docY float64) {
	page := d.PageAt(docY)
	idx := model.HitTest(lay, page, lx, docY)
	if id, ok := d.CommentAt(idx); ok && pointerNearChar(lay, d, idx-1, lx, docY) {
		if i := d.CommentIndex(id); i >= 0 {
			canvas.input.commentPreview = commentPreviewState{Visible: true, Text: d.Comments[i].Text, X: lx, Y: docY}
			return
		}
	}
	canvas.input.commentPreview.Visible = false
}

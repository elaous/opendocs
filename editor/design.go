//go:build js && wasm

// design.go implements Design mode's own interactions on top of
// frames.go's pure Frame/frameInstance model: the frame-boundary/
// corner-handle overlay, hit-testing a click/drag against it, and the
// Explode tool that re-partitions a column into several stacked
// frames. The actual drag-in-progress mouse handling (OnMouseDown/
// OnMouseMove/OnMouseUp) stays in main.gox's wire(), since it's one
// case within canvas input dispatch shared with ordinary cursor
// placement/selection -- not a thing Design mode owns on its own.
package editor

import (
	"strconv"

	"github.com/elaous/OnDesign/editor/model"
)

// dragFrameState is one Design-mode drag in progress: which frame
// (Page/Column/FrameIdx, into the frame chain visibleFrameInstances
// would return) is being edited, which part of it the drag started on
// (Handle), where the pointer started (StartX/StartY, document-
// absolute coordinates), a snapshot of the *whole chain's* frames at
// drag-start (OrigFrames, so every mouse-move computes its new
// position/size from that fixed baseline plus the total delta so far,
// rather than compounding per-event drift), and whether Ctrl was held
// at drag-start (ScopeToPage) -- ScopeToPage doesn't change mid-drag
// even if the key is released, matching the ordinary expectation that
// a modifier decided at the start of a drag stays decided for it.
type dragFrameState struct {
	Page, Column, FrameIdx int
	Handle                 model.FrameHandle
	StartX, StartY         float64
	OrigFrames             []model.Frame
	ScopeToPage            bool
}

// wireDesignMode wires the toolbar's Design-mode toggle and its
// Explode tool. Pageless/View-mode's own toggles also leave Design
// mode as a side effect when their own geometry stops applying (see
// their own doc comments in wire()), but that's those toggles' own
// concern, not this one's.
func (ed *editor) wireDesignMode() {
	ed.on("toolbar-design", "click", func() {
		if ed.doc.Pageless {
			return // frames are page geometry -- nothing to design against in the continuous view
		}
		ed.designMode = !ed.designMode
		if !ed.designMode {
			ed.explodeMode = false
			ed.dragFrame = nil
			ed.canvasElem.Style().Set("cursor", "text")
		}
		ed.redrawPreservingScroll()
	})
	ed.on("toolbar-explode", "click", func() {
		if !ed.designMode {
			return // the Explode tool only makes sense once frames are visible
		}
		ed.explodeMode = !ed.explodeMode
	})
}

// visibleFrameInstances returns one frameInstance per (page, column)
// pair actually visible at the current scroll position -- the set
// drawDesignOverlay paints handles for and designHitTest hit-tests
// against.
func (ed *editor) visibleFrameInstances(lay *model.Layout, viewportH float64) []model.FrameInstance {
	firstPage, lastPage := ed.doc.PagesSpanning(ed.scrollY, viewportH)
	lineCols := model.ColumnCountsByLine(ed.doc.Blocks)
	lineGaps := model.ColumnGapsByLine(ed.doc.Blocks)
	lineWidths := model.ColumnWidthsByLine(ed.doc.Blocks)
	lines := ed.doc.LogicalLines()

	seen := map[model.FrameKey]bool{}
	var out []model.FrameInstance
	for li, l := range lines {
		cl := lay.Chars[l.Start]
		if cl.Page < firstPage || cl.Page > lastPage {
			continue
		}
		key := model.FrameKey{Page: cl.Page, Column: cl.Column}
		if seen[key] {
			continue
		}
		seen[key] = true
		cols := 1
		if li < len(lineCols) {
			cols = lineCols[li]
		}
		gap := model.DefaultColumnGap
		if li < len(lineGaps) {
			gap = lineGaps[li]
		}
		var widths []float64
		if li < len(lineWidths) {
			widths = lineWidths[li]
		}
		out = append(out, model.FrameInstance{
			Page: cl.Page, Column: cl.Column, Cols: cols,
			Frames: ed.doc.EffectiveFrames(cl.Page, cl.Column, cols, gap, widths),
		})
	}
	return out
}

// designHandleSize is the side length (in canvas pixels) of a corner
// handle's hit zone/drawn square, and designEdgeZone how close (in
// canvas pixels) the pointer must be to a frame's own edge to count as
// hovering that edge rather than its body -- see designHitTest.
const (
	designHandleSize = 8.0
	designEdgeZone   = 6.0
)

// drawDesignOverlay paints a border and four corner-handle squares for
// every frame instance visible at the current scroll position, when
// Design mode is on -- the "frame boundaries and vertices become
// visible" affordance a layout designer drags to move/resize/reshape a
// column (see designHitTest/wire's mouse handlers for the actual
// interactions this makes possible). Drawn after all of a page's own
// text, so borders/handles stay visible on top of content rather than
// being painted over by it.
func (ed *editor) drawDesignOverlay(lay *model.Layout, viewportH float64) {
	if !ed.designMode {
		return
	}
	for _, fi := range ed.visibleFrameInstances(lay, viewportH) {
		for _, f := range fi.Frames {
			y := f.Y - ed.scrollY
			ed.ctx.SetStrokeStyle("rgb(37, 99, 235)")
			ed.ctx.SetLineWidth(1)
			ed.ctx.StrokeRect(f.X, y, f.W, f.H)

			ed.ctx.SetFillStyle("rgb(37, 99, 235)")
			half := designHandleSize / 2
			for _, corner := range [][2]float64{
				{f.X, y}, {f.X + f.W, y}, {f.X, y + f.H}, {f.X + f.W, y + f.H},
			} {
				ed.ctx.FillRect(corner[0]-half, corner[1]-half, designHandleSize, designHandleSize)
			}
		}
	}
}

// designHitTest finds which frame instance (docX, docY) -- absolute
// document coordinates, i.e. already offset by ed.scrollY the same way
// charLayout's own Y is -- falls within, and which part of it: within
// designEdgeZone of an edge counts as that edge (or, within
// designEdgeZone of where two edges meet, that corner) rather than the
// body, so a drag started near a frame's own border resizes/reshapes
// it instead of moving the whole thing. Reports ok=false when the
// point isn't within (or within designEdgeZone of) any visible frame
// at all.
func (ed *editor) designHitTest(lay *model.Layout, viewportH, docX, docY float64) (fi model.FrameInstance, frameIdx int, handle model.FrameHandle, ok bool) {
	for _, cand := range ed.visibleFrameInstances(lay, viewportH) {
		for idx, f := range cand.Frames {
			if docX < f.X-designEdgeZone || docX > f.X+f.W+designEdgeZone ||
				docY < f.Y-designEdgeZone || docY > f.Y+f.H+designEdgeZone {
				continue
			}
			nearLeft := model.Abs(docX-f.X) <= designEdgeZone
			nearRight := model.Abs(docX-(f.X+f.W)) <= designEdgeZone
			nearTop := model.Abs(docY-f.Y) <= designEdgeZone
			nearBottom := model.Abs(docY-(f.Y+f.H)) <= designEdgeZone

			switch {
			case nearLeft && nearTop:
				handle = model.FrameHandleCornerTL
			case nearRight && nearTop:
				handle = model.FrameHandleCornerTR
			case nearLeft && nearBottom:
				handle = model.FrameHandleCornerBL
			case nearRight && nearBottom:
				handle = model.FrameHandleCornerBR
			case nearTop:
				handle = model.FrameHandleEdgeTop
			case nearBottom:
				handle = model.FrameHandleEdgeBottom
			case nearLeft:
				handle = model.FrameHandleEdgeLeft
			case nearRight:
				handle = model.FrameHandleEdgeRight
			default:
				if docX < f.X || docX > f.X+f.W || docY < f.Y || docY > f.Y+f.H {
					continue // within designEdgeZone of the rect but not actually inside it, and not near any edge either
				}
				handle = model.FrameHandleBody
			}
			return cand, idx, handle, true
		}
	}
	return model.FrameInstance{}, 0, model.FrameHandleBody, false
}

// cursorForHandle is the CSS cursor style designHitTest's handle
// implies -- move for the body, the matching resize cursor for an edge
// or corner.
func cursorForHandle(h model.FrameHandle) string {
	switch h {
	case model.FrameHandleBody:
		return "move"
	case model.FrameHandleEdgeTop, model.FrameHandleEdgeBottom:
		return "ns-resize"
	case model.FrameHandleEdgeLeft, model.FrameHandleEdgeRight:
		return "ew-resize"
	case model.FrameHandleCornerTL, model.FrameHandleCornerBR:
		return "nwse-resize"
	default: // frameHandleCornerTR, frameHandleCornerBL
		return "nesw-resize"
	}
}

// explodeMaxBoxes caps the Explode tool's box count -- a runaway
// answer would produce frames too short to hold even one row, and
// there's no reason to trust an arbitrary typed number without limit.
const explodeMaxBoxes = 8

// explodeColumn re-partitions fi's current total vertical extent (from
// its first frame's own top to its last frame's own bottom, and its
// first frame's own X/width) into n equal, stacked frames -- the
// Explode tool's effect once the user answers its "how many boxes?"
// prompt, replacing whatever chain existed before rather than adding
// to it. scopeToPage (Ctrl held at click-time) chooses whether the new
// chain becomes the column's template (every page) or just this one
// page's override, the same choice move/resize/reshape make.
func (ed *editor) explodeColumn(fi model.FrameInstance, scopeToPage bool) {
	ed.promptText("Split into how many boxes?", "2", func(answer string, ok bool) {
		if !ok || answer == "" {
			return // cancelled
		}
		n, err := strconv.Atoi(answer)
		if err != nil || n < 1 {
			return // not a usable count -- silently no-op rather than a
			// confusing error dialog for a prototype-stage tool
		}
		if n > explodeMaxBoxes {
			n = explodeMaxBoxes
		}

		top, bottom := fi.Frames[0].Y, fi.Frames[0].Y+fi.Frames[0].H
		x, w := fi.Frames[0].X, fi.Frames[0].W
		for _, f := range fi.Frames[1:] {
			if f.Y < top {
				top = f.Y
			}
			if f.Y+f.H > bottom {
				bottom = f.Y + f.H
			}
		}

		h := (bottom - top) / float64(n)
		chain := make([]model.Frame, n)
		for i := 0; i < n; i++ {
			chain[i] = model.Frame{X: x, Y: top + float64(i)*h, W: w, H: h}
		}
		ed.doc.SetFramesForColumn(fi.Page, fi.Column, chain, scopeToPage)
	})
}

// frameAtCursor returns the specific Frame -- within effectiveFrames'
// chain for the cursor's own column -- that the cursor's own row
// actually falls within. #doc-state's frame* fields report this, so
// an e2e test can verify a Design-mode drag/resize/explode actually
// changed the geometry the cursor's column uses (not just that *some*
// frame changed somewhere), the same way cursorPage/cursorCol already
// let a test verify hitTest's column resolution without a document-
// wide field to read instead.
func (ed *editor) frameAtCursor() model.Frame {
	cl := ed.lastLayout.Chars[ed.doc.Cursor]
	li := ed.doc.LineOf(ed.doc.Cursor)
	cols := model.EffectiveColumnCount(ed.doc.Blocks, li)
	gap := model.EffectiveColumnGap(ed.doc.Blocks, li)
	widths := model.EffectiveColumnWidths(ed.doc.Blocks, li)
	frames := ed.doc.EffectiveFrames(cl.Page, cl.Column, cols, gap, widths)
	for _, f := range frames {
		if cl.Y >= f.Y && cl.Y <= f.Y+f.H {
			return f
		}
	}
	return frames[0]
}

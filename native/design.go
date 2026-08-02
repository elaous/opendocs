// design.go is native's own counterpart to editor/design.go's real
// Design-mode interactions -- hit-testing a click/drag against the
// frame overlay render_document.go's own drawDesignOverlay already
// paints (Phase 44), and the Explode tool. Phase 44 deliberately
// scoped itself to the read-only rendering half only ("a materially
// larger, separate undertaking" than that phase's own narrow slice,
// its own doc comment says); this file closes that gap.
//
// designHitTest/dragFrameState/explodeColumn below mirror
// editor/design.go's own identically-named pieces almost exactly --
// the same pure geometry math against the same portable
// model.FrameInstance/model.ApplyHandleDelta/model.SetFramesForColumn
// this whole thread's own "logic already exists and is portable, only
// a new caller" posture already established for spellcheck squiggles
// (Phase 42), presence cursors (Phase 43), and the overlay rendering
// itself (Phase 44). The one real difference: editor/design.go's own
// visibleFrameInstances prunes to the current scroll viewport (a pure
// performance optimization); native's own frameInstances
// (render_document.go, Phase 44) already disclaims that pruning, so
// designHitTest below needs no viewportH parameter either, unlike its
// web counterpart.
//
// The actual mouse-driven drag state machine (Press starts a drag,
// Drag updates it, Release commits it) lives in interact.go, alongside
// every other real pointer-handling branch HandleDocumentInput already
// has -- this file supplies the pure hit-test/geometry/explode math
// that branch calls into, not the event dispatch itself.
package native

import (
	"strconv"

	"gioui.org/io/key"
	"gioui.org/io/pointer"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/goxgio"
)

// designEdgeZone mirrors editor/design.go's own identically-named,
// identically-valued constant: how close (in canvas pixels) the
// pointer must be to a frame's own edge to count as hovering that edge
// (or, within this same distance of where two edges meet, that corner)
// rather than its body.
const designEdgeZone = 6.0

// dragFrameState mirrors editor/design.go's own identically-named
// type exactly -- see that type's own doc comment for why each field
// is shaped the way it is (a fixed OrigFrames snapshot at drag-start,
// not per-event compounding; ScopeToPage decided once at drag-start,
// not re-read mid-drag).
type dragFrameState struct {
	Page, Column, FrameIdx int
	Handle                 model.FrameHandle
	StartX, StartY         float64
	OrigFrames             []model.Frame
	ScopeToPage            bool
}

// designHitTest mirrors editor/design.go's own (*editor).designHitTest
// exactly, against native's own frameInstances (render_document.go)
// instead of ed.visibleFrameInstances -- see this file's own package
// doc comment for why no viewportH parameter is needed here.
func designHitTest(d *model.Document, lay *model.Layout, docX, docY float64) (fi model.FrameInstance, frameIdx int, handle model.FrameHandle, ok bool) {
	for _, cand := range frameInstances(d, lay) {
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

// explodeMaxBoxes mirrors editor/design.go's own identically-named,
// identically-valued constant.
const explodeMaxBoxes = 8

// explodeColumn mirrors editor/design.go's own (*editor).explodeColumn,
// minus the prompt itself: that method opens a real promptText asking
// "how many boxes?" and calls this same re-partitioning logic from its
// own callback; native's own caller (interact.go) already has the
// answered box count by the time it calls this, via native/prompt.go's
// own OpenPrompt/OpenExplodePrompt. n is clamped to
// [1, explodeMaxBoxes] the identical way; n < 1 is a silent no-op, the
// same "not a usable count" guard the web build's own caller applies
// before ever reaching this function (an unparseable prompt answer
// there never calls explodeColumn at all -- native's own caller
// applies the identical guard one level up, in OpenExplodePrompt).
func explodeColumn(d *model.Document, fi model.FrameInstance, n int, scopeToPage bool) {
	if n < 1 {
		return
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
	d.SetFramesForColumn(fi.Page, fi.Column, chain, scopeToPage)
}

// handleDesignModeGesture is HandleDocumentInput's own Design-mode
// branch (interact.go), factored out here to keep that file's own
// gesture loop readable -- mirrors editor/main.gox.go's own
// OnMouseDown/OnMouseMove/OnMouseUp designMode branches combined into
// one function per real pointer-event kind, since Gio's own
// gesture.Drag delivers Press/Drag/Release through the same Update
// loop interact.go's own ordinary cursor-placement branch already
// uses, rather than three separate callbacks the way html.MouseEvent
// handlers are registered.
//
// x/y arrive already in the document's own absolute coordinate space
// (interact.go's own caller already added scrollY back in, the same
// conversion every other branch of that loop already makes).
// onFrameEdit (typically doc.RecordUndoPoint) fires once a resize/move
// drag actually commits on Release -- mirrors editor/main.gox.go's own
// OnMouseUp calling ed.save() only when ed.dragFrame was non-nil, not
// on every mouse-up regardless. onExplode fires instead of starting an
// ordinary drag when canvas.ExplodeMode() is armed and the click lands
// on a real frame -- interact.go's own caller supplies a closure that
// opens native/prompt.go's own box-count prompt, mirroring
// editor/design.go's own explodeColumn call from inside its own
// promptText callback, just with the prompt's own opening moved to
// the caller instead of this pure-geometry file.
func handleDesignModeGesture(canvas *GioCanvas, d *model.Document, lay *model.Layout, kind pointer.Kind, x, y float64, mods key.Modifiers, onFrameEdit func(), onExplode func(fi model.FrameInstance, scopeToPage bool)) {
	switch kind {
	case pointer.Press:
		fi, frameIdx, handle, ok := designHitTest(d, lay, x, y)
		if !ok {
			return // clicked empty space -- nothing to move/resize/explode
		}
		scopeToPage := mods.Contain(key.ModCtrl) || mods.Contain(key.ModCommand)
		if canvas.ExplodeMode() {
			if onExplode != nil {
				onExplode(fi, scopeToPage)
			}
			canvas.SetExplodeMode(false)
			return
		}
		canvas.input.designDrag = &dragFrameState{
			Page: fi.Page, Column: fi.Column, FrameIdx: frameIdx,
			Handle: handle, StartX: x, StartY: y,
			OrigFrames:  append([]model.Frame(nil), fi.Frames...),
			ScopeToPage: scopeToPage,
		}
	case pointer.Drag:
		st := canvas.input.designDrag
		if st == nil {
			return // dragging started before Design mode turned on, or over empty space -- nothing to update
		}
		dx, dy := x-st.StartX, y-st.StartY
		chain := append([]model.Frame(nil), st.OrigFrames...)
		chain[st.FrameIdx] = model.ApplyHandleDelta(st.OrigFrames[st.FrameIdx], st.Handle, dx, dy)
		d.SetFramesForColumn(st.Page, st.Column, chain, st.ScopeToPage)
	case pointer.Release, pointer.Cancel:
		if canvas.input.designDrag != nil {
			canvas.input.designDrag = nil
			if onFrameEdit != nil {
				onFrameEdit()
			}
		}
	}
}

// OpenExplodePrompt is cmd/native/main.go's own real onExplode callback
// (passed to RenderDocumentWidget/HandleDocumentInput): opens
// native/prompt.go's own real modal asking "Split into how many
// boxes?" (default "2", mirroring editor/design.go's own explodeColumn
// call exactly), and on a real answer, parses it and calls
// explodeColumn against doc.Doc, then records a real undo point --
// mirrors editor/design.go's own explodeColumn/promptText pairing,
// just with the prompt opened here (this package has real access to
// *PromptState/*goxgio.Renderer) rather than inside explodeColumn
// itself (kept a pure geometry function with no UI dependency of its
// own, callable directly from a test with no renderer involved at
// all). An unparseable or empty answer is a silent no-op, the same
// "not a usable count" guard explodeColumn's own doc comment already
// describes one level down.
func OpenExplodePrompt(r *goxgio.Renderer, ps *PromptState, doc *DocState, fi model.FrameInstance, scopeToPage bool) {
	OpenPrompt(r, ps, "Split into how many boxes?", "2", func(answer string, ok bool) {
		if !ok || answer == "" {
			return
		}
		n, err := strconv.Atoi(answer)
		if err != nil || n < 1 {
			return
		}
		explodeColumn(doc.Doc, fi, n, scopeToPage)
		doc.RecordUndoPoint()
	})
}

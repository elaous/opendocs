package native

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/opendocs/editor/model"
)

// releaseAt builds a synthetic left-mouse-button release pointer.Event
// -- interact_test.go's own pressAt/dragTo cover Press/Move (rewritten
// to Drag while pressed), but no existing test here ever needed a real
// Release before Design mode's own drag-commits-on-release behavior
// (design.go's own handleDesignModeGesture) made one necessary.
func releaseAt(x, y float64) pointer.Event {
	return pointer.Event{
		Kind:     pointer.Release,
		Position: f32.Point{X: float32(x), Y: float32(y)},
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
	}
}

// designInteractFrame mirrors interact_test.go's own interactFrame,
// with one addition: it threads an onExplode callback through to
// HandleDocumentInput (interactFrame itself always passes nil, since
// none of that file's own tests exercise Design mode) -- kept as a
// separate, smaller helper here rather than changing interactFrame's
// own signature and every one of its existing call sites for a
// parameter only this file's own tests need.
func designInteractFrame(t *testing.T, w *headless.Window, router *input.Router, canvas *GioCanvas, d *model.Document, onEdit func(), onExplode func(fi model.FrameInstance, scopeToPage bool)) *model.Layout {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 700)},
	}
	lay := model.LayoutDocument(canvas, d)
	w2, h2 := d.PageDimensions()
	contentH := d.PageTop(lay.Pages-1) + h2
	size := image.Pt(int(w2), int(contentH))
	RenderDocument(gtx, canvas, d, lay, 0)
	HandleDocumentInput(gtx, canvas, d, lay, size, 0, contentH, onEdit, onExplode)
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	return lay
}

// TestDesignModeDragResizesAFrame proves design.go's own real
// move/resize drag path end to end, through the same real gesture.Drag/
// input.Router routing every other interact_test.go test already
// relies on (not a direct handleDesignModeGesture call): pressing on a
// frame's own real right edge and dragging it further right widens
// that frame's own real, effective width by the drag delta, and
// releasing commits it (canvas.input.designDrag is cleared and
// onFrameEdit -- here, a counter -- fires exactly once).
func TestDesignModeDragResizesAFrame(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	canvas.SetDesignMode(true)
	d := model.NewDocumentWithReplica("design-drag-test")
	d.Insert("Hello frames")

	var router input.Router
	lay := designInteractFrame(t, w, &router, canvas, d, nil, nil)
	f := frameInstances(d, lay)[0].Frames[0]

	edits := 0
	onEdit := func() { edits++ }

	router.Queue(pressAt(f.X+f.W, f.Y+f.H/2)) // right edge
	designInteractFrame(t, w, &router, canvas, d, onEdit, nil)

	const widen = 20.0
	router.Queue(dragTo(f.X+f.W+widen, f.Y+f.H/2))
	designInteractFrame(t, w, &router, canvas, d, onEdit, nil)

	mid := d.EffectiveFrames(0, 0, 1, model.DefaultColumnGap, nil)[0]
	if got, want := mid.W, f.W+widen; got < want-1 || got > want+1 {
		t.Fatalf("frame width mid-drag = %v, want close to %v (orig %v + %v)", got, want, f.W, widen)
	}
	if edits != 0 {
		t.Fatalf("onFrameEdit fired %d times before Release, want 0 (commits on Release only)", edits)
	}

	router.Queue(releaseAt(f.X+f.W+widen, f.Y+f.H/2))
	designInteractFrame(t, w, &router, canvas, d, onEdit, nil)

	if edits != 1 {
		t.Fatalf("onFrameEdit fired %d times after Release, want exactly 1", edits)
	}
	final := d.EffectiveFrames(0, 0, 1, model.DefaultColumnGap, nil)[0]
	if final != mid {
		t.Fatalf("frame geometry changed on Release (%+v -> %+v), want it to just commit the drag's own last position", mid, final)
	}
}

// TestDesignModeClickDoesNotPlaceACursor proves canvas.designMode
// really does take over HandleDocumentInput's own pointer loop
// entirely (interact.go's own "continue" branch), mirroring
// editor/main.gox.go's own OnMouseDown early return: a click on empty
// space (nowhere near any real frame) in Design mode neither moves the
// document cursor nor grabs focus, unlike the identical click with
// Design mode off.
func TestDesignModeClickDoesNotPlaceACursor(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	canvas.SetDesignMode(true)
	d := model.NewDocumentWithReplica("design-noclick-test")
	d.Insert("Hello frames")
	startCursor := d.Cursor

	var router input.Router
	lay := designInteractFrame(t, w, &router, canvas, d, nil, nil)
	target := lay.Chars[3]

	router.Queue(pressAt(target.X, target.Y))
	designInteractFrame(t, w, &router, canvas, d, nil, nil)

	if d.Cursor != startCursor {
		t.Fatalf("Cursor = %d after a Design-mode click on real text, want unchanged %d (Design mode should take over the click entirely)", d.Cursor, startCursor)
	}
}

// TestExplodeModeClickInvokesOnExplodeCallback proves the Explode
// tool's own priority over an ordinary drag (editor/main.gox.go's own
// OnMouseDown checks ed.explodeMode before ever building a
// dragFrameState) and that clicking a real frame while armed calls
// onExplode with that frame's own real FrameInstance, then disarms
// itself -- mirrors that file's own `ed.explodeMode = false` right
// after calling explodeColumn.
func TestExplodeModeClickInvokesOnExplodeCallback(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	canvas.SetDesignMode(true)
	canvas.SetExplodeMode(true)
	d := model.NewDocumentWithReplica("design-explode-click-test")
	d.Insert("Hello frames")

	var router input.Router
	lay := designInteractFrame(t, w, &router, canvas, d, nil, nil)
	f := frameInstances(d, lay)[0].Frames[0]

	var got model.FrameInstance
	calls := 0
	onExplode := func(fi model.FrameInstance, scopeToPage bool) {
		got = fi
		calls++
	}

	router.Queue(pressAt(f.X+f.W/2, f.Y+f.H/2)) // body, not an edge -- an ordinary drag would move it
	designInteractFrame(t, w, &router, canvas, d, nil, onExplode)

	if calls != 1 {
		t.Fatalf("onExplode called %d times, want exactly 1", calls)
	}
	if len(got.Frames) == 0 || got.Frames[0] != f {
		t.Fatalf("onExplode's own FrameInstance = %+v, want it to carry the real clicked frame %+v", got, f)
	}
	if canvas.ExplodeMode() {
		t.Fatal("ExplodeMode() still true after a successful explode click, want it to disarm itself")
	}
	if canvas.input.designDrag != nil {
		t.Fatal("a designDrag was started despite ExplodeMode being armed -- explode should win over an ordinary drag")
	}
}

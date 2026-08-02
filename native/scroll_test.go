package native

import (
	"bytes"
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
)

// TestClampScrollKeepsWithinBounds proves clampScroll's own four cases
// directly, no GPU needed -- pure arithmetic against plain floats,
// mirroring editor's own (*editor).clampScroll exactly.
func TestClampScrollKeepsWithinBounds(t *testing.T) {
	cases := []struct {
		name                        string
		scrollY, contentH, viewport float64
		want                        float64
	}{
		{"already within bounds stays put", 200, 1000, 300, 200},
		{"negative clamps to 0", -50, 1000, 300, 0},
		{"past maxScroll clamps to maxScroll", 5000, 1000, 300, 700},
		{"content fits entirely: maxScroll is 0", 50, 250, 300, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := clampScroll(c.scrollY, c.contentH, c.viewport); got != c.want {
				t.Errorf("clampScroll(%v, %v, %v) = %v, want %v", c.scrollY, c.contentH, c.viewport, got, c.want)
			}
		})
	}
}

// scrollTestCanvas/scrollTestDoc build a real *GioCanvas (a real
// gioui.org/text.Shaper, no headless GPU window needed -- text shaping
// itself doesn't touch a GPU surface, only the later Fill*/FillText
// paint calls this file's own tests never make) and a real tall
// *model.Document/model.Layout pair, for scrollToCursor's own pure
// unit tests below.
func scrollTestCanvas(t *testing.T) *GioCanvas {
	t.Helper()
	return NewGioCanvas(material.NewTheme().Shaper)
}

// TestScrollToCursorKeepsCursorRowVisible proves scrollToCursor's own
// three real cases against a real *model.Layout: a cursor already
// within [scrollY, scrollY+viewportH) leaves scrollY untouched; a
// cursor above the current scroll position scrolls up to reveal it
// (scrollY becomes exactly the cursor's own row top); a cursor below
// the viewport scrolls down just enough to reveal it (scrollY becomes
// exactly the row's own bottom minus viewportH) -- mirrors editor's
// own (*editor).scrollToCursor exactly.
func TestScrollToCursorKeepsCursorRowVisible(t *testing.T) {
	canvas := scrollTestCanvas(t)
	d := model.NewDocumentWithReplica("scroll-to-cursor-test")
	// Enough newlines that the cursor's own row lands well past a
	// small viewport -- LineHeight is real (model.LineHeight), not
	// hardcoded here, so this stays correct if that constant ever
	// changes.
	for i := 0; i < 40; i++ {
		d.Insert("line\n")
	}
	lay := model.LayoutDocument(canvas, d)

	// Cursor at the very end (last line) -- its own row sits well below
	// a 100px viewport starting at scrollY 0.
	d.ResetCursorTo(d.Len())
	viewportH := 100.0
	got := scrollToCursor(d, lay, 0, viewportH)
	cl := lay.Chars[d.Cursor]
	rh := d.RowHeightAt(d.Cursor)
	wantBottom := model.RowBoxTop(cl.Y, rh) + rh
	if want := wantBottom - viewportH; got != want {
		t.Errorf("scrollToCursor (cursor below viewport) = %v, want %v", got, want)
	}

	// Cursor at the very start -- top0 is that row's own real box top
	// (not necessarily 0: EffectiveMarginTop's own default 1in offset
	// means real row tops start well past the document's own literal
	// y=0). An already-appropriate scrollY sitting exactly at that row
	// top, with a viewport comfortably taller than one row, stays put.
	d.ResetCursorTo(0)
	top0 := model.RowBoxTop(lay.Chars[0].Y, d.RowHeightAt(0))
	if got := scrollToCursor(d, lay, top0, viewportH); got != top0 {
		t.Errorf("scrollToCursor (cursor already visible) = %v, want %v (unchanged)", got, top0)
	}

	// Cursor at the start, but scrollY is currently far down (as if the
	// user had scrolled away, then clicked/arrowed back up to the
	// start) -- scrolls back up to exactly the cursor's own row top.
	if got := scrollToCursor(d, lay, top0+900, viewportH); got != top0 {
		t.Errorf("scrollToCursor (cursor above current scroll) = %v, want %v", got, top0)
	}
}

// scrollTestFrame lays out RenderDocumentWidget(canvas, d, nil) through
// a real headless GPU window/input.Router with the given viewport
// constraints, returning the widget's own real Dimensions -- the
// shared frame helper every real-click/real-scroll test below builds
// on.
func scrollTestFrame(t *testing.T, w *headless.Window, router *input.Router, canvas *GioCanvas, d *model.Document, maxW, maxH int) layout.Dimensions {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(maxW, maxH)},
	}
	dims := RenderDocumentWidget(canvas, d, nil, nil)(gtx)
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	return dims
}

// TestRenderDocumentWidgetReportsBoundedViewport proves
// RenderDocumentWidget's own Dimensions is a real bounded viewport now
// (task #107, Phase 26), not the document's full content height
// unconditionally the way every phase before this one reported it: a
// window shorter than one real Letter-size page (1056px) gets exactly
// that shorter height, not 1056; a window taller than the content gets
// the content's own real height, not artificially stretched to fill
// the window.
func TestRenderDocumentWidgetReportsBoundedViewport(t *testing.T) {
	w, err := headless.NewWindow(900, 1200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	t.Run("window shorter than one page clips to the window", func(t *testing.T) {
		canvas := NewGioCanvas(th.Shaper)
		d := model.NewDocumentWithReplica("viewport-bound-short-window")
		d.Insert("hello")
		var router input.Router
		dims := scrollTestFrame(t, w, &router, canvas, d, 900, 300)
		if dims.Size.Y != 300 {
			t.Errorf("Dimensions.Size.Y = %d, want 300 (the window's own height, shorter than a full 1056px page)", dims.Size.Y)
		}
	})

	t.Run("window taller than the content reports the content's own height", func(t *testing.T) {
		canvas := NewGioCanvas(th.Shaper)
		d := model.NewDocumentWithReplica("viewport-bound-tall-window")
		d.Insert("hello")
		var router input.Router
		dims := scrollTestFrame(t, w, &router, canvas, d, 900, 1200)
		if dims.Size.Y != 1056 {
			t.Errorf("Dimensions.Size.Y = %d, want 1056 (one real Letter-size page, not stretched to the window's own 1200px)", dims.Size.Y)
		}
	})
}

// TestScrollWheelMovesTheRealViewportAndClampsAtEdges proves a real
// pointer.Scroll event, routed through a real input.Router the same
// way interact_test.go's own click/drag tests already are, actually
// moves canvas.input.scrollY -- and that it clamps at both edges
// rather than scrolling past the document's own start/end no matter
// how large the wheel delta is.
func TestScrollWheelMovesTheRealViewportAndClampsAtEdges(t *testing.T) {
	w, err := headless.NewWindow(900, 300)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("scroll-wheel-test")
	d.Insert("hello")
	var router input.Router

	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
	if canvas.input.scrollY != 0 {
		t.Fatalf("scrollY = %v before any scroll, want 0", canvas.input.scrollY)
	}

	router.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Point{Y: 150}})
	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
	if canvas.input.scrollY != 150 {
		t.Fatalf("scrollY after scrolling 150px down = %v, want 150", canvas.input.scrollY)
	}

	// One real Letter page is 1056px tall; a 300px viewport gives a
	// real maxScroll of 1056-300 = 756. A single huge wheel delta must
	// still land exactly at that edge, not overshoot past it.
	router.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Point{Y: 100000}})
	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
	if want := 1056.0 - 300.0; canvas.input.scrollY != want {
		t.Fatalf("scrollY after a huge downward scroll = %v, want %v (clamped at the content's own bottom edge)", canvas.input.scrollY, want)
	}

	router.Queue(pointer.Event{Kind: pointer.Scroll, Scroll: f32.Point{Y: -100000}})
	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
	if canvas.input.scrollY != 0 {
		t.Fatalf("scrollY after a huge upward scroll = %v, want 0 (clamped at the content's own top edge)", canvas.input.scrollY)
	}
}

// TestTouchDragScrollsTheRealViewport proves the other half of
// updateScrollFromWheel's own doc comment (task #107, Phase 62,
// MOBILE.md's own long-disclosed "present but not yet exercised by a
// test" gap): a real touch press-drag sequence, not just the mouse
// wheel TestScrollWheelMovesTheRealViewportAndClampsAtEdges already
// covers, actually moves canvas.input.scrollY through the identical
// canvas.input.scroll gesture.Scroll -- gesture.Scroll.Update's own
// Press case only recognizes a drag as scroll-worthy at all when
// e.Source == pointer.Touch (or GOOS == "android"), a real, distinct
// code path this package had never driven before.
//
// Unlike gesture.Drag (interact.go's own text-selection drag, which
// returns every Drag event unconditionally), gesture.Scroll's own Drag
// case only accumulates real scroll distance once the pointer has
// actually reached pointer.Grabbed priority -- before that, a drag
// beyond gesture.Scroll's own touchSlop only requests a
// pointer.GrabCmd, moving nothing yet. That's why this test needs
// three frames, not two: Press, then a first drag past slop (grab
// requested, scrollY still unchanged), then a second drag (now
// Grabbed, scrollY finally moves) -- collapsing the first two into one
// frame would never observe the "grab requested but not yet honored"
// step gesture.Scroll's own real state machine actually goes through.
func TestTouchDragScrollsTheRealViewport(t *testing.T) {
	w, err := headless.NewWindow(900, 300)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("touch-scroll-test")
	for i := 0; i < 40; i++ {
		d.Insert("real touch-scrollable line\n")
	}
	// Cursor back to the very start -- RenderDocumentWidget's own
	// per-frame scrollToCursor call (scroll.go) would otherwise already
	// auto-scroll the viewport down to wherever the cursor landed after
	// 40 real inserts (its own end-of-document position), the same
	// reason TestClickAccountsForScrollWhenHitTesting's own doc comment
	// gives for a deliberately-placed cursor before that test's own
	// click.
	d.ResetCursorTo(0)
	var router input.Router

	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
	if canvas.input.scrollY != 0 {
		t.Fatalf("scrollY = %v before any touch input, want 0", canvas.input.scrollY)
	}

	router.Queue(touchPressAt(50, 250))
	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
	if canvas.input.scrollY != 0 {
		t.Fatalf("scrollY = %v right after a touch press with no drag yet, want 0", canvas.input.scrollY)
	}

	router.Queue(touchDragTo(50, 100))
	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
	if canvas.input.scrollY != 0 {
		t.Fatalf("scrollY = %v after the grab-requesting first drag (still below pointer.Grabbed priority), want 0", canvas.input.scrollY)
	}

	// Dragging further up (Y decreasing, finger moving toward the top
	// of the screen) reveals content further down the document -- the
	// same natural, content-follows-the-finger direction real touch
	// scrolling everywhere else uses, so scrollY increases. The full
	// 250->0 distance lands here, not just this frame's own 100->0
	// increment: gesture.Scroll's own s.last (gesture.go) never
	// advanced during the ungrabbed frame above, so once Grabbed, the
	// whole displacement since the original press is reported at once.
	router.Queue(touchDragTo(50, 0))
	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
	if want := 250.0; canvas.input.scrollY != want {
		t.Fatalf("scrollY after a real touch drag = %v, want %v", canvas.input.scrollY, want)
	}

	router.Queue(pointer.Event{Kind: pointer.Release, Position: f32.Point{X: 50, Y: 0}, Source: pointer.Touch})
	scrollTestFrame(t, w, &router, canvas, d, 900, 300)
}

// TestClickAccountsForScrollWhenHitTesting proves a real click's own
// local Y is converted back into the document's real absolute
// coordinate space via +scrollY before hit-testing (interact.go's own
// HandleDocumentInput) -- clicking near the very top of a scrolled
// viewport must land the cursor on whatever real document content is
// actually visible there, not on content near the document's own
// unscrolled top.
func TestClickAccountsForScrollWhenHitTesting(t *testing.T) {
	w, err := headless.NewWindow(900, 300)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("scroll-click-test")
	for i := 0; i < 40; i++ {
		d.Insert("line\n")
	}
	lay := model.LayoutDocument(canvas, d)

	// Scroll down first, directly, to exactly some later line's own row
	// top -- this test is about hit-testing with a real, already-
	// nonzero scroll offset, not about how that offset got there (the
	// wheel gesture itself is
	// TestScrollWheelMovesTheRealViewportAndClampsAtEdges's own job).
	// Landing scrollY exactly on a row's own top, and the cursor on
	// that same row, keeps RenderDocumentWidget's own scrollToCursor
	// call a no-op (the row already sits at [scrollY, scrollY+rh), well
	// within any 300px viewport) rather than fighting this test's own
	// manually-set scroll position back to wherever the cursor happens
	// to be.
	scrollRow := 30
	scrollIdx := len("line\n") * scrollRow
	d.ResetCursorTo(scrollIdx)
	// RowBoxTop, not the character's own raw baseline Y -- the same box
	// top production scrollToCursor itself computes and compares
	// against, so RenderDocumentWidget's own per-frame scrollToCursor
	// call treats this as already exactly right rather than nudging it
	// (baseline Y sits below the row's own top by the row's ascent, so
	// using it directly here would read as "cursor above scrollY" and
	// get silently overridden downward before the click below ever
	// fires).
	scrollY := model.RowBoxTop(lay.Chars[scrollIdx].Y, d.RowHeightAt(scrollIdx))
	canvas.input.scrollY = scrollY
	var router input.Router

	scrollTestFrame(t, w, &router, canvas, d, 900, 300)

	// Click near the viewport's own local top (y=5) -- with a nonzero
	// scrollY, that resolves to a real document-absolute y well past
	// the document's own unscrolled start.
	router.Queue(pressAt(0, 5))
	scrollTestFrame(t, w, &router, canvas, d, 900, 300)

	absY := scrollY + 5
	wantIdx := model.HitTest(lay, d.PageAt(absY), 0, absY)
	if d.Cursor != wantIdx {
		t.Fatalf("d.Cursor after clicking near the scrolled viewport's own top = %d, want %d (model.HitTest against real absolute y=%v, local y=5 + scrollY %v)", d.Cursor, wantIdx, absY, scrollY)
	}
	if wantIdx == 0 {
		t.Fatal("test setup produced wantIdx == 0 -- doesn't actually distinguish scrolled from unscrolled hit-testing")
	}
}

// TestRenderDocumentPaintsScrolledContentDifferently proves scrollY
// actually reaches painting, not just canvas.input.scrollY's own
// bookkeeping: the same document, rendered once at scrollY 0 and once
// at a real nonzero scrollY, produces different pixels -- the same
// "prove real painting differs" rigor
// TestRenderDocumentPaintsMoreForLongerText already established for
// document content itself, applied here to scroll position instead.
func TestRenderDocumentPaintsScrolledContentDifferently(t *testing.T) {
	w, err := headless.NewWindow(900, 300)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(scrollY float64) *image.RGBA {
		canvas := NewGioCanvas(th.Shaper)
		d := model.NewDocumentWithReplica("scroll-paint-test")
		for i := 0; i < 40; i++ {
			d.Insert("real scrollable line\n")
		}
		lay := model.LayoutDocument(canvas, d)
		var ops op.Ops
		gtx := layout.Context{Ops: &ops, Constraints: layout.Constraints{Max: image.Pt(900, 300)}}
		RenderDocument(gtx, canvas, d, lay, scrollY)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 900, 300))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img
	}

	unscrolled := frame(0)
	scrolled := frame(400)

	if bytes.Equal(unscrolled.Pix, scrolled.Pix) {
		t.Fatal("frame pixels identical at scrollY 0 vs scrollY 400: scrollY never actually reached painting")
	}
}

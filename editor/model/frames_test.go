package model

import (
	"strings"
	"testing"
)

func TestApplyHandleDeltaBodyMovesPositionOnly(t *testing.T) {
	orig := Frame{X: 100, Y: 200, W: 300, H: 400}
	got := ApplyHandleDelta(orig, FrameHandleBody, 10, -20)
	want := Frame{X: 110, Y: 180, W: 300, H: 400}
	if got != want {
		t.Fatalf("applyHandleDelta(body, +10,-20) = %+v, want %+v", got, want)
	}
}

func TestApplyHandleDeltaEdgesResizeOneDimensionKeepingOppositeEdgeFixed(t *testing.T) {
	orig := Frame{X: 100, Y: 200, W: 300, H: 400}
	cases := []struct {
		handle FrameHandle
		dx, dy float64
		want   Frame
	}{
		// Right edge: only W changes.
		{FrameHandleEdgeRight, 50, 0, Frame{X: 100, Y: 200, W: 350, H: 400}},
		// Bottom edge: only H changes.
		{FrameHandleEdgeBottom, 0, 50, Frame{X: 100, Y: 200, W: 300, H: 450}},
		// Left edge: X and W change, right edge (400) stays fixed.
		{FrameHandleEdgeLeft, 50, 0, Frame{X: 150, Y: 200, W: 250, H: 400}},
		// Top edge: Y and H change, bottom edge (600) stays fixed.
		{FrameHandleEdgeTop, 0, 50, Frame{X: 100, Y: 250, W: 300, H: 350}},
	}
	for _, tc := range cases {
		got := ApplyHandleDelta(orig, tc.handle, tc.dx, tc.dy)
		if got != tc.want {
			t.Fatalf("applyHandleDelta(%v, %v,%v) = %+v, want %+v", tc.handle, tc.dx, tc.dy, got, tc.want)
		}
		// The edge opposite the one dragged must never move.
		switch tc.handle {
		case FrameHandleEdgeLeft:
			if got.X+got.W != orig.X+orig.W {
				t.Fatalf("dragging the left edge moved the right edge: got right=%v, want %v", got.X+got.W, orig.X+orig.W)
			}
		case FrameHandleEdgeTop:
			if got.Y+got.H != orig.Y+orig.H {
				t.Fatalf("dragging the top edge moved the bottom edge: got bottom=%v, want %v", got.Y+got.H, orig.Y+orig.H)
			}
		}
	}
}

func TestApplyHandleDeltaCornersResizeBothDimensions(t *testing.T) {
	orig := Frame{X: 100, Y: 200, W: 300, H: 400}
	// Bottom-right corner: right and bottom edges move; top-left stays fixed.
	got := ApplyHandleDelta(orig, FrameHandleCornerBR, 50, -50)
	want := Frame{X: 100, Y: 200, W: 350, H: 350}
	if got != want {
		t.Fatalf("applyHandleDelta(cornerBR, +50,-50) = %+v, want %+v", got, want)
	}

	// Top-left corner: left and top edges move; bottom-right stays fixed.
	got = ApplyHandleDelta(orig, FrameHandleCornerTL, 50, -50)
	want = Frame{X: 150, Y: 150, W: 250, H: 450}
	if got != want {
		t.Fatalf("applyHandleDelta(cornerTL, +50,-50) = %+v, want %+v", got, want)
	}
	if got.X+got.W != orig.X+orig.W || got.Y+got.H != orig.Y+orig.H {
		t.Fatalf("dragging the top-left corner moved the bottom-right corner: got (%v,%v), want (%v,%v)",
			got.X+got.W, got.Y+got.H, orig.X+orig.W, orig.Y+orig.H)
	}
}

func TestApplyHandleDeltaClampsToMinimumSizeKeepingFixedEdge(t *testing.T) {
	orig := Frame{X: 100, Y: 200, W: 300, H: 400}

	// Dragging the right edge far enough left to collapse the frame
	// clamps W to minFrameSize instead of going to zero or negative.
	got := ApplyHandleDelta(orig, FrameHandleEdgeRight, -1000, 0)
	if got.W != minFrameSize {
		t.Fatalf("applyHandleDelta(edgeRight, -1000,0).W = %v, want %v (clamped)", got.W, minFrameSize)
	}
	if got.X != orig.X {
		t.Fatalf("clamping a right-edge drag moved X, got %v, want %v (left edge fixed)", got.X, orig.X)
	}

	// Dragging the left edge far enough right to collapse the frame
	// clamps W to minFrameSize while keeping the *right* edge fixed
	// (not silently leaving X wrong, which would visually jump the
	// frame instead of just stopping the shrink).
	got = ApplyHandleDelta(orig, FrameHandleEdgeLeft, 1000, 0)
	if got.W != minFrameSize {
		t.Fatalf("applyHandleDelta(edgeLeft, +1000,0).W = %v, want %v (clamped)", got.W, minFrameSize)
	}
	origRight := orig.X + orig.W
	if got.X+got.W != origRight {
		t.Fatalf("clamping a left-edge drag didn't keep the right edge fixed: got right=%v, want %v", got.X+got.W, origRight)
	}
}

func TestDefaultFrameMatchesColumnGeometry(t *testing.T) {
	d := newDocument()
	f := d.defaultFrame(1, 2, 3, DefaultColumnGap, nil)
	wantX := d.ColumnLeft(3, 2, DefaultColumnGap)
	wantY := d.PageTop(1) + d.EffectiveMarginTop()
	wantW := d.ColumnContentWidth(3, DefaultColumnGap)
	wantH := d.PageContentBottom(1) - wantY
	if f.X != wantX || f.Y != wantY || f.W != wantW || f.H != wantH {
		t.Fatalf("defaultFrame(1, 2, 3, DefaultColumnGap, nil) = %+v, want {X:%v Y:%v W:%v H:%v}", f, wantX, wantY, wantW, wantH)
	}
}

func TestFramesForColumnNilWhenNeverTouched(t *testing.T) {
	d := newDocument()
	if got := d.framesForColumn(0, 0); got != nil {
		t.Fatalf("framesForColumn on an untouched document = %+v, want nil", got)
	}
}

func TestEffectiveFramesFallsBackToDefault(t *testing.T) {
	d := newDocument()
	got := d.EffectiveFrames(0, 0, 1, DefaultColumnGap, nil)
	want := d.defaultFrame(0, 0, 1, DefaultColumnGap, nil)
	if len(got) != 1 || got[0] != want {
		t.Fatalf("effectiveFrames on an untouched document = %+v, want [%+v]", got, want)
	}
}

func TestEffectiveFramesReturnsTheOverrideWhenOneExists(t *testing.T) {
	d := newDocument()
	chain := []Frame{{X: 1, Y: 2, W: 3, H: 4}}
	d.SetFramesForColumn(0, 0, chain, false)

	got := d.EffectiveFrames(0, 0, 1, DefaultColumnGap, nil)
	if len(got) != 1 || got[0] != chain[0] {
		t.Fatalf("effectiveFrames after an override = %+v, want %+v (the override, not a synthesized default)", got, chain)
	}
}

func TestSetFramesForColumnTemplateAppliesToEveryPage(t *testing.T) {
	d := newDocument()
	chain := []Frame{{X: 10, Y: 20, W: 100, H: 200}}

	d.SetFramesForColumn(0, 1, chain, false) // no Ctrl: a template, every page

	for _, page := range []int{0, 1, 5} {
		got := d.framesForColumn(page, 1)
		if len(got) != 1 || got[0] != chain[0] {
			t.Fatalf("framesForColumn(%d, 1) = %+v, want %+v (a column template applies to every page)", page, got, chain)
		}
	}
	// A different column, or a page-specific lookup that was never
	// set, must stay untouched.
	if got := d.framesForColumn(0, 0); got != nil {
		t.Fatalf("framesForColumn(0, 0) = %+v, want nil (a different column's template)", got)
	}
}

func TestSetFramesForColumnPageOverrideAppliesToJustThatPage(t *testing.T) {
	d := newDocument()
	template := []Frame{{X: 10, Y: 20, W: 100, H: 200}}
	override := []Frame{{X: 99, Y: 99, W: 50, H: 50}}

	d.SetFramesForColumn(0, 1, template, false) // template: every page
	d.SetFramesForColumn(2, 1, override, true)  // Ctrl: just page 2

	if got := d.framesForColumn(2, 1); len(got) != 1 || got[0] != override[0] {
		t.Fatalf("framesForColumn(2, 1) = %+v, want %+v (the page-specific override wins)", got, override)
	}
	if got := d.framesForColumn(0, 1); len(got) != 1 || got[0] != template[0] {
		t.Fatalf("framesForColumn(0, 1) = %+v, want %+v (the template, untouched by page 2's override)", got, template)
	}
	if got := d.framesForColumn(5, 1); len(got) != 1 || got[0] != template[0] {
		t.Fatalf("framesForColumn(5, 1) = %+v, want %+v (a page with no override falls back to the template)", got, template)
	}
}

func TestColumnFramesRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newDocument()
	d.SetFramesForColumn(0, 1, []Frame{{X: 1, Y: 2, W: 3, H: 4}}, false)
	d.SetFramesForColumn(3, 2, []Frame{{X: 5, Y: 6, W: 7, H: 8}, {X: 9, Y: 10, W: 11, H: 12}}, true)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	got, err := UnmarshalDocument(data, "replica-frames")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}

	if gotFr := got.framesForColumn(0, 1); len(gotFr) != 1 || gotFr[0] != (Frame{X: 1, Y: 2, W: 3, H: 4}) {
		t.Fatalf("ColumnFrames didn't round-trip: framesForColumn(0, 1) = %+v", gotFr)
	}
	gotChain := got.framesForColumn(3, 2)
	wantChain := []Frame{{X: 5, Y: 6, W: 7, H: 8}, {X: 9, Y: 10, W: 11, H: 12}}
	if len(gotChain) != len(wantChain) {
		t.Fatalf("PageFrames chain didn't round-trip: got %+v, want %+v", gotChain, wantChain)
	}
	for i := range wantChain {
		if gotChain[i] != wantChain[i] {
			t.Fatalf("PageFrames chain[%d] = %+v, want %+v", i, gotChain[i], wantChain[i])
		}
	}
}

// TestPageFramesSerializationSortsByPageThenColumn exercises
// serializePageFrames' full sort comparator (including its Page-tie
// Column tie-break), which a single-entry PageFrames map -- like
// TestColumnFramesRoundTripThroughMarshalUnmarshal above uses -- never
// reaches: marshalDocument's JSON output must be deterministic
// (map iteration order isn't) regardless of how many pages/columns
// have overrides.
func TestPageFramesSerializationSortsByPageThenColumn(t *testing.T) {
	d := newDocument()
	d.SetFramesForColumn(1, 2, []Frame{{X: 1}}, true)
	d.SetFramesForColumn(0, 5, []Frame{{X: 2}}, true)
	d.SetFramesForColumn(1, 0, []Frame{{X: 3}}, true) // same page as the first, lower column

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	// Marshal twice more and confirm identical output -- if the sort
	// were missing (or map iteration leaked through), repeated
	// marshals of the same document could differ.
	for i := 0; i < 2; i++ {
		again, err := MarshalDocument(d)
		if err != nil {
			t.Fatalf("marshalDocument (repeat %d): %v", i, err)
		}
		if again != data {
			t.Fatalf("marshalDocument produced non-deterministic output across repeated calls:\n%s\nvs\n%s", data, again)
		}
	}

	got, err := UnmarshalDocument(data, "replica-sort")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	for _, tc := range []struct{ page, col int }{{1, 2}, {0, 5}, {1, 0}} {
		if fr := got.framesForColumn(tc.page, tc.col); len(fr) != 1 {
			t.Fatalf("framesForColumn(%d, %d) after round-trip = %+v, want exactly one frame", tc.page, tc.col, fr)
		}
	}
}

func TestFramesOmittedFromSaveWhenDesignModeNeverUsed(t *testing.T) {
	d := newTestDoc("plain document, no frames ever touched")

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if strings.Contains(data, `"columnFrames"`) || strings.Contains(data, `"pageFrames"`) {
		t.Fatalf("marshalDocument output includes frame fields for a document that never used Design mode: %s", data)
	}
}

func TestClampFrameChainTopClipsFramesToTheRegionTop(t *testing.T) {
	chain := []Frame{
		{X: 10, Y: 24, W: 300, H: 100},  // entirely above top -- dropped
		{X: 10, Y: 124, W: 300, H: 200}, // straddles top -- clipped
		{X: 10, Y: 324, W: 300, H: 100}, // entirely below top -- untouched
	}
	got := ClampFrameChainTop(chain, 200)
	if len(got) != 2 {
		t.Fatalf("clampFrameChainTop kept %d frames, want 2 (the fully-above frame dropped): %+v", len(got), got)
	}
	if got[0].Y != 200 || got[0].H != 124 {
		t.Fatalf("straddling frame clipped to Y=%v H=%v, want Y=200 H=124 (bottom edge 324 preserved)", got[0].Y, got[0].H)
	}
	if got[1] != chain[2] {
		t.Fatalf("fully-below frame changed: got %+v, want %+v", got[1], chain[2])
	}
}

func TestClampFrameChainTopNoOpWhenNothingIsAboveTop(t *testing.T) {
	chain := []Frame{{X: 12, Y: 224, W: 302, H: 400}}
	got := ClampFrameChainTop(chain, 100)
	if len(got) != 1 || got[0] != chain[0] {
		t.Fatalf("clampFrameChainTop(chain fully below top) = %+v, want the chain unchanged", got)
	}
}

func TestClampFrameChainTopAlwaysReturnsAtLeastOneFrame(t *testing.T) {
	chain := []Frame{{X: 12, Y: 24, W: 302, H: 50}}
	got := ClampFrameChainTop(chain, 500) // whole chain above the region top
	if len(got) != 1 {
		t.Fatalf("clampFrameChainTop must keep effectiveFrames' >=1-frame guarantee, got %+v", got)
	}
	if got[0].Y != 500 || got[0].X != 12 || got[0].W != 302 {
		t.Fatalf("degenerate fallback frame = %+v, want it anchored at the region top with the source X/W", got[0])
	}
}

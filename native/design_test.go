package native

import (
	"testing"

	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/goxgio"
)

// designTestFrame builds a plain document (no explicit Frame overrides
// -- EffectiveFrames' own synthesized default, the same setup
// TestRenderDocumentPaintsDesignOverlay already establishes) and
// returns its own real, laid-out first page/column frame -- every test
// below hit-tests against this frame's own real X/Y/W/H rather than
// hand-deriving margin math that would silently drift out of sync with
// whatever model.Document.EffectiveMarginLeft/Top actually resolve to.
func designTestFrame(t *testing.T) (*model.Document, *model.Layout, model.Frame) {
	t.Helper()
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("design-test")
	d.Insert("Hello frames")
	lay := model.LayoutDocument(canvas, d)
	instances := frameInstances(d, lay)
	if len(instances) == 0 || len(instances[0].Frames) == 0 {
		t.Fatal("frameInstances returned no frames -- test setup is broken")
	}
	return d, lay, instances[0].Frames[0]
}

// TestDesignHitTestFindsBodyEdgeAndCorner proves designHitTest's own
// real classification -- mirrors editor/design.go's own
// (*editor).designHitTest exactly (this file's own doc comment), so
// this is really proving the port is faithful, not just that some
// classification happens.
func TestDesignHitTestFindsBodyEdgeAndCorner(t *testing.T) {
	d, lay, f := designTestFrame(t)

	if _, _, handle, ok := designHitTest(d, lay, f.X+f.W/2, f.Y+f.H/2); !ok || handle != model.FrameHandleBody {
		t.Fatalf("center of frame: ok=%v handle=%v, want ok=true handle=FrameHandleBody", ok, handle)
	}
	if _, _, handle, ok := designHitTest(d, lay, f.X, f.Y+f.H/2); !ok || handle != model.FrameHandleEdgeLeft {
		t.Fatalf("left edge: ok=%v handle=%v, want ok=true handle=FrameHandleEdgeLeft", ok, handle)
	}
	if _, _, handle, ok := designHitTest(d, lay, f.X+f.W, f.Y+f.H/2); !ok || handle != model.FrameHandleEdgeRight {
		t.Fatalf("right edge: ok=%v handle=%v, want ok=true handle=FrameHandleEdgeRight", ok, handle)
	}
	if _, _, handle, ok := designHitTest(d, lay, f.X, f.Y); !ok || handle != model.FrameHandleCornerTL {
		t.Fatalf("top-left corner: ok=%v handle=%v, want ok=true handle=FrameHandleCornerTL", ok, handle)
	}
	if _, _, _, ok := designHitTest(d, lay, f.X+f.W+1000, f.Y+f.H+1000); ok {
		t.Fatal("far outside any frame: ok=true, want false")
	}
}

// TestExplodeColumnPartitionsIntoNEqualStackedFrames mirrors
// editor/design.go's own explodeColumn: n equal-height frames, same
// X/W as the original chain's own bounding box, stacked top to bottom
// with no gap.
func TestExplodeColumnPartitionsIntoNEqualStackedFrames(t *testing.T) {
	d := model.NewDocumentWithReplica("explode-test")
	fi := model.FrameInstance{
		Page: 0, Column: 0,
		Frames: []model.Frame{{X: 10, Y: 20, W: 100, H: 90}},
	}
	explodeColumn(d, fi, 3, false)

	got := d.EffectiveFrames(0, 0, 1, model.DefaultColumnGap, nil)
	if len(got) != 3 {
		t.Fatalf("EffectiveFrames after explode = %d frames, want 3: %+v", len(got), got)
	}
	wantH := 30.0
	for i, f := range got {
		wantY := 20.0 + float64(i)*wantH
		if f.X != 10 || f.W != 100 || f.H != wantH || f.Y != wantY {
			t.Errorf("frame %d = %+v, want X=10 W=100 H=%v Y=%v", i, f, wantH, wantY)
		}
	}
}

// TestExplodeColumnClampsToExplodeMaxBoxes mirrors editor/design.go's
// own identical clamp -- a runaway answer produces at most
// explodeMaxBoxes frames, not exactly what was typed.
func TestExplodeColumnClampsToExplodeMaxBoxes(t *testing.T) {
	d := model.NewDocumentWithReplica("explode-clamp-test")
	fi := model.FrameInstance{Frames: []model.Frame{{X: 0, Y: 0, W: 10, H: 80}}}
	explodeColumn(d, fi, 999, false)

	got := d.EffectiveFrames(0, 0, 1, model.DefaultColumnGap, nil)
	if len(got) != explodeMaxBoxes {
		t.Fatalf("EffectiveFrames after explode(999) = %d frames, want %d (clamped)", len(got), explodeMaxBoxes)
	}
}

// TestExplodeColumnIsANoOpForLessThanOneBox mirrors editor/design.go's
// own "not a usable count" guard: explodeColumn itself never mutates
// the document for n < 1 (OpenExplodePrompt's own caller-side
// strconv.Atoi/n<1 check is a second, earlier guard against the same
// class of bad input -- this test is this function's own, independent
// of that caller). orig is established as a real override first (via
// SetFramesForColumn, the same call explodeColumn itself would make on
// success) so "unchanged" has a real prior override to compare
// against, not EffectiveFrames' own synthesized default.
func TestExplodeColumnIsANoOpForLessThanOneBox(t *testing.T) {
	d := model.NewDocumentWithReplica("explode-noop-test")
	orig := model.Frame{X: 5, Y: 5, W: 50, H: 50}
	d.SetFramesForColumn(0, 0, []model.Frame{orig}, false)
	fi := model.FrameInstance{Frames: []model.Frame{orig}}
	explodeColumn(d, fi, 0, false)

	got := d.EffectiveFrames(0, 0, 1, model.DefaultColumnGap, nil)
	if len(got) != 1 || got[0] != orig {
		t.Fatalf("EffectiveFrames after explode(0) = %+v, want unchanged [%+v]", got, orig)
	}
}

// TestOpenExplodePromptCallsExplodeColumnAndRecordsUndoOnValidAnswer
// proves OpenExplodePrompt's own real wiring end to end: opening it
// shows the real prompt (title/default value), and answering it with a
// valid count both mutates the document (via explodeColumn) and
// records a real undo point -- mirrors editor/design.go's own
// explodeColumn/promptText/ed.save() sequence. Undo (not a History()
// length delta) is what actually proves the undo point landed: two
// RecordUndoPoint calls this close together in wall-clock time land
// inside model.UndoState's own real 700ms coalesce window
// (undo.go's own undoCoalesceWindow), which *updates* the most recent
// History entry rather than appending a new one -- real, correct
// behavior for a fast-typing burst, but it means length alone can't
// distinguish "no undo point was recorded" from "one was, coalesced
// into the existing entry." Doc.Undo() reverting the frame change
// either way is the guarantee that actually matters here.
func TestOpenExplodePromptCallsExplodeColumnAndRecordsUndoOnValidAnswer(t *testing.T) {
	r := goxgio.New()
	ps := &PromptState{}
	doc := NewDocState("explode-prompt-test")

	fi := model.FrameInstance{Frames: []model.Frame{{X: 0, Y: 0, W: 40, H: 40}}}
	OpenExplodePrompt(r, ps, doc, fi, false)
	if !ps.Visible() {
		t.Fatal("OpenExplodePrompt didn't open the prompt")
	}
	if ps.Title != "Split into how many boxes?" {
		t.Fatalf("ps.Title = %q, want the real explode prompt title", ps.Title)
	}
	if ps.Value != "2" {
		t.Fatalf("ps.Value = %q, want default \"2\"", ps.Value)
	}

	ps.Value = "4"
	promptRespond(ps, ps.Value, true)

	got := doc.Doc.EffectiveFrames(0, 0, 1, model.DefaultColumnGap, nil)
	if len(got) != 4 {
		t.Fatalf("EffectiveFrames after answering \"4\" = %d frames, want 4", len(got))
	}
	if !doc.Undo() {
		t.Fatal("Undo() = false, want the explode's own real undo point to be there")
	}
	afterUndo := doc.Doc.EffectiveFrames(0, 0, 1, model.DefaultColumnGap, nil)
	if len(afterUndo) == 4 {
		t.Fatalf("EffectiveFrames after Undo() is still the exploded 4-frame chain -- the explode was never actually recorded as an undo point")
	}
}

// TestOpenExplodePromptCancelledAnswerDoesNotMutateOrRecordUndo proves
// the Cancel/Escape path (promptRespond(ps, "", false)) never calls
// explodeColumn at all, mirroring promptText's own onSubmit(_, false)
// contract every real caller (editor/design.go's own explodeColumn
// included) already relies on.
func TestOpenExplodePromptCancelledAnswerDoesNotMutateOrRecordUndo(t *testing.T) {
	r := goxgio.New()
	ps := &PromptState{}
	doc := NewDocState("explode-prompt-cancel-test")
	before := len(doc.History())

	fi := model.FrameInstance{Frames: []model.Frame{{X: 0, Y: 0, W: 40, H: 40}}}
	OpenExplodePrompt(r, ps, doc, fi, false)
	promptRespond(ps, "", false)

	got := doc.Doc.EffectiveFrames(0, 0, 1, model.DefaultColumnGap, nil)
	if len(got) != 1 {
		t.Fatalf("EffectiveFrames after Cancel = %d frames, want 1 (unchanged)", len(got))
	}
	if len(doc.History()) != before {
		t.Fatalf("History() grew after Cancel, want unchanged (%d -> %d)", before, len(doc.History()))
	}
}

package native

import (
	"bytes"
	"image"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/goxgio"
)

// TestHistoryPanelNodeShowsRealEntries proves HistoryPanelNode paints
// genuinely different content depending on doc's own real history --
// not just that *something* non-blank renders (every other panel test
// in this thread already establishes that pattern), but that one real
// recorded entry and two produce different pixels, the direct
// consequence of replaceChildByID actually injecting doc.History()'s
// own real entries rather than always rendering the same static shell.
// (A genuinely empty "No edits yet" state is real too -- History() is
// empty whenever ds.history hasn't recorded anything, e.g. a
// *DocState built some other way than NewDocState -- but NewDocState
// itself always records its own one seed edit, so this test compares
// one entry against two rather than zero against one.)
func TestHistoryPanelNodeShowsRealEntries(t *testing.T) {
	w, err := headless.NewWindow(400, 300)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()

	frame := func(doc *DocState) (*image.RGBA, layout.Dimensions) {
		renderer := goxgio.New()
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(400, 300)},
		}
		dims := RenderHistoryPanel(gtx, th, renderer, doc)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
		img := image.NewRGBA(image.Rect(0, 0, 400, 300))
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("Screenshot: %v", err)
		}
		return img, dims
	}

	oneEntry := NewDocState("history-panel-one-entry-test")
	// NewDocState's own one seed edit already records a real checkpoint
	// (initUndo seeds History against a blank starting state, then the
	// seed Insert's own RecordUndoPoint call diffs against that and
	// checkpoints) -- confirmed directly rather than assumed, so this
	// test's own "different content" comparison is one real entry
	// against two, not zero against one.
	if len(oneEntry.History()) != 1 {
		t.Fatalf("len(oneEntry.History()) = %d, want 1 (NewDocState's own seed edit)", len(oneEntry.History()))
	}
	oneEntryImg, oneEntryDims := frame(oneEntry)
	if oneEntryDims.Size.X == 0 || oneEntryDims.Size.Y == 0 {
		t.Fatalf("one-entry Dimensions = %+v, want non-zero", oneEntryDims)
	}

	twoEntries := NewDocState("history-panel-two-entries-test")
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see doc_test.go
	twoEntries.Doc.ResetCursorTo(twoEntries.Doc.Len())
	twoEntries.Doc.Insert(" More real text.")
	twoEntries.RecordUndoPoint()
	if len(twoEntries.History()) != 2 {
		t.Fatalf("len(twoEntries.History()) = %d, want 2 after a second real RecordUndoPoint call outside the coalesce window", len(twoEntries.History()))
	}
	twoEntriesImg, twoEntriesDims := frame(twoEntries)
	if twoEntriesDims.Size.X == 0 || twoEntriesDims.Size.Y == 0 {
		t.Fatalf("two-entries Dimensions = %+v, want non-zero", twoEntriesDims)
	}

	if bytes.Equal(oneEntryImg.Pix, twoEntriesImg.Pix) {
		t.Fatal("HistoryPanel rendered identical pixels for one history entry and two -- the second entry's own description/timestamp never actually painted")
	}
}

// TestHistoryPanelCloseButtonFiresThroughRealClick proves
// WireHistoryPanelClose works end to end against the real, rebuilt
// HistoryPanelNode tree: a real click on the panel's own close button
// (id "history-close") fires onClose, the same real-click rigor every
// other WireXPanelClose test in this thread already establishes for
// OutlinePanel.
func TestHistoryPanelCloseButtonFiresThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(400, 300)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("history-panel-close-test")
	var closed int
	WireHistoryPanelClose(renderer, func() { closed++ })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(400, 300)},
		}
		RenderHistoryPanel(gtx, th, renderer, doc)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if closed != 0 {
		t.Fatal("onClose fired before any click")
	}

	if !renderer.Click("history-close") {
		t.Fatal(`Click("history-close"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if closed != 1 {
		t.Fatalf("after clicking Close, closed = %d, want 1", closed)
	}
}

// TestToolbarHistoryButtonOpensHistoryPanel proves
// WireToolbarHistoryButton works end to end against ToolbarNode() --
// mirrors TestToolbarOutlineButtonReopensOutlinePanel exactly: a real
// click on the toolbar's own "toolbar-history" button fires onOpen.
func TestToolbarHistoryButtonOpensHistoryPanel(t *testing.T) {
	w, err := headless.NewWindow(900, 200)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	var opened bool
	WireToolbarHistoryButton(renderer, func() { opened = true })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 200)},
		}
		renderer.Layout(gtx, th, ToolbarNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}

	frame()
	if opened {
		t.Fatal("onOpen fired before any click")
	}

	if !renderer.Click("toolbar-history") {
		t.Fatal(`Click("toolbar-history"): no clickable registered for that id after the first Layout`)
	}
	frame()

	if !opened {
		t.Fatal("WireToolbarHistoryButton's onOpen never fired after a real click on the toolbar's own \"toolbar-history\" button")
	}
}

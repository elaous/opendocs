package native

import (
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/model"
)

// toolbarFormattingFrame lays out ToolbarNode() through renderer/router
// against w -- the same frame shape every other "FiresThroughReal*"
// test in render_test.go already uses, factored out here since this
// file's own tests each drive several frames in a row.
func toolbarFormattingFrame(t *testing.T, w *headless.Window, renderer *goxgio.Renderer, th *material.Theme, router *input.Router) {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 400)},
	}
	renderer.Layout(gtx, th, ToolbarNode())
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
}

// TestToolbarFormattingTogglesRealCharacterFormat proves
// WireToolbarFormatting's own character-format toggles end to end: a
// real click on the toolbar's own "toolbar-bold"/"toolbar-italic"
// buttons, routed through the real, unmodified Toolbar tree (not a
// direct doc.Doc.ToggleSelectionFormatAllCursors call), flips the real
// selected text's own CharFormat -- and clicking the same button again
// flips it back, proving this is a real toggle, not a one-way set.
func TestToolbarFormattingTogglesRealCharacterFormat(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-bold")
	doc.Doc.ResetCursorTo(0)
	doc.Doc.MoveCursor(5, true) // select the first 5 characters

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if doc.Doc.FmtAt(0).Bold {
		t.Fatal("selection starts bold before any click")
	}
	if !renderer.Click("toolbar-bold") {
		t.Fatal(`Click("toolbar-bold"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if !doc.Doc.FmtAt(0).Bold {
		t.Fatal("after clicking Bold, the selection's own first character isn't bold")
	}

	if !renderer.Click("toolbar-bold") {
		t.Fatal(`Click("toolbar-bold") (second click): no clickable registered`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if doc.Doc.FmtAt(0).Bold {
		t.Fatal("after clicking Bold a second time, the selection is still bold -- want it toggled back off")
	}
}

// TestToolbarFormattingSetsRealBlockAlignmentAndColumnCount proves the
// paragraph-level side of WireToolbarFormatting: real clicks on
// "toolbar-align-center" and "toolbar-columns-3" set the cursor's own
// block's real BlockMeta.Alignment/ColumnCount fields, the same
// document-model state model.LayoutDocument itself reads.
func TestToolbarFormattingSetsRealBlockAlignmentAndColumnCount(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-align-columns")
	doc.Doc.ResetCursorTo(0)

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if got := doc.Doc.Blocks[0].Alignment; got == model.AlignCenter {
		t.Fatalf("block starts center-aligned before any click (Alignment = %q)", got)
	}
	if !renderer.Click("toolbar-align-center") {
		t.Fatal(`Click("toolbar-align-center"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if got := doc.Doc.Blocks[0].Alignment; got != model.AlignCenter {
		t.Fatalf("after clicking Align Center, Blocks[0].Alignment = %q, want %q", got, model.AlignCenter)
	}

	if !renderer.Click("toolbar-columns-3") {
		t.Fatal(`Click("toolbar-columns-3"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if got := doc.Doc.Blocks[0].ColumnCount; got != 3 {
		t.Fatalf("after clicking the 3-column button, Blocks[0].ColumnCount = %d, want 3", got)
	}
}

// TestToolbarFormattingAppliesRealFontSizeFromAPick proves the value-
// change side of WireToolbarFormatting: opening the real "Font size"
// select and picking its real "12" option (toolbar.gox's own second
// entry -- the first, "0", is the picker's placeholder for "no
// override") sets the selection's own real FontSize through
// model.Document.SetSelectionFontSizeAllCursors, the same open-
// trigger-then-click-a-row mechanism render_test.go's own
// TestToolbarSelectsAllFireThroughRealPicks already established for
// this same real <select>.
func TestToolbarFormattingAppliesRealFontSizeFromAPick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-fontsize")
	doc.Doc.ResetCursorTo(0)
	doc.Doc.MoveCursor(5, true)

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-fontsize") {
		t.Fatal(`Click("toolbar-fontsize"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	rowKey := "toolbar-fontsize\x00" + "12"
	if !renderer.Click(rowKey) {
		t.Fatalf(`Click(%q): no clickable registered for the "12" option row -- the dropdown should be open after the previous click`, rowKey)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if got, want := doc.Doc.FmtAt(0).FontSize, 12.0; got != want {
		t.Fatalf("after picking font size 12, the selection's own FontSize = %v, want %v", got, want)
	}
}

// TestToolbarFormattingRecordsARealUndoPoint proves task #107 Phase
// 20's own extension to WireToolbarFormatting: a real toolbar click
// doesn't just mutate doc.Doc, it also calls doc.RecordUndoPoint (the
// same real *model.UndoState WireToolbarUndoRedo's own Undo/Redo
// buttons already read), so a real Undo click afterward genuinely
// reverts a toolbar-driven edit -- not just typing (interact_test.go's
// own TestUndoRevertsARealKeystroke).
func TestToolbarFormattingRecordsARealUndoPoint(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-undo-formatting")
	doc.Doc.ResetCursorTo(0)
	doc.Doc.MoveCursor(5, true)
	time.Sleep(750 * time.Millisecond) // past undoCoalesceWindow, see doc_test.go

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-bold") {
		t.Fatal(`Click("toolbar-bold"): no clickable registered for that id after the first Layout`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if !doc.Doc.FmtAt(0).Bold {
		t.Fatal("after clicking Bold, the selection's own first character isn't bold")
	}

	if !doc.Undo() {
		t.Fatal("Undo() returned false -- expected the real Bold click to have recorded a real undo point")
	}
	if doc.Doc.FmtAt(0).Bold {
		t.Fatal("after Undo, the selection is still bold -- want the toolbar click reverted")
	}
}

// TestToolbarFormattingSetsRealMixedRatioColumnWidths proves task #107
// Phase 56's own "toolbar-columns-2-1"/"toolbar-columns-1-2" addition:
// a real click sets the cursor's own block's real
// BlockMeta.ColumnWidths through model.Document.SetColumnWidths --
// this doc comment's own earlier claim (that these needed Design-mode
// frame rendering to be visible) turned out to be stale, the same
// existing multi-column layout pipeline
// TestToolbarFormattingSetsRealBlockAlignmentAndColumnCount's own
// "toolbar-columns-3" click already renders correctly.
func TestToolbarFormattingSetsRealMixedRatioColumnWidths(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-columns-ratio")
	doc.Doc.ResetCursorTo(0)

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-columns-2-1") {
		t.Fatal(`Click("toolbar-columns-2-1"): no clickable registered for that id`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if got := doc.Doc.Blocks[0].ColumnWidths; len(got) != 2 || got[0] != 2 || got[1] != 1 {
		t.Fatalf("after clicking the 2:1 column button, Blocks[0].ColumnWidths = %v, want [2 1]", got)
	}

	if !renderer.Click("toolbar-columns-1-2") {
		t.Fatal(`Click("toolbar-columns-1-2"): no clickable registered for that id`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if got := doc.Doc.Blocks[0].ColumnWidths; len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("after clicking the 1:2 column button, Blocks[0].ColumnWidths = %v, want [1 2]", got)
	}
}

// TestToolbarFormattingAppliesRealStyleFromAPick proves task #107
// Phase 56's own "toolbar-style" addition: picking a real "Heading 1"
// option sets the cursor's own block's real StyleName through
// model.Document.SetBlockStyle -- the same open-trigger-then-click-a-
// row mechanism TestToolbarFormattingAppliesRealFontSizeFromAPick
// already established.
func TestToolbarFormattingAppliesRealStyleFromAPick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-style")
	doc.Doc.ResetCursorTo(0)

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-style") {
		t.Fatal(`Click("toolbar-style"): no clickable registered for that id`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	rowKey := "toolbar-style\x00" + "Heading 1"
	if !renderer.Click(rowKey) {
		t.Fatalf(`Click(%q): no clickable registered for the "Heading 1" option row`, rowKey)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if got, want := doc.Doc.Blocks[0].StyleName, "Heading 1"; got != want {
		t.Fatalf("after picking style %q, Blocks[0].StyleName = %q, want %q", want, got, want)
	}
}

// TestToolbarFormattingAppliesRealPageSizeFromAPick proves task #107
// Phase 56's own "toolbar-pagesize" addition: picking "A4" sets the
// real document-wide PageSize through model.Document.SetPageSize.
func TestToolbarFormattingAppliesRealPageSizeFromAPick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-pagesize")

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-pagesize") {
		t.Fatal(`Click("toolbar-pagesize"): no clickable registered for that id`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	rowKey := "toolbar-pagesize\x00" + "a4"
	if !renderer.Click(rowKey) {
		t.Fatalf(`Click(%q): no clickable registered for the "a4" option row`, rowKey)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if got, want := doc.Doc.PageSize, "a4"; got != want {
		t.Fatalf("after picking A4, doc.Doc.PageSize = %q, want %q", got, want)
	}
}

// TestToolbarFormattingAppliesRealImageFloatAndWrapFromAPick proves
// task #107 Phase 56's own "toolbar-float"/"toolbar-wrap" additions:
// with the cursor on a real image block (model.Document.InsertImage,
// the same real image-block-authoring path render_document_test.go's
// own image tests already use), picking "Right" and "Wrap: Contour"
// set that block's real ImageFloat/WrapContour fields through
// model.Document.SetImageFloat/SetImageWrapContour.
func TestToolbarFormattingAppliesRealImageFloatAndWrapFromAPick(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-imagefloat")
	doc.Doc.SelectAll()
	doc.Doc.Delete()
	src := testPNGDataURL(t, 40, 30, color.NRGBA{G: 255, A: 255})
	doc.Doc.InsertImage(src, 40, 30)
	doc.Doc.Cursor, doc.Doc.Anchor = 0, 0 // onto the real image block itself

	canvas := NewGioCanvas(th.Shaper)
	WireToolbarFormatting(renderer, doc, canvas, &PromptState{})

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-float") {
		t.Fatal(`Click("toolbar-float"): no clickable registered for that id`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	rowKey := "toolbar-float\x00" + "right"
	if !renderer.Click(rowKey) {
		t.Fatalf(`Click(%q): no clickable registered for the "right" option row`, rowKey)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if got, want := doc.Doc.Blocks[0].ImageFloat, model.FloatRight; got != want {
		t.Fatalf("after picking Right float, Blocks[0].ImageFloat = %v, want %v", got, want)
	}

	if !renderer.Click("toolbar-wrap") {
		t.Fatal(`Click("toolbar-wrap"): no clickable registered for that id`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	rowKey = "toolbar-wrap\x00" + "contour"
	if !renderer.Click(rowKey) {
		t.Fatalf(`Click(%q): no clickable registered for the "contour" option row`, rowKey)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	if !doc.Doc.Blocks[0].WrapContour {
		t.Fatal("after picking Wrap: Contour, Blocks[0].WrapContour = false, want true")
	}
}

// TestToolbarPageSizeCustomOptionOpensChainedPrompt proves task #107
// Phase 64's own real gap closure: picking "Custom…" through the real
// Toolbar's own "toolbar-pagesize" select, routed through
// WireToolbarFormatting (not a direct OpenCustomPageSizePrompt call),
// opens the real chained prompt asking for a custom width -- and,
// unlike every other value-change case in this file, does *not* itself
// record an undo point yet (SetCustomPageSize isn't called until both
// prompts are answered), proving the "toolbar-pagesize" case's own
// early return before the switch's trailing doc.RecordUndoPoint()
// actually fires.
func TestToolbarPageSizeCustomOptionOpensChainedPrompt(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	doc := NewDocState("test-toolbar-pagesize-custom")
	before := len(doc.History())

	canvas := NewGioCanvas(th.Shaper)
	ps := &PromptState{}
	WireToolbarFormatting(renderer, doc, canvas, ps)

	var router input.Router
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !renderer.Click("toolbar-pagesize") {
		t.Fatal(`Click("toolbar-pagesize"): no clickable registered for that id`)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)
	rowKey := "toolbar-pagesize\x00" + "custom"
	if !renderer.Click(rowKey) {
		t.Fatalf(`Click(%q): no clickable registered for the "custom" option row`, rowKey)
	}
	toolbarFormattingFrame(t, w, renderer, th, &router)

	if !ps.Visible() {
		t.Fatal("picking \"Custom…\" didn't open the real prompt")
	}
	if ps.Title != "Custom page width (inches)" {
		t.Fatalf("ps.Title = %q, want the real custom-width prompt title", ps.Title)
	}
	if len(doc.History()) != before {
		t.Fatalf("History() grew just from opening the prompt, want unchanged (%d -> %d) -- an undo point shouldn't be recorded before the user answers anything", before, len(doc.History()))
	}
}

// TestOpenCustomPageSizePromptSetsCustomSizeOnBothValidAnswers proves
// OpenCustomPageSizePrompt's own real chained mechanism end to end:
// answering the width prompt with a valid number opens the height
// prompt (not a separate, second real user action -- the same
// automatic chaining editor/viewport.go's own nested promptText calls
// establish), and answering that sets the document's own real
// PageW/PageH (in px-at-96dpi, converted from the inches the user
// typed) and records a real undo point. Undo() reverting it (not just
// a History() length delta) is what actually proves the undo point
// landed -- the same reasoning
// TestOpenExplodePromptCallsExplodeColumnAndRecordsUndoOnValidAnswer's
// own doc comment gives for preferring Undo() over a length check.
func TestOpenCustomPageSizePromptSetsCustomSizeOnBothValidAnswers(t *testing.T) {
	r := goxgio.New()
	ps := &PromptState{}
	doc := NewDocState("custom-pagesize-prompt-test")

	OpenCustomPageSizePrompt(r, ps, doc)
	if !ps.Visible() {
		t.Fatal("OpenCustomPageSizePrompt didn't open the width prompt")
	}
	if ps.Value != "8.5" {
		t.Fatalf("ps.Value = %q, want default \"8.5\"", ps.Value)
	}

	promptRespond(ps, "10", true)
	if !ps.Visible() {
		t.Fatal("answering the width prompt with \"10\" didn't chain into the height prompt")
	}
	if ps.Title != "Custom page height (inches)" {
		t.Fatalf("ps.Title = %q, want the real custom-height prompt title", ps.Title)
	}
	if ps.Value != "11" {
		t.Fatalf("ps.Value = %q, want default \"11\"", ps.Value)
	}

	promptRespond(ps, "12", true)

	gotW, gotH := doc.Doc.PageDimensions()
	if wantW, wantH := 10*96.0, 12*96.0; gotW != wantW || gotH != wantH {
		t.Fatalf("PageDimensions() after answering 10in/12in = (%v, %v), want (%v, %v)", gotW, gotH, wantW, wantH)
	}

	if !doc.Undo() {
		t.Fatal("Undo() = false, want the custom page size's own real undo point to be there")
	}
	afterW, afterH := doc.Doc.PageDimensions()
	if afterW == 10*96.0 && afterH == 12*96.0 {
		t.Fatal("PageDimensions() after Undo() is still the custom 10in/12in size -- it was never actually recorded as an undo point")
	}
}

// TestOpenCustomPageSizePromptCancelledWidthNeverOpensHeightOrMutates
// proves Cancel/Escape on the width prompt (promptRespond(ps, "", false))
// closes the whole flow outright -- no height prompt, no document
// mutation, no undo point -- mirroring promptText's own onSubmit(_,
// false) contract every real caller already relies on (see
// TestOpenExplodePromptCancelledAnswerDoesNotMutateOrRecordUndo's own
// identical proof for the Explode prompt).
func TestOpenCustomPageSizePromptCancelledWidthNeverOpensHeightOrMutates(t *testing.T) {
	r := goxgio.New()
	ps := &PromptState{}
	doc := NewDocState("custom-pagesize-cancel-width-test")
	wantW, wantH := doc.Doc.PageDimensions()
	before := len(doc.History())

	OpenCustomPageSizePrompt(r, ps, doc)
	promptRespond(ps, "", false)

	if ps.Visible() {
		t.Fatal("cancelling the width prompt left a prompt open -- the height prompt shouldn't have opened at all")
	}
	gotW, gotH := doc.Doc.PageDimensions()
	if gotW != wantW || gotH != wantH {
		t.Fatalf("PageDimensions() after cancelling width = (%v, %v), want unchanged (%v, %v)", gotW, gotH, wantW, wantH)
	}
	if len(doc.History()) != before {
		t.Fatalf("History() grew after cancelling width, want unchanged (%d -> %d)", before, len(doc.History()))
	}
}

// TestOpenCustomPageSizePromptBadWidthNeverOpensHeight proves a
// non-numeric/non-positive width answer is treated the same as an
// outright Cancel -- silently stopping the chain rather than opening
// the height prompt against a nonsensical width, mirroring
// editor/viewport.go's own identical `errW != nil || w <= 0` guard.
func TestOpenCustomPageSizePromptBadWidthNeverOpensHeight(t *testing.T) {
	r := goxgio.New()
	ps := &PromptState{}
	doc := NewDocState("custom-pagesize-bad-width-test")

	OpenCustomPageSizePrompt(r, ps, doc)
	promptRespond(ps, "not a number", true)

	if ps.Visible() {
		t.Fatal("a non-numeric width answer opened another prompt -- it should have stopped the chain instead")
	}
}

// TestOpenCustomPageSizePromptCancelledHeightNeverMutates proves
// cancelling the *second* prompt (after a valid width answer already
// chained into it) still leaves the document completely untouched --
// SetCustomPageSize is only ever reached once both real answers are
// in hand, never on a partial chain.
func TestOpenCustomPageSizePromptCancelledHeightNeverMutates(t *testing.T) {
	r := goxgio.New()
	ps := &PromptState{}
	doc := NewDocState("custom-pagesize-cancel-height-test")
	wantW, wantH := doc.Doc.PageDimensions()
	before := len(doc.History())

	OpenCustomPageSizePrompt(r, ps, doc)
	promptRespond(ps, "10", true)
	if !ps.Visible() {
		t.Fatal("test bug: height prompt never opened after a valid width answer")
	}
	promptRespond(ps, "", false)

	gotW, gotH := doc.Doc.PageDimensions()
	if gotW != wantW || gotH != wantH {
		t.Fatalf("PageDimensions() after cancelling height = (%v, %v), want unchanged (%v, %v)", gotW, gotH, wantW, wantH)
	}
	if len(doc.History()) != before {
		t.Fatalf("History() grew after cancelling height, want unchanged (%d -> %d)", before, len(doc.History()))
	}
}

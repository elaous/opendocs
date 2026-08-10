package native

import (
	"bytes"
	"image"
	"strings"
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

// TestUpdateCommentHoverShowsRealCommentTextNearCommentedChar proves
// updateCommentHover's own real hit-test/proximity logic directly (no
// GPU/router involved): hovering right over a real commented
// character shows that comment's own real text; hovering somewhere
// far away hides it again -- mirrors OnMouseMove's own real
// CommentAt/pointerNearChar/commentTextByID sequence.
func TestUpdateCommentHoverShowsRealCommentTextNearCommentedChar(t *testing.T) {
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("hover-comment-test")
	d.SelectAll()
	d.Delete()
	d.Insert("Hello native world")
	d.Anchor, d.Cursor = 6, 12 // "native"
	d.AddComment("needs review", commentAuthorName)
	lay := model.LayoutDocument(canvas, d)

	mid := lay.Chars[9] // well inside "native"
	updateCommentHover(canvas, d, lay, mid.X, mid.Y)
	if !canvas.input.commentPreview.Visible {
		t.Fatal("commentPreview.Visible = false hovering right over commented text, want true")
	}
	if canvas.input.commentPreview.Text != "needs review" {
		t.Fatalf("commentPreview.Text = %q, want %q", canvas.input.commentPreview.Text, "needs review")
	}

	updateCommentHover(canvas, d, lay, mid.X, mid.Y+1000)
	if canvas.input.commentPreview.Visible {
		t.Fatal("commentPreview.Visible = true hovering far from any real text, want false")
	}
}

// TestPointerNearCharRejectsFarAwayPositions proves pointerNearChar's
// own real proximity gate (task #222's own reasoning, ported
// verbatim): a position on the very same row but well outside the
// row's own real horizontal extent (past its own 20px pad) is
// rejected, the same "not just HitTest's own always-snaps-somewhere
// idx" rigor commentTextByID's own real web-build caller depends on.
func TestPointerNearCharRejectsFarAwayPositions(t *testing.T) {
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("hover-proximity-test")
	d.Insert("Hi")
	lay := model.LayoutDocument(canvas, d)

	cl := lay.Chars[0]
	if !pointerNearChar(lay, d, 0, cl.X, cl.Y) {
		t.Fatal("pointerNearChar at the real character's own position = false, want true")
	}
	if pointerNearChar(lay, d, 0, cl.X+5000, cl.Y) {
		t.Fatal("pointerNearChar 5000px away on the same row = true, want false")
	}
	if pointerNearChar(lay, d, -1, cl.X, cl.Y) {
		t.Fatal("pointerNearChar(idx=-1) = true, want false (out of range)")
	}
}

// TestUpdateLinkHoverShowsRealHrefNearLinkedChar proves
// updateLinkHover's own real hit-test/proximity logic directly --
// mirrors TestUpdateCommentHoverShowsRealCommentTextNearCommentedChar's
// own shape exactly, for a real Link-styled run (model.Document.
// InsertLink) instead of a real comment.
func TestUpdateLinkHoverShowsRealHrefNearLinkedChar(t *testing.T) {
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("hover-link-test")
	d.SelectAll()
	d.Delete()
	d.Insert("Hello native world")
	d.Anchor, d.Cursor = 6, 12 // "native"
	d.InsertLink("native", "https://example.com")
	lay := model.LayoutDocument(canvas, d)

	mid := lay.Chars[9] // well inside "native"
	updateLinkHover(canvas, d, lay, mid.X, mid.Y)
	if !canvas.input.linkPreview.Visible {
		t.Fatal("linkPreview.Visible = false hovering right over linked text, want true")
	}
	if canvas.input.linkPreview.Text != "https://example.com" {
		t.Fatalf("linkPreview.Text = %q, want %q", canvas.input.linkPreview.Text, "https://example.com")
	}

	updateLinkHover(canvas, d, lay, mid.X, mid.Y+1000)
	if canvas.input.linkPreview.Visible {
		t.Fatal("linkPreview.Visible = true hovering far from any real text, want false")
	}
}

// TestSpellGrammarPreviewAtReturnsMisspelledSuggestion proves
// spellGrammarPreviewAt's own real spellcheck half: a real misspelled
// word (against model.DictFor("en"), the same real embedded dictionary
// render_document_test.go's own squiggle test already uses) returns a
// suggestion-carrying tooltip string with no "(Tab to fix)" suffix --
// see that function's own doc comment for why omitting it is
// deliberate, not an oversight.
func TestSpellGrammarPreviewAtReturnsMisspelledSuggestion(t *testing.T) {
	dict, ok := model.DictFor("en")
	if !ok {
		t.Fatal(`model.DictFor("en") returned ok=false`)
	}
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	canvas.SetSpellCheck(dict, nil)
	d := model.NewDocumentWithReplica("hover-spell-test")
	d.Insert("wrold") // a real one-edit-distance misspelling of "world"

	text, ok := spellGrammarPreviewAt(canvas, d, 2)
	if !ok {
		t.Fatal("spellGrammarPreviewAt(2) ok = false, want true (inside the misspelled word)")
	}
	if !strings.Contains(text, "Misspelled") || !strings.Contains(text, "did you mean") {
		t.Fatalf("spellGrammarPreviewAt text = %q, want it to mention Misspelled and a real suggestion", text)
	}
	if strings.Contains(text, "Tab to fix") {
		t.Fatalf("spellGrammarPreviewAt text = %q, want no \"Tab to fix\" -- native has no Tab-to-fix action", text)
	}
}

// TestSpellGrammarPreviewAtReturnsGrammarIssueMessage proves
// spellGrammarPreviewAt's own real grammar half: a real repeated-word
// issue (model.GrammarCheckRanges' own repeatedWordIssues, via
// canvas.SetGrammarCheck(true, nil)) returns its own message plus a
// real describeGrammarFix suggestion.
func TestSpellGrammarPreviewAtReturnsGrammarIssueMessage(t *testing.T) {
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	canvas.SetGrammarCheck(true, nil)
	d := model.NewDocumentWithReplica("hover-grammar-test")
	d.Insert("the the cat sat")

	text, ok := spellGrammarPreviewAt(canvas, d, 5) // inside the second "the"
	if !ok {
		t.Fatal("spellGrammarPreviewAt(5) ok = false, want true (a real repeated-word issue)")
	}
	if !strings.Contains(text, "Repeated word") {
		t.Fatalf("spellGrammarPreviewAt text = %q, want it to mention \"Repeated word\"", text)
	}
}

// TestUpdateSpellGrammarHoverShowsPreviewNearFlaggedSpan proves
// updateSpellGrammarHover's own real hit-test/proximity logic --
// mirrors TestUpdateCommentHoverShowsRealCommentTextNearCommentedChar's
// own shape, checked against idx itself (not idx-1, unlike Comment/
// Link), matching spellGrammarPreviewAt's own [lo, hi] span check.
func TestUpdateSpellGrammarHoverShowsPreviewNearFlaggedSpan(t *testing.T) {
	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	canvas.SetGrammarCheck(true, nil)
	d := model.NewDocumentWithReplica("hover-spellgrammar-update-test")
	d.Insert("the the cat sat")
	lay := model.LayoutDocument(canvas, d)

	mid := lay.Chars[5] // inside the second "the"
	updateSpellGrammarHover(canvas, d, lay, mid.X, mid.Y)
	if !canvas.input.spellGrammarPreview.Visible {
		t.Fatal("spellGrammarPreview.Visible = false hovering right over a flagged span, want true")
	}

	updateSpellGrammarHover(canvas, d, lay, mid.X, mid.Y+1000)
	if canvas.input.spellGrammarPreview.Visible {
		t.Fatal("spellGrammarPreview.Visible = true hovering far from any real text, want false")
	}
}

// commentHoverFrame mirrors interact_design_test.go's own
// designInteractFrame: a real headless-GPU frame driving
// RenderDocument/HandleDocumentInput through a real input.Router, so a
// queued pointer.Event actually reaches interact.go's own real
// pointer.Filter{Kinds: pointer.Move|pointer.Leave} registration, not
// a direct function call.
func commentHoverFrame(t *testing.T, w *headless.Window, router *input.Router, canvas *GioCanvas, d *model.Document) *model.Layout {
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
	HandleDocumentInput(gtx, canvas, d, lay, size, 0, contentH, nil, nil)
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
	return lay
}

// TestCommentHoverTooltipShowsThroughRealPointerMoveAndHidesOnLeave
// proves the whole path end to end through a real Gio pointer.Move
// event (not a direct updateCommentHover call): moving the pointer
// (with no button held -- Kind: pointer.Move, the identical event
// dragTo's own doc comment already builds, just never preceded by a
// real Press here, so the router never rewrites it to Drag) over real
// commented text shows the tooltip and paints real ink;
// a real pointer.Leave hides it again.
func TestCommentHoverTooltipShowsThroughRealPointerMoveAndHidesOnLeave(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("hover-router-test")
	d.SelectAll()
	d.Delete()
	d.Insert("Hello native world")
	d.Anchor, d.Cursor = 6, 12 // "native"
	d.AddComment("needs review", commentAuthorName)
	d.Cursor, d.Anchor = 0, 0 // clear the selection so it doesn't obscure the row

	var router input.Router
	lay := commentHoverFrame(t, w, &router, canvas, d)
	mid := lay.Chars[9]

	router.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Point{X: float32(mid.X), Y: float32(mid.Y)}, Source: pointer.Mouse})
	commentHoverFrame(t, w, &router, canvas, d)

	if !canvas.input.commentPreview.Visible {
		t.Fatal("commentPreview.Visible = false after a real pointer.Move over commented text, want true")
	}

	// RenderDocument (drawCommentPreview included) paints *before*
	// HandleDocumentInput processes this frame's own queued pointer
	// event -- the identical one-frame lag interact.go's own scrollY
	// update already discloses ("updated here ... rather than before
	// ... imperceptible" for a real, continuously-repainting window,
	// but very much visible when a test takes exactly one screenshot
	// per real frame call). The commentPreview.Visible check just
	// above already confirms the state updated during the call above;
	// one more real frame (no new event queued) is what actually
	// paints it, matching what a second real repaint would show on
	// screen a moment later.
	commentHoverFrame(t, w, &router, canvas, d)

	img := image.NewRGBA(image.Rect(0, 0, 900, 700))
	if err := w.Screenshot(img); err != nil {
		t.Fatalf("Screenshot: %v", err)
	}
	found := false
	for y := 0; y < 700 && !found; y++ {
		for x := 0; x < 900; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 == 209 && g>>8 == 213 && b>>8 == 219 { // commentPreviewBorder
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no comment-preview-border-colored pixel found -- drawCommentPreview isn't reaching the canvas")
	}

	router.Queue(pointer.Event{Kind: pointer.Leave, Source: pointer.Mouse})
	commentHoverFrame(t, w, &router, canvas, d)

	if canvas.input.commentPreview.Visible {
		t.Fatal("commentPreview.Visible = true after a real pointer.Leave, want false")
	}
	commentHoverFrame(t, w, &router, canvas, d) // same one-frame-lag reasoning as above

	afterLeave := image.NewRGBA(image.Rect(0, 0, 900, 700))
	if err := w.Screenshot(afterLeave); err != nil {
		t.Fatalf("Screenshot: %v", err)
	}
	if bytes.Equal(img.Pix, afterLeave.Pix) {
		t.Fatal("frame after pointer.Leave painted identically to the hovering frame -- the tooltip isn't actually being hidden")
	}
}

// TestLinkHoverTooltipShowsThroughRealPointerMove proves task #107
// Phase 58's own real wiring end to end through a real Gio
// pointer.Move event (not a direct updateLinkHover call) -- mirrors
// TestCommentHoverTooltipShowsThroughRealPointerMoveAndHidesOnLeave's
// own shape for the new Link tooltip, confirming interact.go's own
// pointer.Event case actually calls updateLinkHover (not just
// updateCommentHover) and that drawHoverTooltip (this package's own
// shared drawing routine, reused unmodified from Phase 50) paints it.
func TestLinkHoverTooltipShowsThroughRealPointerMove(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("hover-link-router-test")
	d.SelectAll()
	d.Delete()
	d.Insert("Hello native world")
	d.Anchor, d.Cursor = 6, 12 // "native"
	d.InsertLink("native", "https://example.com")
	d.Cursor, d.Anchor = 0, 0 // clear the selection so it doesn't obscure the row

	var router input.Router
	lay := commentHoverFrame(t, w, &router, canvas, d)
	mid := lay.Chars[9]

	router.Queue(pointer.Event{Kind: pointer.Move, Position: f32.Point{X: float32(mid.X), Y: float32(mid.Y)}, Source: pointer.Mouse})
	commentHoverFrame(t, w, &router, canvas, d)

	if !canvas.input.linkPreview.Visible {
		t.Fatal("linkPreview.Visible = false after a real pointer.Move over linked text, want true")
	}

	// One-frame paint lag, same reasoning
	// TestCommentHoverTooltipShowsThroughRealPointerMoveAndHidesOnLeave's
	// own comment already gives.
	commentHoverFrame(t, w, &router, canvas, d)

	img := image.NewRGBA(image.Rect(0, 0, 900, 700))
	if err := w.Screenshot(img); err != nil {
		t.Fatalf("Screenshot: %v", err)
	}
	found := false
	for y := 0; y < 700 && !found; y++ {
		for x := 0; x < 900; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 == 209 && g>>8 == 213 && b>>8 == 219 { // commentPreviewBorder, reused for every hover tooltip
				found = true
				break
			}
		}
	}
	if !found {
		t.Error("no hover-tooltip-border-colored pixel found -- drawHoverTooltip isn't reaching the canvas for linkPreview")
	}
}

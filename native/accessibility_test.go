package native

import (
	"image"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/model"
)

// findEditorNode walks tree looking for the first node whose own Class
// is semantic.Editor -- RenderDocumentWidget's own real semantic node
// for the document canvas (see that function's own doc comment), the
// only Editor-class node either test in this file ever produces.
func findEditorNode(tree []input.SemanticNode) (input.SemanticNode, bool) {
	for _, n := range tree {
		if n.Desc.Class == semantic.Editor {
			return n, true
		}
		if found, ok := findEditorNode(n.Children); ok {
			return found, ok
		}
	}
	return input.SemanticNode{}, false
}

// documentWidgetFrame lays out RenderDocumentWidget(canvas, d, nil)
// through a real input.Router and headless GPU window -- the same
// production closure cmd/native/main.go actually mounts, not a direct
// RenderDocument call the way render_document_test.go's own paint-only
// tests use (those never push the outer clip.Rect this phase's own
// semantic ops attach to).
func documentWidgetFrame(t *testing.T, w *headless.Window, router *input.Router, canvas *GioCanvas, d *model.Document) {
	t.Helper()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 700)},
	}
	RenderDocumentWidget(canvas, d, nil, nil)(gtx)
	router.Frame(gtx.Ops)
	if err := w.Frame(&ops); err != nil {
		t.Fatalf("Frame: %v", err)
	}
}

// TestRenderDocumentWidgetExposesRealSemanticEditorLabel proves task
// #107 Phase 41's own accessibility gap is actually closed, not just
// that the ops compile: RenderDocumentWidget's own real frame produces
// a real Gio semantic tree (input.Router.AppendSemantics, the same
// public API gioui.org/io/input's own semantic_test.go exercises)
// containing a node of Class semantic.Editor whose Label is exactly
// model.Document.DescribeCursorContext's own current result -- and
// that the label genuinely tracks a real cursor move, not a frozen
// string computed once. Before this phase, the document canvas
// produced zero semantic nodes at all (it's raw GioCanvas painting,
// no widget tree), so a docless AppendSemantics tree here would have
// been the pre-Phase-41 baseline.
func TestRenderDocumentWidgetExposesRealSemanticEditorLabel(t *testing.T) {
	w, err := headless.NewWindow(900, 700)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	canvas := NewGioCanvas(th.Shaper)
	d := model.NewDocumentWithReplica("a11y-editor-label-test")
	d.Insert("Hello, screen reader!")
	d.Cursor, d.Anchor = 0, 0

	var router input.Router
	documentWidgetFrame(t, w, &router, canvas, d)

	tree := router.AppendSemantics(nil)
	node, ok := findEditorNode(tree)
	if !ok {
		t.Fatal("no semantic.Editor node found in the real semantic tree -- RenderDocumentWidget's own accessibility wiring never fired")
	}
	wantBefore := d.DescribeCursorContext()
	if node.Desc.Label != wantBefore {
		t.Fatalf("semantic Editor node Label = %q, want %q (d.DescribeCursorContext())", node.Desc.Label, wantBefore)
	}

	// Move the cursor to the end and select back to the start -- a real
	// selection changes DescribeCursorContext's own result from a
	// block-text summary to a "N characters selected: ..." one (see
	// editor/model/a11y.go), so this also proves the label isn't just
	// coincidentally right for a collapsed cursor.
	d.Cursor = d.Len()
	d.Anchor = 0
	documentWidgetFrame(t, w, &router, canvas, d)

	tree = router.AppendSemantics(nil)
	node, ok = findEditorNode(tree)
	if !ok {
		t.Fatal("no semantic.Editor node found after a real selection change")
	}
	wantAfter := d.DescribeCursorContext()
	if wantAfter == wantBefore {
		t.Fatal("test bug: DescribeCursorContext didn't actually change after selecting the whole document")
	}
	if node.Desc.Label != wantAfter {
		t.Fatalf("semantic Editor node Label = %q, want %q (updated d.DescribeCursorContext() after a real selection)", node.Desc.Label, wantAfter)
	}
}

// TestGoxgioPanelsAlreadyExposeRealSemanticsForFree proves a claim this
// phase's own ROADMAP.md/MOBILE.md writeups make but don't otherwise
// verify directly: every real editor/ui panel mounted through
// goxgio.Renderer already carries a real Gio semantic tree today, no
// accessibility-specific work of native's own needed, purely because
// goxgio renders every button through Gio's own material.Button/
// material.ButtonLayoutStyle, and those already call
// semantic.Button.Add internally (gioui.org/widget/material's own
// button.go) -- true before this phase touched anything. Toolbar's own
// buttons are overwhelmingly icon buttons (iconBtn, real icon +
// usually-empty visible text), so this checks for either a real Label
// (a button with real visible text, e.g. a plain btn()) or a real
// Description (an icon button's own accessible name, sourced from its
// "title"/"aria-label" attribute via goxgio's own accessibleNameOf --
// this phase's own gojiberry/goxgio fix, closing a real gap where an
// icon button's accessible name was silently "" the same way its own
// icon glyph was silently unpainted, both symptoms of the same
// textOf-only layoutButton path this phase replaced for buttons with
// real element children). Renders the real Toolbar() component (every
// other panel test in this package already establishes goxgio renders
// arbitrary editor/ui components the same way) through the actual
// production goxgio.Renderer.Layout call path, not a synthetic ops.Ops
// built by hand.
func TestGoxgioPanelsAlreadyExposeRealSemanticsForFree(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()

	var router input.Router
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

	tree := router.AppendSemantics(nil)
	var foundNamedButton bool
	var walk func(nodes []input.SemanticNode)
	walk = func(nodes []input.SemanticNode) {
		for _, n := range nodes {
			if n.Desc.Class == semantic.Button && (n.Desc.Label != "" || n.Desc.Description != "") {
				foundNamedButton = true
			}
			walk(n.Children)
		}
	}
	walk(tree)
	if !foundNamedButton {
		t.Fatal("no semantic.Button node with a real Label or Description found in Toolbar's own real semantic tree -- material.Button's own free accessibility coverage (or this phase's own goxgio icon-button accessible-name fix) regressed")
	}
}

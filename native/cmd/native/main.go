// Command native mounts ToolbarNode() and OutlinePanelNode() -- the
// exact nodes render_test.go's own headless GPU tests already prove
// paint correctly -- into a real native Gio window, the way
// gio-counter-demo's own main.go mounts shared.Counter. Run it on a
// machine with a display:
//
//	go run ./cmd/native
//
// The toolbar's "Document outline" button (id "toolbar-outline") and
// the panel's own close button (id "outline-close") are wired via
// native.WireToolbarOutlineButton/WireOutlinePanelClose to actually
// open and hide the panel -- Phase 11's proof that OutlinePanel can be
// reopened using the toolbar's own real trigger, not a synthetic
// native-only button, closing the gap every earlier phase's own "not
// yet done" section flagged. The vertical stacking of toolbar-above-
// panel below is native's own layout choice (there's no .gox source
// for "how do these two panels relate on screen" to mirror -- the web
// build positions #outline-panel via CSS, which native has no
// equivalent of).
//
// Undo/Redo (native.WireToolbarUndoRedo) are wired to native.DocState's
// own real Undo/Redo methods -- a real *model.Document with a real
// *model.UndoState behind it (doc.go), seeded with one real edit at
// startup so there's something genuine to revert on the very first
// click. This is native's first real application behavior, not just
// proof a click's own plumbing fires -- see doc.go's own doc comment
// for how closely it mirrors editor/undo.go's real browser-side glue.
// A native-only status line (not part of any real .gox component)
// renders the document's own live text below the two real panels, so
// the effect of a real Undo/Redo is actually visible on screen.
//
// Below that, native.RenderDocumentWidget paints the same DocState's
// document as a real page (gray backdrop, white page rect, every real
// character's own real glyph) through native.GioCanvas -- a real
// gioui.org/text.Shaper-backed canvas satisfying model.TextMeasurer,
// driving the exact same model.LayoutDocument/model.FontFor math the
// real web build's own redrawImpl uses (see canvas.go/
// render_document.go's own doc comments for the fuller design and what
// redrawImpl-only extras -- cursor, selection, spellcheck squiggles,
// comments, images -- stay explicitly out of scope here).
//
// Beyond that, this is still narrow: two mounted real editor/ui
// components, four wired controls, no other panels, no cursor/
// selection/editing on the canvas itself (it only ever shows
// DocState's own document, read-only). It exists so the module has a
// real entry point to grow from, not because this window is a usable
// app yet (see OnDesign/docs/ROADMAP.md, task #107).
package main

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/native"
	"github.com/elaous/gojiberry/goxgio"
)

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("OnDesign native (preview)"))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := material.NewTheme()
	renderer := goxgio.New()
	outlineVisible := true
	doc := native.NewDocState("native")
	canvas := native.NewGioCanvas(th.Shaper)

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			native.WireToolbarOutlineButton(renderer, func() { outlineVisible = true })
			native.WireOutlinePanelClose(renderer, func() { outlineVisible = false })
			native.WireToolbarUndoRedo(renderer,
				func() {
					if !doc.Undo() {
						log.Print("toolbar-undo clicked (nothing to undo)")
					}
				},
				func() {
					if !doc.Redo() {
						log.Print("toolbar-redo clicked (nothing to redo)")
					}
				},
			)
			layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return native.RenderToolbar(gtx, th, renderer)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !outlineVisible {
						return layout.Dimensions{}
					}
					return native.RenderOutlinePanel(gtx, th, renderer)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return doc.RenderStatusLine(gtx, th, renderer)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					// doc.Doc is read fresh every frame, not captured
					// once outside this loop: DocState.Undo/Redo replace
					// it wholesale with a new *model.Document (see
					// doc.go's own restoreSnapshot), so a stale captured
					// pointer would keep painting whatever document
					// existed before the most recent Undo/Redo.
					return native.RenderDocumentWidget(canvas, doc.Doc)(gtx)
				}),
			)
			e.Frame(gtx.Ops)
		}
	}
}

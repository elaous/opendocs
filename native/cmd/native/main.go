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
// Undo/Redo (native.WireToolbarUndoRedo) are wired to log lines rather
// than real undo/redo -- native has no document/history model of its
// own yet (that lives in editor/model, not editor/ui), so this is
// still just proof the buttons' own plumbing fires against the real
// toolbar, not real undo/redo behavior.
//
// Beyond that, this is still narrow: two mounted components, four
// wired controls, no other panels, no document-editing canvas. It
// exists so the module has a real entry point to grow from, not
// because this window is a usable app yet (see OnDesign/docs/
// ROADMAP.md, task #107).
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
				func() { log.Print("toolbar-undo clicked (no history model on native yet)") },
				func() { log.Print("toolbar-redo clicked (no history model on native yet)") },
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
			)
			e.Frame(gtx.Ops)
		}
	}
}

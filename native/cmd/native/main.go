// Command native mounts OutlinePanelNode() -- the exact node
// native.RenderOutlinePanel already proves paints correctly in
// render_test.go's headless GPU test -- into a real native Gio
// window, the way gio-counter-demo's own main.go mounts shared.Counter.
// Run it on a machine with a display:
//
//	go run ./cmd/native
//
// This is still Phase 4 scope (see OnDesign/docs/ROADMAP.md, task
// #107): one panel, no interactivity wired beyond what goxgio itself
// provides for a generic button. It exists so the module has a real
// entry point to grow from, not because this window is a usable app
// yet.
package main

import (
	"log"
	"os"

	"gioui.org/app"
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

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			renderer.Layout(gtx, th, native.OutlinePanelNode())
			e.Frame(gtx.Ops)
		}
	}
}

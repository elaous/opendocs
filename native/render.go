// Package native is the first genuine (not just proven-in-isolation)
// consumer of gojiberry/goxgio: it mounts real OnDesign editor/ui/
// *.gox components through goxgio.Renderer, proving the actual
// cross-repo wiring works end to end -- a real component, unmodified,
// rendering through a real Gio window -- not just that both pieces
// separately compile and pass their own tests.
//
// It's a separate Go module from the rest of OnDesign (mirroring
// OnDesign's own existing legacy/ module, which isolates a different
// dependency profile the same way), replace-ing both
// github.com/elaous/OnDesign (for editor/ui) and
// github.com/elaous/gojiberry/goxgio with local sibling checkouts, so
// gioui.org (and the cgo/EGL/Vulkan/X11/Wayland bindings that pulls
// in) never lands in OnDesign's own root go.mod -- every other
// OnDesign build (the real web/wasm app, Electron, CLI tools, ...)
// stays exactly as light as it already is. See gojiberry's own
// goxgio/README.md for how the renderer itself works, and OnDesign's
// docs/ROADMAP.md task #107 entry for the fuller mobile-backend
// design this is one increment of.
package native

import (
	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/ui"
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// OutlinePanelNode returns ui.OutlinePanel() -- OnDesign's own document
// outline/navigator panel, the smallest real panel in editor/ui (13
// lines: a close button, a heading, and an empty div main.gox itself
// populates with outline entries at runtime), completely unmodified.
// Deliberately narrow: the point isn't outline-panel functionality on
// native, it's proving zero changes to a real .gox component are
// needed for it to render through goxgio, the whole premise this
// cross-repo design rests on. Exposed separately from
// RenderOutlinePanel so a test (or another renderer entirely --
// gox.Render for a server-rendered HTML fallback, say) can drive the
// exact same node without going through Gio at all.
func OutlinePanelNode() gox.Node {
	return ui.OutlinePanel()
}

// RenderOutlinePanel lays out OutlinePanelNode() via r.
func RenderOutlinePanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, OutlinePanelNode())
}

// SpecialCharPanelNode returns ui.SpecialCharPanel() unmodified -- the
// special-character/symbol picker, chosen as the second real
// editor/ui component tried on native because, unlike OutlinePanel
// (div/button/h3 only), it exercises the two tags OutlinePanel never
// touched: a real <select> with an <option> (goxgio's own custom
// dropdown widget, the one tag with no widget/material equivalent)
// and an <input type="text"> (goxgio's editor-backed text field).
func SpecialCharPanelNode() gox.Node {
	return ui.SpecialCharPanel()
}

// RenderSpecialCharPanel lays out SpecialCharPanelNode() via r.
func RenderSpecialCharPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, SpecialCharPanelNode())
}

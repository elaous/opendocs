// marginspanel.go mounts ui.MarginsPanel() (task #85) with real
// open/save behavior: unlike every other panel in panels.go (a static
// NodeFunc proving goxgio's own tag coverage, nothing more), this one
// shows a real *DocState's own current resolved margins every time it
// opens and writes typed values back into a real model.Document on
// Save -- a direct port of editor/margins.go's own
// openMarginsPanel/saveMarginsPanel, calling the identical portable
// editor/model methods (Document.EffectiveMarginLeft/Top/Right/Bottom,
// Document.SetMargins) real wasm-only glue already called.
//
// This is the first native panel that needs a *fresh* value shown on
// every open, not just built once (HistoryPanel/FindPanel show live
// state too, but neither has a text input whose displayed value must
// be pushed in from outside): ui.MarginsPanel()'s own four <input
// type=number> fields carry no useful "value" attribute of their own
// (there's nothing to hardcode -- the real value is a live property of
// whichever document happens to be open), and goxgio's own layoutInput
// only ever seeds a widget.Editor's text once, at first creation, with
// no built-in way to re-seed it later. OpenMarginsPanel uses the new
// goxgio.Renderer.SetValue (gojiberry) for exactly this: pushing
// doc.Doc's own current resolved margins, in inches, into the four
// fields' real displayed text every time the panel opens -- the same
// "never show a stale value" rule openMarginsPanel's own doc comment
// states, and the reason SetValue was built (see its own doc comment
// in gojiberry/goxgio/render.go) rather than reusing Focus's
// already-laid-out-once requirement, which the very first open of this
// panel wouldn't yet satisfy.
package native

import (
	"strconv"

	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/ui"
)

// MarginsState holds the four margin fields' own raw typed text (in
// inches), captured live via "change" events the same way FindState
// captures Query/Replacement -- goxgio has no way to read a
// widget.Editor's current text back out except through the "change"
// event it already fires, so this is the native equivalent of reading
// ed.element(id).GetValue() at Save time the real web build's own
// saveMarginsPanel does.
type MarginsState struct {
	Left, Top, Right, Bottom string
}

// marginsPanelIDs pairs each of MarginsPanel's own four field ids with
// the MarginsState field it feeds, used by both OpenMarginsPanel (to
// push a fresh value into each) and WireMarginsPanel (to capture typed
// input back out) -- one table rather than four near-identical
// call-sites in each function.
var marginsPanelIDs = []struct {
	ID    string
	Field func(*MarginsState) *string
}{
	{"margins-left", func(ms *MarginsState) *string { return &ms.Left }},
	{"margins-top", func(ms *MarginsState) *string { return &ms.Top }},
	{"margins-right", func(ms *MarginsState) *string { return &ms.Right }},
	{"margins-bottom", func(ms *MarginsState) *string { return &ms.Bottom }},
}

// formatMargin mirrors editor/styleeditor.go's own formatNumber --
// reused here instead of imported since that one lives in package
// editor (wasm-only), and this is the only value this file needs
// formatted this way.
func formatMargin(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// parseMarginOr mirrors editor/styleeditor.go's own parseStyleNumberOr:
// an unparseable/blank field falls back to fallback (the margin's own
// current resolved value) rather than clobbering it with zero.
func parseMarginOr(s string, fallback float64) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fallback
	}
	return v
}

// OpenMarginsPanel mirrors openMarginsPanel exactly: reads doc.Doc's
// own current resolved margins (in inches), stores them in ms, and
// pushes each one into the real, already-or-not-yet-laid-out
// "margins-*" input via goxgio.Renderer.SetValue -- see this file's own
// package doc comment for why SetValue, not Focus's own laid-out-once
// mechanism, is what makes this work on the very first open too.
func OpenMarginsPanel(r *goxgio.Renderer, doc *DocState, ms *MarginsState) {
	ms.Left = formatMargin(model.PxToInches(doc.Doc.EffectiveMarginLeft()))
	ms.Top = formatMargin(model.PxToInches(doc.Doc.EffectiveMarginTop()))
	ms.Right = formatMargin(model.PxToInches(doc.Doc.EffectiveMarginRight()))
	ms.Bottom = formatMargin(model.PxToInches(doc.Doc.EffectiveMarginBottom()))
	for _, f := range marginsPanelIDs {
		r.SetValue(f.ID, *f.Field(ms))
	}
}

// RenderMarginsPanel lays out the real, unmodified ui.MarginsPanel()
// via r -- unlike FindPanelNode/HistoryPanelNode, MarginsPanel's own
// tree needs no rebuilding at all (its dynamic behavior is entirely in
// what SetValue pushes into already-existing widgets, not in the tree
// gox.Node itself), so there's no MarginsPanelNode of its own the way
// every other real panel in this thread has.
func RenderMarginsPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, ui.MarginsPanel())
}

// WireMarginsPanel wires every control inside MarginsPanel: the four
// fields as live "change" events into ms (mirrors the panel's own real
// <input>s carrying whatever the user last typed), Close (hides the
// panel via onClose, same split WireHistoryPanelClose/WireFindPanel
// already establish), and Save -- mirrors saveMarginsPanel exactly:
// parses each field with parseMarginOr's own current-value fallback,
// calls doc.Doc.SetMargins, then records a real undo point (the real
// web build's own ed.save() calls ed.recordUndoPoint() internally,
// confirmed by reading that method) before closing.
func WireMarginsPanel(r *goxgio.Renderer, doc *DocState, ms *MarginsState, onClose func()) {
	for _, f := range marginsPanelIDs {
		f := f
		r.On(f.ID, "change", func(e gox.Event) {
			*f.Field(ms) = gox.EventValue[string](e)
		})
	}

	r.On("margins-close", "click", func(gox.Event) { onClose() })

	r.On("margins-save", "click", func(gox.Event) {
		d := doc.Doc
		left := parseMarginOr(ms.Left, model.PxToInches(d.EffectiveMarginLeft()))
		top := parseMarginOr(ms.Top, model.PxToInches(d.EffectiveMarginTop()))
		right := parseMarginOr(ms.Right, model.PxToInches(d.EffectiveMarginRight()))
		bottom := parseMarginOr(ms.Bottom, model.PxToInches(d.EffectiveMarginBottom()))
		d.SetMargins(left, top, right, bottom)
		doc.RecordUndoPoint()
		onClose()
	})
}

// WireToolbarMarginsButton registers onOpen to fire when Toolbar's own
// "toolbar-margins" button is clicked, after a fresh OpenMarginsPanel
// call against doc -- mirrors WireToolbarFindButton's own "recompute
// fresh, then show" order.
func WireToolbarMarginsButton(r *goxgio.Renderer, doc *DocState, ms *MarginsState, onOpen func()) {
	r.On("toolbar-margins", "click", func(gox.Event) {
		OpenMarginsPanel(r, doc, ms)
		onOpen()
	})
}

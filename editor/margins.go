//go:build js && wasm

// margins.go is the browser-side half of task #85's margins editor:
// #margins-panel's own open/save wiring (marginsmodel.go's own pure
// logic -- the actual inch<->px conversion and per-document
// resolution). Every margin-aware rendering/layout/export call site
// (layout.go, frames.go, rendering.go's drawPages/drawPageElements,
// exportsnapshot.go/export/pdf.go) reads document.marginLeft()/marginTop()/
// marginRight()/marginBottom() instead of a fixed constant now -- see
// marginsmodel.go's own doc comment.
package editor

import "github.com/elaous/OnDesign/editor/model"

// wireMarginsPanel wires the toolbar's Margins button and the panel's
// own Close/Save controls.
func (ed *editor) wireMarginsPanel() {
	ed.on("toolbar-margins", "click", ed.openMarginsPanel)
	ed.on("margins-close", "click", func() {
		ed.element("margins-panel").ClassListAdd("hidden")
	})
	ed.on("margins-save", "click", ed.saveMarginsPanel)
}

// openMarginsPanel loads #margins-panel's own fields fresh from
// ed.doc every time it opens -- the same "never show a stale value"
// rule openSettingsPanel/openPageElementsPanel already take. Shown in
// inches (pxToInches), the panel's own unit -- always the *resolved*
// value (marginLeft(), not the raw MarginLeft override), so a
// document that's never touched a margin still shows the real 1in
// default it's actually laying out with, not a blank/zero field.
func (ed *editor) openMarginsPanel() {
	ed.element("margins-left").SetValue(formatNumber(model.PxToInches(ed.doc.EffectiveMarginLeft())))
	ed.element("margins-top").SetValue(formatNumber(model.PxToInches(ed.doc.EffectiveMarginTop())))
	ed.element("margins-right").SetValue(formatNumber(model.PxToInches(ed.doc.EffectiveMarginRight())))
	ed.element("margins-bottom").SetValue(formatNumber(model.PxToInches(ed.doc.EffectiveMarginBottom())))
	ed.element("margins-panel").ClassListRemove("hidden")
}

// saveMarginsPanel reads the form back into ed.doc via SetMargins,
// persists it, re-lays-out (a margin change reflows every page's own
// content, not just a redraw), and closes the panel -- the same shape
// savePageElementsPanel's own doc comment describes for a form with
// several fields saved together via one explicit button. An
// unparseable field (blank, non-numeric) falls back to the margin's
// own current resolved value (in inches) rather than clobbering it
// with a bogus one -- parseStyleNumberOr's own "a bad number field
// doesn't clobber a good value" rule, styleeditor.go, reused here
// rather than duplicated.
func (ed *editor) saveMarginsPanel() {
	left := parseStyleNumberOr("margins-left", ed, model.PxToInches(ed.doc.EffectiveMarginLeft()))
	top := parseStyleNumberOr("margins-top", ed, model.PxToInches(ed.doc.EffectiveMarginTop()))
	right := parseStyleNumberOr("margins-right", ed, model.PxToInches(ed.doc.EffectiveMarginRight()))
	bottom := parseStyleNumberOr("margins-bottom", ed, model.PxToInches(ed.doc.EffectiveMarginBottom()))
	ed.doc.SetMargins(left, top, right, bottom)
	ed.element("margins-panel").ClassListAdd("hidden")
	ed.resizeCanvas()
	ed.redraw()
	ed.save()
}

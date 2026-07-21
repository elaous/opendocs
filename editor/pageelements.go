//go:build js && wasm

// pageelements.go is the browser-side half of task #84's page numbers
// and running header/footer: the manager panel's own open/save wiring
// (#pageelements-panel, pageelementsmodel.go's own pure logic).
// Rendering the actual page numbers/header/footer text is
// rendering.go's own drawPageElements, called from drawPages once per
// visible page.
package editor

import "github.com/elaous/OnDesign/editor/model"

// wirePageElementsPanel wires the toolbar's Page Elements button and
// the panel's own Close/Save controls.
func (ed *editor) wirePageElementsPanel() {
	ed.on("toolbar-pageelements", "click", ed.openPageElementsPanel)
	ed.on("pageelements-close", "click", func() {
		ed.element("pageelements-panel").ClassListAdd("hidden")
	})
	ed.on("pageelements-save", "click", ed.savePageElementsPanel)
}

// openPageElementsPanel loads #pageelements-panel's own fields fresh
// from ed.doc every time it opens -- the same "never show a stale
// value" rule openSettingsPanel/openBackgroundPanel already take.
func (ed *editor) openPageElementsPanel() {
	ed.element("pageelements-position").SetValue(string(model.ParsePageNumberPosition(ed.doc.PageNumberPosition)))
	ed.element("pageelements-format").SetValue(string(model.ParsePageNumberFormat(ed.doc.PageNumberFormat)))
	ed.element("pageelements-header").SetValue(ed.doc.HeaderText)
	ed.element("pageelements-footer").SetValue(ed.doc.FooterText)
	ed.element("pageelements-panel").ClassListRemove("hidden")
}

// savePageElementsPanel reads the form back into ed.doc, persists it,
// redraws (so a change is visible immediately, not just after the
// next edit), and closes the panel -- the same shape
// saveSettingsPanel's own doc comment describes for a form with
// several fields saved together via one explicit button.
func (ed *editor) savePageElementsPanel() {
	ed.doc.PageNumberPosition = string(model.ParsePageNumberPosition(ed.element("pageelements-position").GetValue()))
	ed.doc.PageNumberFormat = string(model.ParsePageNumberFormat(ed.element("pageelements-format").GetValue()))
	ed.doc.HeaderText = ed.element("pageelements-header").GetValue()
	ed.doc.FooterText = ed.element("pageelements-footer").GetValue()
	ed.element("pageelements-panel").ClassListAdd("hidden")
	ed.redraw()
	ed.save()
}

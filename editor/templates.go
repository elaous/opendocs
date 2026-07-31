//go:build js && wasm

// templates.go is the browser-side half of task #94's document
// templates: opening #templates-panel (File menu's own "New from
// Template…" item), rendering one card per model.BuiltinTemplates
// entry, and starting a brand new document pre-filled from whichever
// one gets picked. Each card's own .template-item/-label/-meta/
// -actions classes share their CSS declarations with VersionPanel's
// .version-item family (index.html, combined selectors) rather than
// duplicating the rules, since a template card is the same "title,
// one line of detail, an action button" shape a version entry already
// is -- but stay their own distinct class names, not literally reused
// ones: an unscoped page.locator('.version-item') is exactly how
// verify_versions.ts's own e2e coverage already counts saved versions,
// and a shared class would silently inflate that count by however
// many template cards also happen to be in the DOM.
package editor

import "github.com/elaous/OnDesign/editor/model"

// wireTemplatesPanel hooks up the panel's own Close button and
// renders its (static, never-changing) list once -- unlike the
// document manager or version list, BuiltinTemplates never changes at
// runtime, so there's no need to re-render on every open the way
// openVersionPanel/openSpellGrammarPanel do for content that can.
func (ed *editor) wireTemplatesPanel() {
	ed.on("templates-close", "click", func() {
		ed.element("templates-panel").ClassListAdd("hidden")
	})
	ed.renderTemplatesList()
}

// openTemplatesPanel shows #templates-panel -- File menu's "New from
// Template…" item (filemenu.go).
func (ed *editor) openTemplatesPanel() {
	ed.element("templates-panel").ClassListRemove("hidden")
}

// renderTemplatesList paints one card per model.BuiltinTemplates
// entry into #templates-list.
func (ed *editor) renderTemplatesList() {
	list := ed.element("templates-list")
	list.SetInnerHTML("")
	for _, tmpl := range model.BuiltinTemplates {
		tmpl := tmpl
		item := ed.document.CreateElement("div")
		item.ClassListAdd("template-item")

		label := ed.document.CreateElement("div")
		label.ClassListAdd("template-item-label")
		label.SetTextContent(tmpl.Name)
		item.AppendChild(label)

		info := ed.document.CreateElement("div")
		info.ClassListAdd("template-item-meta")
		info.SetTextContent(tmpl.Description)
		item.AppendChild(info)

		actions := ed.document.CreateElement("div")
		actions.ClassListAdd("template-item-actions")
		useBtn := ed.document.CreateElement("button")
		useBtn.SetTextContent("Use Template")
		useBtn.SetAttribute("title", "Create a new document from this template")
		useBtn.AddEventListener("click", jsFuncOf(func() { ed.newDocumentFromTemplate(tmpl) }))
		actions.AppendChild(useBtn)
		item.AppendChild(actions)

		list.AppendChild(item)
	}
}

// newDocumentFromTemplate is newDocumentFromManager's template-aware
// sibling: same flush-current/fresh-ID-and-replica/save-immediately
// shape, just populated via model.ApplyTemplate instead of staying the
// usual single empty paragraph, with the cursor reset to the very top
// (position 0) afterward -- the natural place to start filling a
// template in, rather than ApplyTemplate's own default of leaving it
// at the end of the inserted text (see that function's own doc
// comment).
func (ed *editor) newDocumentFromTemplate(tmpl model.Template) {
	ed.flushSave()
	id := model.NewDocumentID()
	d := model.NewDocumentWithReplica(newReplicaID())
	d.PageSize = ed.config.DefaultPageSize
	model.ApplyTemplate(d, tmpl)
	d.ResetCursorTo(0)
	ed.doc = d
	ed.docID = id
	saveCurrentDocID(id)
	ed.initUndo()
	ed.setSaveStatus(saveStatusPending)
	ed.element("templates-panel").ClassListAdd("hidden")
	ed.element("docmanager-panel").ClassListAdd("hidden")
	ed.resizeCanvas()
	ed.redraw()
	ed.flushSave()
}

//go:build js && wasm

// snippets.go is the browser-side half of task #102's own Snippets:
// opening #snippets-panel (File menu's own "Insert Snippet…" item),
// rendering one card per model.BuiltinSnippets entry, and inserting
// the picked one at the current cursor via model.InsertSnippet. Same
// "static, never-changing list, rendered once" shape templates.go's
// own wireTemplatesPanel/renderTemplatesList already established for
// model.BuiltinTemplates -- BuiltinSnippets never changes at runtime
// either, so there's no need to re-render on every open.
package editor

import "github.com/elaous/OnDesign/editor/model"

// wireSnippetsPanel hooks up the panel's own Close button and renders
// its list once.
func (ed *editor) wireSnippetsPanel() {
	ed.on("snippets-close", "click", func() {
		ed.element("snippets-panel").ClassListAdd("hidden")
	})
	ed.renderSnippetsList()
}

// openSnippetsPanel shows #snippets-panel -- File menu's "Insert
// Snippet…" item (filemenu.go).
func (ed *editor) openSnippetsPanel() {
	ed.element("snippets-panel").ClassListRemove("hidden")
}

// renderSnippetsList paints one card per model.BuiltinSnippets entry
// into #snippets-list, grouped under its own Category label -- unlike
// renderTemplatesList's flat list, since a handful of snippet
// categories (Dictionary, Bibliography, Reference, Quote) is exactly
// the kind of grouping that helps someone scanning for "a citation"
// versus "a definition."
func (ed *editor) renderSnippetsList() {
	list := ed.element("snippets-list")
	list.SetInnerHTML("")
	lastCategory := ""
	for _, s := range model.BuiltinSnippets {
		s := s
		if s.Category != lastCategory {
			heading := ed.document.CreateElement("div")
			heading.ClassListAdd("snippet-category")
			heading.SetTextContent(s.Category)
			list.AppendChild(heading)
			lastCategory = s.Category
		}

		item := ed.document.CreateElement("div")
		item.ClassListAdd("template-item")

		label := ed.document.CreateElement("div")
		label.ClassListAdd("template-item-label")
		label.SetTextContent(s.Name)
		item.AppendChild(label)

		info := ed.document.CreateElement("div")
		info.ClassListAdd("template-item-meta")
		info.SetTextContent(s.Description)
		item.AppendChild(info)

		actions := ed.document.CreateElement("div")
		actions.ClassListAdd("template-item-actions")
		useBtn := ed.document.CreateElement("button")
		useBtn.SetTextContent("Insert")
		useBtn.SetAttribute("title", "Insert this snippet at the cursor")
		useBtn.AddEventListener("click", jsFuncOf(func() { ed.insertSnippet(s) }))
		actions.AppendChild(useBtn)
		item.AppendChild(actions)

		list.AppendChild(item)
	}
}

// insertSnippet inserts s at the current cursor (model.InsertSnippet),
// closes the panel, and redraws/saves -- the same
// redraw-then-save shape every other document-mutating panel action
// here already takes (e.g. wireTablePanel's own Insert Table button).
func (ed *editor) insertSnippet(s model.Snippet) {
	model.InsertSnippet(ed.doc, s)
	ed.element("snippets-panel").ClassListAdd("hidden")
	ed.redraw()
	ed.save()
}

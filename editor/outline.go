//go:build js && wasm

// outline.go is the browser-side half of the document outline panel
// (#outline-panel): rendering the current heading list
// (outlinemodel.go's document.outline()) and jumping the cursor to an
// entry's own position when clicked.
package main

// openOutlinePanel renders the outline fresh (in case the document
// changed since it was last open) and shows the panel.
func (ed *editor) openOutlinePanel() {
	ed.renderOutline()
	ed.document.GetElementByID("outline-panel").ClassListRemove("hidden")
}

// renderOutline rebuilds #outline-list from scratch against
// ed.doc.outline() -- an empty-state message with nothing to list,
// the same "don't just show a blank panel" posture the font picker's
// own "No matching fonts" empty state takes.
func (ed *editor) renderOutline() {
	list := ed.document.GetElementByID("outline-list")
	list.SetInnerHTML("")
	entries := ed.doc.outline()
	if len(entries) == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetTextContent("No headings yet")
		empty.ClassListAdd("outline-empty")
		list.AppendChild(empty)
		return
	}
	for _, e := range entries {
		item := ed.document.CreateElement("div")
		item.SetTextContent(e.Text)
		item.ClassListAdd("outline-item")
		item.ClassListAdd("outline-level-" + itoa(e.Level))
		pos := e.Pos
		item.AddEventListener("click", jsFuncOf(func() {
			ed.doc.Cursor = pos
			ed.doc.Anchor = pos
			ed.doc.ExtraCursors = nil
			ed.document.GetElementByID("outline-panel").ClassListAdd("hidden")
			ed.redraw()
		}))
		list.AppendChild(item)
	}
}

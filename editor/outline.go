//go:build js && wasm

// outline.go is the browser-side half of the document outline panel
// (#outline-panel): rendering the current heading list
// (outline.go's document.outline()) and jumping the cursor to an
// entry's own position when clicked.
package editor

// wireOutlinePanel wires the toolbar's Outline button and the panel's
// own Close control.
func (ed *editor) wireOutlinePanel() {
	ed.on("toolbar-outline", "click", ed.openOutlinePanel)
	ed.on("outline-close", "click", func() {
		ed.element("outline-panel").ClassListAdd("hidden")
	})
}

// openOutlinePanel renders the outline fresh (in case the document
// changed since it was last open) and shows the panel.
func (ed *editor) openOutlinePanel() {
	ed.renderOutline()
	ed.element("outline-panel").ClassListRemove("hidden")
}

// renderOutline rebuilds #outline-list from scratch against
// ed.doc.outline() -- an empty-state message with nothing to list,
// the same "don't just show a blank panel" posture the font picker's
// own "No matching fonts" empty state takes.
func (ed *editor) renderOutline() {
	releaseJSFuncs(ed.outlineFuncs)
	ed.outlineFuncs = nil
	list := ed.element("outline-list")
	list.SetInnerHTML("")
	entries := ed.doc.Outline()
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
		clickFn := jsFuncOf(func() {
			ed.doc.Cursor = pos
			ed.doc.Anchor = pos
			ed.doc.ExtraCursors = nil
			ed.element("outline-panel").ClassListAdd("hidden")
			ed.redraw()
		})
		item.AddEventListener("click", clickFn)
		ed.outlineFuncs = append(ed.outlineFuncs, clickFn)
		list.AppendChild(item)
	}
}

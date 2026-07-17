//go:build js && wasm

// specialchar.go is the browser-side half of the special-character/
// symbol picker (#specialchar-panel): rendering the (possibly
// search-filtered) grid from specialcharmodel.go's filterSpecialChars,
// and inserting a clicked character at every live cursor. Unlike
// Insert Link or the Outline panel, this stays open after an insert
// (`closeOnInsert` is deliberately not a thing here) -- inserting
// several special characters in a row without reopening the panel
// each time is the whole point, the same way a real word processor's
// own symbol dialog behaves.
package main

// wireSpecialCharPicker hooks up the toolbar button, the panel's own
// Close button, and search-as-you-type filtering (an `input` listener
// re-rendering the grid on every keystroke, the same pattern the font
// picker's own search field already uses).
func (ed *editor) wireSpecialCharPicker() {
	ed.document.GetElementByID("toolbar-specialchar").AddEventListener("click", jsFuncOf(func() {
		ed.openSpecialCharPicker()
	}))
	ed.document.GetElementByID("specialchar-close").AddEventListener("click", jsFuncOf(func() {
		ed.document.GetElementByID("specialchar-panel").ClassListAdd("hidden")
	}))
	search := ed.document.GetElementByID("specialchar-search")
	search.AddEventListener("input", jsFuncOf(func() {
		ed.renderSpecialCharGrid(search.GetValue())
	}))
}

// openSpecialCharPicker clears any leftover search text and renders
// the full grid fresh every time it opens -- the same "never show a
// stale form" posture openSettingsPanel/openBulletListEditor take.
func (ed *editor) openSpecialCharPicker() {
	ed.document.GetElementByID("specialchar-search").SetValue("")
	ed.renderSpecialCharGrid("")
	ed.document.GetElementByID("specialchar-panel").ClassListRemove("hidden")
	ed.document.GetElementByID("specialchar-search").Focus()
}

// renderSpecialCharGrid rebuilds #specialchar-grid from scratch
// against filterSpecialChars(query) -- an empty-state message with no
// matches, the same "don't just show a blank panel" posture the font
// picker's own "No matching fonts" empty state takes.
func (ed *editor) renderSpecialCharGrid(query string) {
	grid := ed.document.GetElementByID("specialchar-grid")
	grid.SetInnerHTML("")
	matches := filterSpecialChars(query)
	if len(matches) == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetTextContent("No matching characters")
		empty.ClassListAdd("specialchar-empty")
		grid.AppendChild(empty)
		return
	}
	for _, sc := range matches {
		sc := sc
		item := ed.document.CreateElement("button")
		item.SetTextContent(sc.Char)
		item.SetAttribute("title", sc.Name)
		item.ClassListAdd("specialchar-item")
		item.AddEventListener("click", jsFuncOf(func() {
			ed.doc.insert(sc.Char)
			ed.redraw()
			ed.save()
		}))
		grid.AppendChild(item)
	}
}

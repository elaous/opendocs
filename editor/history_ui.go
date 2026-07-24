//go:build js && wasm

// history_ui.go is the browser-side half of the command history panel
// (#history-panel, task #118): rendering ed.history's own History
// entries (model/history.go's DescribeChange output, recorded once
// per checkpoint by recordUndoPoint -- undo.go's own doc comment)
// newest first, the same "click a toolbar button, see a live list"
// shape outline.go's own #outline-panel already has. Read-only: no
// click-to-restore here, unlike outline's click-to-jump -- task #118
// only calls for a description and a timestamp per edit, not a
// version-restore UI (that's task #157's own, still-open, Document
// versioning).
package editor

// wireHistoryPanel wires the toolbar's History button and the panel's
// own Close control.
func (ed *editor) wireHistoryPanel() {
	ed.on("toolbar-history", "click", ed.openHistoryPanel)
	ed.on("history-close", "click", func() {
		ed.element("history-panel").ClassListAdd("hidden")
	})
}

// openHistoryPanel renders the history fresh (in case an edit
// happened since it was last open) and shows the panel.
func (ed *editor) openHistoryPanel() {
	ed.renderHistory()
	ed.element("history-panel").ClassListRemove("hidden")
}

// renderHistory rebuilds #history-list from scratch against
// ed.history's own History entries, newest first -- the most recent
// edit is the one a user opening this panel is almost always after,
// not the oldest one still on the stack. An empty-state message with
// nothing to list, the same posture renderOutline's own doc comment
// describes.
func (ed *editor) renderHistory() {
	list := ed.element("history-list")
	list.SetInnerHTML("")
	if ed.history == nil || len(ed.history.History) == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetTextContent("No edits yet")
		empty.ClassListAdd("history-empty")
		list.AppendChild(empty)
		return
	}
	entries := ed.history.History
	for i := len(entries) - 1; i >= 0; i-- {
		e := entries[i]
		item := ed.document.CreateElement("div")
		item.ClassListAdd("history-item")

		desc := ed.document.CreateElement("div")
		desc.SetTextContent(e.Description)
		desc.ClassListAdd("history-item-description")
		item.AppendChild(desc)

		at := ed.document.CreateElement("div")
		at.SetTextContent(e.At.Local().Format("Jan 2, 3:04 PM"))
		at.ClassListAdd("history-item-time")
		item.AppendChild(at)

		list.AppendChild(item)
	}
}

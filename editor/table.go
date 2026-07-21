//go:build js && wasm

// table.go is the browser-side half of task #78's Insert Table dialog
// (#table-panel, ui/tablepanel.gox): a small rows/columns prompt, the
// same shape link.go's own Insert Link dialog uses for its label/href
// fields -- see that file's own doc comment. Everything else about
// tables (InsertTable itself, row/column insert/delete, Tab-to-next-
// cell navigation) lives in blocks.go, pure logic reachable from a
// native test with no browser at all; this file is only the dialog's
// open/commit wiring plus the context menu's own table actions.
package editor

import "strconv"

// wireTablePanel wires the toolbar's Insert Table button and the
// panel's own Insert/Cancel controls.
func (ed *editor) wireTablePanel() {
	ed.on("toolbar-insert-table", "click", ed.openTablePanel)
	ed.on("table-insert", "click", ed.commitTablePanel)
	ed.on("table-cancel", "click", func() {
		ed.element("table-panel").ClassListAdd("hidden")
		ed.hidden.Focus()
	})
}

// openTablePanel resets #table-panel's row/column fields to a
// reasonable default (3x3, matching the panel's own static HTML
// defaults, in case an earlier open left different values behind) and
// shows it.
func (ed *editor) openTablePanel() {
	ed.element("table-rows").SetValue("3")
	ed.element("table-cols").SetValue("3")
	ed.element("table-panel").ClassListRemove("hidden")
	ed.element("table-rows").Focus()
}

// commitTablePanel reads the panel's own row/column fields, inserts
// the table (document.InsertTable clamps out-of-range or unparseable
// values to something sane rather than rejecting them outright), and
// closes the panel.
func (ed *editor) commitTablePanel() {
	rows, err := strconv.Atoi(ed.element("table-rows").GetValue())
	if err != nil {
		rows = 3
	}
	cols, err := strconv.Atoi(ed.element("table-cols").GetValue())
	if err != nil {
		cols = 3
	}
	ed.doc.InsertTable(rows, cols)
	ed.element("table-panel").ClassListAdd("hidden")
	ed.hidden.Focus()
	ed.redraw()
	ed.save()
}

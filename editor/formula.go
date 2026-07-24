//go:build js && wasm

// formula.go is the browser-side half of Insert formula (task #99,
// model/blocks.go's own InsertFormula/BlockFormula): just the
// toolbar button's own click wiring. Unlike Insert Image/Table/Form
// Field, there's no dialog to collect parameters through -- a formula
// has none, it's just typed text in a visually distinct block, the
// same "no panel needed" shape converting to a code block already has
// (the "$$ " Markdown shortcut, blocks.go's own markdownShortcut
// entry, is this button's own keyboard-only equivalent).
package editor

// wireFormulaButton wires the toolbar's Insert Formula button.
func (ed *editor) wireFormulaButton() {
	ed.on("toolbar-insert-formula", "click", func() {
		ed.doc.InsertFormula()
		ed.redraw()
		ed.save()
	})
}

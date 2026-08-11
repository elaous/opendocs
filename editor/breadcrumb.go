//go:build js && wasm

// breadcrumb.go is the browser-side half of the cursor-position
// breadcrumb (#breadcrumb-bar): rendering the heading ancestor path at
// the primary cursor -- model.Document.Breadcrumb()'s own pure logic
// -- as "How to Write > Writing Prologue" text, updated once per
// redraw (updateWordCount's own neighbor in redrawImpl) so it always
// tracks typing, cursor moves, and formatting changes alike without a
// separate dirty-tracking mechanism of its own.
package editor

// updateBreadcrumb refreshes #breadcrumb-bar from ed.doc.Breadcrumb().
// An empty path (no heading above the cursor, or an empty document)
// clears the text but never hides the bar itself -- app.css's own
// #breadcrumb-bar rule fixes its height regardless of content, so the
// canvas below it never shifts position as headings come in and out
// of the cursor's own path while typing. An earlier version toggled a
// "hidden" class here instead, which moved #editor-canvas's own Y
// enough to break coordinate-based clicks (both real ones, and
// canvasBoxCDP-style test helpers across the suite) -- see app.css's
// own doc comment for the full story.
func (ed *editor) updateBreadcrumb() {
	path := ed.doc.Breadcrumb()
	bar := ed.element("breadcrumb-bar")
	if len(path) == 0 {
		bar.SetTextContent("")
		return
	}
	text := path[0].Text
	for _, e := range path[1:] {
		text += " > " + e.Text
	}
	bar.SetTextContent(text)
}

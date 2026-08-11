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
// hides the bar entirely rather than showing it blank -- the same
// "don't show empty chrome" posture the outline panel's own empty
// state takes, just via hiding instead of a placeholder message,
// since a breadcrumb with nothing to say has no useful placeholder.
func (ed *editor) updateBreadcrumb() {
	path := ed.doc.Breadcrumb()
	bar := ed.element("breadcrumb-bar")
	if len(path) == 0 {
		bar.ClassListAdd("hidden")
		return
	}
	text := path[0].Text
	for _, e := range path[1:] {
		text += " > " + e.Text
	}
	bar.SetTextContent(text)
	bar.ClassListRemove("hidden")
}

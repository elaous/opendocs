//go:build js && wasm

// a11y.go is the browser-side half of task #88's screen-reader
// support -- see model/a11y.go's own doc comment for why this needs a
// dedicated element (#a11y-live) rather than reusing the existing
// keystroke-capture input.
package editor

// updateA11yLive pushes model.Document.DescribeCursorContext's own
// current result into #a11y-live's textContent, called once per
// redraw (redrawImpl, main.gox) -- the same place updateDebugState/
// updateToolbarState/updateWordCount already run from. A no-op when
// the text hasn't actually changed since the last call
// (ed.a11yLastAnnounced): most redraws are a plain repaint (scrolling,
// zooming, a formatting toggle that touched neither the text nor the
// cursor's own line/selection), and rewriting an aria-live region's
// content to the same string it already held would still be liable to
// re-trigger some screen readers' own announcement of it.
func (ed *editor) updateA11yLive() {
	text := ed.doc.DescribeCursorContext()
	if text == ed.a11yLastAnnounced {
		return
	}
	ed.a11yLastAnnounced = text
	ed.element("a11y-live").SetTextContent(text)
}

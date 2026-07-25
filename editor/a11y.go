//go:build js && wasm

// a11y.go is the browser-side half of task #88's screen-reader
// support -- see model/a11y.go's own doc comment for why this needs a
// dedicated element (#a11y-live) rather than reusing the existing
// keystroke-capture input. updateA11yDocumentText (task #179) is a
// second, later addition -- see its own doc comment for why it's a
// genuinely different element from #a11y-live, not a bigger version
// of the same one.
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

// updateA11yDocumentText (task #179) keeps #a11y-document-text --
// `ui/shell.gox`'s new, visually-hidden `role="region"` -- in sync
// with the document's own full plain text (model.Document.String(),
// the same raw-text projection FindMatches/exportSelectionMarkdown's
// own selection-scoped sibling already read through elsewhere).
// Deliberately a *third* element, distinct from both #a11y-live (a
// transient aria-live announcement, not a live region a browse-mode
// cursor could read start to finish -- ROADMAP.md's own task #179
// entry explains why that shape doesn't serve a braille display well)
// and #editor-hidden-input (whose own "input" listener, main.gox,
// treats any non-empty value as freshly-typed content and immediately
// clears it, so it can never hold real document text either -- the
// same reasoning task #88's own a11y-live already needed a dedicated
// element for). This one carries no `aria-live` attribute at all: an
// ordinary block of static, real text content is exactly what a
// screen reader's own browse-mode virtual cursor (what a connected
// braille display actually follows) already knows how to navigate on
// its own, panned independently of wherever the canvas's own cursor
// happens to be -- no special role beyond `region` (so it's
// discoverable as a named landmark, not just incidentally present in
// the page) is needed for that.
//
// Same no-op-when-unchanged guard as updateA11yLive
// (ed.a11yDocTextLastRendered), for the same reason: most redraws
// don't touch the document's own text at all, and there's no reason
// to touch this element's DOM content (or risk disturbing wherever a
// screen reader's own browse-mode cursor currently sits within it)
// when nothing actually changed.
func (ed *editor) updateA11yDocumentText() {
	text := ed.doc.String()
	if text == ed.a11yDocTextLastRendered {
		return
	}
	ed.a11yDocTextLastRendered = text
	ed.element("a11y-document-text").SetTextContent(text)
}

//go:build js && wasm

// wordcount.go is the browser-side half of the word/character/page
// count readout (#wc-count, next to #save-status): which text gets
// counted (the active selection if there is one, else the whole
// document -- wordcountmodel.go's countWords/countCharacters do the
// actual counting either way) and writing the result into the DOM.
package editor

import "github.com/elaous/OnDesign/editor/model"

// updateWordCount refreshes #wc-count from ed.doc's current state --
// called once per redraw (updateDebugState's own neighbor) so it's
// always in sync with typing, formatting, and selection changes alike
// without a separate dirty-tracking mechanism of its own. Page count
// is a whole-document metric with no per-selection meaning, so a
// selection's own readout drops it rather than showing a number that
// isn't actually about the selection.
func (ed *editor) updateWordCount() {
	if ed.doc.HasSelection() {
		lo, hi := ed.doc.Selection()
		text := ed.doc.TextRange(lo, hi)
		ed.element("wc-count").SetTextContent(
			"selection: " + itoa(model.CountWords(text)) + " words, " + itoa(model.CountCharacters(text)) + " characters")
		return
	}
	text := ed.doc.String()
	pages := 1
	if ed.lastLayout != nil {
		pages = ed.lastLayout.Pages
	}
	ed.element("wc-count").SetTextContent(
		itoa(model.CountWords(text)) + " words, " + itoa(model.CountCharacters(text)) + " characters, " + itoa(pages) + " pages")
}

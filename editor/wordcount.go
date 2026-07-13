//go:build js && wasm

// wordcount.go is the browser-side half of the word/character/page
// count readout (#wc-count, next to #save-status): which text gets
// counted (the active selection if there is one, else the whole
// document -- wordcountmodel.go's countWords/countCharacters do the
// actual counting either way) and writing the result into the DOM.
package main

// updateWordCount refreshes #wc-count from ed.doc's current state --
// called once per redraw (updateDebugState's own neighbor) so it's
// always in sync with typing, formatting, and selection changes alike
// without a separate dirty-tracking mechanism of its own. Page count
// is a whole-document metric with no per-selection meaning, so a
// selection's own readout drops it rather than showing a number that
// isn't actually about the selection.
func (ed *editor) updateWordCount() {
	if ed.doc.hasSelection() {
		lo, hi := ed.doc.selection()
		text := ed.doc.textRange(lo, hi)
		ed.document.GetElementByID("wc-count").SetTextContent(
			"selection: " + itoa(countWords(text)) + " words, " + itoa(countCharacters(text)) + " characters")
		return
	}
	text := ed.doc.String()
	pages := 1
	if ed.lastLayout != nil {
		pages = ed.lastLayout.Pages
	}
	ed.document.GetElementByID("wc-count").SetTextContent(
		itoa(countWords(text)) + " words, " + itoa(countCharacters(text)) + " characters, " + itoa(pages) + " pages")
}

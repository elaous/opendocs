//go:build js && wasm

// clipboard.go is the browser-side half of task #133's Copy/Cut/Paste/
// Paste as text/Define/Search/Translate/Clear actions -- reached from
// the canvas context menu (canvascontextmenu.go), which gates the
// Edit-only ones on ed.viewMode itself (see that file's own doc
// comment, and viewMode's own in main.gox for View mode more broadly).
// Copy/Cut/Paste read and write the real system clipboard via
// domrt/browser's ReadClipboardText/WriteClipboardText (text only --
// there's no rich-clipboard-format story anywhere else in this app
// either, so "Paste as text" strips only the inherited-formatting
// default plain Paste would otherwise apply, not any incoming markup).
// Define/Search reuse openLinkURL's own "open a new tab" primitive
// (canvascontextmenu.go) -- neither needs a result back in the
// document, just a browser tab pointed at the right query. Translate
// does too, but only as a fallback: with a real translate backend
// configured (task #106, ed.config.TranslateBackendURL,
// editor/translate's Fetch), it replaces the selection with the
// actual translated text instead.
package editor

import (
	"net/url"
	"strings"
	"unicode"

	"github.com/elaous/OnDesign/editor/translate"
	"github.com/elaous/gojiberry/domrt/browser"
)

// looksLikeURL is deliberately conservative -- an http(s):// prefix
// only, not a general "does this smell like a domain name" heuristic --
// since a false positive here would silently turn an ordinary pasted
// sentence into a broken link instead of inserting it as text.
func looksLikeURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// selectedText is the primary cursor's own selected text, or "" with
// none.
func (ed *editor) selectedText() string {
	if !ed.doc.hasSelection() {
		return ""
	}
	lo, hi := ed.doc.selection()
	return ed.doc.textRange(lo, hi)
}

// copySelection writes the selected text to the system clipboard -- a
// no-op with nothing selected. Runs in its own goroutine: like
// insertImageFile's own ReadAsDataURL call, WriteClipboardText blocks
// on a real JS Promise (domrt.Await), and blocking a DOM event
// callback itself -- rather than a goroutine dispatched from one --
// freezes the single-threaded JS event loop the Promise needs in order
// to ever resolve, which wasm's own runtime detects and fatally exits
// on ("Go program has already exited" on every event after). A denied/
// failed write (e.g. missing permission) has nothing useful to surface
// to the user from here -- this app has no toast/notification system
// to report it through, the same reasoning ed.save()'s own storage-
// write path already accepts elsewhere -- so the error is simply
// discarded.
func (ed *editor) copySelection() {
	text := ed.selectedText()
	if text == "" {
		return
	}
	go func() {
		_ = browser.WriteClipboardText(text)
	}()
}

// cutSelection copies the selection to the clipboard, then deletes it.
// The delete doesn't need to wait for the copy's own goroutine to
// finish -- WriteClipboardText only reads text, which selectedText
// already captured before either happens.
func (ed *editor) cutSelection() {
	if !ed.doc.hasSelection() {
		return
	}
	ed.copySelection()
	ed.doc.delete()
	ed.redraw()
	ed.save()
}

// pasteClipboard reads the system clipboard and inserts it at the
// cursor (replacing the selection, if any), inheriting whatever
// formatting already sits there -- the same rule typing/insert() apply.
// Runs in its own goroutine -- see copySelection's own doc comment for
// why a blocking clipboard call can never run directly in a DOM event
// callback.
func (ed *editor) pasteClipboard() {
	go func() {
		text, err := browser.ReadClipboardText()
		if err != nil || text == "" {
			return
		}
		ed.doc.insert(text)
		ed.redraw()
		ed.save()
	}()
}

// pasteAsText reads the system clipboard and inserts it the same way
// pasteClipboard does, except via insertPlain -- see its own doc
// comment for why that's the meaningful "without styles" distinction
// in an app whose clipboard integration is plain-text only.
func (ed *editor) pasteAsText() {
	go func() {
		text, err := browser.ReadClipboardText()
		if err != nil || text == "" {
			return
		}
		ed.doc.insertPlain(text)
		ed.redraw()
		ed.save()
	}()
}

// clearSelection deletes the current selection -- a no-op with none.
// The context menu's own "Clear" item; unlike Cut, nothing is copied
// first.
func (ed *editor) clearSelection() {
	if !ed.doc.hasSelection() {
		return
	}
	ed.doc.delete()
	ed.redraw()
	ed.save()
}

// firstWord returns s's own first whitespace-delimited word (or all of
// s, if it has none) -- Define looks up one word, not a whole phrase.
func firstWord(s string) string {
	for i, r := range s {
		if unicode.IsSpace(r) {
			return s[:i]
		}
	}
	return s
}

// defineSelection opens a dictionary lookup for the selection's own
// first word in a new tab, via Google's "define:" search operator --
// this app has no dedicated dictionary API/key of its own to reach for
// instead.
func (ed *editor) defineSelection() {
	word := firstWord(ed.selectedText())
	if word == "" {
		return
	}
	openLinkURL("https://www.google.com/search?q=define:" + url.QueryEscape(word))
}

// searchSelection opens a web search for the selected text in a new
// tab.
func (ed *editor) searchSelection() {
	text := ed.selectedText()
	if text == "" {
		return
	}
	openLinkURL("https://www.google.com/search?q=" + url.QueryEscape(text))
}

// translateSelection replaces the selection with its own translation
// via the configured translate backend (task #106, editor/translate's
// Fetch) if one's set up (ed.config.TranslateBackendURL);
// otherwise it falls back to opening Google Translate for the
// selection in a new tab, the stopgap this action originally shipped
// as (task #133) -- no API key, no backend, no result posted back
// into the document, just a browser tab pointed at the right query.
// Runs the real-translation path in its own goroutine -- see
// copySelection's own doc comment for why a blocking network call can
// never run directly in a DOM event callback.
func (ed *editor) translateSelection() {
	text := ed.selectedText()
	if text == "" {
		return
	}
	backend := ed.config.TranslateBackendURL
	if backend == "" {
		openLinkURL("https://translate.google.com/?text=" + url.QueryEscape(text))
		return
	}
	lo, hi := ed.doc.selection()
	target := ed.config.TranslateTargetLang
	go func() {
		translated, err := translate.Fetch(backend, text, target)
		if err != nil || translated == "" {
			return
		}
		ed.doc.replaceRange(lo, hi, translated)
		ed.redraw()
		ed.save()
	}()
}

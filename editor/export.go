//go:build js && wasm

// export.go is the browser-side half of document export: turning
// exportmodel.go's/exportepubmodel.go's/exportpdfmodel.go's/
// exportdocxmodel.go's pure ExportX serializers into an actual file
// the user's browser saves to disk, with no server round trip -- task
// #72's own seven formats are all done as of this file. The toolbar's
// own format <select> (#toolbar-export-format) picks which one the
// Export button's own click triggers. A hypothetical further format
// would follow the same shape: one new case in
// exportCurrentDocument's own switch, one new <option> in
// toolbar.gox, and (only if the format is text-based, the way EPUB/
// PDF/DOCX are not) a call to downloadFile rather than
// downloadBinaryFile.
package main

import (
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
)

// wireExport hooks up the toolbar's Export button.
func (ed *editor) wireExport() {
	ed.on("toolbar-export", "click", ed.exportCurrentDocument)
}

// exportCurrentDocument triggers a browser download of the current
// document in whichever format the toolbar's own format picker
// currently has selected -- "md" (the default) when the select's own
// value is empty or unrecognized, the same "don't fail outright over
// a surprising value" posture parseConfig's own doc comment takes for
// a corrupt saved setting.
func (ed *editor) exportCurrentDocument() {
	switch ed.element("toolbar-export-format").GetValue() {
	case "txt":
		ed.downloadFile("document.txt", "text/plain", ed.doc.ExportText())
	case "html":
		ed.downloadFile("document.html", "text/html", ed.doc.ExportHTML())
	case "rtf":
		ed.downloadFile("document.rtf", "application/rtf", ed.doc.ExportRTF())
	case "epub":
		// EPUB is the first genuinely binary format -- its zip bytes
		// aren't valid UTF-8 text, so it needs downloadBinaryFile
		// (below) rather than downloadFile's string-based path.
		// ExportEPUB's in-memory zip-writing has no realistic failure
		// mode (see its own doc comment), so a silent no-op on error
		// matches this file's own established posture elsewhere (e.g.
		// main.gox.go's ReadAsDataURL/ParseFloat call sites) rather
		// than inventing a new error-surfacing path for a case that
		// shouldn't occur.
		data, err := ed.doc.ExportEPUB()
		if err != nil {
			return
		}
		ed.downloadBinaryFile("document.epub", "application/epub+zip", data)
	case "pdf":
		data, err := ed.doc.ExportPDF()
		if err != nil {
			return
		}
		ed.downloadBinaryFile("document.pdf", "application/pdf", data)
	case "docx":
		data, err := ed.doc.ExportDOCX()
		if err != nil {
			return
		}
		ed.downloadBinaryFile("document.docx",
			"application/vnd.openxmlformats-officedocument.wordprocessingml.document", data)
	default:
		ed.downloadFile("document.md", "text/markdown", ed.doc.ExportMarkdown())
	}
}

// downloadFile triggers a save-to-disk of content as a file named
// name: a Blob (a browser-only concept, hence the raw js.Global()
// call rather than a domrt/html typed wrapper -- the same idiom
// plugin.go's own Worker-script loading already uses for the
// identical "turn a Go string into a Blob" step) becomes an object
// URL, assigned to a momentarily-created <a download> element's href,
// then clicked -- <a download> is what actually triggers the
// browser's own "Save As" behavior instead of navigation. The object
// URL is revoked right after: unlike plugin.go's one-per-session
// Worker script, an export can run repeatedly in one page load, so
// nothing else should still be holding this one open by the time this
// returns.
func (ed *editor) downloadFile(name, mimeType, content string) {
	blob := js.Global().Get("Blob").New(
		[]any{content},
		map[string]any{"type": mimeType},
	)
	url := browser.CreateObjectURL(browser.WrapFile(blob))
	defer browser.RevokeObjectURL(url)

	anchor := ed.document.CreateElement("a").AsAnchor()
	anchor.SetHref(url)
	anchor.SetDownload(name)
	anchor.Click()
}

// downloadBinaryFile is downloadFile's counterpart for content that
// isn't valid UTF-8 text (e.g. ExportEPUB's zip bytes): passing raw
// bytes through downloadFile's own string parameter would corrupt
// them, since syscall/js marshals a Go string to a JS string assuming
// valid UTF-8, then re-encodes it as UTF-16 -- fine for the other
// ExportX formats (all plain text by construction) but not for
// arbitrary binary data. js.CopyBytesToJS instead copies content
// byte-for-byte into a JS Uint8Array, which the Blob constructor
// accepts directly with no string/UTF-16 step in between. Otherwise
// this is the same object-URL/<a download> dance downloadFile uses.
func (ed *editor) downloadBinaryFile(name, mimeType string, content []byte) {
	array := js.Global().Get("Uint8Array").New(len(content))
	js.CopyBytesToJS(array, content)
	blob := js.Global().Get("Blob").New(
		[]any{array},
		map[string]any{"type": mimeType},
	)
	url := browser.CreateObjectURL(browser.WrapFile(blob))
	defer browser.RevokeObjectURL(url)

	anchor := ed.document.CreateElement("a").AsAnchor()
	anchor.SetHref(url)
	anchor.SetDownload(name)
	anchor.Click()
}

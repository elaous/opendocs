//go:build js && wasm

// export.go is the browser-side half of document export: turning
// exportsnapshot.go's ExportX methods (thin adapters over the real
// editor/export package -- see that package's own doc comment) into
// an actual file the user's browser saves to disk, with no server
// round trip -- task #72's own seven formats are all done as of this
// file. File > Export
// (filemenu.go, task #127) picks which one by calling exportAs
// directly with the clicked item's own format -- the toolbar's old
// format <select> + Export button pair this replaced instead read a
// live <select> value at click time; exportAs takes the format as a
// plain parameter so either caller shape works. A hypothetical further
// format would follow the same shape: one new case in exportAs's own
// switch, one new entry in filemenu.gox's fileMenuExportFormats, and
// (only if the format is text-based, the way EPUB/PDF/DOCX are not) a
// call to downloadFile rather than downloadBinaryFile.
package editor

import (
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
)

// exportAs triggers a browser download of the current document in
// format ("md" and every other unrecognized value both fall through to
// Markdown, the same "don't fail outright over a surprising value"
// posture parseConfig's own doc comment takes for a corrupt saved
// setting -- format is a fixed, known-good string literal at every
// call site today, but this keeps a stray future typo degrading
// gracefully rather than silently doing nothing).
func (ed *editor) exportAs(format string) {
	ed.recordTelemetryCommand("export-" + format)
	switch format {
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

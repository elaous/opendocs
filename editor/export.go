//go:build js && wasm

// export.go is the browser-side half of document export: turning
// exportmodel.go's pure ExportX serializers into an actual file the
// user's browser saves to disk, with no server round trip. The
// toolbar's own format <select> (#toolbar-export-format) picks which
// one the Export button's own click triggers. More formats (PDF,
// DOCX, EPUB -- see the roadmap) can follow the same shape once they
// have their own ExportX serializer in exportmodel.go: one new case
// in exportCurrentDocument's own switch, one new <option> in
// toolbar.gox.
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

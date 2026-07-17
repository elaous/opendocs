//go:build js && wasm

// export.go is the browser-side half of document export: turning
// exportmodel.go's pure ExportMarkdown into an actual file the user's
// browser saves to disk, with no server round trip. More formats
// (PDF, TXT, RTF, DOCX, HTML, EPUB -- see the roadmap) can follow the
// same downloadFile shape once they have their own ExportX serializer
// in exportmodel.go; only the toolbar wiring below and one new call
// need to grow.
package main

import (
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
)

// wireExport hooks up the toolbar's Export button.
func (ed *editor) wireExport() {
	ed.on("toolbar-export", "click", ed.exportMarkdown)
}

// exportMarkdown triggers a browser download of the current document
// as document.md.
func (ed *editor) exportMarkdown() {
	ed.downloadFile("document.md", "text/markdown", ed.doc.ExportMarkdown())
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

//go:build js && wasm

// print.go is the browser-side half of task #93's print support: a
// new File menu item that opens the document as a real, correctly-
// paginated PDF in a new browser tab, where the browser's own PDF
// viewer supplies both the print button (Ctrl/Cmd+P against it goes
// straight to the OS print dialog) and the preview itself -- rather
// than the `@media print`/`window.print()` route the ROADMAP's own
// original framing of this task considered: a `<canvas>` prints at
// whatever resolution/pagination it happens to be rendered at on
// screen, not a real page size, so `window.print()` aimed at this
// app's own canvas would print however the current zoom/scroll
// happened to look, not the document. Reusing export.go's own already-
// correct PDF pipeline (export/pdf.go, real page geometry/fonts, no
// browser rendering involved at all) sidesteps that problem entirely
// instead of fighting it.
package editor

import (
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
)

// wirePrint hooks up the File menu's own Print item.
func (ed *editor) wirePrint() {
	ed.on("file-menu-print", "click", func() {
		ed.closeFileMenu()
		ed.printDocument()
	})
}

// printDocument generates the current document as a PDF (the same
// export/pdf.go pipeline File > Export > PDF uses) and opens it in a
// new tab -- a no-op on a PDF-generation error, the same silent-
// degrade posture exportAs's own "pdf" case already takes (export.go),
// since ExportPDF's own realistic failure modes are exactly as rare
// here as they are there. Deliberately doesn't revoke the object URL
// the way downloadFile/downloadBinaryFile do right after their own
// <a download> click: those have already captured the bytes into a
// completed download by the time they revoke, but a PDF viewer tab
// keeps reading from this URL for as long as it stays open -- revoking
// it immediately would break that tab's own rendering. The browser
// reclaims it itself once the tab closes or navigates away.
func (ed *editor) printDocument() {
	data, err := ed.doc.ExportPDF()
	if err != nil {
		return
	}
	array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(array, data)
	blob := js.Global().Get("Blob").New(
		[]any{array},
		map[string]any{"type": "application/pdf"},
	)
	url := browser.CreateObjectURL(browser.WrapFile(blob))
	js.Global().Call("open", url, "_blank")
}

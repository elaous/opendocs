//go:build js && wasm

// export_braille.go is task #180's own browser-side half: exportBRF
// triggers a browser download of the current document transcribed to
// real Grade 1/Grade 2 braille via the configured
// gojiberry/brailleserver deployment (editor/braille's own Fetch).
// Unlike every format exportAs (export.go) already handles, real
// transcription needs a network round trip -- liblouis has no Go
// binding, so correct contraction rules can only be applied server-
// side -- so this isn't one more case in exportAs's own synchronous
// switch; it's wired directly from the File menu (filemenu.go) as its
// own async, guarded action instead, the same shape
// toggleReadAloud/translateSelection already take for a backend-
// required feature with no offline fallback to degrade to.
package editor

import (
	"github.com/elaous/OnDesign/editor/braille"
	"github.com/elaous/OnDesign/editor/export"
	"github.com/elaous/gojiberry/domrt/browser"
)

// exportBRF shows an explanatory alert (voiceover.go's own
// toggleReadAloud precedent) rather than attempting anything with no
// BrailleBackendURL configured -- there's no reasonable offline
// fallback the way Translate has Google Translate, or Voice has a
// silent no-op: real Grade 1/Grade 2 transcription simply doesn't
// exist without liblouis running somewhere.
func (ed *editor) exportBRF() {
	if ed.config.BrailleBackendURL == "" {
		browser.Window().Alert("Configure a Braille backend URL in Settings first.")
		return
	}
	text := ed.doc.ExportText()
	if text == "" {
		return
	}
	if !ed.tryBeginAsync("export-brf") {
		return
	}
	ed.recordTelemetryCommand("export-brf")
	backend := ed.config.BrailleBackendURL
	go func() {
		defer ed.endAsync("export-brf")
		result, err := braille.Fetch(backend, text, "")
		if err != nil || result == "" {
			browser.Window().Alert("Braille export failed: the configured backend didn't return a result.")
			return
		}
		data, _ := export.BRF{Braille: result}.Export(export.Snapshot{})
		ed.downloadFile("document.brf", "application/x-brf", string(data))
	}()
}

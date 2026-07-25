//go:build js && wasm && ondesign_no_docx

// docximport_wire_stub.go is docximport_wire.go's excluded-build
// counterpart -- task #181's build-time feature config. Built with
// `-tags ondesign_no_docx`, this keeps File menu > Import Word
// Document… clickable (the .gox-rendered menu item itself isn't
// conditionally compiled, so it's still there) but explains why
// nothing happens instead of silently doing nothing, the same
// explanatory-alert posture voiceover.go/dictation.go already take
// for a backend that isn't configured. See
// model/exportsnapshot_docx_stub.go's own doc comment for the
// measured size this flag saves by keeping editor/docximport (and the
// github.com/gomutex/godocx dependency it, like DOCX export, needs)
// out of the build entirely.
package editor

import "github.com/elaous/gojiberry/domrt/browser"

func (ed *editor) wireDocxImport() {
	ed.on("file-menu-import-docx", "click", func() {
		ed.closeFileMenu()
		browser.Window().Alert("DOCX import isn't included in this build.")
	})
}

//go:build js && wasm && !opendocs_no_docx

// docximport_wire.go is the browser-side half of task #171's document
// import: Import Word Document… (File menu, filemenu.go's own doc
// comment had flagged this as a still-unbuilt gap) opens
// #docx-import-file-input, the same hidden-<input type=file>-plus-
// visible-trigger trick images.go's own wireImages already established
// for Insert Image. editor/docximport (pure Go, no js/wasm dependency
// of its own) does the actual .docx parsing; this file's only job is
// getting a picked file's bytes to it and turning the result into a
// new document, the same "start a new document, then populate it"
// shape newDocumentFromTemplate (templates.go) already uses for
// model.ApplyTemplate.
//
// Excluded from an opendocs_no_docx build (task #181's own build-time
// feature config) -- docximport_wire_stub.go is the matching stub,
// wiring the same menu item to an explanatory alert instead of a real
// import, so editor/docximport (which, like DOCX export, depends on
// github.com/gomutex/godocx) becomes unreachable and the WASM linker
// drops it. See model/exportsnapshot_docx_stub.go's own doc comment
// for the measured combined size savings.
package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/docximport"
	"github.com/elaous/opendocs/editor/model"
)

func (ed *editor) wireDocxImport() {
	fileInput := ed.element("docx-import-file-input")
	ed.on("file-menu-import-docx", "click", func() {
		ed.closeFileMenu()
		fileInput.Click()
	})
	ed.on("docx-import-file-input", "change", func() {
		files := fileInput.AsInput().Files()
		if len(files) == 0 {
			return
		}
		ed.importDocxFile(browser.WrapFile(files[0]), func() {
			fileInput.SetValue("") // so re-picking the same file fires change again
		})
	})
}

// importDocxFile reads file, parses it as a .docx (editor/docximport),
// and -- on success -- replaces the current session with a brand new
// document populated from it, the same flush-current/fresh-ID-and-
// replica/save-immediately shape the document manager panel's own
// NewDocument (editor/docmanager) and newDocumentFromTemplate already
// share. Runs in its own goroutine --
// File.ReadAsArrayBuffer blocks on a real FileReader round trip, see
// copySelection's own doc comment (clipboard.go) for why that can
// never happen directly inside a DOM event callback. Guarded by
// tryBeginAsync/endAsync (task #164, key "docx-import") so picking a
// second file while the first is still being read/parsed can't race
// it. A read or parse failure surfaces via a plain window.alert --
// this app has no toast/notification system (see copySelection's own
// doc comment on that), but a failed *file open* is exactly the kind
// of immediate, one-shot action a synchronous alert already covers
// elsewhere (dictation.go/voiceover.go's own microphone/backend-
// missing alerts) -- unlike most of this app's own network calls,
// which degrade silently since they're routine/expected to sometimes
// fail, a corrupt or non-.docx file the user explicitly picked
// deserves to be told, plainly, that nothing happened and why. done,
// if non-nil, runs once the attempt finishes either way, success or
// failure -- the file-input change handler above uses it to reset the
// <input>'s own value so re-picking the same file fires change again.
func (ed *editor) importDocxFile(file browser.File, done func()) {
	if !ed.tryBeginAsync("docx-import") {
		return
	}
	go func() {
		defer ed.endAsync("docx-import")
		if done != nil {
			defer done()
		}

		raw, err := file.ReadAsArrayBuffer()
		if err != nil {
			browser.Window().Alert("Couldn't read " + file.Name() + ": " + err.Error())
			return
		}
		snap, err := docximport.FromBytes(raw)
		if err != nil {
			browser.Window().Alert("Couldn't import " + file.Name() + " -- it doesn't look like a valid .docx file.")
			return
		}

		ed.flushSave()
		id := model.NewDocumentID()
		d := model.NewDocumentWithReplica(newReplicaID())
		d.PageSize = ed.config.DefaultPageSize
		d.ImportSnapshot(snap)
		ed.doc = d
		ed.docID = id
		saveCurrentDocID(id)
		ed.initUndo()
		ed.setSaveStatus(saveStatusPending)
		ed.resizeCanvas()
		ed.redraw()
		ed.flushSave() // saved immediately, not debounced -- see docmanager.Manager.NewDocument's own doc comment
	}()
}

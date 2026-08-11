//go:build js && wasm

package editor

import (
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/html"
	"github.com/elaous/opendocs/editor/docmanager"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/storage"
)

// The methods below make *editor satisfy docmanager.Host, so the
// document manager panel's own state and logic (editor/docmanager,
// formerly documentmanager*.go directly on editor) can be injected
// with *editor -- see newEditor's own ed.docManager = docmanager.New(ed)
// -- without editor/docmanager importing editor back, which would be a
// cycle. Each wraps an already-existing unexported editor method or
// field; docmanager.Host's own doc comment explains why the wrappers
// need exporting even though the methods/fields they forward to don't.
var _ docmanager.Host = (*editor)(nil)

func (ed *editor) CreateElement(tag string) *html.Element { return ed.document.CreateElement(tag) }
func (ed *editor) Element(id string) *html.Element        { return ed.element(id) }
func (ed *editor) On(id, event string, fn func())         { ed.on(id, event, fn) }

func (ed *editor) Storage() storage.Adapter { return ed.storage }
func (ed *editor) Doc() *model.Document     { return ed.doc }
func (ed *editor) SetDoc(d *model.Document) { ed.doc = d }
func (ed *editor) DocID() string            { return ed.docID }
func (ed *editor) SetCurrentDocID(id string) {
	ed.docID = id
	saveCurrentDocID(id)
}
func (ed *editor) DefaultPageSize() string { return ed.config.DefaultPageSize }
func (ed *editor) NewReplicaID() string    { return newReplicaID() }

func (ed *editor) Save()                  { ed.save() }
func (ed *editor) FlushSave()             { ed.flushSave() }
func (ed *editor) MarkSaving()            { ed.setSaveStatus(saveStatusPending) }
func (ed *editor) MarkSaved()             { ed.setSaveStatus(saveStatusSaved) }
func (ed *editor) ResizeCanvas()          { ed.resizeCanvas() }
func (ed *editor) Redraw()                { ed.redraw() }
func (ed *editor) CheckLanguageMismatch() { ed.checkLanguageMismatch() }
func (ed *editor) InitUndo()              { ed.initUndo() }

func (ed *editor) TryBeginAsync(key string) bool { return ed.tryBeginAsync(key) }
func (ed *editor) EndAsync(key string)           { ed.endAsync(key) }

func (ed *editor) PromptText(title, defaultValue string, onSubmit func(value string, ok bool)) {
	ed.promptText(title, defaultValue, onSubmit)
}
func (ed *editor) ConfirmAction(title, message, confirmLabel string, danger bool, onConfirm func()) {
	ed.confirmAction(title, message, confirmLabel, danger, onConfirm)
}
func (ed *editor) NewFlatButton(iconName, label, title string, onClick func()) (*html.Element, js.Func) {
	return ed.newFlatButton(iconName, label, title, onClick)
}

//go:build js && wasm

// documentmanager.go is the browser-side half of the document manager
// panel (#docmanager-panel, task #81): listing every document the
// configured StorageAdapter holds, opening a different one,
// duplicating one, deleting one, and starting a brand new one --
// exactly the multi-document manager storagemodel.go's own doc
// comment anticipated ("every adapter already speaks in terms of IDs
// so a future multi-document manager (task 81) can reuse this same
// interface unchanged"). documentmanagermodel.go (no js/wasm
// dependency) carries the pure logic: deriving a title from a
// document's own content, ordering the list, and generating fresh
// document IDs.
package main

import "github.com/elaous/gojiberry/domrt/browser"

// docManagerStorageKey is where the currently-open document's own ID
// persists across reloads -- a plain LocalStorage key, deliberately
// not routed through the configured StorageAdapter, the same
// "meta-information outlives any one document, keep it separate from
// the document's own storage" reasoning configStorageKey's own doc
// comment draws for settings. Always LocalStorage regardless of which
// backend the document itself is saved through, since which document
// is open is this browser's own bookkeeping, not something a Remote
// backend's other clients should see or share.
const docManagerStorageKey = "ondesign-current-doc"

// loadCurrentDocID returns the last-open document's own ID, or
// storageDefaultDocID (the fixed single-document key every install
// before this feature shipped already saved under) if none was ever
// recorded -- the same no-migration-step posture
// localStorageDocKey's own doc comment takes.
func loadCurrentDocID() string {
	if id, ok := browser.LocalStorage.Get(docManagerStorageKey); ok && id != "" {
		return id
	}
	return storageDefaultDocID
}

// saveCurrentDocID persists which document is open, so a reload -- or
// a future session opening this same browser again -- resumes on the
// same one rather than snapping back to storageDefaultDocID.
func saveCurrentDocID(id string) {
	browser.LocalStorage.Set(docManagerStorageKey, id)
}

// wireDocumentManager hooks up the toolbar's Documents button, the
// panel's own close/New Document buttons -- every row's own
// Open/Duplicate/Delete buttons are added fresh each render by
// renderDocumentManagerRows instead, since the set of documents (and
// therefore of rows/ids) changes over time.
func (ed *editor) wireDocumentManager() {
	ed.on("toolbar-docmanager", "click", ed.openDocumentManager)
	ed.on("docmanager-close", "click", func() {
		ed.element("docmanager-panel").ClassListAdd("hidden")
	})
	ed.on("docmanager-new", "click", ed.newDocumentFromManager)
}

// openDocumentManager shows the panel and (re)renders its list fresh
// every time it opens, in case documents were saved/deleted since it
// was last open.
func (ed *editor) openDocumentManager() {
	ed.element("docmanager-panel").ClassListRemove("hidden")
	ed.renderDocumentManagerList()
}

// renderDocumentManagerList shows a loading placeholder synchronously
// (List/Load can take a real network/IndexedDB round trip -- unlike
// LocalStorage's genuinely synchronous calls, see flushSave's own doc
// comment), then rebuilds #docmanager-list for real once every
// document's own metadata and content have loaded. The blocking
// storage calls run in their own goroutine, not directly in this
// click-handler callback -- the same deadlock flushSave's own doc
// comment describes for a blocking IndexedDB/Remote call reached
// directly from a JS-callback goroutine.
func (ed *editor) renderDocumentManagerList() {
	list := ed.element("docmanager-list")
	list.SetInnerHTML("")
	loading := ed.document.CreateElement("div")
	loading.SetTextContent("Loading…")
	loading.ClassListAdd("docmanager-empty")
	list.AppendChild(loading)

	storage := ed.storage
	currentID := ed.docID
	go func() {
		metas, err := storage.List()
		if err != nil {
			ed.renderDocumentManagerMessage("Couldn't list saved documents: " + err.Error())
			return
		}
		summaries := make([]documentSummary, 0, len(metas))
		for _, meta := range metas {
			data, ok, err := storage.Load(meta.ID)
			if err != nil || !ok {
				continue // one unreadable entry shouldn't blank the whole list
			}
			summaries = append(summaries, summarizeDocument(meta, data))
		}
		sortDocumentSummaries(summaries)
		ed.renderDocumentManagerRows(summaries, currentID)
	}()
}

// renderDocumentManagerMessage replaces #docmanager-list's contents
// with a single plain message -- used for both the "nothing saved
// yet" and the "List itself failed" cases, the same "don't just show
// a blank panel" posture the outline panel's own empty state takes.
func (ed *editor) renderDocumentManagerMessage(text string) {
	list := ed.element("docmanager-list")
	list.SetInnerHTML("")
	empty := ed.document.CreateElement("div")
	empty.SetTextContent(text)
	empty.ClassListAdd("docmanager-empty")
	list.AppendChild(empty)
}

// renderDocumentManagerRows paints one row per summary -- title, a
// meta caption (documentManagerMetaText), and Open/Duplicate/Delete
// buttons, the current document marked and given no Open button of
// its own (opening the document that's already open is a no-op the
// UI shouldn't offer). Called back from renderDocumentManagerList's
// own goroutine once its List/Load round trip finishes.
func (ed *editor) renderDocumentManagerRows(summaries []documentSummary, currentID string) {
	if len(summaries) == 0 {
		ed.renderDocumentManagerMessage("No saved documents yet")
		return
	}
	list := ed.element("docmanager-list")
	list.SetInnerHTML("")
	for _, s := range summaries {
		id := s.ID
		row := ed.document.CreateElement("div")
		row.ClassListAdd("docmanager-item")
		if id == currentID {
			row.ClassListAdd("docmanager-current")
		}

		info := ed.document.CreateElement("div")
		info.ClassListAdd("docmanager-info")
		title := ed.document.CreateElement("div")
		title.ClassListAdd("docmanager-title")
		title.SetTextContent(s.Title)
		info.AppendChild(title)
		meta := ed.document.CreateElement("div")
		meta.ClassListAdd("docmanager-meta")
		meta.SetTextContent(documentManagerMetaText(s))
		info.AppendChild(meta)
		row.AppendChild(info)

		actions := ed.document.CreateElement("div")
		actions.ClassListAdd("docmanager-actions")
		if id != currentID {
			openBtn := ed.document.CreateElement("button")
			openBtn.SetTextContent("Open")
			openBtn.AddEventListener("click", jsFuncOf(func() { ed.openDocument(id) }))
			actions.AppendChild(openBtn)
		}
		dupBtn := ed.document.CreateElement("button")
		dupBtn.SetTextContent("Duplicate")
		dupBtn.AddEventListener("click", jsFuncOf(func() { ed.duplicateDocument(id) }))
		actions.AppendChild(dupBtn)
		delBtn := ed.document.CreateElement("button")
		delBtn.SetTextContent("Delete")
		delBtn.AddEventListener("click", jsFuncOf(func() { ed.deleteDocument(id) }))
		actions.AppendChild(delBtn)
		row.AppendChild(actions)

		list.AppendChild(row)
	}
}

// openDocument switches the editor to a different saved document:
// flushes whatever's currently open first (a pending autosave
// debounce would otherwise still be in flight for the document being
// left), loads id's own saved bytes, replaces ed.doc wholesale, resets
// undo history and any in-progress selection/multi-cursor state (none
// of which make sense carried over into an entirely different
// document), and persists id as the one to resume on the next reload.
func (ed *editor) openDocument(id string) {
	ed.flushSave()
	storage := ed.storage
	go func() {
		data, ok, err := storage.Load(id)
		if err != nil || !ok {
			return
		}
		d, err := unmarshalDocument(string(data), newReplicaID())
		if err != nil {
			return
		}
		d.Cursor = d.Len()
		d.Anchor = d.Cursor
		ed.doc = d
		ed.docID = id
		saveCurrentDocID(id)
		ed.initUndo()
		ed.setSaveStatus(saveStatusSaved)
		ed.element("docmanager-panel").ClassListAdd("hidden")
		ed.resizeCanvas()
		ed.redraw()
	}()
}

// duplicateDocument copies id's own saved bytes under a freshly
// generated ID -- a copy on disk, not a copy in the editor: the
// original stays exactly as saved, and the duplicate doesn't become
// the currently-open document, the same way "Duplicate" in a real
// file browser adds a new file without switching you to it.
//
// Duplicating the document that's currently open marshals ed.doc
// directly instead of loading id back from storage: flushSave's own
// write to storage is asynchronous and debounced, so a Load right
// after it could still race a still-in-flight write and pick up
// stale content -- reading the live in-memory document sidesteps that
// race entirely rather than trying to sequence around it.
func (ed *editor) duplicateDocument(id string) {
	if id == ed.docID {
		s, err := marshalDocument(ed.doc)
		if err != nil {
			return
		}
		data := []byte(s)
		storage := ed.storage
		go func() {
			if err := storage.Save(newDocumentID(), data); err != nil {
				return
			}
			ed.renderDocumentManagerList()
		}()
		return
	}
	storage := ed.storage
	go func() {
		data, ok, err := storage.Load(id)
		if err != nil || !ok {
			return
		}
		if err := storage.Save(newDocumentID(), data); err != nil {
			return
		}
		ed.renderDocumentManagerList()
	}()
}

// deleteDocument removes id from storage after a confirmation prompt
// -- a destructive, unrecoverable action deserves one, the same
// posture the page-size picker's own custom-size prompt takes for a
// different kind of "ask before acting" moment. Deleting the
// currently-open document leaves it open in the editor itself
// (nothing forces a switch away); it just disappears from storage and
// the list, the same way deleting a file a text editor still has open
// doesn't close that editor.
func (ed *editor) deleteDocument(id string) {
	if !browser.Window().Confirm("Delete this document? This can't be undone.") {
		return
	}
	storage := ed.storage
	go func() {
		if err := storage.Delete(id); err != nil {
			return
		}
		ed.renderDocumentManagerList()
	}()
}

// newDocumentFromManager starts a brand new, blank document: flushes
// whatever's currently open, then switches to a fresh ID/replica with
// an empty document (no welcome text -- that's only for a genuinely
// first-ever install, see loadDocument's own doc comment) sized to
// the configured default page size, and saves it immediately so it
// shows up in the list right away rather than only after the autosave
// debounce eventually fires.
func (ed *editor) newDocumentFromManager() {
	ed.flushSave()
	id := newDocumentID()
	d := newDocumentWithReplica(newReplicaID())
	d.PageSize = ed.config.DefaultPageSize
	ed.doc = d
	ed.docID = id
	saveCurrentDocID(id)
	ed.initUndo()
	ed.setSaveStatus(saveStatusPending)
	ed.element("docmanager-panel").ClassListAdd("hidden")
	ed.resizeCanvas()
	ed.redraw()
	ed.flushSave() // saved immediately, not debounced -- see this func's own doc comment
}

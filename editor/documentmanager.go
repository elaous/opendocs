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
// panel's own close/New Document/search/sort controls -- every card's
// own Open/Duplicate/Delete buttons are added fresh each render by
// renderDocumentManagerCards instead, since the set of documents (and
// therefore of cards/ids) changes over time.
func (ed *editor) wireDocumentManager() {
	ed.on("toolbar-docmanager", "click", ed.openDocumentManager)
	ed.on("docmanager-close", "click", func() {
		ed.element("docmanager-panel").ClassListAdd("hidden")
	})
	ed.on("docmanager-new", "click", ed.newDocumentFromManager)

	search := ed.element("docmanager-search")
	ed.on("docmanager-search", "input", func() {
		ed.docManagerQuery = search.GetValue()
		ed.applyDocumentManagerFilter()
	})
	sortSelect := ed.element("docmanager-sort")
	ed.on("docmanager-sort", "change", func() {
		ed.docManagerSortByName = sortSelect.GetValue() == "name"
		ed.applyDocumentManagerFilter()
	})
}

// openDocumentManager shows the panel, resets its search box to empty
// (the same "never reopens a panel showing a stale filter from last
// time" posture toggleFontPicker/openSpecialCharPicker already take
// for their own search boxes), and (re)loads its list fresh -- in
// case documents were saved/deleted since it was last open.
func (ed *editor) openDocumentManager() {
	ed.element("docmanager-panel").ClassListRemove("hidden")
	ed.docManagerQuery = ""
	ed.element("docmanager-search").SetValue("")
	ed.renderDocumentManagerList()
}

// renderDocumentManagerList shows a loading placeholder synchronously
// (List/Load can take a real network/IndexedDB round trip -- unlike
// LocalStorage's genuinely synchronous calls, see flushSave's own doc
// comment), then caches every document's own metadata/content as
// ed.docManagerSummaries once loaded and renders it. The blocking
// storage calls run in their own goroutine, not directly in this
// click-handler callback -- the same deadlock flushSave's own doc
// comment describes for a blocking IndexedDB/Remote call reached
// directly from a JS-callback goroutine.
func (ed *editor) renderDocumentManagerList() {
	grid := ed.element("docmanager-list")
	grid.SetInnerHTML("")
	loading := ed.document.CreateElement("div")
	loading.SetTextContent("Loading…")
	loading.ClassListAdd("docmanager-empty")
	grid.AppendChild(loading)

	storage := ed.storage
	go func() {
		metas, err := storage.List()
		if err != nil {
			ed.docManagerSummaries = nil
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
		ed.docManagerSummaries = summaries
		ed.applyDocumentManagerFilter()
	}()
}

// applyDocumentManagerFilter re-filters/re-sorts ed.docManagerSummaries
// (already loaded -- see renderDocumentManagerList) against the
// search box's current query and the sort control's current mode, and
// re-renders. No storage round trip -- see filterDocumentSummaries's
// own doc comment for why re-filtering what's already in memory, not
// a fresh List/Load, is what runs on every keystroke/change here.
func (ed *editor) applyDocumentManagerFilter() {
	filtered := filterDocumentSummaries(ed.docManagerSummaries, ed.docManagerQuery)
	// filterDocumentSummaries returns its input slice as-is (same
	// backing array as ed.docManagerSummaries) when the query is
	// empty -- sort a copy instead of filtered directly, so sorting
	// the visible list in place never reorders the cached one
	// underneath it.
	sorted := append([]documentSummary(nil), filtered...)
	if ed.docManagerSortByName {
		sortDocumentSummariesByName(sorted)
	} else {
		sortDocumentSummariesByModified(sorted)
	}
	ed.renderDocumentManagerCards(sorted)
}

// renderDocumentManagerMessage replaces #docmanager-list's contents
// with a single plain message -- used for both the "nothing saved
// yet"/"no matches" and the "List itself failed" cases, the same
// "don't just show a blank panel" posture the outline panel's own
// empty state takes.
func (ed *editor) renderDocumentManagerMessage(text string) {
	grid := ed.element("docmanager-list")
	grid.SetInnerHTML("")
	empty := ed.document.CreateElement("div")
	empty.SetTextContent(text)
	empty.ClassListAdd("docmanager-empty")
	grid.AppendChild(empty)
}

// renderDocumentManagerCards paints one card per summary in a grid --
// a text preview (documentSummary.Preview, styled to look like a small
// page), title, a meta caption (documentManagerMetaText), and
// Open/Duplicate/Delete buttons, the current document marked and given
// no Open button of its own (opening the document that's already open
// is a no-op the UI shouldn't offer). Called from
// applyDocumentManagerFilter every time the loaded list, search query,
// or sort mode changes.
func (ed *editor) renderDocumentManagerCards(summaries []documentSummary) {
	if len(summaries) == 0 {
		if ed.docManagerQuery != "" {
			ed.renderDocumentManagerMessage("No documents match \"" + ed.docManagerQuery + "\"")
		} else {
			ed.renderDocumentManagerMessage("No saved documents yet")
		}
		return
	}
	currentID := ed.docID
	grid := ed.element("docmanager-list")
	grid.SetInnerHTML("")
	for _, s := range summaries {
		id := s.ID
		card := ed.document.CreateElement("div")
		card.ClassListAdd("docmanager-card")
		if id == currentID {
			card.ClassListAdd("docmanager-current")
		}

		preview := ed.document.CreateElement("div")
		preview.ClassListAdd("docmanager-preview")
		preview.SetTextContent(s.Preview)
		card.AppendChild(preview)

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
		card.AppendChild(info)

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
		card.AppendChild(actions)

		grid.AppendChild(card)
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

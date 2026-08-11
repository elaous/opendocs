//go:build js && wasm

// actions.go is the panel's own document actions -- open/duplicate/
// edit-tags/delete/restore/permanently-delete/empty-trash/new --
// triggered from the panel's own New Document button (docmanager.go)
// or the per-card context menu (menu.go).
package docmanager

import (
	"strconv"
	"strings"

	"github.com/elaous/opendocs/editor/model"
)

// OpenDocument switches the editor to a different saved document:
// flushes whatever's currently open first (a pending autosave
// debounce would otherwise still be in flight for the document being
// left), loads id's own saved bytes, replaces the live document
// wholesale, resets undo history and any in-progress selection/multi-
// cursor state (none of which make sense carried over into an
// entirely different document), and persists id as the one to resume
// on the next reload. Guarded by TryBeginAsync/EndAsync (task #164) --
// a card can only be clicked while its own document isn't already open
// (see renderCards), but a rapid double-click on two different cards
// before the first Load lands would otherwise race two swaps against
// the live document; the guard makes the second click a no-op instead.
func (m *Manager) OpenDocument(id string) {
	if !m.host.TryBeginAsync("doc-open") {
		return
	}
	m.host.FlushSave()
	adapter := m.host.Storage()
	go func() {
		defer m.host.EndAsync("doc-open")
		data, ok, err := adapter.Load(id)
		if err != nil || !ok {
			return
		}
		d, err := model.UnmarshalDocument(string(data), m.host.NewReplicaID())
		if err != nil {
			return
		}
		d.Cursor = d.Len()
		d.Anchor = d.Cursor
		m.host.SetDoc(d)
		m.host.SetCurrentDocID(id)
		m.host.InitUndo()
		m.host.MarkSaved()
		m.host.Element("docmanager-panel").ClassListAdd("hidden")
		m.host.ResizeCanvas()
		m.host.Redraw()
		m.host.CheckLanguageMismatch()
	}()
}

// Duplicate copies id's own saved bytes under a freshly generated ID
// -- a copy on disk, not a copy in the editor: the original stays
// exactly as saved, and the duplicate doesn't become the currently-
// open document, the same way "Duplicate" in a real file browser adds
// a new file without switching you to it.
//
// Duplicating the document that's currently open marshals the live
// document directly instead of loading id back from storage: a
// debounced flush's own write to storage is asynchronous, so a Load
// right after it could still race a still-in-flight write and pick up
// stale content -- reading the live in-memory document sidesteps that
// race entirely rather than trying to sequence around it.
//
// Guarded by TryBeginAsync/EndAsync (task #164), one key shared by
// both branches -- a rapid double-click on the same card's own
// Duplicate action would otherwise be able to fire two overlapping
// Saves under two different fresh IDs before the first one's own
// list reload lands.
func (m *Manager) Duplicate(id string) {
	if !m.host.TryBeginAsync("doc-duplicate") {
		return
	}
	if id == m.host.DocID() {
		s, err := model.MarshalDocument(m.host.Doc())
		if err != nil {
			m.host.EndAsync("doc-duplicate")
			return
		}
		data := []byte(s)
		adapter := m.host.Storage()
		go func() {
			defer m.host.EndAsync("doc-duplicate")
			if err := adapter.Save(model.NewDocumentID(), data); err != nil {
				return
			}
			m.load()
		}()
		return
	}
	adapter := m.host.Storage()
	go func() {
		defer m.host.EndAsync("doc-duplicate")
		data, ok, err := adapter.Load(id)
		if err != nil || !ok {
			return
		}
		if err := adapter.Save(model.NewDocumentID(), data); err != nil {
			return
		}
		m.load()
	}()
}

// EditTags prompts for id's own tags -- a single comma-separated text
// field, prefilled with its current tags joined by ", " -- and applies
// the result via model.Document.SetDocumentTags. A cancelled prompt
// returns ok=false the same as an OK on a blank field returns
// answer="", so an empty result here is treated as "no change" rather
// than wiping existing tags.
//
// Same live-doc-vs-load-mutate-save duality Duplicate's own doc
// comment explains: editing the currently-open document's own tags
// mutates it directly and goes through the normal save debounce (so
// its own unsaved-state UI stays consistent), while any other document
// is loaded, mutated, and saved back out immediately. The live-doc
// branch patches m.summaries directly and re-renders from that, rather
// than a fresh list reload -- the same race Duplicate's own doc
// comment describes (a debounced/still-in-flight save can lose to a
// Load that reads storage before it lands) would otherwise show stale
// (pre-edit) tags on the card that was just edited.
//
// The other-document branch is guarded by TryBeginAsync/EndAsync (task
// #164, key "doc-tags") for the Load/Save round trip itself.
func (m *Manager) EditTags(id string) {
	if id == m.host.DocID() {
		doc := m.host.Doc()
		m.host.PromptText("Tags (comma-separated)", strings.Join(doc.Tags, ", "), func(answer string, ok bool) {
			if !ok || answer == "" {
				return
			}
			doc.SetDocumentTags(answer)
			m.host.Save()
			for i := range m.summaries {
				if m.summaries[i].ID == id {
					m.summaries[i].Tags = doc.Tags
					break
				}
			}
			m.applyFilter()
		})
		return
	}
	if !m.host.TryBeginAsync("doc-tags") {
		return
	}
	adapter := m.host.Storage()
	go func() {
		data, ok, err := adapter.Load(id)
		if err != nil || !ok {
			m.host.EndAsync("doc-tags")
			return
		}
		d, err := model.UnmarshalDocument(string(data), "docmanager-tag-edit")
		if err != nil {
			m.host.EndAsync("doc-tags")
			return
		}
		m.host.PromptText("Tags (comma-separated)", strings.Join(d.Tags, ", "), func(answer string, ok bool) {
			defer m.host.EndAsync("doc-tags")
			if !ok || answer == "" {
				return
			}
			d.SetDocumentTags(answer)
			out, err := model.MarshalDocument(d)
			if err != nil {
				return
			}
			if err := adapter.Save(id, []byte(out)); err != nil {
				return
			}
			m.load()
		})
	}()
}

// DeleteDocument moves id to the trash (model.Document.SoftDelete) --
// no confirmation dialog, since this step is fully reversible via
// RestoreDocument below. The document's own content is untouched, just
// re-saved with Deleted/DeletedAt set, so it round-trips back exactly.
// PermanentlyDeleteDocument (below) is where the one truly irreversible
// step left in the trash system lives, behind its own confirmation.
// Deleting the currently-open document leaves it open in the editor
// itself (nothing forces a switch away).
func (m *Manager) DeleteDocument(id string) {
	if id == m.host.DocID() {
		doc := m.host.Doc()
		doc.SoftDelete()
		m.host.Save()
		m.setSummaryTrashed(id, true, doc.DeletedAt)
		return
	}
	if !m.host.TryBeginAsync("doc-delete") {
		return
	}
	adapter := m.host.Storage()
	go func() {
		defer m.host.EndAsync("doc-delete")
		data, ok, err := adapter.Load(id)
		if err != nil || !ok {
			return
		}
		d, err := model.UnmarshalDocument(string(data), "docmanager-trash")
		if err != nil {
			return
		}
		d.SoftDelete()
		out, err := model.MarshalDocument(d)
		if err != nil {
			return
		}
		if err := adapter.Save(id, []byte(out)); err != nil {
			return
		}
		m.setSummaryTrashed(id, true, d.DeletedAt)
	}()
}

// RestoreDocument takes id back out of the trash -- the trash view's
// own Restore action, the mirror image of DeleteDocument. No
// confirmation dialog: like the delete itself, this is fully
// reversible (DeleteDocument again).
func (m *Manager) RestoreDocument(id string) {
	if id == m.host.DocID() {
		doc := m.host.Doc()
		doc.Restore()
		m.host.Save()
		m.setSummaryTrashed(id, false, "")
		return
	}
	if !m.host.TryBeginAsync("doc-restore") {
		return
	}
	adapter := m.host.Storage()
	go func() {
		defer m.host.EndAsync("doc-restore")
		data, ok, err := adapter.Load(id)
		if err != nil || !ok {
			return
		}
		d, err := model.UnmarshalDocument(string(data), "docmanager-restore")
		if err != nil {
			return
		}
		d.Restore()
		out, err := model.MarshalDocument(d)
		if err != nil {
			return
		}
		if err := adapter.Save(id, []byte(out)); err != nil {
			return
		}
		m.setSummaryTrashed(id, false, "")
	}()
}

// setSummaryTrashed patches m.summaries in place -- DeleteDocument/
// RestoreDocument's own shared tail -- rather than a full list reload,
// the same "already know the new value, just re-filter/re-sort what's
// in memory" posture EditTags's own live-doc branch takes for a tag
// edit.
func (m *Manager) setSummaryTrashed(id string, deleted bool, deletedAt string) {
	for i := range m.summaries {
		if m.summaries[i].ID == id {
			m.summaries[i].Deleted = deleted
			m.summaries[i].DeletedAt = deletedAt
			break
		}
	}
	m.applyFilter()
}

// PermanentlyDeleteDocument removes id from storage for real, after a
// confirmation dialog -- the one truly irreversible step the trash
// system has left. Guarded by TryBeginAsync/EndAsync (task #164)
// inside the confirmation's own callback: ConfirmAction already blocks
// a second click from opening its own dialog while one is showing, but
// two already-confirmed clicks queued up before the first lands could
// otherwise both fire.
func (m *Manager) PermanentlyDeleteDocument(id string) {
	m.host.ConfirmAction("Delete permanently", "Permanently delete this document? This can't be undone.", "Delete Permanently", true, func() {
		if !m.host.TryBeginAsync("doc-delete-permanent") {
			return
		}
		adapter := m.host.Storage()
		go func() {
			defer m.host.EndAsync("doc-delete-permanent")
			if err := adapter.Delete(id); err != nil {
				return
			}
			m.load()
		}()
	})
}

// EmptyTrash permanently deletes every currently-trashed document at
// once, after a single confirmation dialog -- the trash view's own
// bulk action, alongside PermanentlyDeleteDocument's per-item one. A
// no-op with nothing to confirm when the trash is already empty.
func (m *Manager) EmptyTrash() {
	trashed := model.TrashedDocumentSummaries(m.summaries)
	if len(trashed) == 0 {
		return
	}
	m.host.ConfirmAction("Empty trash", "Permanently delete all "+strconv.Itoa(len(trashed))+" documents in the trash? This can't be undone.", "Empty Trash", true, func() {
		if !m.host.TryBeginAsync("doc-empty-trash") {
			return
		}
		adapter := m.host.Storage()
		go func() {
			defer m.host.EndAsync("doc-empty-trash")
			for _, s := range trashed {
				_ = adapter.Delete(s.ID) // best-effort; one failure shouldn't block the rest
			}
			m.load()
		}()
	})
}

// NewDocument starts a brand new, blank document: flushes whatever's
// currently open, then switches to a fresh ID/replica with an empty
// document (no welcome text -- that's only for a genuinely first-ever
// install) sized to the configured default page size, and saves it
// immediately so it shows up in the list right away rather than only
// after the autosave debounce eventually fires.
func (m *Manager) NewDocument() {
	m.host.FlushSave()
	id := model.NewDocumentID()
	d := model.NewDocumentWithReplica(m.host.NewReplicaID())
	d.PageSize = m.host.DefaultPageSize()
	m.host.SetDoc(d)
	m.host.SetCurrentDocID(id)
	m.host.InitUndo()
	m.host.MarkSaving()
	m.host.Element("docmanager-panel").ClassListAdd("hidden")
	m.host.ResizeCanvas()
	m.host.Redraw()
	m.host.FlushSave() // saved immediately, not debounced -- see this func's own doc comment
}

//go:build js && wasm

// versions.go is the browser-side half of Document versioning (task
// #157, ui/versionpanel.gox): an explicit "Save Version Now" action
// (optionally labeled) plus a browse/restore/delete list, persisted
// through ed.versions (always a storage.IndexedDBVersionStore -- see
// editor/storage/versions.go's own doc comment for why version history
// doesn't follow ed.storage's own configurable backend choice at all).
//
// Restoring a version mirrors documentmanager.go's own openDocument
// almost exactly -- "restoring just replaces, the same way opening a
// different document already does" -- except restoreVersion also
// re-saves through ed.storage afterward (openDocument never needs to:
// switching to a different document's own storage record is already
// correct and untouched, but restoring OVERWRITES what "current" means
// for the SAME docID, so the live record has to be brought in line with
// it explicitly, or a reload would silently revert the restore).
//
// No diff view here, and no automatic autosave-cadence snapshots --
// both explicitly out of v1's scope, see docs/CHANGELOG.md's own
// writeup for this task.
package editor

import (
	"strconv"
	"time"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/OnDesign/editor/storage"
	"github.com/elaous/gojiberry/domrt/browser"
)

// wireVersionPanel hooks up the panel's own Close/Save Version Now
// controls -- opening the panel itself is the File menu's own Version
// History… item (filemenu.go); each version row's own Restore/Delete
// buttons are added fresh by renderVersionList instead, since the list
// of versions changes over time.
func (ed *editor) wireVersionPanel() {
	ed.on("version-close", "click", func() {
		ed.element("version-panel").ClassListAdd("hidden")
	})
	ed.on("version-save-now", "click", ed.saveNamedVersion)
}

// openVersionPanel shows the panel and (re)loads its list fresh -- in
// case versions were saved/deleted since it was last open.
func (ed *editor) openVersionPanel() {
	ed.element("version-panel").ClassListRemove("hidden")
	ed.renderVersionList()
}

// saveNamedVersion prompts for an optional label and saves a new
// version of the currently-open document's own live content. Unlike
// tag.go's own openBlockTagPrompt (where a cancelled/blank prompt means
// "no change", to avoid silently wiping existing data), an unlabeled
// version is a valid, common, low-risk outcome, not a destructive one --
// so this always saves regardless of what Prompt returns, treating ""
// as "no label" rather than "abort".
//
// Marshals ed.doc directly rather than loading id back from storage --
// the same race duplicateDocument's own doc comment describes
// (flushSave's own write is debounced/asynchronous, so a Load right
// after it could still pick up stale content) -- reading the live
// in-memory document sidesteps that race entirely.
func (ed *editor) saveNamedVersion() {
	ed.promptText("Label this version (optional)", "", func(label string, ok bool) {
		s, err := model.MarshalDocument(ed.doc)
		if err != nil {
			return
		}
		data := []byte(s)
		versions := ed.versions
		docID := ed.docID
		go func() {
			if _, err := versions.SaveVersion(docID, data, label); err != nil {
				return
			}
			// Keeps autoSaveVersionIfDirty's own next tick from
			// immediately duplicating a version the user just saved by
			// hand -- see lastVersionSnapshotText's own doc comment
			// (main.gox).
			ed.lastVersionSnapshotText = s
			ed.renderVersionList()
		}()
	})
}

// versionAutosaveInterval is how often autoSaveVersionIfDirty checks
// for unsaved changes worth snapshotting (task #226: "versions should
// save automatically, not only on manual Save Version") -- long enough
// that it never competes with save()'s own much shorter content-
// autosave debounce (a wholly different concern: that one keeps the
// *current* document from being lost, this one builds *restorable
// history* of it over time), short enough that a real editing session
// accumulates more than one checkpoint. 10 minutes matches Word's own
// AutoRecover default -- a reasonable, well-precedented starting point
// absent a specific requirement for something else.
const versionAutosaveInterval = 10 * 60 * 1000 // milliseconds, window.SetInterval's own unit

// autoSaveVersionIfDirty is versionAutosaveInterval's own periodic
// tick (wired once from wire(), main.gox): saves a new "Autosaved"
// version of the live document, but only when its content actually
// differs from whichever version (manual or automatic) was saved most
// recently -- an unedited document between ticks would otherwise pile
// up identical duplicates in the version list forever. Deliberately
// runs regardless of ed.viewMode: like downloadCurrentImage's own
// "Download Image" action, saving a version only ever *reads* the
// document, so View mode's own mutation-blocking has nothing to do
// with it.
//
// Guarded by tryBeginAsync (task #164, guard.go): without it, a tick
// landing while the previous one's own SaveVersion call is still in
// flight would see the same still-stale lastVersionSnapshotText (not
// updated until that earlier call's own goroutine finishes) and save
// a duplicate -- caught by this file's own e2e coverage
// (verify_versions.ts) running a short ?versionAutosaveMs= interval,
// where an IndexedDB round trip taking a real fraction of the tick
// interval is far more likely to actually happen than at production's
// 10-minute spacing, but the race exists at any interval.
func (ed *editor) autoSaveVersionIfDirty() {
	s, err := model.MarshalDocument(ed.doc)
	if err != nil || s == ed.lastVersionSnapshotText {
		return
	}
	if !ed.tryBeginAsync("autoSaveVersion") {
		return
	}
	data := []byte(s)
	versions := ed.versions
	docID := ed.docID
	go func() {
		defer ed.endAsync("autoSaveVersion")
		if _, err := versions.SaveVersion(docID, data, "Autosaved"); err != nil {
			return
		}
		ed.lastVersionSnapshotText = s
		// Only refresh the panel's own list if it's actually open --
		// unlike saveNamedVersion (a direct response to the user's own
		// click on that exact panel), this fires on a background timer
		// that could land while the panel is closed or another one
		// entirely is open, and re-rendering a hidden panel would just
		// be wasted work.
		if !ed.element("version-panel").ClassListContains("hidden") {
			ed.renderVersionList()
		}
	}()
}

// renderVersionList shows a loading placeholder synchronously (the
// IndexedDB round trip isn't genuinely synchronous -- see
// renderDocumentManagerList's own doc comment for the same reasoning),
// then rebuilds #version-list from ed.versions.ListVersions's own
// newest-first result once it resolves.
func (ed *editor) renderVersionList() {
	releaseJSFuncs(ed.versionListFuncs)
	ed.versionListFuncs = nil
	list := ed.element("version-list")
	list.SetInnerHTML("")
	loading := ed.document.CreateElement("div")
	loading.SetTextContent("Loading…")
	loading.ClassListAdd("version-empty")
	list.AppendChild(loading)

	versions := ed.versions
	docID := ed.docID
	go func() {
		metas, err := versions.ListVersions(docID)
		if err != nil {
			ed.renderVersionMessage("Couldn't list versions: " + err.Error())
			return
		}
		ed.renderVersionItems(metas)
	}()
}

// renderVersionMessage replaces #version-list's contents with a single
// plain message -- the same "don't just show a blank panel" posture
// renderDocumentManagerMessage's own doc comment describes.
func (ed *editor) renderVersionMessage(text string) {
	releaseJSFuncs(ed.versionListFuncs)
	ed.versionListFuncs = nil
	list := ed.element("version-list")
	list.SetInnerHTML("")
	empty := ed.document.CreateElement("div")
	empty.SetTextContent(text)
	empty.ClassListAdd("version-empty")
	list.AppendChild(empty)
}

// formatVersionTimestamp renders a VersionMeta.CreatedAt (RFC3339, always
// parseable since IndexedDBVersionStore is the only writer) in local
// time, the same "Jan 2, 3:04 PM" layout renderHistory's own doc
// comment uses for command history entries. A parse failure (should
// never happen) falls back to the raw string rather than panicking.
func formatVersionTimestamp(createdAt string) string {
	t, err := time.Parse(time.RFC3339, createdAt)
	if err != nil {
		return createdAt
	}
	return t.Local().Format("Jan 2, 3:04 PM")
}

// renderVersionItems paints one row per version, newest first: its
// label (or "Unlabeled" when none was given), a formatted timestamp and
// size, and Restore/Delete buttons. Called from renderVersionList once
// ListVersions resolves.
func (ed *editor) renderVersionItems(metas []storage.VersionMeta) {
	if len(metas) == 0 {
		ed.renderVersionMessage("No versions saved yet")
		return
	}
	releaseJSFuncs(ed.versionListFuncs)
	ed.versionListFuncs = nil
	list := ed.element("version-list")
	list.SetInnerHTML("")
	for _, meta := range metas {
		id := meta.ID
		item := ed.document.CreateElement("div")
		item.ClassListAdd("version-item")

		label := ed.document.CreateElement("div")
		label.ClassListAdd("version-item-label")
		if meta.Label != "" {
			label.SetTextContent(meta.Label)
		} else {
			label.SetTextContent("Unlabeled")
		}
		item.AppendChild(label)

		info := ed.document.CreateElement("div")
		info.ClassListAdd("version-item-meta")
		info.SetTextContent(formatVersionTimestamp(meta.CreatedAt) + " · " + strconv.Itoa(meta.Size) + " bytes")
		item.AppendChild(info)

		actions := ed.document.CreateElement("div")
		actions.ClassListAdd("version-item-actions")

		restoreBtn := ed.document.CreateElement("button")
		restoreBtn.SetTextContent("Restore")
		restoreBtn.SetAttribute("title", "Restore this version, replacing the current content")
		restoreFn := jsFuncOf(func() { ed.restoreVersion(id) })
		restoreBtn.AddEventListener("click", restoreFn)
		ed.versionListFuncs = append(ed.versionListFuncs, restoreFn)
		actions.AppendChild(restoreBtn)

		deleteBtn := ed.document.CreateElement("button")
		deleteBtn.SetTextContent("Delete")
		deleteBtn.SetAttribute("title", "Delete this version")
		deleteFn := jsFuncOf(func() { ed.deleteVersion(id) })
		deleteBtn.AddEventListener("click", deleteFn)
		ed.versionListFuncs = append(ed.versionListFuncs, deleteFn)
		actions.AppendChild(deleteBtn)

		item.AppendChild(actions)
		list.AppendChild(item)
	}
}

// restoreVersion replaces the currently-open document wholesale with
// versionID's own saved content -- mirrors openDocument's own
// flush-then-replace-then-reset-undo sequence, plus a final ed.save()
// (see this file's own top doc comment for why that extra step is
// necessary here but not there).
func (ed *editor) restoreVersion(versionID string) {
	if !browser.Window().Confirm("Restore this version? Your current content will be replaced (though still saved in its own version history).") {
		return
	}
	ed.flushSave()
	versions := ed.versions
	docID := ed.docID
	go func() {
		data, ok, err := versions.LoadVersion(docID, versionID)
		if err != nil || !ok {
			return
		}
		d, err := model.UnmarshalDocument(string(data), newReplicaID())
		if err != nil {
			return
		}
		d.Cursor = d.Len()
		d.Anchor = d.Cursor
		ed.doc = d
		ed.initUndo()
		ed.element("version-panel").ClassListAdd("hidden")
		ed.resizeCanvas()
		ed.redraw()
		ed.save()
	}()
}

// deleteVersion removes one saved version after a confirmation prompt
// -- the same destructive-action posture deleteDocument's own doc
// comment describes.
func (ed *editor) deleteVersion(versionID string) {
	if !browser.Window().Confirm("Delete this version? This can't be undone.") {
		return
	}
	versions := ed.versions
	docID := ed.docID
	go func() {
		if err := versions.DeleteVersion(docID, versionID); err != nil {
			return
		}
		ed.renderVersionList()
	}()
}

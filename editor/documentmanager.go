//go:build js && wasm

// documentmanager.go is the browser-side half of the document manager
// panel (#docmanager-panel, task #81): listing every document the
// configured storage.Adapter holds, opening a different one,
// duplicating one, deleting one, and starting a brand new one --
// exactly the multi-document manager editor/storage's own doc
// comment anticipated ("every adapter already speaks in terms of IDs
// so a future multi-document manager (task 81) can reuse this same
// interface unchanged"). documentmanager.go (no js/wasm
// dependency) carries the pure logic: deriving a title from a
// document's own content, ordering the list, and generating fresh
// document IDs.
//
// Task #126 replaced each card's own always-visible Open/Duplicate/
// Delete button row with two interactions closer to a real file
// browser's own: clicking a card opens it directly
// (renderDocumentManagerCards' own click listener), and Duplicate/
// Delete moved into a small context menu (openDocManagerMenu/
// closeDocManagerMenu) opened by a right-click
// (html.Element.OnContextMenu, gojiberry's own suppress-the-native-
// menu-and-report-position primitive) or a touch long-press (hand-
// rolled here via touchstart/touchmove/touchend and
// browser.Window().SetTimeout/ClearTimeout, the same debounce-timer
// idiom save()'s own doc comment describes -- gojiberry has no touch
// event wrapper to reuse). Rename isn't here yet: it needs documents
// to gain an actual editable title field first (today's Title is
// derived read-only from content -- see documentTitle's own doc
// comment), which is its own scope, not just UI. Multi-select is
// similarly still open -- see docs/ROADMAP.md's own Document
// lifecycle entry for both.
package editor

import (
	"fmt"
	"strings"
	"syscall/js"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/storage"
)

// docManagerLongPressMS is how long a touch has to hold still before
// it counts as a long-press (opening the same per-card context menu a
// right-click would) rather than the start of a scroll -- 500ms, the
// same rough threshold most native long-press gestures use.
const docManagerLongPressMS = 500

// docManagerLongPressSlop is how many CSS px of movement a held touch
// tolerates before it's treated as a scroll/drag instead of a
// long-press, canceling the pending timer.
const docManagerLongPressSlop = 10.0

// docManagerStorageKey is where the currently-open document's own ID
// persists across reloads -- a plain LocalStorage key, deliberately
// not routed through the configured storage.Adapter, the same
// "meta-information outlives any one document, keep it separate from
// the document's own storage" reasoning configStorageKey's own doc
// comment draws for settings. Always LocalStorage regardless of which
// backend the document itself is saved through, since which document
// is open is this browser's own bookkeeping, not something a Remote
// backend's other clients should see or share.
const docManagerStorageKey = "opendocs-current-doc"

// loadCurrentDocID returns the last-open document's own ID, or
// storage.DefaultDocID (the fixed single-document key every install
// before this feature shipped already saved under) if none was ever
// recorded -- the same no-migration-step posture
// localStorageDocKey's own doc comment takes.
func loadCurrentDocID() string {
	if id, ok := browser.LocalStorage.Get(docManagerStorageKey); ok && id != "" {
		return id
	}
	return storage.DefaultDocID
}

// saveCurrentDocID persists which document is open, so a reload -- or
// a future session opening this same browser again -- resumes on the
// same one rather than snapping back to storage.DefaultDocID.
func saveCurrentDocID(id string) {
	browser.LocalStorage.Set(docManagerStorageKey, id)
}

// wireDocumentManager hooks up the panel's own close/New Document/
// search/sort controls -- opening the panel itself is the File menu's
// own Open Documents… item (filemenu.go), task #127 having made the
// toolbar's standalone Documents button redundant with it; every
// card's own Open/Duplicate/Delete buttons are added fresh each
// render by renderDocumentManagerCards instead, since the set of
// documents (and therefore of cards/ids) changes over time.
func (ed *editor) wireDocumentManager() {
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
	tagFilter := ed.element("docmanager-tag-filter")
	ed.on("docmanager-tag-filter", "change", func() {
		ed.docManagerTagFilter = tagFilter.GetValue()
		ed.applyDocumentManagerFilter()
	})
	ed.on("docmanager-trash-toggle", "click", ed.toggleDocManagerTrash)
	ed.on("docmanager-empty-trash", "click", ed.emptyTrash)
}

// toggleDocManagerTrash flips between the document manager's own
// normal view and its trash view, updating the panel's own heading
// (#docmanager-heading, panelHeading's own id) and New Document/Empty
// Trash buttons' visibility to match -- New Document makes no sense
// while looking at the trash, and Empty Trash makes no sense outside
// it.
func (ed *editor) toggleDocManagerTrash() {
	ed.docManagerShowTrash = !ed.docManagerShowTrash
	if ed.docManagerShowTrash {
		ed.element("docmanager-heading").SetTextContent("Trash")
		ed.element("docmanager-new").ClassListAdd("hidden")
		ed.element("docmanager-empty-trash").ClassListRemove("hidden")
	} else {
		ed.element("docmanager-heading").SetTextContent("Documents")
		ed.element("docmanager-new").ClassListRemove("hidden")
		ed.element("docmanager-empty-trash").ClassListAdd("hidden")
	}
	ed.applyDocumentManagerFilter()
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
	ed.docManagerTagFilter = ""
	ed.element("docmanager-tag-filter").SetValue("")
	ed.docManagerShowTrash = false
	ed.element("docmanager-heading").SetTextContent("Documents")
	ed.element("docmanager-new").ClassListRemove("hidden")
	ed.element("docmanager-empty-trash").ClassListAdd("hidden")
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
	releaseJSFuncs(ed.docManagerCardFuncs)
	ed.docManagerCardFuncs = nil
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
		summaries := make([]model.DocumentSummary, 0, len(metas))
		for _, meta := range metas {
			data, ok, err := storage.Load(meta.ID)
			if err != nil || !ok {
				continue // one unreadable entry shouldn't blank the whole list
			}
			summaries = append(summaries, model.SummarizeDocument(meta, data))
		}
		ed.docManagerSummaries = ed.sweepExpiredTrash(summaries)
		ed.applyDocumentManagerFilter()
	}()
}

// sweepExpiredTrash permanently removes (a real storage.Delete, no
// confirmation dialog -- the 30-day wait in the trash already served
// as the confirmation) every entry that's sat in the trash past
// model.TrashRetentionDays, returning summaries with those entries
// dropped. Runs once per renderDocumentManagerList (every time the
// panel is opened) -- the closest a client-only app with no
// server-side cron of its own can get to "check on a schedule,"
// short of a storage backend that enforces retention itself.
func (ed *editor) sweepExpiredTrash(summaries []model.DocumentSummary) []model.DocumentSummary {
	now := time.Now()
	var out []model.DocumentSummary
	for _, s := range summaries {
		if model.IsTrashExpired(s, now) {
			_ = ed.storage.Delete(s.ID) // best-effort; a failure just leaves it for the next sweep to retry
			continue
		}
		out = append(out, s)
	}
	return out
}

// applyDocumentManagerFilter re-filters/re-sorts ed.docManagerSummaries
// (already loaded -- see renderDocumentManagerList) against the
// search box's current query and the sort control's current mode, and
// re-renders. No storage round trip -- see filterDocumentSummaries's
// own doc comment for why re-filtering what's already in memory, not
// a fresh List/Load, is what runs on every keystroke/change here.
//
// The base list this filters from depends on the view: the trash view
// always starts from model.TrashedDocumentSummaries; the normal view
// starts from model.ActiveDocumentSummaries (trash excluded) with an
// empty query, but widens to every summary -- active and trashed
// alike -- the moment there's a real search query, so a trashed
// document a user is looking for still turns up (tagged red by
// renderDocumentManagerCards) instead of looking like it never
// existed.
func (ed *editor) applyDocumentManagerFilter() {
	ed.populateDocManagerTagFilterOptions()
	var base []model.DocumentSummary
	switch {
	case ed.docManagerShowTrash:
		base = model.TrashedDocumentSummaries(ed.docManagerSummaries)
	case ed.docManagerQuery != "":
		base = ed.docManagerSummaries
	default:
		base = model.ActiveDocumentSummaries(ed.docManagerSummaries)
	}
	filtered := model.FilterDocumentSummaries(base, ed.docManagerQuery)
	filtered = model.FilterDocumentSummariesByTag(filtered, ed.docManagerTagFilter)
	// filterDocumentSummaries*'s own doc comments: both return their
	// input slice as-is when the filter is empty -- sort a copy
	// instead of filtered directly, so sorting the visible list in
	// place never reorders the cached one underneath it.
	sorted := append([]model.DocumentSummary(nil), filtered...)
	if ed.docManagerSortByName {
		model.SortDocumentSummariesByName(sorted)
	} else {
		model.SortDocumentSummariesByModified(sorted)
	}
	ed.renderDocumentManagerCards(sorted)
}

// populateDocManagerTagFilterOptions rebuilds #docmanager-tag-filter's
// own option list from every tag in use across ed.docManagerSummaries
// -- the full, unfiltered list, so narrowing by title/tag doesn't
// itself shrink which other tags remain pickable -- preserving the
// previously selected value if it's still present, the same posture
// populateSpecialCharFontOptions already takes for its own dynamic
// list.
func (ed *editor) populateDocManagerTagFilterOptions() {
	sel := ed.element("docmanager-tag-filter")
	prev := sel.GetValue()
	sel.SetInnerHTML("")

	all := ed.document.CreateElement("option")
	all.SetAttribute("value", "")
	all.SetTextContent("All tags")
	sel.AppendChild(all)

	for _, tag := range model.AllDocumentTags(ed.docManagerSummaries) {
		opt := ed.document.CreateElement("option")
		opt.SetAttribute("value", tag)
		opt.SetTextContent(tag)
		sel.AppendChild(opt)
	}
	sel.SetValue(prev)
}

// renderDocumentManagerMessage replaces #docmanager-list's contents
// with a single plain message -- used for both the "nothing saved
// yet"/"no matches" and the "List itself failed" cases, the same
// "don't just show a blank panel" posture the outline panel's own
// empty state takes.
func (ed *editor) renderDocumentManagerMessage(text string) {
	releaseJSFuncs(ed.docManagerCardFuncs)
	ed.docManagerCardFuncs = nil
	grid := ed.element("docmanager-list")
	grid.SetInnerHTML("")
	empty := ed.document.CreateElement("div")
	empty.SetTextContent(text)
	empty.ClassListAdd("docmanager-empty")
	grid.AppendChild(empty)
}

// renderDocumentManagerCards paints one card per summary in a grid --
// a text preview (documentSummary.Preview, styled to look like a small
// page), title, and a meta caption (documentManagerMetaText). Clicking
// a card (other than the current document's own, which does nothing --
// opening the document that's already open is a no-op the UI
// shouldn't offer) opens it directly; right-click or a touch
// long-press opens a Duplicate/Delete context menu instead (see
// openDocManagerMenu). Called from applyDocumentManagerFilter every
// time the loaded list, search query, or sort mode changes.
func (ed *editor) renderDocumentManagerCards(summaries []model.DocumentSummary) {
	releaseJSFuncs(ed.docManagerCardFuncs)
	ed.docManagerCardFuncs = nil
	if len(summaries) == 0 {
		switch {
		case ed.docManagerQuery != "":
			ed.renderDocumentManagerMessage("No documents match \"" + ed.docManagerQuery + "\"")
		case ed.docManagerShowTrash:
			ed.renderDocumentManagerMessage("Trash is empty")
		default:
			ed.renderDocumentManagerMessage("No saved documents yet")
		}
		return
	}
	currentID := ed.docID
	now := time.Now()
	grid := ed.element("docmanager-list")
	grid.SetInnerHTML("")
	for _, s := range summaries {
		id, trashed := s.ID, s.Deleted
		card := ed.document.CreateElement("div")
		card.ClassListAdd("docmanager-card")
		if id == currentID {
			card.ClassListAdd("docmanager-current")
		}
		if trashed {
			card.ClassListAdd("docmanager-trashed")
			tag := ed.document.CreateElement("span")
			tag.ClassListAdd("docmanager-trashed-tag")
			tag.SetTextContent("Trashed")
			card.AppendChild(tag)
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
		if trashed {
			meta.SetTextContent(model.TrashExpiryText(s, now))
		} else {
			meta.SetTextContent(model.DocumentManagerMetaText(s))
		}
		info.AppendChild(meta)
		if len(s.Tags) > 0 {
			tags := ed.document.CreateElement("div")
			tags.ClassListAdd("docmanager-tags")
			for _, tag := range s.Tags {
				chip := ed.document.CreateElement("span")
				chip.ClassListAdd("docmanager-tag")
				chip.SetTextContent(tag)
				tags.AppendChild(chip)
			}
			info.AppendChild(tags)
		}
		card.AppendChild(info)

		// A trashed card doesn't open on click -- restoring it first
		// (the context menu's own Restore) is the deliberate extra
		// step, the same "not directly usable until you take it out of
		// the trash" behavior a real file manager's own trash gives.
		if id != currentID && !trashed {
			openFn := jsFuncOf(func() { ed.openDocument(id) })
			card.AddEventListener("click", openFn)
			ed.docManagerCardFuncs = append(ed.docManagerCardFuncs, openFn)
		}
		ctxFn := card.OnContextMenu(func(x, y float64) { ed.openDocManagerMenu(id, trashed, x, y) })
		ed.docManagerCardFuncs = append(ed.docManagerCardFuncs, ctxFn)
		ed.docManagerCardFuncs = append(ed.docManagerCardFuncs, ed.wireDocManagerLongPress(card, id, trashed)...)

		grid.AppendChild(card)
	}
}

// wireDocManagerLongPress opens the same context menu a right-click
// does (openDocManagerMenu) after card is held for
// docManagerLongPressMS with no more than docManagerLongPressSlop px
// of movement -- gojiberry has no typed touch-event wrapper the way
// it does for OnContextMenu/mouse events (see this file's own top
// doc comment), so this reaches syscall/js directly for the raw
// TouchEvent's own touches[0].clientX/clientY, the same idiom
// jsFuncOf's own doc comment uses for the no-arg case. touchstart
// itself is never preventDefault'd (that would break ordinary
// scrolling within the grid); only a touchend that followed a fired
// long-press is, to suppress the browser's own synthetic click that
// would otherwise follow and immediately open the document underneath
// the menu that's now showing.
// wireDocManagerLongPress returns the three js.Func values it attaches
// (touchstart/touchmove/touchend) so the caller can track them
// alongside card's own other listeners for release on the next
// rebuild -- see docManagerCardFuncs's own doc comment.
func (ed *editor) wireDocManagerLongPress(card *html.Element, id string, trashed bool) []js.Func {
	window := browser.Window()
	timerActive := false
	var timerID int
	fired := false
	var startX, startY float64

	cancel := func() {
		if timerActive {
			window.ClearTimeout(timerID)
			timerActive = false
		}
	}

	touchstartFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		touches := args[0].Get("touches")
		if touches.Length() == 0 {
			return nil
		}
		t := touches.Index(0)
		startX, startY = t.Get("clientX").Float(), t.Get("clientY").Float()
		fired = false
		timerActive = true
		timerID = window.SetTimeout(func() {
			timerActive = false
			fired = true
			ed.openDocManagerMenu(id, trashed, startX, startY)
		}, docManagerLongPressMS)
		return nil
	})
	card.AddEventListener("touchstart", touchstartFn)
	touchmoveFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 || !timerActive {
			return nil
		}
		touches := args[0].Get("touches")
		if touches.Length() == 0 {
			return nil
		}
		t := touches.Index(0)
		dx := t.Get("clientX").Float() - startX
		dy := t.Get("clientY").Float() - startY
		if dx*dx+dy*dy > docManagerLongPressSlop*docManagerLongPressSlop {
			cancel()
		}
		return nil
	})
	card.AddEventListener("touchmove", touchmoveFn)
	touchendFn := js.FuncOf(func(this js.Value, args []js.Value) any {
		cancel()
		if fired && len(args) > 0 {
			args[0].Call("preventDefault")
		}
		return nil
	})
	card.AddEventListener("touchend", touchendFn)
	return []js.Func{touchstartFn, touchmoveFn, touchendFn}
}

// openDocManagerMenu shows a small Duplicate/Delete menu for the card
// with the given id, positioned at (x, y) -- viewport-relative client
// coordinates, the same ones OnContextMenu/the long-press handler
// above both already report. Rebuilds #docmanager-contextmenu from
// scratch each time (SetInnerHTML(""), the same "clear and repaint"
// idiom renderDocumentManagerMessage/-Cards already use for their own
// container), so opening a second menu implicitly closes whatever was
// already showing -- at most one is ever open. The full-viewport
// backdrop underneath closes it on any outside click.
func (ed *editor) openDocManagerMenu(id string, trashed bool, x, y float64) {
	releaseJSFuncs(ed.docManagerMenuFuncs)
	ed.docManagerMenuFuncs = nil
	root := ed.element("docmanager-contextmenu")
	root.SetInnerHTML("")

	backdrop := ed.document.CreateElement("div")
	backdrop.ClassListAdd("docmanager-contextmenu-backdrop")
	backdropFn := jsFuncOf(ed.closeDocManagerMenu)
	backdrop.AddEventListener("click", backdropFn)
	ed.docManagerMenuFuncs = append(ed.docManagerMenuFuncs, backdropFn)
	root.AppendChild(backdrop)

	menu := ed.document.CreateElement("div")
	menu.ClassListAdd("docmanager-contextmenu")
	menu.SetAttribute("style", fmt.Sprintf("left: %.0fpx; top: %.0fpx;", x, y))

	// item builds one menu button (newFlatButton, button.go: a
	// Material Symbols icon plus label, index.html's own .flat-btn
	// class) that closes this menu before running action -- the same
	// shape canvascontextmenu.go's own item closure uses.
	item := func(iconName, label, title string, action func()) {
		btn, fn := ed.newFlatButton(iconName, label, title, func() {
			ed.closeDocManagerMenu()
			action()
		})
		ed.docManagerMenuFuncs = append(ed.docManagerMenuFuncs, fn)
		menu.AppendChild(btn)
	}

	if trashed {
		item("restore_from_trash", "Restore", "Move this document out of the trash", func() { ed.restoreDocument(id) })
		item("delete_forever", "Delete Permanently", "Permanently delete this document -- this can't be undone", func() { ed.permanentlyDeleteDocument(id) })
	} else {
		item("content_copy", "Duplicate", "Duplicate this document", func() { ed.duplicateDocument(id) })
		item("sell", "Edit Tags…", "Edit this document's own tags", func() { ed.editDocumentTags(id) })
		item("delete", "Delete", "Move this document to the trash", func() { ed.deleteDocument(id) })
	}

	root.AppendChild(menu)
}

// closeDocManagerMenu hides whatever openDocManagerMenu last showed.
//
// Deliberately does NOT release docManagerMenuFuncs here, even though
// this also discards the elements they're attached to (the same
// SetInnerHTML("") pattern that does trigger a release in
// renderDocumentManagerList/-Cards): every menu button's own handler
// (dupFn/tagFn/delFn above) calls this as its *first* statement, while
// still executing as part of that very button's own click dispatch --
// releasing docManagerMenuFuncs here would release that handler's own
// underlying js.Func mid-call. Ordinarily harmless (the call already
// in flight keeps running), except a real click can synchronously
// dispatch a second time on the same, by-then-detached-but-still-
// listening button before Go's event loop ever gets a turn -- e.g. two
// back-to-back native `.click()` calls on the same element, exactly
// what verify_guard.ts's own rapid-double-Duplicate-click test does --
// and that second dispatch would then be calling an already-Released
// func, a hard syscall/js error ("call to released function"), not
// just a leak. So these are left alive until the *next*
// openDocManagerMenu call releases them instead (openDocManagerMenu is
// only ever reached from a fresh right-click/long-press, a genuinely
// separate later user action, never synchronously nested inside one of
// this menu's own still-executing button handlers) -- bounding the
// leak to at most one closed-and-never-reopened menu's worth of funcs,
// rather than eliminating it outright.
func (ed *editor) closeDocManagerMenu() {
	ed.element("docmanager-contextmenu").SetInnerHTML("")
}

// openDocument switches the editor to a different saved document:
// flushes whatever's currently open first (a pending autosave
// debounce would otherwise still be in flight for the document being
// left), loads id's own saved bytes, replaces ed.doc wholesale, resets
// undo history and any in-progress selection/multi-cursor state (none
// of which make sense carried over into an entirely different
// document), and persists id as the one to resume on the next reload.
// Guarded by tryBeginAsync/endAsync (task #164) -- a card can only be
// clicked while its own document isn't already open (see
// renderDocumentManagerCards), but a rapid double-click on two
// different cards before the first Load lands would otherwise race
// two swaps against ed.doc/ed.docID; the guard makes the second click
// a no-op instead.
func (ed *editor) openDocument(id string) {
	if !ed.tryBeginAsync("doc-open") {
		return
	}
	ed.flushSave()
	storage := ed.storage
	go func() {
		defer ed.endAsync("doc-open")
		data, ok, err := storage.Load(id)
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
		ed.docID = id
		saveCurrentDocID(id)
		ed.initUndo()
		ed.setSaveStatus(saveStatusSaved)
		ed.element("docmanager-panel").ClassListAdd("hidden")
		ed.resizeCanvas()
		ed.redraw()
		ed.checkLanguageMismatch()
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
//
// Guarded by tryBeginAsync/endAsync (task #164), one key shared by
// both branches -- a rapid double-click on the same card's own
// Duplicate action would otherwise be able to fire two overlapping
// Saves under two different fresh IDs before the first one's own
// renderDocumentManagerList lands.
func (ed *editor) duplicateDocument(id string) {
	if !ed.tryBeginAsync("doc-duplicate") {
		return
	}
	if id == ed.docID {
		s, err := model.MarshalDocument(ed.doc)
		if err != nil {
			ed.endAsync("doc-duplicate")
			return
		}
		data := []byte(s)
		storage := ed.storage
		go func() {
			defer ed.endAsync("doc-duplicate")
			if err := storage.Save(model.NewDocumentID(), data); err != nil {
				return
			}
			ed.renderDocumentManagerList()
		}()
		return
	}
	storage := ed.storage
	go func() {
		defer ed.endAsync("doc-duplicate")
		data, ok, err := storage.Load(id)
		if err != nil || !ok {
			return
		}
		if err := storage.Save(model.NewDocumentID(), data); err != nil {
			return
		}
		ed.renderDocumentManagerList()
	}()
}

// editDocumentTags prompts for id's own tags -- a single comma-
// separated text field, prefilled with its current tags joined by
// ", " -- and applies the result via SetDocumentTags. A cancelled
// prompt returns ok=false the same as an OK on a blank field returns
// answer="" (see promptText's own doc comment), so an empty result
// here is treated as "no change" rather than wiping existing tags --
// the same tradeoff tag.go's own openBlockTagPrompt takes, for the
// same reason. There's no separate "clear all tags" affordance beyond
// this: submitting a genuinely non-empty-but-all-whitespace value
// (e.g. " ") would still parse to zero tags via SetDocumentTags, so
// that remains possible, just not indistinguishable-from-Cancel.
//
// Same live-doc-vs-load-mutate-save duality duplicateDocument's own
// doc comment explains: editing the currently-open document's own
// tags mutates ed.doc directly and goes through the normal ed.save()
// debounce (so its own unsaved-state UI stays consistent), while any
// other document is loaded, mutated, and saved back out immediately.
// The live-doc branch patches ed.docManagerSummaries directly and
// re-renders from that, rather than a fresh renderDocumentManagerList
// reload -- the same race duplicateDocument's own doc comment
// describes (a debounced/still-in-flight save can lose to a Load
// that reads storage before it lands) would otherwise show stale
// (pre-edit) tags on the card that was just edited.
//
// The other-document branch is guarded by tryBeginAsync/endAsync
// (task #164, key "doc-tags") for the Load/Save round trip itself;
// promptText's own single-in-flight-prompt guard (prompt.go) now
// covers the case the old blocking browser.Window.Prompt got for free
// (a second click landing while the tag prompt is still open) for both
// branches.
func (ed *editor) editDocumentTags(id string) {
	if id == ed.docID {
		ed.promptText("Tags (comma-separated)", strings.Join(ed.doc.Tags, ", "), func(answer string, ok bool) {
			if !ok || answer == "" {
				return
			}
			ed.doc.SetDocumentTags(answer)
			ed.save()
			for i := range ed.docManagerSummaries {
				if ed.docManagerSummaries[i].ID == id {
					ed.docManagerSummaries[i].Tags = ed.doc.Tags
					break
				}
			}
			ed.applyDocumentManagerFilter()
		})
		return
	}
	if !ed.tryBeginAsync("doc-tags") {
		return
	}
	storage := ed.storage
	go func() {
		data, ok, err := storage.Load(id)
		if err != nil || !ok {
			ed.endAsync("doc-tags")
			return
		}
		d, err := model.UnmarshalDocument(string(data), "docmanager-tag-edit")
		if err != nil {
			ed.endAsync("doc-tags")
			return
		}
		ed.promptText("Tags (comma-separated)", strings.Join(d.Tags, ", "), func(answer string, ok bool) {
			defer ed.endAsync("doc-tags")
			if !ok || answer == "" {
				return
			}
			d.SetDocumentTags(answer)
			out, err := model.MarshalDocument(d)
			if err != nil {
				return
			}
			if err := storage.Save(id, []byte(out)); err != nil {
				return
			}
			ed.renderDocumentManagerList()
		})
	}()
}

// deleteDocument moves id to the trash (model.Document.SoftDelete) --
// no confirmation dialog, since this step is fully reversible via
// restoreDocument below. The document's own content is untouched,
// just re-saved with Deleted/DeletedAt set, so it round-trips back
// exactly. permanentlyDeleteDocument (below) is where the old
// confirmAction dialog this function used to show moved to, since
// that's the one truly irreversible step left in the trash system.
// Deleting the currently-open document leaves it open in the editor
// itself (nothing forces a switch away), the same posture this
// function always took, just via a save rather than a real removal.
func (ed *editor) deleteDocument(id string) {
	if id == ed.docID {
		ed.doc.SoftDelete()
		ed.save()
		ed.setDocManagerSummaryTrashed(id, true, ed.doc.DeletedAt)
		return
	}
	if !ed.tryBeginAsync("doc-delete") {
		return
	}
	storage := ed.storage
	go func() {
		defer ed.endAsync("doc-delete")
		data, ok, err := storage.Load(id)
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
		if err := storage.Save(id, []byte(out)); err != nil {
			return
		}
		ed.setDocManagerSummaryTrashed(id, true, d.DeletedAt)
	}()
}

// restoreDocument takes id back out of the trash -- the trash view's
// own Restore action, the mirror image of deleteDocument. No
// confirmation dialog: like the delete itself, this is fully
// reversible (deleteDocument again).
func (ed *editor) restoreDocument(id string) {
	if id == ed.docID {
		ed.doc.Restore()
		ed.save()
		ed.setDocManagerSummaryTrashed(id, false, "")
		return
	}
	if !ed.tryBeginAsync("doc-restore") {
		return
	}
	storage := ed.storage
	go func() {
		defer ed.endAsync("doc-restore")
		data, ok, err := storage.Load(id)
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
		if err := storage.Save(id, []byte(out)); err != nil {
			return
		}
		ed.setDocManagerSummaryTrashed(id, false, "")
	}()
}

// setDocManagerSummaryTrashed patches ed.docManagerSummaries in place
// -- deleteDocument/restoreDocument's own shared tail -- rather than a
// full renderDocumentManagerList reload, the same "already know the
// new value, just re-filter/re-sort what's in memory" posture
// editDocumentTags's own live-doc branch takes for a tag edit.
func (ed *editor) setDocManagerSummaryTrashed(id string, deleted bool, deletedAt string) {
	for i := range ed.docManagerSummaries {
		if ed.docManagerSummaries[i].ID == id {
			ed.docManagerSummaries[i].Deleted = deleted
			ed.docManagerSummaries[i].DeletedAt = deletedAt
			break
		}
	}
	ed.applyDocumentManagerFilter()
}

// permanentlyDeleteDocument removes id from storage for real, after a
// confirmation dialog -- the one truly irreversible step the trash
// system has left, the same "ask before acting" posture the old
// deleteDocument (now just a soft, reversible move to the trash) used
// to take for every delete. Guarded by tryBeginAsync/endAsync (task
// #164) inside the confirmation's own callback, the same reasoning
// the old deleteDocument's own doc comment gave: confirmAction already
// blocks a second click from opening its own dialog while one is
// showing, but two already-confirmed clicks queued up before the
// first lands could otherwise both fire.
func (ed *editor) permanentlyDeleteDocument(id string) {
	ed.confirmAction("Delete permanently", "Permanently delete this document? This can't be undone.", "Delete Permanently", true, func() {
		if !ed.tryBeginAsync("doc-delete-permanent") {
			return
		}
		storage := ed.storage
		go func() {
			defer ed.endAsync("doc-delete-permanent")
			if err := storage.Delete(id); err != nil {
				return
			}
			ed.renderDocumentManagerList()
		}()
	})
}

// emptyTrash permanently deletes every currently-trashed document at
// once, after a single confirmation dialog -- the trash view's own
// bulk action, alongside permanentlyDeleteDocument's per-item one. A
// no-op with nothing to confirm when the trash is already empty.
func (ed *editor) emptyTrash() {
	trashed := model.TrashedDocumentSummaries(ed.docManagerSummaries)
	if len(trashed) == 0 {
		return
	}
	ed.confirmAction("Empty trash", "Permanently delete all "+itoa(len(trashed))+" documents in the trash? This can't be undone.", "Empty Trash", true, func() {
		if !ed.tryBeginAsync("doc-empty-trash") {
			return
		}
		storage := ed.storage
		go func() {
			defer ed.endAsync("doc-empty-trash")
			for _, s := range trashed {
				_ = storage.Delete(s.ID) // best-effort; one failure shouldn't block the rest
			}
			ed.renderDocumentManagerList()
		}()
	})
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
	id := model.NewDocumentID()
	d := model.NewDocumentWithReplica(newReplicaID())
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

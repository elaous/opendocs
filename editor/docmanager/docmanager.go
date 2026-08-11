//go:build js && wasm

// Package docmanager implements the document manager panel
// (#docmanager-panel, task #81): listing every document the
// configured storage.Adapter holds, opening a different one,
// duplicating one, editing its tags, moving it to (and restoring it
// from) the trash, and starting a brand new one.
//
// It has no import of editor -- doing so would be a cycle, since
// editor is what wires this panel up -- and instead is handed
// everything it needs (DOM access, the current document, storage,
// save/undo/redraw, dialogs) through the Host interface, injected via
// New. *editor satisfies Host (see editor/docmanager_host.go); the
// state that used to live directly on the editor struct as
// docManager*/wireDocumentManager/openDocumentManager/etc. now lives
// on Manager instead, reached from editor as ed.docManager.
package docmanager

import (
	"syscall/js"
	"time"

	"github.com/elaous/gojiberry/domrt/html"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/storage"
)

// Host is everything Manager needs from its embedding editor, kept to
// exactly the calls documentmanager*.go's own methods used to make
// directly on ed. Every method here is implemented by *editor.
type Host interface {
	// DOM access, the same GetElementByID-cache/AddEventListener/
	// CreateElement chain editor's own element/on methods wrap.
	Element(id string) *html.Element
	CreateElement(tag string) *html.Element
	On(id, event string, fn func())

	// Document/storage state.
	Storage() storage.Adapter
	Doc() *model.Document
	SetDoc(d *model.Document)
	DocID() string
	// SetCurrentDocID both switches which document is open and persists
	// that choice (see docManagerStorageKey's own doc comment in
	// editor/documentmanager.go, its permanent home).
	SetCurrentDocID(id string)
	DefaultPageSize() string
	NewReplicaID() string

	// Save/undo/redraw side effects a document switch or edit needs.
	Save()
	FlushSave()
	MarkSaving()
	MarkSaved()
	ResizeCanvas()
	Redraw()
	CheckLanguageMismatch()
	InitUndo()

	// tryBeginAsync/endAsync's own single-flight guard (task #164) for
	// the storage round trips below.
	TryBeginAsync(key string) bool
	EndAsync(key string)

	// Dialogs.
	PromptText(title, defaultValue string, onSubmit func(value string, ok bool))
	ConfirmAction(title, message, confirmLabel string, danger bool, onConfirm func())
	NewFlatButton(iconName, label, title string, onClick func()) (*html.Element, js.Func)
}

// Manager holds the document manager panel's own live state: the
// last-loaded list of summaries, the search/sort/tag-filter/trash-view
// controls' current values, and every js.Func the panel's dynamically
// rebuilt card grid and context menu have attached (released and
// replaced on every rebuild -- see cardFuncs/menuFuncs below).
type Manager struct {
	host Host

	// summaries is the panel's own last List/Load result (see load),
	// re-filtered/re-sorted in place by query/sortByName/tagFilter/
	// showTrash on every keystroke or control change rather than a
	// fresh storage round trip -- see load's own doc comment.
	summaries  []model.DocumentSummary
	query      string
	sortByName bool
	tagFilter  string
	showTrash  bool

	// cardFuncs/menuFuncs hold every js.Func the card grid/context menu
	// currently attaches -- released before each rebuild, the same
	// leak releaseJSFuncs's own doc comment describes for any feature
	// that repaints a dynamic element set via SetInnerHTML(+ fresh
	// AddEventListener calls) rather than ever updating one in place.
	cardFuncs []js.Func
	menuFuncs []js.Func
}

// New constructs a Manager backed by host -- ordinarily *editor,
// injected once from newEditor after the editor value itself exists
// (see editor/docmanager_host.go).
func New(host Host) *Manager {
	return &Manager{host: host}
}

// Wire hooks up the panel's own close/New Document/search/sort/tag-
// filter/trash-toggle/empty-trash controls -- opening the panel itself
// is the File menu's own Open Documents… item (filemenu.go).
func (m *Manager) Wire() {
	m.host.On("docmanager-close", "click", func() {
		m.host.Element("docmanager-panel").ClassListAdd("hidden")
	})
	m.host.On("docmanager-new", "click", m.NewDocument)

	search := m.host.Element("docmanager-search")
	m.host.On("docmanager-search", "input", func() {
		m.query = search.GetValue()
		m.applyFilter()
	})
	sortSelect := m.host.Element("docmanager-sort")
	m.host.On("docmanager-sort", "change", func() {
		m.sortByName = sortSelect.GetValue() == "name"
		m.applyFilter()
	})
	tagFilter := m.host.Element("docmanager-tag-filter")
	m.host.On("docmanager-tag-filter", "change", func() {
		m.tagFilter = tagFilter.GetValue()
		m.applyFilter()
	})
	m.host.On("docmanager-trash-toggle", "click", m.toggleTrash)
	m.host.On("docmanager-empty-trash", "click", m.EmptyTrash)
}

// toggleTrash flips between the document manager's own normal view
// and its trash view, updating the panel's own heading
// (#docmanager-heading) and New Document/Empty Trash buttons'
// visibility to match.
func (m *Manager) toggleTrash() {
	m.showTrash = !m.showTrash
	if m.showTrash {
		m.host.Element("docmanager-heading").SetTextContent("Trash")
		m.host.Element("docmanager-new").ClassListAdd("hidden")
		m.host.Element("docmanager-empty-trash").ClassListRemove("hidden")
	} else {
		m.host.Element("docmanager-heading").SetTextContent("Documents")
		m.host.Element("docmanager-new").ClassListRemove("hidden")
		m.host.Element("docmanager-empty-trash").ClassListAdd("hidden")
	}
	m.applyFilter()
}

// Open shows the panel, resets its search box to empty, and (re)loads
// its list fresh -- in case documents were saved/deleted since it was
// last open. The File menu's own Open Documents… item (filemenu.go).
func (m *Manager) Open() {
	m.host.Element("docmanager-panel").ClassListRemove("hidden")
	m.query = ""
	m.host.Element("docmanager-search").SetValue("")
	m.tagFilter = ""
	m.host.Element("docmanager-tag-filter").SetValue("")
	m.showTrash = false
	m.host.Element("docmanager-heading").SetTextContent("Documents")
	m.host.Element("docmanager-new").ClassListRemove("hidden")
	m.host.Element("docmanager-empty-trash").ClassListAdd("hidden")
	m.load()
}

// load shows a loading placeholder synchronously (List/Load can take a
// real network/IndexedDB round trip), then caches every document's own
// metadata/content as m.summaries once loaded and renders it. The
// blocking storage calls run in their own goroutine, not directly in
// this click-handler callback.
func (m *Manager) load() {
	releaseJSFuncs(m.cardFuncs)
	m.cardFuncs = nil
	grid := m.host.Element("docmanager-list")
	grid.SetInnerHTML("")
	loading := m.host.CreateElement("div")
	loading.SetTextContent("Loading…")
	loading.ClassListAdd("docmanager-empty")
	grid.AppendChild(loading)

	adapter := m.host.Storage()
	go func() {
		metas, err := adapter.List()
		if err != nil {
			m.summaries = nil
			m.renderMessage("Couldn't list saved documents: " + err.Error())
			return
		}
		summaries := make([]model.DocumentSummary, 0, len(metas))
		for _, meta := range metas {
			data, ok, err := adapter.Load(meta.ID)
			if err != nil || !ok {
				continue // one unreadable entry shouldn't blank the whole list
			}
			summaries = append(summaries, model.SummarizeDocument(meta, data))
		}
		m.summaries = m.sweepExpiredTrash(summaries)
		m.applyFilter()
	}()
}

// sweepExpiredTrash permanently removes (a real storage.Delete, no
// confirmation dialog -- the 30-day wait in the trash already served
// as the confirmation) every entry that's sat in the trash past
// model.TrashRetentionDays, returning summaries with those entries
// dropped. Runs once per load (every time the panel is opened).
func (m *Manager) sweepExpiredTrash(summaries []model.DocumentSummary) []model.DocumentSummary {
	now := time.Now()
	adapter := m.host.Storage()
	var out []model.DocumentSummary
	for _, s := range summaries {
		if model.IsTrashExpired(s, now) {
			_ = adapter.Delete(s.ID) // best-effort; a failure just leaves it for the next sweep to retry
			continue
		}
		out = append(out, s)
	}
	return out
}

// applyFilter re-filters/re-sorts m.summaries (already loaded -- see
// load) against the search box's current query and the sort control's
// current mode, and re-renders. No storage round trip.
//
// The base list this filters from depends on the view: the trash view
// always starts from model.TrashedDocumentSummaries; the normal view
// starts from model.ActiveDocumentSummaries (trash excluded) with an
// empty query, but widens to every summary -- active and trashed
// alike -- the moment there's a real search query, so a trashed
// document a user is looking for still turns up (tagged red by
// renderCards) instead of looking like it never existed.
func (m *Manager) applyFilter() {
	m.populateTagFilterOptions()
	var base []model.DocumentSummary
	switch {
	case m.showTrash:
		base = model.TrashedDocumentSummaries(m.summaries)
	case m.query != "":
		base = m.summaries
	default:
		base = model.ActiveDocumentSummaries(m.summaries)
	}
	filtered := model.FilterDocumentSummaries(base, m.query)
	filtered = model.FilterDocumentSummariesByTag(filtered, m.tagFilter)
	// filterDocumentSummaries*'s own doc comments: both return their
	// input slice as-is when the filter is empty -- sort a copy
	// instead of filtered directly, so sorting the visible list in
	// place never reorders the cached one underneath it.
	sorted := append([]model.DocumentSummary(nil), filtered...)
	if m.sortByName {
		model.SortDocumentSummariesByName(sorted)
	} else {
		model.SortDocumentSummariesByModified(sorted)
	}
	m.renderCards(sorted)
}

// populateTagFilterOptions rebuilds #docmanager-tag-filter's own
// option list from every tag in use across m.summaries -- the full,
// unfiltered list, so narrowing by title/tag doesn't itself shrink
// which other tags remain pickable -- preserving the previously
// selected value if it's still present.
func (m *Manager) populateTagFilterOptions() {
	sel := m.host.Element("docmanager-tag-filter")
	prev := sel.GetValue()
	sel.SetInnerHTML("")

	all := m.host.CreateElement("option")
	all.SetAttribute("value", "")
	all.SetTextContent("All tags")
	sel.AppendChild(all)

	for _, tag := range model.AllDocumentTags(m.summaries) {
		opt := m.host.CreateElement("option")
		opt.SetAttribute("value", tag)
		opt.SetTextContent(tag)
		sel.AppendChild(opt)
	}
	sel.SetValue(prev)
}

// renderMessage replaces #docmanager-list's contents with a single
// plain message -- used for both the "nothing saved yet"/"no matches"
// and the "List itself failed" cases.
func (m *Manager) renderMessage(text string) {
	releaseJSFuncs(m.cardFuncs)
	m.cardFuncs = nil
	grid := m.host.Element("docmanager-list")
	grid.SetInnerHTML("")
	empty := m.host.CreateElement("div")
	empty.SetTextContent(text)
	empty.ClassListAdd("docmanager-empty")
	grid.AppendChild(empty)
}

// renderCards paints one card per summary in a grid -- a text preview
// (documentSummary.Preview, styled to look like a small page), title,
// and a meta caption (model.DocumentManagerMetaText). Clicking a card
// (other than the current document's own, which does nothing) opens it
// directly; right-click or a touch long-press opens a Duplicate/Delete
// context menu instead (see openMenu, menu.go). Called from
// applyFilter every time the loaded list, search query, or sort mode
// changes.
func (m *Manager) renderCards(summaries []model.DocumentSummary) {
	releaseJSFuncs(m.cardFuncs)
	m.cardFuncs = nil
	if len(summaries) == 0 {
		switch {
		case m.query != "":
			m.renderMessage("No documents match \"" + m.query + "\"")
		case m.showTrash:
			m.renderMessage("Trash is empty")
		default:
			m.renderMessage("No saved documents yet")
		}
		return
	}
	currentID := m.host.DocID()
	now := time.Now()
	grid := m.host.Element("docmanager-list")
	grid.SetInnerHTML("")
	for _, s := range summaries {
		id, trashed := s.ID, s.Deleted
		card := m.host.CreateElement("div")
		card.ClassListAdd("docmanager-card")
		if id == currentID {
			card.ClassListAdd("docmanager-current")
		}
		if trashed {
			card.ClassListAdd("docmanager-trashed")
			tag := m.host.CreateElement("span")
			tag.ClassListAdd("docmanager-trashed-tag")
			tag.SetTextContent("Trashed")
			card.AppendChild(tag)
		}

		preview := m.host.CreateElement("div")
		preview.ClassListAdd("docmanager-preview")
		preview.SetTextContent(s.Preview)
		card.AppendChild(preview)

		info := m.host.CreateElement("div")
		info.ClassListAdd("docmanager-info")
		title := m.host.CreateElement("div")
		title.ClassListAdd("docmanager-title")
		title.SetTextContent(s.Title)
		info.AppendChild(title)
		meta := m.host.CreateElement("div")
		meta.ClassListAdd("docmanager-meta")
		if trashed {
			meta.SetTextContent(model.TrashExpiryText(s, now))
		} else {
			meta.SetTextContent(model.DocumentManagerMetaText(s))
		}
		info.AppendChild(meta)
		if len(s.Tags) > 0 {
			tags := m.host.CreateElement("div")
			tags.ClassListAdd("docmanager-tags")
			for _, tag := range s.Tags {
				chip := m.host.CreateElement("span")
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
			openFn := jsFuncOf(func() { m.OpenDocument(id) })
			card.AddEventListener("click", openFn)
			m.cardFuncs = append(m.cardFuncs, openFn)
		}
		ctxFn := card.OnContextMenu(func(x, y float64) { m.openMenu(id, trashed, x, y) })
		m.cardFuncs = append(m.cardFuncs, ctxFn)
		m.cardFuncs = append(m.cardFuncs, m.wireLongPress(card, id, trashed)...)

		grid.AppendChild(card)
	}
}

// jsFuncOf adapts a plain, argument-less Go closure to the
// js.FuncOf(func(js.Value, []js.Value) any) shape AddEventListener
// expects.
func jsFuncOf(fn func()) js.Func {
	return js.FuncOf(func(this js.Value, args []js.Value) any {
		fn()
		return nil
	})
}

// releaseJSFuncs calls Release on every js.Func in funcs -- see
// cardFuncs/menuFuncs's own doc comment for why the panel's own
// dynamically rebuilt elements need this on every rebuild.
func releaseJSFuncs(funcs []js.Func) {
	for _, f := range funcs {
		f.Release()
	}
}

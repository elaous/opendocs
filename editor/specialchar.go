//go:build js && wasm

// specialchar.go is the browser-side half of the special-character/
// symbol picker (#specialchar-panel). Two modes share one grid:
// "Common Symbols" (the default), search-filtered against
// specialchar.go's curated specialChars table, and browsing one
// specific locally-registered font's own real character repertoire
// (fetched from gojiberry/fontserver's own /local/symbols endpoint,
// cached per family in ed.symbolCache) -- picked via the panel's own
// font <select>, populated from the same ed.fonts fontpicker.go
// already loads (local fonts only; a font whose Source isn't "local"
// has no fontserver file to read a cmap from, see that field's own
// doc comment). Clicking an entry inserts it at every live cursor
// and, unlike Insert Link or the Outline panel, leaves the panel open
// afterward: inserting several special characters in a row without
// reopening the panel each time is the whole point, the same way a
// real word processor's own symbol dialog behaves.
package editor

import (
	"net/url"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/domrt/browser"
)

// specialCharFontBrowseCap bounds how many of a browsed font's own
// glyphs actually render into the grid at once -- expandSymbolRanges'
// own doc comment explains why (a CJK font can have tens of thousands
// of glyphs); narrowing which font is selected is the only way to
// reach a specific one past the cap, the same tradeoff
// fontPickerPreviewCap already makes for the font picker's own list.
const specialCharFontBrowseCap = 300

// wireSpecialCharPicker hooks up the toolbar button, the panel's own
// Close button, search-as-you-type filtering (Common Symbols mode
// only), and the font <select>'s own change event (switching in and
// out of font-browse mode).
func (ed *editor) wireSpecialCharPicker() {
	ed.on("toolbar-specialchar", "click", ed.openSpecialCharPicker)
	ed.on("specialchar-close", "click", func() {
		ed.element("specialchar-panel").ClassListAdd("hidden")
	})
	search := ed.element("specialchar-search")
	ed.on("specialchar-search", "input", func() {
		ed.renderSpecialCharGrid(search.GetValue())
	})
	ed.on("specialchar-font", "change", func() {
		ed.renderSpecialCharGrid(search.GetValue())
	})
}

// openSpecialCharPicker clears any leftover search text, refreshes the
// font <select>'s own options (a local font that loaded after the
// panel was last open should show up), and renders the full grid
// fresh every time it opens -- the same "never show a stale form"
// posture openSettingsPanel/openBulletListEditor take.
func (ed *editor) openSpecialCharPicker() {
	ed.element("specialchar-search").SetValue("")
	ed.populateSpecialCharFontOptions()
	ed.renderSpecialCharGrid("")
	ed.element("specialchar-panel").ClassListRemove("hidden")
	ed.element("specialchar-search").Focus()
}

// populateSpecialCharFontOptions rebuilds #specialchar-font's own
// option list: "Common Symbols" (value "", always first and always
// present) plus one option per locally-registered font ed.fonts
// currently knows about. Preserves the previously selected value when
// it's still present, so re-opening the panel mid-session doesn't
// silently kick a user back to Common Symbols while they're browsing
// a font.
func (ed *editor) populateSpecialCharFontOptions() {
	sel := ed.element("specialchar-font")
	prev := sel.GetValue()
	sel.SetInnerHTML("")

	common := ed.document.CreateElement("option")
	common.SetAttribute("value", "")
	common.SetTextContent("Common Symbols")
	sel.AppendChild(common)

	for _, f := range ed.fonts {
		if f.Source != "local" {
			continue
		}
		opt := ed.document.CreateElement("option")
		opt.SetAttribute("value", f.Name)
		opt.SetTextContent(f.Name)
		sel.AppendChild(opt)
	}
	sel.SetValue(prev)
}

// renderSpecialCharGrid dispatches on the font <select>'s own current
// value: "" means Common Symbols (search-filtered against
// filterSpecialChars), anything else means browse that font's own
// symbols (renderFontSymbols, query ignored -- a font-derived entry's
// only "name" is its U+XXXX codepoint label, not worth search-
// filtering by).
func (ed *editor) renderSpecialCharGrid(query string) {
	family := ed.element("specialchar-font").GetValue()
	search := ed.element("specialchar-search")
	if family == "" {
		search.AsInput().SetDisabled(false)
		ed.renderSpecialCharEntries(model.FilterSpecialChars(query), "No matching characters")
		return
	}
	search.AsInput().SetDisabled(true)
	ed.renderFontSymbols(family)
}

// renderFontSymbols shows family's own cached symbol table if
// ed.symbolCache already has it (from an earlier browse this
// session), or shows a loading placeholder and fetches it from
// fontserver otherwise. The fetch runs in its own goroutine
// (browser.Fetch blocks on domrt.Await, which needs one, the same
// reason loadFonts' own fetches do) and re-checks the font <select>'s
// own value before rendering the result -- the user may have switched
// to a different font (or back to Common Symbols) while the request
// was still in flight, and that later selection's own render should
// win, not a stale response landing after it.
func (ed *editor) renderFontSymbols(family string) {
	if ranges, ok := ed.symbolCache[family]; ok {
		ed.showSymbolRanges(ranges)
		return
	}
	releaseJSFuncs(ed.specialCharGridFuncs)
	ed.specialCharGridFuncs = nil
	grid := ed.element("specialchar-grid")
	grid.SetInnerHTML("")
	loading := ed.document.CreateElement("div")
	loading.SetTextContent("Loading " + family + "'s symbols...")
	loading.ClassListAdd("specialchar-empty")
	grid.AppendChild(loading)

	go func() {
		var body struct {
			Ranges []model.SymbolRange `json:"ranges"`
		}
		if resp, err := browser.FetchTimeout(ed.fontsBase+"/local/symbols?family="+url.QueryEscape(family), backendFetchTimeout); err == nil && resp.OK {
			_ = resp.JSON(&body) // a decode failure leaves body zero-valued -- showSymbolRanges' own empty-state message covers it
		}
		ed.symbolCache[family] = body.Ranges
		if ed.element("specialchar-font").GetValue() == family {
			ed.showSymbolRanges(body.Ranges)
		}
	}()
}

// showSymbolRanges expands ranges (capped, specialCharFontBrowseCap)
// into the grid, appending a "N more not shown" note when the cap
// actually cut something off.
func (ed *editor) showSymbolRanges(ranges []model.SymbolRange) {
	entries, truncated := model.ExpandSymbolRanges(ranges, specialCharFontBrowseCap)
	ed.renderSpecialCharEntries(entries, "This font has no symbols to show")
	if truncated <= 0 {
		return
	}
	note := ed.document.CreateElement("div")
	note.SetTextContent(itoa(truncated) + " more not shown -- narrow your search or pick a different font")
	note.ClassListAdd("specialchar-empty")
	ed.element("specialchar-grid").AppendChild(note)
}

// renderSpecialCharEntries rebuilds #specialchar-grid from entries --
// an empty-state message (emptyText) with nothing to show, the same
// "don't just show a blank panel" posture the font picker's own "No
// matching fonts" empty state takes. Shared by both Common Symbols
// and font-browse mode; only the empty-state wording differs.
func (ed *editor) renderSpecialCharEntries(entries []model.SpecialChar, emptyText string) {
	releaseJSFuncs(ed.specialCharGridFuncs)
	ed.specialCharGridFuncs = nil
	grid := ed.element("specialchar-grid")
	grid.SetInnerHTML("")
	if len(entries) == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetTextContent(emptyText)
		empty.ClassListAdd("specialchar-empty")
		grid.AppendChild(empty)
		return
	}
	for _, sc := range entries {
		sc := sc
		item := ed.document.CreateElement("button")
		item.SetTextContent(sc.Char)
		item.SetAttribute("title", sc.Name)
		item.ClassListAdd("specialchar-item")
		clickFn := jsFuncOf(func() {
			ed.doc.Insert(sc.Char)
			ed.redraw()
			ed.save()
		})
		item.AddEventListener("click", clickFn)
		ed.specialCharGridFuncs = append(ed.specialCharGridFuncs, clickFn)
		grid.AppendChild(item)
	}
}

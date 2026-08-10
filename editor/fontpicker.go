//go:build js && wasm

// fontpicker.go is the browser-side half of the font picker: a
// searchable panel (#font-picker in index.html) listing three
// always-available built-in families (serif/monospace/Lora, already
// loaded via index.html's own <link>s) plus, for every configured
// fontsBases entry (the page's own ?fonts= query param, always first
// if present -- the same opt-in convention ?sync= already uses for
// gojiberry/syncserver, see syncServerURL -- plus any the user has
// since added at runtime, task: font repository manager, fontrepo.go),
// whatever that gojiberry/fontserver instance reports for its own
// local font directory and the Google Fonts catalog. Each item renders
// its own name in its own face, the same live-preview idea Google
// Fonts' own picker uses, lazily: a family's @font-face (local) or
// Google css2 <link> (google) is only injected into <head> the first
// time that family is actually shown or picked (ensureFontFaceLoaded),
// and the rendered list itself is capped (fontPickerPreviewCap) so a
// large Google catalog doesn't try to load hundreds of font files just
// because the panel opened -- narrowing the search is how you reach
// anything past the cap, the same tradeoff Google Fonts' own
// virtualized list makes less visibly. The list's own final "More..."
// entry (appendFontPickerMoreItem) opens fontrepo.go's own management
// panel: add another fontsBases entry, or download a Google Fonts
// family to the primary one for local, offline-capable hosting.
package editor

import (
	"fmt"
	"net/url"
	"strings"
	"syscall/js"

	"github.com/elaous/gojiberry/domrt"
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
)

// fontPickerPreviewCap bounds how many items renderFontPickerList
// actually renders (and therefore how many font files/stylesheets it
// might load) for one query -- see this file's own doc comment.
const fontPickerPreviewCap = 50

// fontPickerCloseDelayMs is how long the pointer can sit over neither
// the toolbar's Font button nor the open picker itself (wandering
// elsewhere on the toolbar, say, or crossing the small visual gap
// between the button and the panel below it) before
// wireFontPickerHoverClose closes it -- long enough that an ordinary
// button-to-panel hand movement never trips it, short enough that
// drifting away and getting distracted doesn't leave the picker open
// indefinitely the way relying solely on click-elsewhere-to-close
// would.
const fontPickerCloseDelayMs = 1500

// fontEntry is one family the picker can offer. Source decides how
// ensureFontFaceLoaded makes it actually renderable: "builtin"
// families are already loaded by index.html and need nothing further,
// and neither does "system" -- a font already installed on the user's
// own machine (task #175's own Electron follow-on, see
// systemFontsAvailable/loadSystemFonts below) is already resolvable by
// family name the same way "serif"/"monospace" are, no @font-face or
// stylesheet <link> needed.
type fontEntry struct {
	Name   string
	Source string // "builtin", "local", "google", "system"
}

// fontVariant is one local family's single weight/style cut, enough
// to build one @font-face rule from -- see injectLocalFontFace. Base
// is which of ed.fontsBases this variant was reported by -- needed
// now that there can be more than one (task: font repository manager,
// "point at a different font-repository URL entirely"): two different
// bases can each report their own same-named family, and a variant's
// own Path only ever resolves against the specific base that reported
// it, not fontsBases[0] unconditionally the way a single-base build
// could always assume.
type fontVariant struct {
	Weight int
	Italic bool
	Path   string // relative to Base's /local/files/, e.g. from fontserver's Variant.Path
	Base   string
}

// builtinFonts are always offered, independent of whether a
// fontserver is configured at all -- the same three choices the
// picker's predecessor, the plain <select id="toolbar-fontfamily">,
// used to offer directly, plus "" ("Default"), which clears a
// selection's font-family override the same way the old select's
// blank placeholder entry did.
func builtinFonts() []fontEntry {
	return []fontEntry{
		{Name: "Default", Source: "builtin"},
		{Name: "serif", Source: "builtin"},
		{Name: "monospace", Source: "builtin"},
		{Name: "Lora", Source: "builtin"},
	}
}

// fontServerURL reads ?fonts= off the page's own URL, mirroring
// syncServerURL's own doc comment: opening the editor with
// ?fonts=http://localhost:8082 is how you point it at a running
// gojiberry/fontserver. Returns "" (online/local fonts disabled,
// picker still offers the four builtins) when absent or the URL
// doesn't parse.
func fontServerURL() string {
	href := browser.Window().Location().Get("href").String()
	u, err := url.Parse(href)
	if err != nil {
		return ""
	}
	return u.Query().Get("fonts")
}

type localFontsResponse struct {
	Families []struct {
		Name     string `json:"name"`
		Variants []struct {
			Weight int    `json:"weight"`
			Italic bool   `json:"italic"`
			Path   string `json:"path"`
		} `json:"variants"`
	} `json:"families"`
}

type googleFontsResponse struct {
	Enabled  bool `json:"enabled"`
	Families []struct {
		Family string `json:"family"`
	} `json:"families"`
}

// loadFonts populates ed.fonts with the builtins, then -- for every
// configured fontsBases entry (fontServerURL's own ?fonts= query
// param, always first if present, plus any the user has since added
// via the font picker's own "More..." panel, loadExtraFontBases) --
// fetches that base's local and Google catalogs and merges them in,
// re-rendering the picker list once all of them land. A missing or
// unreachable base just contributes nothing, same as fontserver's own
// /google/fonts endpoint degrading to an empty list with no API key
// configured: this is the client-side half of that same "absent
// config means fewer choices, not an error" posture, now per-base
// instead of all-or-nothing. The first base to report a given family
// name wins it (fontsBases' own order -- ?fonts= first, then added
// bases in the order they were added) -- an intentional, simple
// tiebreak for the same family existing on two configured bases,
// not attempted to be resolved any more cleverly than that.
// Runs the network half in its own goroutine -- browser.Fetch blocks
// on domrt.Await, which needs one, the same reason syncTick does.
// Guarded by tryBeginAsync/endAsync (task #164, key "load-fonts") --
// called again by fontrepo.go whenever a base is added/removed or a
// family is downloaded, on top of its original once-at-startup call,
// so re-entrancy during an in-flight fetch is a real, not just
// defensive, possibility now.
func (ed *editor) loadFonts() {
	ed.fonts = builtinFonts()
	bases := fontServerURL()
	ed.fontsBases = nil
	if bases != "" {
		ed.fontsBases = append(ed.fontsBases, bases)
	}
	for _, b := range loadExtraFontBases() {
		if b != bases {
			ed.fontsBases = append(ed.fontsBases, b)
		}
	}
	ed.renderFontPickerList(ed.fontPickerQuery)
	ed.loadSystemFonts()
	if len(ed.fontsBases) == 0 {
		return
	}
	if !ed.tryBeginAsync("load-fonts") {
		return
	}
	go func() {
		defer ed.endAsync("load-fonts")
		seen := make(map[string]bool, len(ed.fonts))
		for _, f := range ed.fonts {
			seen[f.Name] = true
		}
		for _, base := range ed.fontsBases {
			var local localFontsResponse
			if resp, err := browser.FetchTimeout(base+"/local/fonts", backendFetchTimeout); err == nil && resp.OK {
				_ = resp.JSON(&local) // a decode failure leaves local zero-valued -- same degrade as an unreachable fontserver
			}
			var g googleFontsResponse
			if resp, err := browser.FetchTimeout(base+"/google/fonts", backendFetchTimeout); err == nil && resp.OK {
				_ = resp.JSON(&g) // same degrade as above
			}

			for _, f := range local.Families {
				if seen[f.Name] || len(f.Variants) == 0 {
					continue
				}
				seen[f.Name] = true
				variants := make([]fontVariant, len(f.Variants))
				for i, v := range f.Variants {
					variants[i] = fontVariant{Weight: v.Weight, Italic: v.Italic, Path: v.Path, Base: base}
				}
				ed.localVariants[f.Name] = variants
				ed.fonts = append(ed.fonts, fontEntry{Name: f.Name, Source: "local"})
			}
			for _, f := range g.Families {
				if seen[f.Family] {
					continue
				}
				seen[f.Family] = true
				ed.fonts = append(ed.fonts, fontEntry{Name: f.Family, Source: "google"})
			}
		}
		ed.renderFontPickerList(ed.fontPickerQuery)
	}()
}

// fontBaseFor returns the fontsBases entry family's own local variants
// were reported by (localVariants[family][0].Base), or fontsBases[0]
// as a best-effort fallback for a family this doesn't recognize as
// local at all (specialchar.go's own renderFontSymbols calls this
// speculatively for whatever the font <select> currently shows,
// including a Google or builtin family with no real local base of its
// own) -- "" with no base configured at all, which every caller
// already treats as "nothing to fetch" the same way an empty
// ed.fontsBases did before this existed.
func (ed *editor) fontBaseFor(family string) string {
	if variants := ed.localVariants[family]; len(variants) > 0 {
		return variants[0].Base
	}
	if len(ed.fontsBases) > 0 {
		return ed.fontsBases[0]
	}
	return ""
}

// systemFontsAvailable reports whether ondesignElectron.listFonts is
// present -- electron/preload.js's own contextBridge, wired up only
// when this build is actually running inside the Electron shell (task
// #175's own follow-on): a plain browser tab has no such global, so
// this degrades to the same "no system fonts offered" posture as an
// unconfigured fontserver, not an error.
func systemFontsAvailable() bool {
	bridge := js.Global().Get("ondesignElectron")
	return bridge.Truthy() && bridge.Get("listFonts").Truthy()
}

// loadSystemFonts merges the local machine's own installed font
// families (main.js's 'list-fonts' IPC handler, backed by the
// font-list npm package) into ed.fonts, Source "system" -- orthogonal
// to fontServerURL's own ?fonts= opt-in above, since local font
// enumeration depends only on which shell this build is running
// inside, not on any deployer configuration. Guarded by its own
// tryBeginAsync/endAsync key (not "load-fonts": this and the
// fontserver fetch above are independent operations with no ordering
// dependency, safe to run concurrently -- see this file's own
// loadFonts doc comment for why re-entrancy guarding matters here at
// all).
func (ed *editor) loadSystemFonts() {
	if !systemFontsAvailable() {
		return
	}
	if !ed.tryBeginAsync("load-system-fonts") {
		return
	}
	go func() {
		defer ed.endAsync("load-system-fonts")
		promise := js.Global().Get("ondesignElectron").Call("listFonts")
		result, err := domrt.Await(promise)
		if err != nil {
			return
		}
		seen := make(map[string]bool, len(ed.fonts))
		for _, f := range ed.fonts {
			seen[f.Name] = true
		}
		for i := 0; i < result.Length(); i++ {
			name := result.Index(i).String()
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			ed.fonts = append(ed.fonts, fontEntry{Name: name, Source: "system"})
		}
		ed.renderFontPickerList(ed.fontPickerQuery)
	}()
}

// wireFontPicker hooks up the toolbar's Font button, the panel's
// search input (live-filtering on every keystroke, closing on
// Escape), each rendered item's click (see appendFontPickerItem), and
// the two ways the picker closes itself without an explicit pick:
// clicking anywhere else at all (not just elsewhere in the toolbar),
// and the pointer sitting over neither the button nor the panel for
// too long (wireFontPickerHoverClose).
func (ed *editor) wireFontPicker() {
	ed.on("toolbar-fontfamily-btn", "click", ed.toggleFontPicker)

	// Closes the picker on a mousedown anywhere else on the page --
	// task #236's own "font select should close if another button is
	// clicked" originally scoped this to #toolbar alone, which meant a
	// click on the canvas, a panel, or anywhere outside the toolbar
	// entirely left the picker open (and visually on top of) whatever
	// that click did instead. Body-scoped now, the same "one delegated
	// listener covers everywhere at once" shape, just widened to
	// actually cover everywhere; checked via the raw DOM's own
	// closest(), since neither the picker's own toggle button nor a
	// click inside the still-open picker itself (its search input, its
	// own item list) should close it here.
	ed.document.Body().OnMouseDown(func(evt html.MouseEvent) {
		if ed.element("font-picker").ClassListContains("hidden") {
			return
		}
		target := evt.Value.Get("target")
		if !target.Call("closest", "#font-picker, #toolbar-fontfamily-btn").IsNull() {
			return
		}
		ed.closeFontPicker()
	})
	ed.wireFontPickerHoverClose()

	search := ed.element("font-picker-search")
	ed.on("font-picker-search", "input", func() {
		ed.fontPickerQuery = search.GetValue()
		ed.renderFontPickerList(ed.fontPickerQuery)
	})
	search.OnKeyDown(func(evt html.KeyEvent) {
		if evt.Key == "Escape" {
			ed.closeFontPicker()
		}
	})
}

// wireFontPickerHoverClose auto-closes the picker fontPickerCloseDelayMs
// after the pointer leaves both the toolbar's Font button and the
// picker panel itself, unless it re-enters either one first --
// registered once (mouseenter/mouseleave on each, not a dynamic
// per-open pair, the same "wire it once, guard with state" shape every
// other persistent listener in this codebase uses). The button and
// panel are two separate, non-nested elements (the panel is a
// sibling positioned below the button by CSS, not a DOM child of it),
// so moving the pointer between them always fires a leave on one
// immediately followed by an enter on the other -- the enter cancels
// whatever timer the leave just armed before it can fire, as long as
// the gap between them is under fontPickerCloseDelayMs, which an
// ordinary hand movement always is.
func (ed *editor) wireFontPickerHoverClose() {
	panel := ed.element("font-picker")
	cancelClose := func() {
		if !ed.fontPickerCloseTimerActive {
			return
		}
		browser.Window().ClearTimeout(ed.fontPickerCloseTimerID)
		ed.fontPickerCloseTimerActive = false
	}
	scheduleClose := func() {
		if panel.ClassListContains("hidden") {
			return
		}
		cancelClose()
		ed.fontPickerCloseTimerActive = true
		ed.fontPickerCloseTimerID = browser.Window().SetTimeout(func() {
			ed.fontPickerCloseTimerActive = false
			ed.closeFontPicker()
		}, fontPickerCloseDelayMs)
	}
	ed.on("toolbar-fontfamily-btn", "mouseenter", cancelClose)
	ed.on("toolbar-fontfamily-btn", "mouseleave", scheduleClose)
	ed.on("font-picker", "mouseenter", cancelClose)
	ed.on("font-picker", "mouseleave", scheduleClose)
}

// applyFontToSelection is the font picker's default destination (set
// by wire) -- pick a font with no style editor involved, and it goes
// straight to the current selection's charFormat.FontFamily override.
func (ed *editor) applyFontToSelection(family string) {
	ed.doc.SetSelectionFontFamilyAllCursors(family)
	ed.redraw()
	ed.save()
}

func (ed *editor) toggleFontPicker() {
	panel := ed.element("font-picker")
	if panel.ClassListContains("hidden") {
		ed.openFontPicker()
	} else {
		ed.closeFontPicker()
	}
}

// openFontPicker shows the panel and resets it to an unfiltered,
// focused search box -- shared by the toolbar's own Font button
// (wireFontPicker) and the style editor's font field (styleeditor.go),
// so opening it always starts from the same clean state regardless of
// which caller's onFontPicked destination is about to receive the
// pick.
func (ed *editor) openFontPicker() {
	panel := ed.element("font-picker")
	panel.ClassListRemove("hidden")
	search := ed.element("font-picker-search")
	search.SetValue("")
	ed.fontPickerQuery = ""
	ed.renderFontPickerList("")
	search.Focus()
}

// closeFontPicker hides the panel and cancels any pending
// wireFontPickerHoverClose timer -- without this, closing the picker
// some other way (a click elsewhere, Escape, actually picking a font)
// while a hover-close timer from an earlier pointer-leave is still
// armed would leave it armed; if the picker gets reopened before that
// timer fires, it would then auto-close the freshly reopened picker
// for a pointer movement that happened before it was even open.
func (ed *editor) closeFontPicker() {
	ed.element("font-picker").ClassListAdd("hidden")
	if ed.fontPickerCloseTimerActive {
		browser.Window().ClearTimeout(ed.fontPickerCloseTimerID)
		ed.fontPickerCloseTimerActive = false
	}
}

// renderFontPickerList rebuilds #font-picker-list from ed.fonts,
// case-insensitively substring-filtered by query, capped at
// fontPickerPreviewCap items (see this file's own doc comment for
// why). A no-op on the DOM beyond clearing it if fonts hasn't loaded
// yet -- loadFonts calls this again once it has.
func (ed *editor) renderFontPickerList(query string) {
	list := ed.element("font-picker-list")
	if list == nil {
		return
	}
	releaseJSFuncs(ed.fontPickerFuncs)
	ed.fontPickerFuncs = nil
	list.SetInnerHTML("")
	q := strings.ToLower(query)
	shown := 0
	for _, f := range ed.fonts {
		if q != "" && !strings.Contains(strings.ToLower(f.Name), q) {
			continue
		}
		shown++
		if shown > fontPickerPreviewCap {
			break
		}
		ed.appendFontPickerItem(list, f)
	}
	if shown == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetClassName("font-picker-empty")
		empty.SetTextContent("No matching fonts")
		list.AppendChild(empty)
	}
	ed.appendFontPickerMoreItem(list)
}

// appendFontPickerMoreItem appends the "More..." entry every render of
// #font-picker-list ends with (task: font repository manager) --
// unconditional, never filtered out by query the way an ordinary font
// entry above is (renderFontPickerList's own query loop runs before
// this), since it opens a management panel rather than picking a
// family: it should stay reachable no matter how the search narrows
// the list above it.
func (ed *editor) appendFontPickerMoreItem(list *html.Element) {
	item := ed.document.CreateElement("div")
	item.SetClassName("font-picker-item font-picker-more")
	item.SetTextContent("More…")
	clickFn := jsFuncOf(func() {
		ed.closeFontPicker()
		ed.openFontRepoPanel()
	})
	item.AddEventListener("click", clickFn)
	ed.fontPickerFuncs = append(ed.fontPickerFuncs, clickFn)
	list.AppendChild(item)
}

func (ed *editor) appendFontPickerItem(list *html.Element, f fontEntry) {
	ed.ensureFontFaceLoaded(f)
	item := ed.document.CreateElement("div")
	item.SetClassName("font-picker-item")
	item.SetTextContent(f.Name)
	if f.Name != "Default" {
		item.Style().Set("font-family", quotedFontFamily(f.Name))
	}
	name := f.Name
	if name == "Default" {
		name = ""
	}
	clickFn := jsFuncOf(func() {
		ed.closeFontPicker()
		if ed.onFontPicked != nil {
			ed.onFontPicked(name)
		}
	})
	item.AddEventListener("click", clickFn)
	ed.fontPickerFuncs = append(ed.fontPickerFuncs, clickFn)
	list.AppendChild(item)
}

// ensureFontFaceLoaded makes f's own name actually renderable in that
// family the first time it's shown or picked -- a builtin needs
// nothing (index.html already loaded it), a local family gets one
// @font-face rule per scanned variant (so the browser picks the
// matching weight/style face the same way it would for any
// ordinarily-declared font, covering Bold/Italic fidelity), and a
// Google family gets a <link> to Google's own css2 endpoint requesting
// regular/bold in both styles -- the same convention index.html's own
// Lora <link> already uses, and one that needs no API key (unlike the
// /google/fonts listing endpoint) since it's just the public
// stylesheet API.
func (ed *editor) ensureFontFaceLoaded(f fontEntry) {
	if f.Source == "builtin" || ed.fontFacesLoaded[f.Name] {
		return
	}
	ed.fontFacesLoaded[f.Name] = true
	switch f.Source {
	case "local":
		ed.injectLocalFontFace(f.Name)
	case "google":
		ed.injectGoogleFontLink(f.Name)
	}
}

func (ed *editor) injectLocalFontFace(family string) {
	variants := ed.localVariants[family]
	if len(variants) == 0 {
		return
	}
	var css strings.Builder
	for _, v := range variants {
		style := "normal"
		if v.Italic {
			style = "italic"
		}
		format := "truetype"
		if strings.HasSuffix(strings.ToLower(v.Path), ".otf") {
			format = "opentype"
		}
		fmt.Fprintf(&css, "@font-face{font-family:%s;src:url(%q) format(%q);font-weight:%d;font-style:%s;font-display:swap;}\n",
			quotedFontFamily(family), v.Base+"/local/files/"+v.Path, format, v.Weight, style)
	}
	styleEl := ed.document.CreateElement("style")
	styleEl.SetTextContent(css.String())
	ed.document.QuerySelector("head").AppendChild(styleEl)
}

func (ed *editor) injectGoogleFontLink(family string) {
	link := ed.document.CreateElement("link")
	link.SetAttribute("rel", "stylesheet")
	link.SetAttribute("href", "https://fonts.googleapis.com/css2?family="+url.QueryEscape(family)+":ital,wght@0,400;0,700;1,400;1,700&display=swap")
	ed.document.QuerySelector("head").AppendChild(link)
}

// quotedFontFamily wraps a family name for use as a CSS font-family
// value, since family names routinely contain spaces ("Open Sans")
// that would otherwise need to be the *only* token to parse correctly.
func quotedFontFamily(family string) string {
	return `"` + strings.ReplaceAll(family, `"`, `\"`) + `"`
}

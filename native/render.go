// Package native is the first genuine (not just proven-in-isolation)
// consumer of gojiberry/goxgio: it mounts real OnDesign editor/ui/
// *.gox components through goxgio.Renderer, proving the actual
// cross-repo wiring works end to end -- a real component, unmodified,
// rendering through a real Gio window -- not just that both pieces
// separately compile and pass their own tests.
//
// It's a separate Go module from the rest of OnDesign (mirroring
// OnDesign's own existing legacy/ module, which isolates a different
// dependency profile the same way), replace-ing both
// github.com/elaous/opendocs (for editor/ui) and
// github.com/elaous/gojiberry/goxgio with local sibling checkouts, so
// gioui.org (and the cgo/EGL/Vulkan/X11/Wayland bindings that pulls
// in) never lands in OnDesign's own root go.mod -- every other
// OnDesign build (the real web/wasm app, Electron, CLI tools, ...)
// stays exactly as light as it already is. See gojiberry's own
// goxgio/README.md for how the renderer itself works, and OnDesign's
// docs/ROADMAP.md task #107 entry for the fuller mobile-backend
// design this is one increment of.
package native

import (
	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/ui"
)

// OutlinePanelNode returns ui.OutlinePanel() -- OnDesign's own document
// outline/navigator panel, the smallest real panel in editor/ui (13
// lines: a close button, a heading, and an empty div main.gox itself
// populates with outline entries at runtime), completely unmodified.
// Deliberately narrow: the point isn't outline-panel functionality on
// native, it's proving zero changes to a real .gox component are
// needed for it to render through goxgio, the whole premise this
// cross-repo design rests on. Exposed separately from
// RenderOutlinePanel so a test (or another renderer entirely --
// gox.Render for a server-rendered HTML fallback, say) can drive the
// exact same node without going through Gio at all.
func OutlinePanelNode() gox.Node {
	return ui.OutlinePanel()
}

// RenderOutlinePanel lays out OutlinePanelNode() via r.
func RenderOutlinePanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, OutlinePanelNode())
}

// WireOutlinePanelClose registers onClose to fire when
// OutlinePanelNode()'s own close button (id "outline-close", the id
// common.gox's closeButton helper gives it) is clicked, via
// goxgio.Renderer.On -- the ID-based delegation goxgio gained
// specifically because ui.OutlinePanel(), like every real
// editor/ui/*.gox component, has no onClick prop of its own: its real
// interactivity is meant to be attached externally by ID, the same way
// main.gox's own wire() attaches every handler in the real web app
// (ed.on("outline-close", "click", ...)). This is the first control on
// native that actually does something, closing the gap every earlier
// phase's "not yet done" section flagged -- OutlinePanel itself is
// still completely unmodified.
//
// Call this once per frame before laying out OutlinePanelNode via r
// (registering the same id+event again just replaces the previous
// handler, so calling it every frame with a fresh closure over current
// state -- e.g. one that flips a "panel visible" flag the caller reads
// on its next render -- is the intended, cheap use, the same shape
// gio-counter-demo's own OnInc/OnDec closures already take).
func WireOutlinePanelClose(r *goxgio.Renderer, onClose func()) {
	r.On("outline-close", "click", func(gox.Event) { onClose() })
}

// SpecialCharPanelNode returns ui.SpecialCharPanel() unmodified -- the
// special-character/symbol picker, chosen as the second real
// editor/ui component tried on native because, unlike OutlinePanel
// (div/button/h3 only), it exercises the two tags OutlinePanel never
// touched: a real <select> with an <option> (goxgio's own custom
// dropdown widget, the one tag with no widget/material equivalent)
// and an <input type="text"> (goxgio's editor-backed text field).
func SpecialCharPanelNode() gox.Node {
	return ui.SpecialCharPanel()
}

// RenderSpecialCharPanel lays out SpecialCharPanelNode() via r.
func RenderSpecialCharPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, SpecialCharPanelNode())
}

// WireSpecialCharPanelFont registers onFontChange to fire with the
// selected value whenever SpecialCharPanelNode()'s own font picker (id
// "specialchar-font") changes, via goxgio.Renderer.On -- mirroring
// specialchar.go's own ed.on("specialchar-font", "change", ...) wiring
// for the real web build. SpecialCharPanelNode() ships with a single
// "Common Symbols" option (value "") until something populates more
// via the same logic populateSpecialCharFontOptions runs for the web
// app (not reimplemented here), so this proves the plumbing fires end
// to end, not a real font switch.
func WireSpecialCharPanelFont(r *goxgio.Renderer, onFontChange func(value string)) {
	r.On("specialchar-font", "change", func(e gox.Event) {
		onFontChange(gox.EventValue[string](e))
	})
}

// WireSpecialCharPanelSearch registers onSearch to fire with the
// current text whenever SpecialCharPanelNode()'s own search input (id
// "specialchar-search") changes, via goxgio.Renderer.On -- mirroring
// specialchar.go's own ed.on("specialchar-search", "input", ...)
// wiring for the real web build. goxgio doesn't distinguish "input"
// (per keystroke) from "change" (on blur/commit) for a text field --
// its own widget.Editor change detection already fires per keystroke,
// closer to "input" than a blur-triggered "change" anyway -- so this
// registers against "change", goxgio's one event name for a text
// field. Callers still need to focus the input themselves via
// goxgio.Renderer.Focus("specialchar-search") before typing, since
// unlike a button/select (clickable by identity, no coordinates
// needed) a text field only receives focus from a real pointer click
// or a Focus call.
func WireSpecialCharPanelSearch(r *goxgio.Renderer, onSearch func(query string)) {
	r.On("specialchar-search", "change", func(e gox.Event) {
		onSearch(gox.EventValue[string](e))
	})
}

// LanguagePanelNode returns ui.LanguagePanel() unmodified -- the spell
// checker's enable toggle and language picker, chosen as the third
// real editor/ui component tried on native because it exercises three
// things nothing before it did: a real <input type="checkbox"> inside
// a <label> (goxgio's default handling for <label> -- an unrecognized
// tag -- just lays out its children, same as any other), a <select>
// with four genuinely distinct real options (SpecialCharPanel's own
// font picker only ever ships one), and a plain <p>/<span> pair for a
// status line.
func LanguagePanelNode() gox.Node {
	return ui.LanguagePanel()
}

// RenderLanguagePanel lays out LanguagePanelNode() via r.
func RenderLanguagePanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, LanguagePanelNode())
}

// WireLanguagePanel registers onSpellcheckToggle, onLanguageChange, and
// onSave against LanguagePanelNode()'s own checkbox (id
// "settings-spellcheck-enabled"), select (id
// "settings-spellcheck-language"), and Save button (id
// "settings-spellcheck-save"), via goxgio.Renderer.On -- mirroring
// however the real web build's own settings-wiring code attaches
// those same three ids. Unlike SpecialCharPanel's font picker, this
// select ships four real, distinct options ("en"/"es"/"fr"/"de"), so a
// real onLanguageChange can actually observe a different value being
// picked, not just that the plumbing fires.
func WireLanguagePanel(r *goxgio.Renderer, onSpellcheckToggle func(enabled bool), onLanguageChange func(value string), onSave func()) {
	r.On("settings-spellcheck-enabled", "change", func(e gox.Event) {
		onSpellcheckToggle(e.Checked)
	})
	r.On("settings-spellcheck-language", "change", func(e gox.Event) {
		onLanguageChange(gox.EventValue[string](e))
	})
	r.On("settings-spellcheck-save", "click", func(gox.Event) { onSave() })
}

// ToolbarNode returns ui.Toolbar() unmodified -- the app's real
// primary toolbar (317 lines: formatting, alignment, zoom, page-size,
// column-count, and panel-open buttons/selects, everything the four
// prior panels' own tags already cover -- confirmed by grepping
// toolbar.gox's own gox.El calls before mounting it, since a much
// larger, denser tree is more likely to hit an unsupported tag than
// any single small panel was). Its own icons (iconSpan) render as
// their literal Material Symbols ligature name (e.g. "toc", "undo")
// rather than a glyph, since there's no web font loaded on native --
// iconSpan's own doc comment already designs for exactly this
// fallback, so it's expected degradation, not a new bug.
func ToolbarNode() gox.Node {
	return ui.Toolbar()
}

// RenderToolbar lays out ToolbarNode() via r.
func RenderToolbar(gtx layout.Context, th *material.Theme, r *goxgio.Renderer) layout.Dimensions {
	return r.Layout(gtx, th, ToolbarNode())
}

// WireToolbarOutlineButton registers onOpenOutline to fire when
// ToolbarNode()'s own "Document outline" button (id "toolbar-outline")
// is clicked, via goxgio.Renderer.On -- mirroring outline.go's own
// ed.on("toolbar-outline", "click", ed.openOutlinePanel) wiring for
// the real web build. Combined with WireOutlinePanelClose, this closes
// the "no way to reopen OutlinePanel" gap every earlier phase's own
// "not yet done" section flagged, using the toolbar's real trigger
// rather than a synthetic native-only button.
func WireToolbarOutlineButton(r *goxgio.Renderer, onOpenOutline func()) {
	r.On("toolbar-outline", "click", func(gox.Event) { onOpenOutline() })
}

// WireToolbarUndoRedo registers onUndo/onRedo to fire when
// ToolbarNode()'s own Undo/Redo buttons (ids "toolbar-undo" and
// "toolbar-redo") are clicked, via goxgio.Renderer.On -- mirroring
// main.gox's own ed.on("toolbar-undo", "click", ed.undo) and
// ed.on("toolbar-redo", "click", ed.redo) wiring for the real web
// build. cmd/native/main.go passes closures over a real DocState
// (doc.go) here, so a real click now genuinely reverts/reapplies a
// real edit -- see doc.go's own doc comment.
func WireToolbarUndoRedo(r *goxgio.Renderer, onUndo func(), onRedo func()) {
	r.On("toolbar-undo", "click", func(gox.Event) { onUndo() })
	r.On("toolbar-redo", "click", func(gox.Event) { onRedo() })
}

// toolbarButtonIDs lists every plain click button ToolbarNode()
// renders, other than "toolbar-undo"/"toolbar-redo"/"toolbar-outline"/
// "toolbar-history"/"toolbar-find"/"toolbar-margins"/"toolbar-settings"
// (already covered by name above/in
// historypanel.go/findpanel.go/marginspanel.go/settingspanel.go, since
// each has its own established caller in cmd/native/main.go). Copied
// directly from toolbar.gox's own
// btn/iconBtn/iconBtnNode call sites, in source order, deliberately not
// including the two hidden <input type=file> elements (no click
// semantics of their own in the real app either -- other buttons
// trigger them programmatically) or the decorative icon-span ids
// (toolbar-viewmode-icon etc., which live on a <span> inside the
// button, not the button itself).
var toolbarButtonIDs = []string{
	"toolbar-styleeditor", "toolbar-fontfamily-btn",
	"toolbar-bold", "toolbar-italic", "toolbar-underline", "toolbar-strikethrough",
	"toolbar-superscript", "toolbar-subscript", "toolbar-clearformat", "toolbar-copyformat",
	"toolbar-link", "toolbar-color-clear", "toolbar-highlight-clear",
	"toolbar-titlecase", "toolbar-sentencecase", "toolbar-bullet", "toolbar-numbered",
	"toolbar-indent-decrease", "toolbar-indent-increase",
	"toolbar-indentright-decrease", "toolbar-indentright-increase",
	"toolbar-align-left", "toolbar-align-center", "toolbar-align-right", "toolbar-align-justify",
	"toolbar-columns-1", "toolbar-columns-2", "toolbar-columns-3", "toolbar-columns-4",
	"toolbar-columns-2-1", "toolbar-columns-1-2",
	"toolbar-design", "toolbar-explode", "toolbar-pageless", "toolbar-view-margins",
	"toolbar-shortcuts", "toolbar-spellgrammar",
	"toolbar-add-comment", "toolbar-comments", "toolbar-tag",
	"toolbar-bullet-decrease", "toolbar-bullet-increase", "toolbar-bulletlist",
	"toolbar-specialchar", "toolbar-insert-image", "toolbar-insert-table",
	"toolbar-insert-formfield", "toolbar-insert-formula", "toolbar-form-fill-mode",
	"toolbar-background", "toolbar-pageelements",
	"toolbar-viewmode", "toolbar-readaloud", "toolbar-dictate",
	"toolbar-plugins",
}

// WireToolbarButtons registers onClick to fire with a button's own id
// whenever any button listed in toolbarButtonIDs is clicked, via
// goxgio.Renderer.On -- one generic function rather than the
// one-named-function-per-control shape every earlier phase in this
// thread used (WireOutlinePanelClose, WireToolbarUndoRedo, ...),
// because at this scale (58 buttons) that shape stops being readable,
// and because -- unlike Undo/Redo/Outline/History -- none of these has
// real behavior behind it yet on native beyond WireToolbarFormatting's
// own selection-scoped subset: the only thing worth proving for the
// rest right now is that every one of these ids actually resolves to a
// real clickable in the real, unmodified Toolbar tree, which this does
// exhaustively (see render_test.go's own
// TestToolbarButtonsAllFireThroughRealClicks). "toolbar-history",
// "toolbar-find", "toolbar-margins", and "toolbar-settings" were each
// removed from this table when it gained real dedicated wiring
// (WireToolbarHistoryButton, historypanel.go, task #107 Phase 22;
// WireToolbarFindButton, findpanel.go, Phase 23; WireToolbarMarginsButton,
// marginspanel.go, Phase 24; WireToolbarSettingsButton, settingspanel.go,
// Phase 25) -- leaving any of them here too would have meant whichever
// of the two On calls registered last each frame silently clobbered the
// other's handler for the same id (goxgio.Renderer.On is a plain map
// write, last one wins), the exact bug this removal avoids rather than
// one this codebase ever actually shipped.
func WireToolbarButtons(r *goxgio.Renderer, onClick func(id string)) {
	for _, id := range toolbarButtonIDs {
		id := id
		r.On(id, "click", func(gox.Event) { onClick(id) })
	}
}

// toolbarValueIDs lists every ToolbarNode() control whose real event is
// "change" carrying a string value: the ten real <select>s (four
// distinct-per-select real options each, not SpecialCharPanel's
// single-option font picker) plus the two type="color" <input>s
// (toolbar-color/toolbar-highlight -- goxgio has no dedicated color-
// picker widget, so these render and behave as a plain text field, the
// same as any other non-checkbox <input>).
var toolbarValueIDs = []string{
	"toolbar-style", "toolbar-fontsize", "toolbar-lineheight", "toolbar-spacebefore",
	"toolbar-firstlineindent", "toolbar-columngap", "toolbar-pagesize", "toolbar-zoom",
	"toolbar-float", "toolbar-wrap",
	"toolbar-color", "toolbar-highlight",
}

// WireToolbarValueChanges registers onChange to fire with an id and its
// new value whenever any control listed in toolbarValueIDs changes, via
// goxgio.Renderer.On -- see WireToolbarButtons' own doc comment for why
// this is table-driven rather than one named function per control.
func WireToolbarValueChanges(r *goxgio.Renderer, onChange func(id, value string)) {
	for _, id := range toolbarValueIDs {
		id := id
		r.On(id, "change", func(e gox.Event) { onChange(id, gox.EventValue[string](e)) })
	}
}

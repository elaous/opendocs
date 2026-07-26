//go:build js && wasm

// styleeditor.go is the browser-side half of the style editor: a
// modal panel (#style-editor in index.html) listing every style
// document.AllStyleNames() can resolve, letting a user select one to
// edit its properties, save changes back via document.SetStyle,
// create a wholly new named style, or delete/reset one via
// document.DeleteStyle -- the write paths styles.go's own data model
// didn't have before this file existed (resolveStyle previously only
// ever *read* d.Styles, populated only by loading a document someone
// else had already edited). The style editor's own font field reuses
// the font picker (fontpicker.go) rather than a second implementation
// -- see pickFontForStyleEditor and onFontPicked's own doc comment on
// the editor struct.
package editor

import (
	"strconv"
	"strings"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/domrt/browser"
)

// wireStyleEditor hooks up the toolbar's Style Editor button, the
// panel's New/Save/Delete/Close buttons, and its own Font field
// (which retargets the shared font picker at pickFontForStyleEditor
// for the duration of one pick).
func (ed *editor) wireStyleEditor() {
	ed.on("toolbar-styleeditor", "click", ed.toggleStyleEditor)
	ed.on("style-editor-close", "click", ed.closeStyleEditor)
	ed.on("style-editor-new", "click", ed.newStyleEditorStyle)
	ed.on("style-editor-save", "click", ed.saveStyleEditorStyle)
	ed.on("style-editor-delete", "click", ed.deleteStyleEditorStyle)
	ed.on("style-editor-font-btn", "click", func() {
		ed.onFontPicked = ed.pickFontForStyleEditor
		ed.openFontPicker()
	})
}

func (ed *editor) toggleStyleEditor() {
	panel := ed.element("style-editor")
	if panel.ClassListContains("hidden") {
		ed.openStyleEditor()
	} else {
		ed.closeStyleEditor()
	}
}

func (ed *editor) openStyleEditor() {
	ed.element("style-editor").ClassListRemove("hidden")
	releaseJSFuncs(ed.styleEditorListFuncs)
	ed.styleEditorListFuncs = nil
	ed.renderStyleEditorList()
}

// closeStyleEditor also restores onFontPicked to apply-to-selection,
// in case the panel is closed mid-pick (the font picker itself was
// opened from here but never actually clicked) -- without this, the
// *next* time the toolbar's own Font button is used it would silently
// write into a style edit nobody can see instead of the selection.
func (ed *editor) closeStyleEditor() {
	ed.element("style-editor").ClassListAdd("hidden")
	ed.onFontPicked = ed.applyFontToSelection
}

// renderStyleEditorList rebuilds #style-editor-list from
// document.AllStyleNames(), highlighting whichever name is currently
// loaded into the form (styleEditorName).
//
// Deliberately does not release styleEditorListFuncs itself -- unlike
// documentmanager.go's own card-list render functions, this one is
// reachable synchronously from inside one of its own tracked funcs
// (loadStyleIntoEditor, called directly by a list item's own click
// handler below, calls back into this function before returning) --
// see loadStyleIntoEditor's own doc comment. openStyleEditor/
// saveStyleEditorStyle/deleteStyleEditorStyle release before their own
// (safe, non-reentrant) calls here instead.
func (ed *editor) renderStyleEditorList() {
	list := ed.element("style-editor-list")
	list.SetInnerHTML("")
	for _, name := range ed.doc.AllStyleNames() {
		item := ed.document.CreateElement("div")
		item.SetClassName("style-editor-item")
		if name == ed.styleEditorName {
			item.ClassListAdd("active")
		}
		item.SetTextContent(name)
		n := name
		clickFn := jsFuncOf(func() {
			ed.loadStyleIntoEditor(n)
		})
		item.AddEventListener("click", clickFn)
		ed.styleEditorListFuncs = append(ed.styleEditorListFuncs, clickFn)
		list.AppendChild(item)
	}
}

// loadStyleIntoEditor resolves name's current Style (its override if
// customized, else the shipped built-in) into the form -- any
// unsaved edit to whatever was loaded before is discarded, the same
// "selecting something else abandons the in-progress edit" behavior a
// real style/paragraph dialog has.
//
// Its own renderStyleEditorList call at the end deliberately doesn't
// release styleEditorListFuncs first: this function runs synchronously
// inside a list item's own click handler (renderStyleEditorList's own
// clickFn above), itself one of the tracked funcs -- releasing here
// would release that still-executing handler mid-call, the same hazard
// documentmanager.go's closeDocManagerMenu doc comment covers.
func (ed *editor) loadStyleIntoEditor(name string) {
	ed.styleEditorName = name
	ed.styleEditorForm = ed.doc.ResolveStyle(name)

	ed.element("style-editor-name").SetTextContent(name)
	ed.populateStyleEditorForm(ed.styleEditorForm)
	ed.element("style-editor-empty").ClassListAdd("hidden")
	ed.element("style-editor-form").ClassListRemove("hidden")

	deleteBtn := ed.element("style-editor-delete")
	if model.IsBuiltinStyleName(name) {
		deleteBtn.SetTextContent("Reset to Default")
	} else {
		deleteBtn.SetTextContent("Delete Style")
	}
	ed.renderStyleEditorList()
}

func (ed *editor) populateStyleEditorForm(s model.Style) {
	ed.element("style-editor-charstyle").AsInput().SetChecked(s.CharacterStyle)
	ed.element("style-editor-bold").AsInput().SetChecked(s.Bold)
	ed.element("style-editor-italic").AsInput().SetChecked(s.Italic)
	ed.element("style-editor-underline").AsInput().SetChecked(s.Underline)
	ed.element("style-editor-outlinelevel").SetValue(strconv.Itoa(s.OutlineLevel))
	ed.element("style-editor-sizemult").SetValue(formatNumber(s.FontSizeMultiplier))
	ed.element("style-editor-lineheight").SetValue(formatNumber(s.LineHeightMultiplier))
	ed.element("style-editor-indent").SetValue(formatNumber(s.IndentExtra))
	ed.element("style-editor-spacebefore").SetValue(formatNumber(s.SpaceBefore))
	ed.element("style-editor-spaceafter").SetValue(formatNumber(s.SpaceAfter))
	ed.element("style-editor-firstlineindent").SetValue(formatNumber(s.FirstLineIndent))
	ed.updateStyleEditorFontButtonLabel()
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// formatColumnWidths renders a task #136 asymmetric-column weight-ratio
// list (BlockMeta.ColumnWidths) for #doc-state's own "columnWidths="
// field -- comma-joined (e.g. "2,1"), or "" for nil (even split), the
// same "no override" convention every other #doc-state field already
// uses for its own zero value.
func formatColumnWidths(widths []float64) string {
	parts := make([]string, len(widths))
	for i, w := range widths {
		parts[i] = formatNumber(w)
	}
	return strings.Join(parts, ",")
}

func (ed *editor) updateStyleEditorFontButtonLabel() {
	label := ed.styleEditorForm.FontFamily
	if label == "" {
		label = "Default"
	}
	ed.element("style-editor-font-btn").SetTextContent(label)
}

// readStyleEditorForm reads every field back out of the form into a
// Style, starting from styleEditorForm so FontFamily (set by the font
// picker, not any field this function reads) survives untouched. A
// number field that fails to parse (left blank, say) keeps its prior
// value rather than silently zeroing that property out.
func (ed *editor) readStyleEditorForm() model.Style {
	s := ed.styleEditorForm
	s.CharacterStyle = ed.element("style-editor-charstyle").AsInput().Checked()
	s.Bold = ed.element("style-editor-bold").AsInput().Checked()
	s.Italic = ed.element("style-editor-italic").AsInput().Checked()
	s.Underline = ed.element("style-editor-underline").AsInput().Checked()
	if level, err := strconv.Atoi(ed.element("style-editor-outlinelevel").GetValue()); err == nil {
		s.OutlineLevel = level
	}
	s.FontSizeMultiplier = parseStyleNumberOr("style-editor-sizemult", ed, s.FontSizeMultiplier)
	s.LineHeightMultiplier = parseStyleNumberOr("style-editor-lineheight", ed, s.LineHeightMultiplier)
	s.IndentExtra = parseStyleNumberOr("style-editor-indent", ed, s.IndentExtra)
	s.SpaceBefore = parseStyleNumberOr("style-editor-spacebefore", ed, s.SpaceBefore)
	s.SpaceAfter = parseStyleNumberOr("style-editor-spaceafter", ed, s.SpaceAfter)
	s.FirstLineIndent = parseStyleNumberOr("style-editor-firstlineindent", ed, s.FirstLineIndent)
	return s
}

func parseStyleNumberOr(id string, ed *editor, fallback float64) float64 {
	v, err := strconv.ParseFloat(ed.element(id).GetValue(), 64)
	if err != nil {
		return fallback
	}
	return v
}

// newStyleEditorStyle prompts for a name (the same prompt-then-parse
// shape the Explode tool's own dialog and the custom page-size dialog
// already use), silently no-ops on a blank/cancelled answer, and
// otherwise creates it with Normal-like defaults (FontSizeMultiplier/
// LineHeightMultiplier: 1, everything else zero) and loads it into
// the form for editing -- it does not apply itself to the current
// selection or block; a newly created style has to be picked from the
// toolbar's own style <select> (refreshStyleOptions makes it
// available there immediately) like any other, the same way creating
// a paragraph style in a real word processor doesn't retroactively
// reformat whatever you happened to be typing.
func (ed *editor) newStyleEditorStyle() {
	name := browser.Window().Prompt("New style name", "")
	if name == "" {
		return
	}
	ed.doc.SetStyle(name, model.Style{FontSizeMultiplier: 1, LineHeightMultiplier: 1})
	ed.refreshStyleOptions()
	ed.loadStyleIntoEditor(name)
	ed.save()
}

// saveStyleEditorStyle writes the form's current values back to
// document.Styles under styleEditorName and redraws -- immediately,
// since every block or character currently referencing this style
// needs to reflect the edit right away, not just the next time
// something else happens to trigger a redraw.
func (ed *editor) saveStyleEditorStyle() {
	if ed.styleEditorName == "" {
		return
	}
	ed.styleEditorForm = ed.readStyleEditorForm()
	ed.doc.SetStyle(ed.styleEditorName, ed.styleEditorForm)
	ed.refreshStyleOptions()
	releaseJSFuncs(ed.styleEditorListFuncs)
	ed.styleEditorListFuncs = nil
	ed.renderStyleEditorList()
	ed.redraw()
	ed.save()
}

// deleteStyleEditorStyle removes the loaded style's override (see
// DeleteStyle's own doc comment for the built-in-reset-vs-custom-
// removal distinction the button's label already signaled) and
// closes the form back to its empty state, since whatever was loaded
// either no longer exists or has changed underneath the open edit.
func (ed *editor) deleteStyleEditorStyle() {
	if ed.styleEditorName == "" {
		return
	}
	ed.doc.DeleteStyle(ed.styleEditorName)
	ed.styleEditorName = ""
	ed.element("style-editor-form").ClassListAdd("hidden")
	ed.element("style-editor-empty").ClassListRemove("hidden")
	ed.refreshStyleOptions()
	releaseJSFuncs(ed.styleEditorListFuncs)
	ed.styleEditorListFuncs = nil
	ed.renderStyleEditorList()
	ed.redraw()
	ed.save()
}

// pickFontForStyleEditor is onFontPicked's destination while the
// style editor's own Font field opened the picker (see
// wireStyleEditor) -- it writes into the in-progress form, not the
// current selection, and restores onFontPicked to
// applyFontToSelection immediately after, so only the one pick that
// opened it is redirected.
func (ed *editor) pickFontForStyleEditor(family string) {
	ed.styleEditorForm.FontFamily = family
	ed.onFontPicked = ed.applyFontToSelection
	ed.updateStyleEditorFontButtonLabel()
}

// refreshStyleOptions rebuilds #toolbar-style's <option> children
// from document.AllStyleNames(), so a style created or deleted
// through the style editor becomes (or stops being) choosable from
// the quick toolbar picker too -- the two surfaces share one source
// of truth instead of the toolbar's own options ever being
// hand-maintained HTML matching styleOrder by hand. Preserves the
// current selection when that name still resolves to something;
// falls back to the cursor's own block's effective style name
// otherwise (e.g. right after that exact style was just deleted).
func (ed *editor) refreshStyleOptions() {
	sel := ed.element("toolbar-style")
	prev := sel.GetValue()
	sel.SetInnerHTML("")
	stillExists := false
	for _, name := range ed.doc.AllStyleNames() {
		opt := ed.document.CreateElement("option")
		opt.SetAttribute("value", name)
		opt.SetTextContent(name)
		sel.AppendChild(opt)
		if name == prev {
			stillExists = true
		}
	}
	if stillExists {
		sel.SetValue(prev)
		return
	}
	block := ed.doc.Blocks[ed.doc.LineOf(ed.doc.Cursor)]
	name := block.StyleName
	if name == "" {
		name = model.DefaultStyleNameForKind(block.Kind)
	}
	sel.SetValue(name)
}

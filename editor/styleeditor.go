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
package main

import (
	"strconv"

	"github.com/elaous/gojiberry/domrt/browser"
)

// wireStyleEditor hooks up the toolbar's Style Editor button, the
// panel's New/Save/Delete/Close buttons, and its own Font field
// (which retargets the shared font picker at pickFontForStyleEditor
// for the duration of one pick).
func (ed *editor) wireStyleEditor() {
	ed.document.GetElementByID("toolbar-styleeditor").AddEventListener("click", jsFuncOf(func() {
		ed.toggleStyleEditor()
	}))
	ed.document.GetElementByID("style-editor-close").AddEventListener("click", jsFuncOf(func() {
		ed.closeStyleEditor()
	}))
	ed.document.GetElementByID("style-editor-new").AddEventListener("click", jsFuncOf(func() {
		ed.newStyleEditorStyle()
	}))
	ed.document.GetElementByID("style-editor-save").AddEventListener("click", jsFuncOf(func() {
		ed.saveStyleEditorStyle()
	}))
	ed.document.GetElementByID("style-editor-delete").AddEventListener("click", jsFuncOf(func() {
		ed.deleteStyleEditorStyle()
	}))
	ed.document.GetElementByID("style-editor-font-btn").AddEventListener("click", jsFuncOf(func() {
		ed.onFontPicked = ed.pickFontForStyleEditor
		ed.openFontPicker()
	}))
}

func (ed *editor) toggleStyleEditor() {
	panel := ed.document.GetElementByID("style-editor")
	if panel.ClassListContains("hidden") {
		ed.openStyleEditor()
	} else {
		ed.closeStyleEditor()
	}
}

func (ed *editor) openStyleEditor() {
	ed.document.GetElementByID("style-editor").ClassListRemove("hidden")
	ed.renderStyleEditorList()
}

// closeStyleEditor also restores onFontPicked to apply-to-selection,
// in case the panel is closed mid-pick (the font picker itself was
// opened from here but never actually clicked) -- without this, the
// *next* time the toolbar's own Font button is used it would silently
// write into a style edit nobody can see instead of the selection.
func (ed *editor) closeStyleEditor() {
	ed.document.GetElementByID("style-editor").ClassListAdd("hidden")
	ed.onFontPicked = ed.applyFontToSelection
}

// renderStyleEditorList rebuilds #style-editor-list from
// document.AllStyleNames(), highlighting whichever name is currently
// loaded into the form (styleEditorName).
func (ed *editor) renderStyleEditorList() {
	list := ed.document.GetElementByID("style-editor-list")
	list.SetInnerHTML("")
	for _, name := range ed.doc.AllStyleNames() {
		item := ed.document.CreateElement("div")
		item.SetClassName("style-editor-item")
		if name == ed.styleEditorName {
			item.ClassListAdd("active")
		}
		item.SetTextContent(name)
		n := name
		item.AddEventListener("click", jsFuncOf(func() {
			ed.loadStyleIntoEditor(n)
		}))
		list.AppendChild(item)
	}
}

// loadStyleIntoEditor resolves name's current Style (its override if
// customized, else the shipped built-in) into the form -- any
// unsaved edit to whatever was loaded before is discarded, the same
// "selecting something else abandons the in-progress edit" behavior a
// real style/paragraph dialog has.
func (ed *editor) loadStyleIntoEditor(name string) {
	ed.styleEditorName = name
	ed.styleEditorForm = ed.doc.resolveStyle(name)

	ed.document.GetElementByID("style-editor-name").SetTextContent(name)
	ed.populateStyleEditorForm(ed.styleEditorForm)
	ed.document.GetElementByID("style-editor-empty").ClassListAdd("hidden")
	ed.document.GetElementByID("style-editor-form").ClassListRemove("hidden")

	deleteBtn := ed.document.GetElementByID("style-editor-delete")
	if isBuiltinStyleName(name) {
		deleteBtn.SetTextContent("Reset to Default")
	} else {
		deleteBtn.SetTextContent("Delete Style")
	}
	ed.renderStyleEditorList()
}

func (ed *editor) populateStyleEditorForm(s Style) {
	ed.document.GetElementByID("style-editor-charstyle").AsInput().SetChecked(s.CharacterStyle)
	ed.document.GetElementByID("style-editor-bold").AsInput().SetChecked(s.Bold)
	ed.document.GetElementByID("style-editor-italic").AsInput().SetChecked(s.Italic)
	ed.document.GetElementByID("style-editor-underline").AsInput().SetChecked(s.Underline)
	ed.document.GetElementByID("style-editor-sizemult").SetValue(formatNumber(s.FontSizeMultiplier))
	ed.document.GetElementByID("style-editor-lineheight").SetValue(formatNumber(s.LineHeightMultiplier))
	ed.document.GetElementByID("style-editor-indent").SetValue(formatNumber(s.IndentExtra))
	ed.document.GetElementByID("style-editor-spacebefore").SetValue(formatNumber(s.SpaceBefore))
	ed.document.GetElementByID("style-editor-spaceafter").SetValue(formatNumber(s.SpaceAfter))
	ed.document.GetElementByID("style-editor-firstlineindent").SetValue(formatNumber(s.FirstLineIndent))
	ed.updateStyleEditorFontButtonLabel()
}

func formatNumber(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

func (ed *editor) updateStyleEditorFontButtonLabel() {
	label := ed.styleEditorForm.FontFamily
	if label == "" {
		label = "Default"
	}
	ed.document.GetElementByID("style-editor-font-btn").SetTextContent(label)
}

// readStyleEditorForm reads every field back out of the form into a
// Style, starting from styleEditorForm so FontFamily (set by the font
// picker, not any field this function reads) survives untouched. A
// number field that fails to parse (left blank, say) keeps its prior
// value rather than silently zeroing that property out.
func (ed *editor) readStyleEditorForm() Style {
	s := ed.styleEditorForm
	s.CharacterStyle = ed.document.GetElementByID("style-editor-charstyle").AsInput().Checked()
	s.Bold = ed.document.GetElementByID("style-editor-bold").AsInput().Checked()
	s.Italic = ed.document.GetElementByID("style-editor-italic").AsInput().Checked()
	s.Underline = ed.document.GetElementByID("style-editor-underline").AsInput().Checked()
	s.FontSizeMultiplier = parseStyleNumberOr("style-editor-sizemult", ed, s.FontSizeMultiplier)
	s.LineHeightMultiplier = parseStyleNumberOr("style-editor-lineheight", ed, s.LineHeightMultiplier)
	s.IndentExtra = parseStyleNumberOr("style-editor-indent", ed, s.IndentExtra)
	s.SpaceBefore = parseStyleNumberOr("style-editor-spacebefore", ed, s.SpaceBefore)
	s.SpaceAfter = parseStyleNumberOr("style-editor-spaceafter", ed, s.SpaceAfter)
	s.FirstLineIndent = parseStyleNumberOr("style-editor-firstlineindent", ed, s.FirstLineIndent)
	return s
}

func parseStyleNumberOr(id string, ed *editor, fallback float64) float64 {
	v, err := strconv.ParseFloat(ed.document.GetElementByID(id).GetValue(), 64)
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
	ed.doc.SetStyle(name, Style{FontSizeMultiplier: 1, LineHeightMultiplier: 1})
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
	ed.document.GetElementByID("style-editor-form").ClassListAdd("hidden")
	ed.document.GetElementByID("style-editor-empty").ClassListRemove("hidden")
	ed.refreshStyleOptions()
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
	sel := ed.document.GetElementByID("toolbar-style")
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
	block := ed.doc.Blocks[ed.doc.lineOf(ed.doc.Cursor)]
	name := block.StyleName
	if name == "" {
		name = defaultStyleNameForKind(block.Kind)
	}
	sel.SetValue(name)
}

//go:build js && wasm

// formfields.go is the browser-side half of Form fields (task #95,
// ui/formfieldpanel.gox) and fill mode (task #96): the Insert Form
// Field dialog's own open/commit wiring, and fillFormField's own
// click-driven interaction with an already-inserted field. Everything
// about a form field's own data (InsertFormField, SetFormFieldValue,
// ToggleFormFieldChecked, CycleFormFieldOption) lives in
// model/formfields.go, pure logic reachable from a native test with no
// browser at all -- this file is only the dialog and the fill-mode
// click dispatch.
//
// Fill mode (ed.formFillMode) is a plain independent toggle, not a
// third state layered onto ed.viewMode's own Edit/View split: clicking
// a form field in fill mode intercepts that one click (see wire()'s
// own OnMouseDown, main.gox) regardless of whether Edit or View mode
// is otherwise active, so a recipient of a View-mode share link can
// still fill out a form without being able to edit the surrounding
// document -- the exact scenario a real "fill out this form" link
// implies.
//
// Every fill-mode interaction reuses this codebase's existing simple-
// modal-prompt idiom (Window.Prompt for text/number/number-range, a
// direct click-driven toggle/cycle for checkbox/select) rather than
// inventing real in-place canvas text editing or a drag-driven slider
// thumb -- the same complexity-avoidance trade every other "small,
// structured input" dialog in this app already takes (Insert Link's
// label/href, the page-size Custom prompt, tag.go's own Tag prompt),
// chosen over a bigger, riskier canvas-native input surface. See
// docs/CHANGELOG.md's own entry for the fuller "still open" list this
// leaves (no drag-to-set-the-slider, no in-place typing, no required-
// field validation).
package editor

import (
	"strconv"
	"strings"

	"github.com/elaous/opendocs/editor/model"
)

// formFieldPanelGroupIDs maps each FormFieldType's own String() value
// to the #formfield-panel property group it shows -- refreshFormField
// PanelVisibility's own lookup table. FormFieldNumber and
// FormFieldNumberRange share the same "number" group (both take
// Min/Max/Step; the panel's own type <select> distinguishes which kind
// of widget the shared properties end up applied to, not which
// property group is relevant).
var formFieldPanelGroupIDs = map[string]string{
	"text":        "formfield-group-text",
	"number":      "formfield-group-number",
	"checkbox":    "",
	"select":      "formfield-group-select",
	"numberRange": "formfield-group-number",
}

// wireFormFieldPanel wires the toolbar's Insert Form Field button, the
// panel's own Insert/Cancel controls, the type <select>'s own
// visibility refresh, and the fill-mode toggle button.
func (ed *editor) wireFormFieldPanel() {
	ed.on("toolbar-insert-formfield", "click", ed.openFormFieldPanel)
	ed.on("formfield-insert", "click", ed.commitFormFieldPanel)
	ed.on("formfield-cancel", "click", func() {
		ed.element("formfield-panel").ClassListAdd("hidden")
		ed.hidden.Focus()
	})
	ed.on("formfield-type", "change", ed.refreshFormFieldPanelVisibility)
	ed.on("toolbar-form-fill-mode", "click", ed.toggleFormFillMode)
}

// openFormFieldPanel resets every field to a blank/default state (the
// same "never reopens showing stale values from last time" posture
// openTablePanel already takes for its own row/column fields) and
// shows the panel.
func (ed *editor) openFormFieldPanel() {
	ed.element("formfield-label").SetValue("")
	ed.element("formfield-type").SetValue("text")
	ed.element("formfield-placeholder").SetValue("")
	ed.element("formfield-minlen").SetValue("")
	ed.element("formfield-maxlen").SetValue("")
	ed.element("formfield-autocomplete").SetValue("")
	ed.element("formfield-min").SetValue("")
	ed.element("formfield-max").SetValue("")
	ed.element("formfield-step").SetValue("1")
	ed.element("formfield-options").SetValue("")
	ed.refreshFormFieldPanelVisibility()
	ed.element("formfield-panel").ClassListRemove("hidden")
	ed.element("formfield-label").Focus()
}

// refreshFormFieldPanelVisibility shows only the property group
// matching the type <select>'s own current value, hiding the other
// two -- called on that select's own "change" event and once when the
// panel opens, so it never shows a stale set of fields left visible
// from a previous type choice.
func (ed *editor) refreshFormFieldPanelVisibility() {
	current := ed.element("formfield-type").GetValue()
	for _, groupID := range formFieldPanelGroupIDs {
		if groupID != "" {
			ed.element(groupID).ClassListAdd("hidden")
		}
	}
	if groupID := formFieldPanelGroupIDs[current]; groupID != "" {
		ed.element(groupID).ClassListRemove("hidden")
	}
}

// commitFormFieldPanel reads every field (regardless of which group is
// currently visible -- InsertFormField/applyFormFieldSpec only ever
// use the ones relevant to spec.Type, the same "harmless to carry
// unused properties" posture BlockMeta's own image-specific fields
// take on a non-image block), inserts the field, and closes the panel.
func (ed *editor) commitFormFieldPanel() {
	spec := model.FormFieldSpec{
		Type:         model.ParseFormFieldType(ed.element("formfield-type").GetValue()),
		Label:        ed.element("formfield-label").GetValue(),
		Placeholder:  ed.element("formfield-placeholder").GetValue(),
		Autocomplete: ed.element("formfield-autocomplete").GetValue(),
	}
	spec.MinLen, _ = strconv.Atoi(ed.element("formfield-minlen").GetValue())
	spec.MaxLen, _ = strconv.Atoi(ed.element("formfield-maxlen").GetValue())
	spec.Min, _ = strconv.ParseFloat(ed.element("formfield-min").GetValue(), 64)
	spec.Max, _ = strconv.ParseFloat(ed.element("formfield-max").GetValue(), 64)
	spec.Step, _ = strconv.ParseFloat(ed.element("formfield-step").GetValue(), 64)
	if raw := ed.element("formfield-options").GetValue(); raw != "" {
		for _, opt := range strings.Split(raw, ",") {
			if opt = strings.TrimSpace(opt); opt != "" {
				spec.Options = append(spec.Options, opt)
			}
		}
	}
	ed.doc.InsertFormField(spec)
	ed.element("formfield-panel").ClassListAdd("hidden")
	ed.hidden.Focus()
	ed.redraw()
	ed.save()
}

// toggleFormFillMode flips ed.formFillMode and the toolbar button's own
// pressed look together -- the same explicit bool-field-plus-class
// pairing viewMode/designMode already keep in sync with their own
// toolbar state, rather than deriving the mode from the DOM class
// alone.
func (ed *editor) toggleFormFillMode() {
	ed.formFillMode = !ed.formFillMode
	if ed.formFillMode {
		ed.element("toolbar-form-fill-mode").ClassListAdd("active")
	} else {
		ed.element("toolbar-form-fill-mode").ClassListRemove("active")
	}
}

// fillFormField is fill mode's own click dispatch for the form field
// on line li (called from wire()'s OnMouseDown once it's confirmed
// ed.formFillMode is on and the clicked line is a BlockFormField) --
// checkbox/select act immediately on click (toggle/cycle), text/
// number/number-range prompt for a new value first. See this file's
// own top doc comment for why a prompt rather than in-place typing or
// slider dragging.
func (ed *editor) fillFormField(li int) {
	meta := ed.doc.Blocks[li]
	switch meta.FormFieldType {
	case model.FormFieldCheckbox:
		ed.doc.ToggleFormFieldChecked(li)
		ed.redraw()
		ed.save()
	case model.FormFieldSelect:
		ed.doc.CycleFormFieldOption(li)
		ed.redraw()
		ed.save()
	default:
		ed.promptText(meta.FormFieldLabel+formFieldRangeHint(meta), meta.FormFieldValue, func(answer string, ok bool) {
			// "" (or Cancel) is ambiguous between Cancel and a
			// deliberately blanked field (promptText's own doc
			// comment) -- treated as "no change" here, the same
			// tradeoff tag.go's own openBlockTagPrompt takes for a
			// field that already holds real data, rather than
			// saveNamedVersion's "always save" posture (versions.go),
			// since a filled-in form value is exactly the kind of data
			// silently wiping would be destructive to.
			if !ok || answer == "" {
				return
			}
			if !ed.doc.SetFormFieldValue(li, answer) {
				return
			}
			ed.redraw()
			ed.save()
		})
	}
}

// formFieldRangeHint appends a "(min-max)" hint to a number/number-
// range field's own Prompt message when both bounds are configured --
// see SetFormFieldValue's own doc comment for why a 0/0 (Max not >
// Min) pair means "no bounds configured" rather than an actual
// [0,0] range.
func formFieldRangeHint(meta model.BlockMeta) string {
	if meta.FormFieldMax > meta.FormFieldMin {
		return " (" + strconv.FormatFloat(meta.FormFieldMin, 'g', -1, 64) + "-" + strconv.FormatFloat(meta.FormFieldMax, 'g', -1, 64) + ")"
	}
	return ""
}

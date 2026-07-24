// formfields.go implements Form fields (task #95) and fill mode's own
// data-side support (task #96): a new BlockFormField content kind, the
// same "empty logical line, real content lives on BlockMeta" shape
// BlockImage already established (see blocks.go's BlockFormField doc
// comment) rather than a formatted-line BlockKind -- text/number/
// checkbox/select/number-range fields each carry their own subset of
// properties (FormFieldPlaceholder/MinLen/MaxLen/Autocomplete for
// text; FormFieldMin/Max/Step for number and number-range;
// FormFieldOptions for select), all living on the one shared BlockMeta
// the same way BlockImage's own ImageFloat-specific fields
// (WrapContour, ImageClip*) sit unused-but-present on every image
// regardless of its own float mode.
//
// FormFieldValue is deliberately one string for every field kind
// rather than a typed union (a bool for checkbox, a float64 for
// number/number-range, ...): it's a single flat field
// document.go's marshalDocument/unmarshalDocument already serializes
// for free as part of BlockMeta, with no field-kind-specific
// (de)serialization branch needed, and every fill-mode mutator below
// (SetFormFieldValue/ToggleFormFieldChecked/CycleFormFieldOption)
// already validates against the field's own FormFieldType before
// writing it, so nothing downstream needs FormFieldValue's own type to
// be enforced by the Go type system to stay well-formed. "" always
// means "not filled in yet" across every kind (rendering.go shows
// FormFieldPlaceholder, or a kind-appropriate default label, whenever
// it's empty).
//
// v1 scope, like every other feature in this codebase: no required-
// field validation gating anything (a form with empty fields exports/
// saves exactly as-is, the same way an empty document does), and no
// separate "form" grouping construct -- a document's own form fields
// are just its BlockFormField lines, collected in document order,
// exactly the same "the blocks are the document, there's no shadow
// index to keep in sync" posture BlockTableCell's own row-major layout
// already takes.
package model

import "strconv"

// FormFieldType is a BlockFormField line's own widget kind -- see
// blocks.go's BlockMeta.FormFieldType doc comment for the shared-field
// design this drives.
type FormFieldType int

const (
	FormFieldText FormFieldType = iota
	FormFieldNumber
	FormFieldCheckbox
	FormFieldSelect
	FormFieldNumberRange
)

// String names t the way #doc-state (and the Insert Form Field panel's
// own type picker) reports it -- see ParseFormFieldType for the
// reverse direction.
func (t FormFieldType) String() string {
	switch t {
	case FormFieldNumber:
		return "number"
	case FormFieldCheckbox:
		return "checkbox"
	case FormFieldSelect:
		return "select"
	case FormFieldNumberRange:
		return "numberRange"
	default:
		return "text"
	}
}

// ParseFormFieldType maps the panel's own <select> value to a
// FormFieldType, unrecognized strings (including "") degrading to
// FormFieldText the same way parseBlockKind degrades to
// BlockParagraph.
func ParseFormFieldType(s string) FormFieldType {
	switch s {
	case "number":
		return FormFieldNumber
	case "checkbox":
		return FormFieldCheckbox
	case "select":
		return FormFieldSelect
	case "numberRange":
		return FormFieldNumberRange
	default:
		return FormFieldText
	}
}

// FormFieldLabelHeight/FormFieldGap/FormFieldInputHeight are a
// non-checkbox field's own fixed widget geometry: a label line, a
// small gap, then the input box -- real px values rather than derived
// from LineHeight/FontSize the way a text row's own height is, since
// this is UI chrome for a fixed-size widget, not type set at the
// document's own font size (the same reasoning ImageRowHeight's own
// scaled-image height is a real pixel value, not a font metric).
const (
	FormFieldLabelHeight = LineHeight
	FormFieldGap         = 6.0
	FormFieldInputHeight = 32.0
	// FormFieldCheckboxSize is the checkbox glyph's own square side --
	// a checkbox field renders as one inline row (glyph + label,
	// FormFieldRowHeight's own single-LineHeight case below), unlike
	// every other kind's separate label-then-box layout, the same
	// familiar `<input type=checkbox> Label` idiom every form UI uses.
	FormFieldCheckboxSize = 16.0
)

// FormFieldRowHeight is the row height a BlockFormField line needs --
// rendering.go's own FormFieldRowHeight case (and layout.go/blocks.go's
// matching row-height dispatch sites) all call this rather than
// RowHeightForLine, the same way ImageRowHeight already stands in for
// an image's own line. Never below LineHeight, so hit-testing/the
// caret keep at least a text row's worth of height on a checkbox
// field's own single-row layout.
func FormFieldRowHeight(meta BlockMeta) float64 {
	if meta.FormFieldType == FormFieldCheckbox {
		return LineHeight
	}
	return FormFieldLabelHeight + FormFieldGap + FormFieldInputHeight
}

// FormFieldSpec is the Insert Form Field panel's own input, gathered
// into one value so InsertFormField takes a single parameter instead
// of the nine-argument signature the BlockMeta fields it copies from
// would otherwise need.
type FormFieldSpec struct {
	Type           FormFieldType
	Label          string
	Placeholder    string
	MinLen         int
	MaxLen         int
	Autocomplete   string
	Min, Max, Step float64
	Options        []string
}

// InsertFormField inserts a form-field block at the primary cursor --
// the same "convert an empty paragraph in place, otherwise split
// around a fresh line" shape InsertImage already establishes (see its
// own doc comment), so a following line always exists afterward and
// the cursor lands there, letting typing continue below the field.
// A no-op when spec.Label is empty -- an unlabeled field would render
// with nothing identifying what it collects, the same "reject rather
// than insert something useless" posture InsertImage takes for a
// blank src.
func (d *Document) InsertFormField(spec FormFieldSpec) {
	if spec.Label == "" {
		return
	}
	d.CollapseCursors()
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	if lines[li].Start == lines[li].End && d.Blocks[li].Kind == BlockParagraph {
		d.Blocks[li].Kind = BlockFormField
		applyFormFieldSpec(&d.Blocks[li], spec)
		d.Insert("\n")
		return
	}
	d.Insert("\n\n")
	mid := LineContaining(d.LogicalLines(), d.Cursor) - 1
	d.Blocks[mid].Kind = BlockFormField
	applyFormFieldSpec(&d.Blocks[mid], spec)
}

func applyFormFieldSpec(b *BlockMeta, spec FormFieldSpec) {
	b.FormFieldType = spec.Type
	b.FormFieldLabel = spec.Label
	b.FormFieldPlaceholder = spec.Placeholder
	b.FormFieldMinLen = spec.MinLen
	b.FormFieldMaxLen = spec.MaxLen
	b.FormFieldAutocomplete = spec.Autocomplete
	b.FormFieldMin = spec.Min
	b.FormFieldMax = spec.Max
	b.FormFieldStep = spec.Step
	b.FormFieldOptions = append([]string(nil), spec.Options...)
	b.FormFieldValue = ""
}

// FormFieldChecked reports a checkbox field's own current value --
// FormFieldValue == "true" (ToggleFormFieldChecked's only two possible
// writes are "true"/"false"; empty/unset reads as false, the same
// "absent means the zero value" posture every other bool-shaped
// BlockMeta field takes).
func FormFieldChecked(meta BlockMeta) bool {
	return meta.FormFieldValue == "true"
}

// FormFieldExportText renders a form-field block's own current state
// as one plain line of text -- exportsnapshot.go's exportBlockKind
// maps BlockFormField to export.Paragraph rather than a dedicated
// export.BlockKind (there's no meaningful "interactive widget" concept
// in a static Markdown/HTML/RTF/EPUB/PDF/DOCX export anyway, and every
// existing Exporter already knows how to render an ordinary paragraph
// of Segments), with this string as that paragraph's own sole segment.
// A checkbox becomes a Unicode checkbox glyph plus its label -- the
// same static-approximation posture ColumnBreak's own export already
// takes (a real interactive control has no static equivalent, so this
// picks the most legible plain-text stand-in rather than inventing a
// new export concept just for it).
func FormFieldExportText(meta BlockMeta) string {
	if meta.FormFieldType == FormFieldCheckbox {
		if FormFieldChecked(meta) {
			return "☑ " + meta.FormFieldLabel
		}
		return "☐ " + meta.FormFieldLabel
	}
	value := meta.FormFieldValue
	if value == "" {
		value = "____________"
	}
	return meta.FormFieldLabel + ": " + value
}

// SetFormFieldValue is fill mode's own text/number/number-range/select
// mutator (checkbox uses ToggleFormFieldChecked, select's own click
// interaction uses CycleFormFieldOption instead -- see
// editor/formfields.go's own doc comment for why click alone drives
// checkbox/select rather than a text prompt). Reports
// whether it actually wrote a value: false for an out-of-range li, a
// non-form-field line, a select value not among FormFieldOptions, or a
// number/number-range value that doesn't parse as a float -- callers
// (editor/formfields.go's saveFormFieldValue) treat false as "leave
// the field's own prior value alone" rather than clearing it.
//
// A number/number-range value outside [FormFieldMin, FormFieldMax] is
// clamped rather than rejected, when both bounds are set (Max >
// Min -- an unset 0/0 pair means "no bounds configured", the same
// "0 means inherit/unset" footing ColumnGap's own doc comment
// describes) -- clamping silently is friendlier for a fill-mode user
// who typed a value just outside a slider's own range than an
// outright rejection would be, and matches how a real `<input
// type=range>`/`type=number min max>` clamps in a browser.
func (d *Document) SetFormFieldValue(li int, value string) bool {
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockFormField {
		return false
	}
	b := &d.Blocks[li]
	switch b.FormFieldType {
	case FormFieldNumber, FormFieldNumberRange:
		n, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return false
		}
		if b.FormFieldMax > b.FormFieldMin {
			if n < b.FormFieldMin {
				n = b.FormFieldMin
			}
			if n > b.FormFieldMax {
				n = b.FormFieldMax
			}
		}
		b.FormFieldValue = strconv.FormatFloat(n, 'g', -1, 64)
		return true
	case FormFieldText:
		if b.FormFieldMaxLen > 0 && len(value) > b.FormFieldMaxLen {
			value = value[:b.FormFieldMaxLen]
		}
		b.FormFieldValue = value
		return true
	case FormFieldSelect:
		for _, opt := range b.FormFieldOptions {
			if opt == value {
				b.FormFieldValue = value
				return true
			}
		}
		return false
	default:
		return false
	}
}

// ToggleFormFieldChecked flips a checkbox field's own value -- a
// no-op (reporting false) for an out-of-range li, a non-form-field
// line, or a form field that isn't FormFieldCheckbox.
func (d *Document) ToggleFormFieldChecked(li int) bool {
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockFormField || d.Blocks[li].FormFieldType != FormFieldCheckbox {
		return false
	}
	b := &d.Blocks[li]
	if b.FormFieldValue == "true" {
		b.FormFieldValue = "false"
	} else {
		b.FormFieldValue = "true"
	}
	return true
}

// CycleFormFieldOption advances a select field to its next option,
// wrapping back to the first after the last -- fill mode's own click
// interaction for select (see this file's own top doc comment for why
// a real canvas-drawn dropdown listbox isn't attempted for v1). An
// unset field (FormFieldValue == "") starts at FormFieldOptions[0]
// rather than advancing past it, so the very first click always picks
// something rather than skipping to the second option. A stale value
// no longer present in FormFieldOptions (the panel offers no way to
// edit an existing field's own options after insert, so this can only
// happen via a hand-edited/synced document) resets to the first option
// rather than getting stuck. A no-op (reporting false) for an
// out-of-range li, a non-form-field line, a form field that isn't
// FormFieldSelect, or one with no options at all.
func (d *Document) CycleFormFieldOption(li int) bool {
	if li < 0 || li >= len(d.Blocks) || d.Blocks[li].Kind != BlockFormField || d.Blocks[li].FormFieldType != FormFieldSelect {
		return false
	}
	b := &d.Blocks[li]
	if len(b.FormFieldOptions) == 0 {
		return false
	}
	if b.FormFieldValue != "" {
		for i, opt := range b.FormFieldOptions {
			if opt == b.FormFieldValue {
				b.FormFieldValue = b.FormFieldOptions[(i+1)%len(b.FormFieldOptions)]
				return true
			}
		}
	}
	b.FormFieldValue = b.FormFieldOptions[0]
	return true
}

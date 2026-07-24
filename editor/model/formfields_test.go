package model

import "testing"

func textFieldSpec(label string) FormFieldSpec {
	return FormFieldSpec{Type: FormFieldText, Label: label, Placeholder: "e.g. Jane Doe", MaxLen: 40}
}

func TestFormFieldTypeStringAndParseRoundTrip(t *testing.T) {
	for _, ft := range []FormFieldType{FormFieldText, FormFieldNumber, FormFieldCheckbox, FormFieldSelect, FormFieldNumberRange} {
		if got := ParseFormFieldType(ft.String()); got != ft {
			t.Fatalf("ParseFormFieldType(%q) = %v, want %v", ft.String(), got, ft)
		}
	}
	if got := ParseFormFieldType("bogus"); got != FormFieldText {
		t.Fatalf("ParseFormFieldType(bogus) = %v, want FormFieldText (the default)", got)
	}
}

func TestInsertFormFieldConvertsAnEmptyParagraphInPlace(t *testing.T) {
	d := newDocument() // one empty paragraph block
	d.InsertFormField(textFieldSpec("Name"))

	if got := len(d.Blocks); got != 2 {
		t.Fatalf("len(Blocks) = %d, want 2 (the field line plus a fresh paragraph after)", got)
	}
	if d.Blocks[0].Kind != BlockFormField || d.Blocks[0].FormFieldLabel != "Name" {
		t.Fatalf("Blocks[0] = %+v, want the form field block", d.Blocks[0])
	}
	if d.Blocks[0].FormFieldType != FormFieldText || d.Blocks[0].FormFieldPlaceholder != "e.g. Jane Doe" || d.Blocks[0].FormFieldMaxLen != 40 {
		t.Fatalf("Blocks[0] = %+v, want the text field's own properties applied", d.Blocks[0])
	}
	if d.Blocks[0].FormFieldValue != "" {
		t.Fatalf("Blocks[0].FormFieldValue = %q, want empty on a freshly inserted field", d.Blocks[0].FormFieldValue)
	}
	if d.Blocks[1].Kind != BlockParagraph {
		t.Fatalf("Blocks[1].Kind = %v, want a fresh paragraph after the field", d.Blocks[1].Kind)
	}
	if li := LineContaining(d.LogicalLines(), d.Cursor); li != 1 {
		t.Fatalf("cursor on line %d, want 1 (the paragraph after the field)", li)
	}
	if got := len(d.LogicalLines()); got != len(d.Blocks) {
		t.Fatalf("len(logicalLines()) = %d != len(Blocks) = %d, the invariant must hold", got, len(d.Blocks))
	}
}

func TestInsertFormFieldSplitsANonEmptyLineAroundTheField(t *testing.T) {
	d := newTestDoc("hello world")
	d.Cursor, d.Anchor = 5, 5 // between "hello" and " world"

	d.InsertFormField(textFieldSpec("Name"))

	if got, want := d.String(), "hello\n\n world"; got != want {
		t.Fatalf("text = %q, want %q (line split around an empty field line)", got, want)
	}
	if got := len(d.Blocks); got != 3 {
		t.Fatalf("len(Blocks) = %d, want 3", got)
	}
	if d.Blocks[0].Kind != BlockParagraph || d.Blocks[1].Kind != BlockFormField || d.Blocks[2].Kind != BlockParagraph {
		t.Fatalf("kinds = %v/%v/%v, want paragraph/formField/paragraph", d.Blocks[0].Kind, d.Blocks[1].Kind, d.Blocks[2].Kind)
	}
	if li := LineContaining(d.LogicalLines(), d.Cursor); li != 2 {
		t.Fatalf("cursor on line %d, want 2 (the tail after the field)", li)
	}
}

func TestInsertFormFieldRejectsAnEmptyLabel(t *testing.T) {
	d := newTestDoc("untouched")
	d.InsertFormField(FormFieldSpec{Type: FormFieldText, Label: ""})
	if got := len(d.Blocks); got != 1 {
		t.Fatalf("len(Blocks) = %d after an unlabeled insert, want the original 1", got)
	}
}

func TestFormFieldRowHeightIsSmallerForCheckboxThanEveryOtherKind(t *testing.T) {
	checkbox := BlockMeta{FormFieldType: FormFieldCheckbox}
	if got := FormFieldRowHeight(checkbox); got != LineHeight {
		t.Fatalf("FormFieldRowHeight(checkbox) = %v, want LineHeight (%v)", got, LineHeight)
	}
	for _, ft := range []FormFieldType{FormFieldText, FormFieldNumber, FormFieldSelect, FormFieldNumberRange} {
		meta := BlockMeta{FormFieldType: ft}
		if got := FormFieldRowHeight(meta); got <= LineHeight {
			t.Fatalf("FormFieldRowHeight(%v) = %v, want more than a single LineHeight (label + input box)", ft, got)
		}
	}
}

func TestSetFormFieldValueOnText(t *testing.T) {
	d := newDocument()
	d.InsertFormField(FormFieldSpec{Type: FormFieldText, Label: "Name", MaxLen: 5})

	if !d.SetFormFieldValue(0, "Alice") {
		t.Fatalf("SetFormFieldValue should succeed for a value within MaxLen")
	}
	if got := d.Blocks[0].FormFieldValue; got != "Alice" {
		t.Fatalf("FormFieldValue = %q, want %q", got, "Alice")
	}

	if !d.SetFormFieldValue(0, "Alexandria") {
		t.Fatalf("SetFormFieldValue should still succeed (truncating), not reject, a too-long value")
	}
	if got := d.Blocks[0].FormFieldValue; got != "Alexa" {
		t.Fatalf("FormFieldValue = %q, want truncated to MaxLen 5 (%q)", got, "Alexa")
	}
}

func TestSetFormFieldValueOnNumberClampsToBounds(t *testing.T) {
	d := newDocument()
	d.InsertFormField(FormFieldSpec{Type: FormFieldNumber, Label: "Age", Min: 0, Max: 120})

	if !d.SetFormFieldValue(0, "45") {
		t.Fatalf("SetFormFieldValue should succeed for an in-range number")
	}
	if got := d.Blocks[0].FormFieldValue; got != "45" {
		t.Fatalf("FormFieldValue = %q, want %q", got, "45")
	}

	if !d.SetFormFieldValue(0, "500") {
		t.Fatalf("SetFormFieldValue should succeed (clamping), not reject, an out-of-range number")
	}
	if got := d.Blocks[0].FormFieldValue; got != "120" {
		t.Fatalf("FormFieldValue = %q, want clamped to Max 120", got)
	}

	if !d.SetFormFieldValue(0, "-5") {
		t.Fatalf("SetFormFieldValue should succeed (clamping) for a below-Min number")
	}
	if got := d.Blocks[0].FormFieldValue; got != "0" {
		t.Fatalf("FormFieldValue = %q, want clamped to Min 0", got)
	}

	if d.SetFormFieldValue(0, "not-a-number") {
		t.Fatalf("SetFormFieldValue should reject an unparseable number")
	}
}

func TestSetFormFieldValueOnSelectRequiresAKnownOption(t *testing.T) {
	d := newDocument()
	d.InsertFormField(FormFieldSpec{Type: FormFieldSelect, Label: "Size", Options: []string{"S", "M", "L"}})

	if !d.SetFormFieldValue(0, "M") {
		t.Fatalf("SetFormFieldValue should succeed for a listed option")
	}
	if got := d.Blocks[0].FormFieldValue; got != "M" {
		t.Fatalf("FormFieldValue = %q, want %q", got, "M")
	}
	if d.SetFormFieldValue(0, "XL") {
		t.Fatalf("SetFormFieldValue should reject a value not among FormFieldOptions")
	}
	if got := d.Blocks[0].FormFieldValue; got != "M" {
		t.Fatalf("a rejected SetFormFieldValue should leave the prior value alone, got %q", got)
	}
}

func TestSetFormFieldValueOnWrongLineOrKindFails(t *testing.T) {
	d := newDocument()
	d.InsertFormField(FormFieldSpec{Type: FormFieldText, Label: "Name"})
	if d.SetFormFieldValue(-1, "x") || d.SetFormFieldValue(99, "x") {
		t.Fatalf("SetFormFieldValue should reject an out-of-range line index")
	}
	if d.SetFormFieldValue(1, "x") { // the fresh paragraph after the field
		t.Fatalf("SetFormFieldValue should reject a non-BlockFormField line")
	}
}

func TestToggleFormFieldChecked(t *testing.T) {
	d := newDocument()
	d.InsertFormField(FormFieldSpec{Type: FormFieldCheckbox, Label: "Subscribe"})

	if FormFieldChecked(d.Blocks[0]) {
		t.Fatalf("a freshly inserted checkbox should start unchecked")
	}
	if !d.ToggleFormFieldChecked(0) {
		t.Fatalf("ToggleFormFieldChecked should succeed on a checkbox field")
	}
	if !FormFieldChecked(d.Blocks[0]) {
		t.Fatalf("checkbox should be checked after one toggle")
	}
	if !d.ToggleFormFieldChecked(0) {
		t.Fatalf("ToggleFormFieldChecked should succeed a second time")
	}
	if FormFieldChecked(d.Blocks[0]) {
		t.Fatalf("checkbox should be unchecked again after a second toggle")
	}

	d2 := newDocument()
	d2.InsertFormField(FormFieldSpec{Type: FormFieldText, Label: "Name"})
	if d2.ToggleFormFieldChecked(0) {
		t.Fatalf("ToggleFormFieldChecked should reject a non-checkbox field")
	}
}

func TestCycleFormFieldOptionWrapsAndStartsAtTheFirst(t *testing.T) {
	d := newDocument()
	d.InsertFormField(FormFieldSpec{Type: FormFieldSelect, Label: "Size", Options: []string{"S", "M", "L"}})

	if !d.CycleFormFieldOption(0) {
		t.Fatalf("CycleFormFieldOption should succeed on a select field with options")
	}
	if got := d.Blocks[0].FormFieldValue; got != "S" {
		t.Fatalf("first CycleFormFieldOption should pick the first option, got %q", got)
	}
	d.CycleFormFieldOption(0)
	if got := d.Blocks[0].FormFieldValue; got != "M" {
		t.Fatalf("second CycleFormFieldOption should advance to the second option, got %q", got)
	}
	d.CycleFormFieldOption(0)
	if got := d.Blocks[0].FormFieldValue; got != "L" {
		t.Fatalf("third CycleFormFieldOption should advance to the third option, got %q", got)
	}
	d.CycleFormFieldOption(0)
	if got := d.Blocks[0].FormFieldValue; got != "S" {
		t.Fatalf("fourth CycleFormFieldOption should wrap back to the first option, got %q", got)
	}
}

func TestCycleFormFieldOptionRejectsNoOptionsOrWrongKind(t *testing.T) {
	d := newDocument()
	d.InsertFormField(FormFieldSpec{Type: FormFieldSelect, Label: "Empty"})
	if d.CycleFormFieldOption(0) {
		t.Fatalf("CycleFormFieldOption should reject a select field with no options")
	}

	d2 := newDocument()
	d2.InsertFormField(FormFieldSpec{Type: FormFieldNumber, Label: "Age"})
	if d2.CycleFormFieldOption(0) {
		t.Fatalf("CycleFormFieldOption should reject a non-select field")
	}
}

func TestFormFieldExportText(t *testing.T) {
	checked := BlockMeta{FormFieldType: FormFieldCheckbox, FormFieldLabel: "Subscribe", FormFieldValue: "true"}
	if got, want := FormFieldExportText(checked), "☑ Subscribe"; got != want {
		t.Fatalf("FormFieldExportText(checked) = %q, want %q", got, want)
	}
	unchecked := BlockMeta{FormFieldType: FormFieldCheckbox, FormFieldLabel: "Subscribe"}
	if got, want := FormFieldExportText(unchecked), "☐ Subscribe"; got != want {
		t.Fatalf("FormFieldExportText(unchecked) = %q, want %q", got, want)
	}
	filled := BlockMeta{FormFieldType: FormFieldText, FormFieldLabel: "Name", FormFieldValue: "Alice"}
	if got, want := FormFieldExportText(filled), "Name: Alice"; got != want {
		t.Fatalf("FormFieldExportText(filled) = %q, want %q", got, want)
	}
	empty := BlockMeta{FormFieldType: FormFieldText, FormFieldLabel: "Name"}
	if got := FormFieldExportText(empty); got == "Name: " {
		t.Fatalf("FormFieldExportText(empty) = %q, want a visible blank placeholder, not a bare trailing colon", got)
	}
}

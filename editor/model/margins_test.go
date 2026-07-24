package model

import (
	"strings"
	"testing"
)

func TestResolveMarginFallsBackToDefault(t *testing.T) {
	if got := resolveMargin(0); got != defaultMargin {
		t.Fatalf("resolveMargin(0) = %v, want defaultMargin (%v)", got, defaultMargin)
	}
	if got := resolveMargin(-5); got != defaultMargin {
		t.Fatalf("resolveMargin(-5) = %v, want defaultMargin (%v)", got, defaultMargin)
	}
	if got := resolveMargin(48); got != 48 {
		t.Fatalf("resolveMargin(48) = %v, want 48", got)
	}
}

func TestDocumentMarginAccessorsDefaultToDefaultMargin(t *testing.T) {
	d := newDocument()
	if got := d.EffectiveMarginLeft(); got != defaultMargin {
		t.Fatalf("marginLeft() = %v, want %v", got, defaultMargin)
	}
	if got := d.EffectiveMarginTop(); got != defaultMargin {
		t.Fatalf("marginTop() = %v, want %v", got, defaultMargin)
	}
	if got := d.EffectiveMarginRight(); got != defaultMargin {
		t.Fatalf("marginRight() = %v, want %v", got, defaultMargin)
	}
	if got := d.EffectiveMarginBottom(); got != defaultMargin {
		t.Fatalf("marginBottom() = %v, want %v", got, defaultMargin)
	}
}

func TestSetMarginsConvertsInchesToPxAndResolves(t *testing.T) {
	d := newDocument()
	d.SetMargins(0.5, 1, 1.5, 2)
	if got, want := d.EffectiveMarginLeft(), 48.0; got != want {
		t.Fatalf("marginLeft() = %v, want %v", got, want)
	}
	if got, want := d.EffectiveMarginTop(), 96.0; got != want {
		t.Fatalf("marginTop() = %v, want %v", got, want)
	}
	if got, want := d.EffectiveMarginRight(), 144.0; got != want {
		t.Fatalf("marginRight() = %v, want %v", got, want)
	}
	if got, want := d.EffectiveMarginBottom(), 192.0; got != want {
		t.Fatalf("marginBottom() = %v, want %v", got, want)
	}
}

func TestSetMarginsNonPositiveDegradesToDefault(t *testing.T) {
	d := newDocument()
	d.SetMargins(1, 1, 1, 1) // establish real overrides first
	d.SetMargins(0, -1, 1, 1)
	if got := d.EffectiveMarginLeft(); got != defaultMargin {
		t.Fatalf("marginLeft() after a 0 input = %v, want defaultMargin (%v)", got, defaultMargin)
	}
	if got := d.EffectiveMarginTop(); got != defaultMargin {
		t.Fatalf("marginTop() after a negative input = %v, want defaultMargin (%v)", got, defaultMargin)
	}
	if got, want := d.EffectiveMarginRight(), 96.0; got != want {
		t.Fatalf("marginRight() = %v, want %v", got, want)
	}
}

func TestPxToInchesInchesToPxRoundTrip(t *testing.T) {
	if got, want := PxToInches(96), 1.0; got != want {
		t.Fatalf("pxToInches(96) = %v, want %v", got, want)
	}
	if got, want := inchesToPx(1), 96.0; got != want {
		t.Fatalf("inchesToPx(1) = %v, want %v", got, want)
	}
	if got, want := inchesToPx(PxToInches(240)), 240.0; got != want {
		t.Fatalf("round trip = %v, want %v", got, want)
	}
}

func TestMarginsAffectColumnAndPageGeometry(t *testing.T) {
	d := newDocument()
	w, _ := d.PageDimensions()
	defaultWidth := d.ColumnContentWidth(1, DefaultColumnGap)

	d.SetMargins(2, 1, 2, 1) // wider left/right margins
	narrowerWidth := d.ColumnContentWidth(1, DefaultColumnGap)
	if narrowerWidth >= defaultWidth {
		t.Fatalf("columnContentWidth(1) = %v after widening margins, want less than the default %v", narrowerWidth, defaultWidth)
	}
	wantWidth := w - inchesToPx(2) - inchesToPx(2)
	if narrowerWidth != wantWidth {
		t.Fatalf("columnContentWidth(1) = %v, want %v", narrowerWidth, wantWidth)
	}
}

func TestMarginsRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("hello")
	d.SetMargins(0.5, 0.75, 1, 1.25)

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if !strings.Contains(data, `"marginLeft":`) {
		t.Fatalf("marshaled output missing marginLeft: %s", data)
	}

	got, err := UnmarshalDocument(data, "replica")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.EffectiveMarginLeft() != 48 || got.EffectiveMarginTop() != 72 || got.EffectiveMarginRight() != 96 || got.EffectiveMarginBottom() != 120 {
		t.Fatalf("margins did not round-trip: left=%v top=%v right=%v bottom=%v",
			got.EffectiveMarginLeft(), got.EffectiveMarginTop(), got.EffectiveMarginRight(), got.EffectiveMarginBottom())
	}
}

func TestMarginsOmittedFromJSONWhenUnused(t *testing.T) {
	d := newTestDoc("just some plain text")
	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	for _, key := range []string{`"marginLeft":`, `"marginTop":`, `"marginRight":`, `"marginBottom":`} {
		if strings.Contains(data, key) {
			t.Fatalf("marshaled output has %s for a document that never touched margins: %s", key, data)
		}
	}
}

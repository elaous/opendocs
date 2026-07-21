package editor

import (
	"strings"
	"testing"
)

func TestParsePageNumberPositionDegradesUnrecognizedToOff(t *testing.T) {
	tests := []struct {
		in   string
		want pageNumberPosition
	}{
		{"top-left", PageNumberTopLeft},
		{"top-center", PageNumberTopCenter},
		{"top-right", PageNumberTopRight},
		{"bottom-left", PageNumberBottomLeft},
		{"bottom-center", PageNumberBottomCenter},
		{"bottom-right", PageNumberBottomRight},
		{"", PageNumberOff},
		{"bogus", PageNumberOff},
	}
	for _, tc := range tests {
		if got := ParsePageNumberPosition(tc.in); got != tc.want {
			t.Errorf("parsePageNumberPosition(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestParsePageNumberFormatDegradesUnrecognizedToPlain(t *testing.T) {
	tests := []struct {
		in   string
		want pageNumberFormat
	}{
		{"n", pageNumberFormatPlain},
		{"page-n", pageNumberFormatPage},
		{"n-of-total", pageNumberFormatOfTotal},
		{"", pageNumberFormatPlain},
		{"bogus", pageNumberFormatPlain},
	}
	for _, tc := range tests {
		if got := ParsePageNumberFormat(tc.in); got != tc.want {
			t.Errorf("parsePageNumberFormat(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatPageNumber(t *testing.T) {
	tests := []struct {
		format pageNumberFormat
		page   int
		total  int
		want   string
	}{
		{pageNumberFormatPlain, 0, 5, "1"},
		{pageNumberFormatPlain, 4, 5, "5"},
		{pageNumberFormatPage, 0, 5, "Page 1"},
		{pageNumberFormatOfTotal, 0, 5, "1 of 5"},
		{pageNumberFormatOfTotal, 2, 5, "3 of 5"},
	}
	for _, tc := range tests {
		if got := FormatPageNumber(tc.format, tc.page, tc.total); got != tc.want {
			t.Errorf("formatPageNumber(%q, %d, %d) = %q, want %q", tc.format, tc.page, tc.total, got, tc.want)
		}
	}
}

func TestResolveHeaderFooterTextSubstitutesTokens(t *testing.T) {
	got := ResolveHeaderFooterText("Page {page} of {pages} - Draft", 0, 5)
	want := "Page 1 of 5 - Draft"
	if got != want {
		t.Fatalf("resolveHeaderFooterText() = %q, want %q", got, want)
	}
}

func TestResolveHeaderFooterTextEmptyTemplateStaysEmpty(t *testing.T) {
	if got := ResolveHeaderFooterText("", 0, 5); got != "" {
		t.Fatalf("resolveHeaderFooterText(\"\", ...) = %q, want empty", got)
	}
}

func TestResolveHeaderFooterTextNoTokensPassesThrough(t *testing.T) {
	got := ResolveHeaderFooterText("Confidential", 2, 10)
	if got != "Confidential" {
		t.Fatalf("resolveHeaderFooterText() = %q, want unchanged", got)
	}
}

func TestPageElementsRoundTripThroughMarshalUnmarshal(t *testing.T) {
	d := newTestDoc("hello")
	d.PageNumberPosition = "bottom-center"
	d.PageNumberFormat = "n-of-total"
	d.HeaderText = "My Doc"
	d.FooterText = "Page {page}"

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	if !strings.Contains(data, `"pageNumberPosition":"bottom-center"`) {
		t.Fatalf("marshaled output missing pageNumberPosition: %s", data)
	}

	got, err := UnmarshalDocument(data, "replica")
	if err != nil {
		t.Fatalf("unmarshalDocument: %v", err)
	}
	if got.PageNumberPosition != "bottom-center" || got.PageNumberFormat != "n-of-total" ||
		got.HeaderText != "My Doc" || got.FooterText != "Page {page}" {
		t.Fatalf("page elements did not round-trip: %+v", got)
	}
}

func TestPageElementsOmittedFromJSONWhenUnused(t *testing.T) {
	d := newTestDoc("just some plain text")
	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("marshalDocument: %v", err)
	}
	for _, key := range []string{`"pageNumberPosition":`, `"pageNumberFormat":`, `"headerText":`, `"footerText":`} {
		if strings.Contains(data, key) {
			t.Fatalf("marshaled output has %s for a document that never used page elements: %s", key, data)
		}
	}
}

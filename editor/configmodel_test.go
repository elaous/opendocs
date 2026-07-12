package main

import "testing"

func TestParseConfigEmptyReturnsDefaults(t *testing.T) {
	got := parseConfig("")
	want := defaultConfig()
	if got != want {
		t.Fatalf("parseConfig(\"\") = %+v, want defaultConfig() %+v", got, want)
	}
}

func TestParseConfigInvalidJSONReturnsDefaults(t *testing.T) {
	got := parseConfig("{not json")
	want := defaultConfig()
	if got != want {
		t.Fatalf("parseConfig(invalid) = %+v, want defaultConfig() %+v", got, want)
	}
}

func TestParseConfigDecodesEveryField(t *testing.T) {
	got := parseConfig(`{"theme":"dark","autosaveDelayMs":5000,"defaultPageSize":"a4"}`)
	want := appConfig{Theme: "dark", AutosaveDelayMs: 5000, DefaultPageSize: "a4"}
	if got != want {
		t.Fatalf("parseConfig(full) = %+v, want %+v", got, want)
	}
}

func TestParseConfigMissingFieldFallsBackToDefault(t *testing.T) {
	// An older save from before DefaultPageSize existed -- the field
	// missing from the JSON entirely, not present-but-empty.
	got := parseConfig(`{"theme":"dark","autosaveDelayMs":3000}`)
	if got.Theme != "dark" || got.AutosaveDelayMs != 3000 {
		t.Fatalf("parseConfig(partial) = %+v, want the two present fields decoded as-is", got)
	}
	if got.DefaultPageSize != defaultConfig().DefaultPageSize {
		t.Fatalf("parseConfig(partial).DefaultPageSize = %q, want defaultConfig()'s own %q for the missing field", got.DefaultPageSize, defaultConfig().DefaultPageSize)
	}
}

func TestDefaultConfigValues(t *testing.T) {
	got := defaultConfig()
	if got.Theme != "light" {
		t.Fatalf("defaultConfig().Theme = %q, want \"light\"", got.Theme)
	}
	if got.AutosaveDelayMs != defaultAutosaveDelayMs {
		t.Fatalf("defaultConfig().AutosaveDelayMs = %v, want defaultAutosaveDelayMs (%v)", got.AutosaveDelayMs, defaultAutosaveDelayMs)
	}
	if got.DefaultPageSize != "letter" {
		t.Fatalf("defaultConfig().DefaultPageSize = %q, want \"letter\"", got.DefaultPageSize)
	}
}

package main

import (
	"reflect"
	"testing"
)

func TestParseConfigEmptyReturnsDefaults(t *testing.T) {
	got := parseConfig("")
	want := defaultConfig()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseConfig(\"\") = %+v, want defaultConfig() %+v", got, want)
	}
}

func TestParseConfigInvalidJSONReturnsDefaults(t *testing.T) {
	got := parseConfig("{not json")
	want := defaultConfig()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseConfig(invalid) = %+v, want defaultConfig() %+v", got, want)
	}
}

func TestParseConfigDecodesEveryField(t *testing.T) {
	got := parseConfig(`{"theme":"dark","autosaveDelayMs":5000,"defaultPageSize":"a4","storageBackend":"indexeddb","storageRemoteURL":"https://example.com","defaultBulletSymbol":"-","spellCheckEnabled":false,"spellCheckCustomWords":["gojiberry"],"spellCheckLanguage":"fr","translateBackendURL":"https://translate.example.com","translateTargetLang":"JA"}`)
	want := appConfig{Theme: "dark", AutosaveDelayMs: 5000, DefaultPageSize: "a4", StorageBackend: "indexeddb", StorageRemoteURL: "https://example.com", DefaultBulletSymbol: "-", SpellCheckEnabled: false, SpellCheckCustomWords: []string{"gojiberry"}, SpellCheckLanguage: "fr", TranslateBackendURL: "https://translate.example.com", TranslateTargetLang: "JA"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseConfig(full) = %+v, want %+v", got, want)
	}
}

func TestParseConfigInvalidSpellCheckLanguageFallsBackToEnglish(t *testing.T) {
	got := parseConfig(`{"spellCheckLanguage":"some-removed-language"}`)
	if got.SpellCheckLanguage != "en" {
		t.Fatalf("parseConfig(invalid language).SpellCheckLanguage = %q, want \"en\"", got.SpellCheckLanguage)
	}
}

func TestParseConfigInvalidStorageBackendFallsBackToDefault(t *testing.T) {
	// A saved value from a since-removed backend, or plain corruption --
	// isValidStorageBackend's own doc comment describes why this
	// degrades to defaultStorageBackend rather than erroring.
	got := parseConfig(`{"storageBackend":"some-removed-backend"}`)
	if got.StorageBackend != defaultStorageBackend {
		t.Fatalf("parseConfig(invalid storage backend).StorageBackend = %q, want defaultStorageBackend (%q)", got.StorageBackend, defaultStorageBackend)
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
	if got.DefaultBulletSymbol != defaultBulletSymbol {
		t.Fatalf("parseConfig(partial).DefaultBulletSymbol = %q, want defaultBulletSymbol (%q) for the missing field", got.DefaultBulletSymbol, defaultBulletSymbol)
	}
	if got.SpellCheckEnabled != true {
		t.Fatalf("parseConfig(partial).SpellCheckEnabled = %v, want true (defaultConfig's own value) for the missing field", got.SpellCheckEnabled)
	}
	if got.SpellCheckLanguage != "en" {
		t.Fatalf("parseConfig(partial).SpellCheckLanguage = %q, want \"en\" (defaultConfig's own value) for the missing field", got.SpellCheckLanguage)
	}
	if got.TranslateTargetLang != "EN-US" {
		t.Fatalf("parseConfig(partial).TranslateTargetLang = %q, want \"EN-US\" (defaultConfig's own value) for the missing field", got.TranslateTargetLang)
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
	if got.StorageBackend != storageBackendLocalStorage {
		t.Fatalf("defaultConfig().StorageBackend = %q, want storageBackendLocalStorage (%q)", got.StorageBackend, storageBackendLocalStorage)
	}
	if got.DefaultBulletSymbol != defaultBulletSymbol {
		t.Fatalf("defaultConfig().DefaultBulletSymbol = %q, want defaultBulletSymbol (%q)", got.DefaultBulletSymbol, defaultBulletSymbol)
	}
	if got.SpellCheckEnabled != true {
		t.Fatalf("defaultConfig().SpellCheckEnabled = %v, want true", got.SpellCheckEnabled)
	}
	if len(got.SpellCheckCustomWords) != 0 {
		t.Fatalf("defaultConfig().SpellCheckCustomWords = %v, want empty", got.SpellCheckCustomWords)
	}
	if got.SpellCheckLanguage != "en" {
		t.Fatalf("defaultConfig().SpellCheckLanguage = %q, want \"en\"", got.SpellCheckLanguage)
	}
	if got.TranslateBackendURL != "" {
		t.Fatalf("defaultConfig().TranslateBackendURL = %q, want empty (no backend configured out of the box)", got.TranslateBackendURL)
	}
	if got.TranslateTargetLang != "EN-US" {
		t.Fatalf("defaultConfig().TranslateTargetLang = %q, want \"EN-US\"", got.TranslateTargetLang)
	}
}

func TestEffectiveBulletSymbol(t *testing.T) {
	if got := effectiveBulletSymbol(appConfig{DefaultBulletSymbol: "-"}); got != "-" {
		t.Fatalf("effectiveBulletSymbol(custom) = %q, want %q", got, "-")
	}
	if got := effectiveBulletSymbol(appConfig{}); got != defaultBulletSymbol {
		t.Fatalf("effectiveBulletSymbol(empty) = %q, want defaultBulletSymbol (%q)", got, defaultBulletSymbol)
	}
}

func TestIsValidStorageBackend(t *testing.T) {
	for _, name := range []string{storageBackendLocalStorage, storageBackendIndexedDB, storageBackendRemote} {
		if !isValidStorageBackend(name) {
			t.Fatalf("isValidStorageBackend(%q) = false, want true", name)
		}
	}
	if isValidStorageBackend("some-removed-backend") {
		t.Fatalf("isValidStorageBackend(unknown) = true, want false")
	}
	if isValidStorageBackend("") {
		t.Fatalf("isValidStorageBackend(\"\") = true, want false")
	}
}

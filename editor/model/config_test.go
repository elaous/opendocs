package model

import (
	"reflect"
	"testing"

	"github.com/elaous/opendocs/editor/storage"
)

func TestParseConfigEmptyReturnsDefaults(t *testing.T) {
	got := ParseConfig("")
	want := DefaultConfig()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseConfig(\"\") = %+v, want defaultConfig() %+v", got, want)
	}
}

func TestParseConfigInvalidJSONReturnsDefaults(t *testing.T) {
	got := ParseConfig("{not json")
	want := DefaultConfig()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseConfig(invalid) = %+v, want defaultConfig() %+v", got, want)
	}
}

func TestParseConfigDecodesEveryField(t *testing.T) {
	got := ParseConfig(`{"theme":"dark","autosaveDelayMs":5000,"defaultPageSize":"a4","storageBackend":"indexeddb","storageRemoteURL":"https://example.com","defaultBulletSymbol":"-","spellCheckEnabled":false,"spellCheckCustomWords":["gojiberry"],"spellCheckLanguage":"fr","grammarCheckEnabled":false,"translateBackendURL":"https://translate.example.com","translateTargetLang":"JA","grammarBackendURL":"http://localhost:11434","grammarBackendModel":"mistral","voiceBackendURL":"http://localhost:8084","telemetryEnabled":true,"telemetryBackendURL":"https://telemetry.example.com","brailleBackendURL":"https://braille.example.com","uiLanguage":"es"}`)
	want := AppConfig{Theme: "dark", AutosaveDelayMs: 5000, DefaultPageSize: "a4", StorageBackend: "indexeddb", StorageRemoteURL: "https://example.com", DefaultBulletSymbol: "-", SpellCheckEnabled: false, SpellCheckCustomWords: []string{"gojiberry"}, SpellCheckLanguage: "fr", GrammarCheckEnabled: false, TranslateBackendURL: "https://translate.example.com", TranslateTargetLang: "JA", GrammarBackendURL: "http://localhost:11434", GrammarBackendModel: "mistral", VoiceBackendURL: "http://localhost:8084", TelemetryEnabled: true, TelemetryBackendURL: "https://telemetry.example.com", BrailleBackendURL: "https://braille.example.com", UILanguage: "es"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseConfig(full) = %+v, want %+v", got, want)
	}
}

func TestParseConfigInvalidSpellCheckLanguageFallsBackToEnglish(t *testing.T) {
	got := ParseConfig(`{"spellCheckLanguage":"some-removed-language"}`)
	if got.SpellCheckLanguage != "en" {
		t.Fatalf("parseConfig(invalid language).SpellCheckLanguage = %q, want \"en\"", got.SpellCheckLanguage)
	}
}

func TestParseConfigInvalidUILanguageFallsBackToEnglish(t *testing.T) {
	got := ParseConfig(`{"uiLanguage":"some-removed-ui-language"}`)
	if got.UILanguage != "" {
		t.Fatalf("parseConfig(invalid UI language).UILanguage = %q, want \"\" (English)", got.UILanguage)
	}
}

func TestParseConfigInvalidStorageBackendFallsBackToDefault(t *testing.T) {
	// A saved value from a since-removed backend, or plain corruption --
	// storage.IsValidBackend's own doc comment describes why this
	// degrades to storage.DefaultBackend rather than erroring.
	got := ParseConfig(`{"storageBackend":"some-removed-backend"}`)
	if got.StorageBackend != storage.DefaultBackend {
		t.Fatalf("parseConfig(invalid storage backend).StorageBackend = %q, want storage.DefaultBackend (%q)", got.StorageBackend, storage.DefaultBackend)
	}
}

func TestParseConfigMissingFieldFallsBackToDefault(t *testing.T) {
	// An older save from before DefaultPageSize existed -- the field
	// missing from the JSON entirely, not present-but-empty.
	got := ParseConfig(`{"theme":"dark","autosaveDelayMs":3000}`)
	if got.Theme != "dark" || got.AutosaveDelayMs != 3000 {
		t.Fatalf("parseConfig(partial) = %+v, want the two present fields decoded as-is", got)
	}
	if got.DefaultPageSize != DefaultConfig().DefaultPageSize {
		t.Fatalf("parseConfig(partial).DefaultPageSize = %q, want defaultConfig()'s own %q for the missing field", got.DefaultPageSize, DefaultConfig().DefaultPageSize)
	}
	if got.DefaultBulletSymbol != defaultBulletSymbol {
		t.Fatalf("parseConfig(partial).DefaultBulletSymbol = %q, want defaultBulletSymbol (%q) for the missing field", got.DefaultBulletSymbol, defaultBulletSymbol)
	}
	if got.SpellCheckEnabled != true {
		t.Fatalf("parseConfig(partial).SpellCheckEnabled = %v, want true (defaultConfig's own value) for the missing field", got.SpellCheckEnabled)
	}
	if got.GrammarCheckEnabled != true {
		t.Fatalf("parseConfig(partial).GrammarCheckEnabled = %v, want true (defaultConfig's own value) for the missing field", got.GrammarCheckEnabled)
	}
	if got.SpellCheckLanguage != "en" {
		t.Fatalf("parseConfig(partial).SpellCheckLanguage = %q, want \"en\" (defaultConfig's own value) for the missing field", got.SpellCheckLanguage)
	}
	if got.TranslateTargetLang != "EN-US" {
		t.Fatalf("parseConfig(partial).TranslateTargetLang = %q, want \"EN-US\" (defaultConfig's own value) for the missing field", got.TranslateTargetLang)
	}
	if got.TelemetryEnabled != false {
		t.Fatalf("parseConfig(partial).TelemetryEnabled = %v, want false (defaultConfig's own value) for the missing field", got.TelemetryEnabled)
	}
	if got.UILanguage != "" {
		t.Fatalf("parseConfig(partial).UILanguage = %q, want \"\" (defaultConfig's own value) for the missing field", got.UILanguage)
	}
}

func TestDefaultConfigValues(t *testing.T) {
	got := DefaultConfig()
	if got.Theme != "light" {
		t.Fatalf("defaultConfig().Theme = %q, want \"light\"", got.Theme)
	}
	if got.AutosaveDelayMs != defaultAutosaveDelayMs {
		t.Fatalf("defaultConfig().AutosaveDelayMs = %v, want defaultAutosaveDelayMs (%v)", got.AutosaveDelayMs, defaultAutosaveDelayMs)
	}
	if got.DefaultPageSize != "letter" {
		t.Fatalf("defaultConfig().DefaultPageSize = %q, want \"letter\"", got.DefaultPageSize)
	}
	if got.StorageBackend != storage.LocalStorage {
		t.Fatalf("defaultConfig().StorageBackend = %q, want storage.LocalStorage (%q)", got.StorageBackend, storage.LocalStorage)
	}
	if got.DefaultBulletSymbol != defaultBulletSymbol {
		t.Fatalf("defaultConfig().DefaultBulletSymbol = %q, want defaultBulletSymbol (%q)", got.DefaultBulletSymbol, defaultBulletSymbol)
	}
	if got.SpellCheckEnabled != true {
		t.Fatalf("defaultConfig().SpellCheckEnabled = %v, want true", got.SpellCheckEnabled)
	}
	if got.GrammarCheckEnabled != true {
		t.Fatalf("defaultConfig().GrammarCheckEnabled = %v, want true", got.GrammarCheckEnabled)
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
	if got.GrammarBackendURL != "" {
		t.Fatalf("defaultConfig().GrammarBackendURL = %q, want empty (no LLM grammar backend configured out of the box)", got.GrammarBackendURL)
	}
	if got.GrammarBackendModel != "" {
		t.Fatalf("defaultConfig().GrammarBackendModel = %q, want empty (EffectiveGrammarBackendModel supplies the real fallback)", got.GrammarBackendModel)
	}
	if got.VoiceBackendURL != "" {
		t.Fatalf("defaultConfig().VoiceBackendURL = %q, want empty (no voice backend configured out of the box)", got.VoiceBackendURL)
	}
	if got.TelemetryEnabled != false {
		t.Fatalf("defaultConfig().TelemetryEnabled = %v, want false (opt-in, not opt-out)", got.TelemetryEnabled)
	}
	if got.TelemetryBackendURL != "" {
		t.Fatalf("defaultConfig().TelemetryBackendURL = %q, want empty (no collector configured out of the box)", got.TelemetryBackendURL)
	}
	if got.BrailleBackendURL != "" {
		t.Fatalf("defaultConfig().BrailleBackendURL = %q, want empty (no braille backend configured out of the box)", got.BrailleBackendURL)
	}
	if got.UILanguage != "" {
		t.Fatalf("defaultConfig().UILanguage = %q, want empty (English, the app's own chrome as shipped)", got.UILanguage)
	}
}

func TestIsValidUILanguage(t *testing.T) {
	for _, l := range UILanguages {
		if !IsValidUILanguage(l.Code) {
			t.Fatalf("IsValidUILanguage(%q) = false, want true", l.Code)
		}
	}
	if IsValidUILanguage("some-removed-ui-language") {
		t.Fatalf("IsValidUILanguage(unknown) = true, want false")
	}
}

func TestEffectiveGrammarBackendModel(t *testing.T) {
	if got := EffectiveGrammarBackendModel(AppConfig{GrammarBackendModel: "mistral"}); got != "mistral" {
		t.Fatalf("EffectiveGrammarBackendModel(custom) = %q, want %q", got, "mistral")
	}
	if got := EffectiveGrammarBackendModel(AppConfig{}); got != defaultGrammarBackendModel {
		t.Fatalf("EffectiveGrammarBackendModel(empty) = %q, want defaultGrammarBackendModel (%q)", got, defaultGrammarBackendModel)
	}
}

func TestEffectiveBulletSymbol(t *testing.T) {
	if got := EffectiveBulletSymbol(AppConfig{DefaultBulletSymbol: "-"}); got != "-" {
		t.Fatalf("effectiveBulletSymbol(custom) = %q, want %q", got, "-")
	}
	if got := EffectiveBulletSymbol(AppConfig{}); got != defaultBulletSymbol {
		t.Fatalf("effectiveBulletSymbol(empty) = %q, want defaultBulletSymbol (%q)", got, defaultBulletSymbol)
	}
}

func TestIsValidStorageBackend(t *testing.T) {
	for _, name := range []string{storage.LocalStorage, storage.IndexedDB, storage.Remote} {
		if !storage.IsValidBackend(name) {
			t.Fatalf("storage.IsValidBackend(%q) = false, want true", name)
		}
	}
	if storage.IsValidBackend("some-removed-backend") {
		t.Fatalf("storage.IsValidBackend(unknown) = true, want false")
	}
	if storage.IsValidBackend("") {
		t.Fatalf("storage.IsValidBackend(\"\") = true, want false")
	}
}

package model

import "testing"

func TestTrEnglishNeverLooksUpAnything(t *testing.T) {
	for _, locale := range []string{"", "en"} {
		if s, ok := Tr(locale, "Bold (Ctrl/Cmd+B)"); ok || s != "" {
			t.Fatalf("Tr(%q, ...) = (%q, %v), want (\"\", false) -- English is never looked up", locale, s, ok)
		}
	}
}

func TestTrUnsupportedLocaleFalse(t *testing.T) {
	if s, ok := Tr("xx-not-a-real-locale", "Bold (Ctrl/Cmd+B)"); ok || s != "" {
		t.Fatalf(`Tr("xx-not-a-real-locale", ...) = (%q, %v), want ("", false)`, s, ok)
	}
}

func TestTrUnknownStringFalse(t *testing.T) {
	if s, ok := Tr("es", "this string was never translated"); ok || s != "" {
		t.Fatalf(`Tr("es", unknown string) = (%q, %v), want ("", false)`, s, ok)
	}
}

func TestTrKnownSpanishString(t *testing.T) {
	s, ok := Tr("es", "Bold (Ctrl/Cmd+B)")
	if !ok {
		t.Fatalf(`Tr("es", "Bold (Ctrl/Cmd+B)") ok = false, want true`)
	}
	if s == "" || s == "Bold (Ctrl/Cmd+B)" {
		t.Fatalf(`Tr("es", "Bold (Ctrl/Cmd+B)") = %q, want a real, different Spanish string`, s)
	}
}

// TestUITranslationsSpanishEntriesAreNonEmpty guards against a copy-
// paste mistake in the (large, hand-written) catalog leaving some
// entry's own Spanish value blank -- every key should map to real,
// non-empty text.
func TestUITranslationsSpanishEntriesAreNonEmpty(t *testing.T) {
	for k, v := range UITranslations["es"] {
		if v == "" {
			t.Errorf("UITranslations[\"es\"][%q] is empty", k)
		}
	}
}

func TestUILanguagesIncludesEnglishAndSpanish(t *testing.T) {
	var haveEnglish, haveSpanish bool
	for _, l := range UILanguages {
		if l.Code == "" && l.Name == "English" {
			haveEnglish = true
		}
		if l.Code == "es" {
			haveSpanish = true
		}
	}
	if !haveEnglish {
		t.Fatalf("UILanguages missing an English (\"\") entry: %v", UILanguages)
	}
	if !haveSpanish {
		t.Fatalf("UILanguages missing a Spanish (\"es\") entry: %v", UILanguages)
	}
}

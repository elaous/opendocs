package model

import "testing"

func TestDetectLanguageEnglish(t *testing.T) {
	text := "The quick brown fox jumps over the lazy dog, and it is a story that has been told for many years with this exact wording."
	code, ok := DetectLanguage(text)
	if !ok || code != "en" {
		t.Fatalf("DetectLanguage(english) = (%q, %v), want (en, true)", code, ok)
	}
}

func TestDetectLanguageSpanish(t *testing.T) {
	text := "El perro corre por el parque y la gente que lo ve se sorprende con su velocidad, una historia que se cuenta para todos."
	code, ok := DetectLanguage(text)
	if !ok || code != "es" {
		t.Fatalf("DetectLanguage(spanish) = (%q, %v), want (es, true)", code, ok)
	}
}

func TestDetectLanguageFrench(t *testing.T) {
	text := "Le chat et le chien sont dans la maison, et les enfants qui jouent dans le jardin ne sont pas encore rentrés pour le dîner."
	code, ok := DetectLanguage(text)
	if !ok || code != "fr" {
		t.Fatalf("DetectLanguage(french) = (%q, %v), want (fr, true)", code, ok)
	}
}

func TestDetectLanguageGerman(t *testing.T) {
	text := "Der Hund und die Katze sind im Garten, und das Kind, das mit ihnen spielt, ist nicht mehr im Haus für das Abendessen."
	code, ok := DetectLanguage(text)
	if !ok || code != "de" {
		t.Fatalf("DetectLanguage(german) = (%q, %v), want (de, true)", code, ok)
	}
}

func TestDetectLanguageTooShortIsNotOK(t *testing.T) {
	code, ok := DetectLanguage("The dog runs.")
	if ok {
		t.Fatalf("DetectLanguage(too short) = (%q, %v), want ok=false", code, ok)
	}
}

func TestDetectLanguageAmbiguousTextIsNotOK(t *testing.T) {
	// Mostly proper nouns/numbers, no real stopword density in any
	// supported language.
	text := "Zorlax 9000 Vex Kryll Thane Borgus Fennik 42 Ultravox Prime Delta 7 Omega."
	code, ok := DetectLanguage(text)
	if ok {
		t.Fatalf("DetectLanguage(ambiguous) = (%q, %v), want ok=false", code, ok)
	}
}

func TestDetectLanguageEmptyText(t *testing.T) {
	code, ok := DetectLanguage("")
	if ok {
		t.Fatalf("DetectLanguage(\"\") = (%q, %v), want ok=false", code, ok)
	}
}

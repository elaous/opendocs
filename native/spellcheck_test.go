package native

import (
	"testing"

	"github.com/elaous/OnDesign/editor/model"
)

// TestSpellDictForRespectsEnabledFlag proves SpellDictFor's own "off"
// gate: SpellCheckEnabled false returns a nil dict regardless of
// language, mirroring editor/spellcheck.go's own activeSpellDict/
// spellRanges "return nil without recomputing anything once spellcheck
// is turned off" contract.
func TestSpellDictForRespectsEnabledFlag(t *testing.T) {
	cfg := model.DefaultConfig()
	cfg.SpellCheckEnabled = false
	dict, custom := SpellDictFor(&cfg)
	if dict != nil || custom != nil {
		t.Fatalf("SpellDictFor with SpellCheckEnabled=false: dict=%v custom=%v, want both nil", dict, custom)
	}
}

// TestSpellDictForEnglishReturnsARealDictionary proves the default
// config ("en", enabled -- model.DefaultConfig's own values) resolves
// to a real, non-empty English dictionary with no network/download
// step at all, since it's embedded directly in editor/model (task
// #135) -- the reason native can offer spellcheck squiggles at all
// with zero language-pack infrastructure of its own.
func TestSpellDictForEnglishReturnsARealDictionary(t *testing.T) {
	cfg := model.DefaultConfig()
	dict, _ := SpellDictFor(&cfg)
	if dict == nil {
		t.Fatal("SpellDictFor with the default config: dict = nil, want the real embedded English dictionary")
	}
	if _, ok := dict["hello"]; !ok {
		t.Error(`dict["hello"] missing -- not the real Hunspell-expanded dictionary`)
	}
	if _, ok := dict["zzxyqnonword"]; ok {
		t.Error(`dict["zzxyqnonword"] present -- dictionary contains a word that was never actually in it`)
	}
}

// TestSpellDictForLowercasesCustomWords proves the custom-word set is
// built lowercased the same way editor/spellcheck.go's own
// customSpellWords already does, so a custom word added in one case
// still matches a differently-cased occurrence later.
func TestSpellDictForLowercasesCustomWords(t *testing.T) {
	cfg := model.DefaultConfig()
	cfg.SpellCheckCustomWords = []string{"Gojiberry", "ONDESIGN"}
	_, custom := SpellDictFor(&cfg)
	if _, ok := custom["gojiberry"]; !ok {
		t.Errorf(`custom["gojiberry"] missing, got %v`, custom)
	}
	if _, ok := custom["ondesign"]; !ok {
		t.Errorf(`custom["ondesign"] missing, got %v`, custom)
	}
}

// TestSpellDictForUnavailableLanguageReturnsNil proves a language with
// no loaded dictionary (native has no langpack.go download path of its
// own -- see SpellDictFor's own doc comment) returns nil rather than
// silently falling back to English, mirroring activeSpellDict's own
// "false with a language that's ... still downloading" contract.
func TestSpellDictForUnavailableLanguageReturnsNil(t *testing.T) {
	cfg := model.DefaultConfig()
	cfg.SpellCheckLanguage = "xx-not-a-real-language"
	dict, _ := SpellDictFor(&cfg)
	if dict != nil {
		t.Fatalf("SpellDictFor with an unloaded language: dict = %v, want nil", dict)
	}
}

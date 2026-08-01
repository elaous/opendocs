// spellcheck.go is native's own thin config-to-dictionary glue for
// RenderDocument's own squiggle-underline pass (task #107, Phase 42):
// editor/spellcheck.go's own activeSpellDict/customSpellWords are
// wasm-gated (methods on *editor, reading ed.config/ed.doc), so this
// mirrors their logic against a portable *model.AppConfig directly --
// the same "logic already exists and is portable, only a new caller"
// posture every other native rendering-fidelity phase in this thread
// has taken.
package native

import (
	"strings"

	"github.com/elaous/OnDesign/editor/model"
)

// SpellDictFor returns the dictionary/custom-word-set RenderDocument's
// own squiggle pass should check against for cfg's current settings --
// mirrors editor/spellcheck.go's own activeSpellDict/customSpellWords
// exactly, including its "off" cases: dict is nil (turning squiggles
// off entirely, see canvasSpellCheck's own doc comment) when
// SpellCheckEnabled is false, or when SpellCheckLanguage names a
// language whose dictionary isn't loaded -- native never downloads
// language packs the way the web build's own langpack.go does (task
// #105 has no native counterpart yet), so in practice this only ever
// really resolves for the default "en" (or "") -- English's own
// Hunspell dictionary is embedded directly in editor/model (task #135,
// model.DictFor's own doc comment: "embedded in the wasm binary
// itself", equally true of a plain native binary), needing no network
// fetch at all.
func SpellDictFor(cfg *model.AppConfig) (dict, custom map[string]struct{}) {
	if !cfg.SpellCheckEnabled {
		return nil, nil
	}
	dict, ok := model.DictFor(cfg.SpellCheckLanguage)
	if !ok {
		return nil, nil
	}
	custom = make(map[string]struct{}, len(cfg.SpellCheckCustomWords))
	for _, w := range cfg.SpellCheckCustomWords {
		custom[strings.ToLower(w)] = struct{}{}
	}
	return dict, custom
}

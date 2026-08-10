// config.go holds the settings panel's pure data model --
// appConfig itself, its defaults, and JSON parsing -- with no js/wasm
// build tag, the same "pure logic gets a plain native unit test" split
// layout.go's own doc comment establishes for layout.go/main.gox.
// config.go (wasm-only) is the thin LocalStorage/DOM wiring on top.
package model

import (
	"encoding/json"

	"github.com/elaous/opendocs/editor/storage"
)

// AppConfig is the settings panel's own persisted state: Theme
// ("light"/"dark", config.go's applyConfig toggles a <body> class off
// it), AutosaveDelayMs (main.gox's save() debounce, milliseconds), and
// DefaultPageSize ("letter"/"a4", applied only at new-document
// creation -- see loadDocument's own doc comment). Its Go zero value
// is never actually used on its own -- defaultConfig fills in real
// defaults, and parseConfig falls back to them wholesale whenever
// nothing's saved yet or a saved value fails to parse.
type AppConfig struct {
	Theme           string `json:"theme"`
	AutosaveDelayMs int    `json:"autosaveDelayMs"`
	DefaultPageSize string `json:"defaultPageSize"`

	// StorageBackend is the "default adapter" the document manager
	// config point in the roadmap refers to -- see editor/storage's
	// own doc comment for why this lives here (in the settings panel's
	// config) rather than in a document-manager config that doesn't
	// exist yet. One of storage.LocalStorage/IndexedDB/Remote.
	StorageBackend string `json:"storageBackend"`
	// StorageRemoteURL is the gojiberry/docstore server's base URL,
	// only meaningful when StorageBackend == storage.Remote.
	StorageRemoteURL string `json:"storageRemoteURL"`

	// DefaultBulletSymbol is what a BlockBulletItem renders in front of
	// its own text (drawBlockDecorations, main.gox) when it has no
	// per-block override of its own -- a user preference, the same
	// "outlives any one document" footing Theme/AutosaveDelayMs stand
	// on, not a per-document property. Falls back to defaultBulletSymbol
	// ("•", a plain bullet) whenever empty, the same way
	// StorageBackend falls back to storage.LocalStorage.
	DefaultBulletSymbol string `json:"defaultBulletSymbol"`

	// SpellCheckEnabled gates spellcheck.go's own squiggle-underline
	// redraw pass and its context-menu suggestion items -- task #79.
	// Defaults to true (defaultConfig), the same "on unless the user
	// turns it off" footing autosave/theme already stand on.
	SpellCheckEnabled bool `json:"spellCheckEnabled"`
	// SpellCheckCustomWords is the user's own "Add to Dictionary"
	// additions (spellcheck.go's context-menu action appends to this
	// and persists via saveConfig) -- merged into spell.go's
	// isKnownWord/spellCheckRanges as the custom set alongside the
	// embedded dictionary. Empty by default; order doesn't matter, it's
	// only ever consulted as a set.
	SpellCheckCustomWords []string `json:"spellCheckCustomWords"`
	// SpellCheckLanguage selects which of spell.go's
	// availableLanguages the spell checker/Tab-autocomplete draw their
	// dictionary from -- one of their own Code values ("en", "es", ...).
	// "en" is always available (embedded in the wasm binary); any other
	// language is fetched over HTTP and cached in IndexedDB the first
	// time it's selected (langpack.go's ensureLanguageLoaded).
	SpellCheckLanguage string `json:"spellCheckLanguage"`

	// GrammarCheckEnabled gates grammarcheck.go's own squiggle-underline
	// redraw pass and its context-menu "Fix" items -- task #115.
	// Defaults to true, the same "on unless the user turns it off"
	// footing SpellCheckEnabled already stands on. Unlike spell
	// checking, grammar checking needs no dictionary/language
	// selection: model.GrammarCheckRanges' own three pattern-based
	// rules (repeated word, extra spaces, missing capitalization) are
	// language-agnostic-in-practice (v1 scope -- see grammar.go's own
	// doc comment) and always available offline.
	GrammarCheckEnabled bool `json:"grammarCheckEnabled"`

	// TranslateBackendURL is a gojiberry/translateserver base URL --
	// empty (the default) means no real translate backend is
	// configured, so the canvas context menu's own Translate action
	// (clipboard.go's translateSelection) falls back to task #133's
	// own stopgap (opening Google Translate for the selection in a new
	// tab) instead of actually calling out to one. Unlike spell-check
	// dictionaries, a translate backend can't be auto-provisioned the
	// same way (it needs a real API key held server-side, task #106's
	// own doc comment in docs/ROADMAP.md), so this has to be something
	// the user points at themselves.
	TranslateBackendURL string `json:"translateBackendURL"`
	// TranslateTargetLang is the language code (a DeepL target-language
	// code, e.g. "EN-US"/"FR"/"JA") the real translate backend
	// translates into -- meaningless while TranslateBackendURL is
	// empty.
	TranslateTargetLang string `json:"translateTargetLang"`

	// StripImageMetadata gates images.go's own readImageSrc -- task
	// #130's "clean geo data" opt-in: when true, an inserted image's
	// own EXIF/XMP/Photoshop-IPTC metadata (GPS location data
	// especially) is stripped before it's stored, via
	// model.StripImageMetadata. Defaults to false: "opt-in" per
	// docs/ROADMAP.md's own framing, since stripping isn't free (a
	// slower ReadAsArrayBuffer + re-encode path instead of the direct
	// ReadAsDataURL one) and most users inserting, say, a screenshot or
	// a stock photo have no metadata worth stripping in the first
	// place.
	StripImageMetadata bool `json:"stripImageMetadata"`

	// GrammarBackendURL is a local Ollama server's own base URL (e.g.
	// "http://localhost:11434", scripts/start-ollama.sh's own default
	// port) -- empty (the default) means no LLM grammar backend is
	// configured, so grammarcheck.go's own grammarIssues keeps serving
	// just model.GrammarCheckRanges' three offline pattern rules.
	// Unlike TranslateBackendURL, this never needs to hold a real API
	// key (Ollama runs locally with none), so there's no reason this
	// couldn't default to a same-origin guess the way SpellCheckLanguage
	// defaults to "en" -- left opt-in anyway, since a configured-but-
	// unreachable backend would otherwise silently eat the debounce
	// delay described on GrammarBackendModel's own doc comment on every
	// keystroke pause for a server that was never actually running.
	GrammarBackendURL string `json:"grammarBackendURL"`
	// GrammarBackendModel is which model grammarllm.Fetch asks the
	// configured GrammarBackendURL to run -- falls back to
	// defaultGrammarBackendModel (below) when empty, the same
	// DefaultBulletSymbol/EffectiveBulletSymbol empty-string-fallback
	// shape, so a saved config from before this field existed (or one
	// that just never touched it) still names a real model rather than
	// asking Ollama to run "".
	GrammarBackendModel string `json:"grammarBackendModel"`

	// VoiceBackendURL is a gojiberry/voiceserver base URL (e.g.
	// "http://localhost:8084") -- empty (the default) means both Read
	// Aloud (task #116) and Dictation (task #117) stay off. Same
	// footing as GrammarBackendURL, not TranslateBackendURL: Piper/
	// whisper.cpp both run fully locally behind voiceserver, no API key
	// involved, so there's nothing here that needs protecting -- just
	// an address to reach, opt-in for the same "don't eat a request
	// against a backend that was never actually running" reasoning
	// GrammarBackendURL's own doc comment gives.
	VoiceBackendURL string `json:"voiceBackendURL"`

	// TelemetryEnabled (task #178) is the person using the editor's own
	// explicit consent -- deliberately a separate field from
	// TelemetryBackendURL below, not "URL set == on" the way every
	// other *BackendURL field here works. For a self-hosted, multi-user
	// deployment, an operator configuring TelemetryBackendURL is not
	// the same thing as the person sitting at the keyboard consenting
	// to it, so both have to be true before editor/telemetry ever sends
	// anything -- see telemetry_wiring.go's recordTelemetryCommand.
	// Defaults to false: opt-in, not opt-out, the same footing
	// StripImageMetadata's own doc comment describes for a new
	// capability that isn't just fixing an accidental default-on leak.
	TelemetryEnabled bool `json:"telemetryEnabled"`
	// TelemetryBackendURL is a collector's own base URL -- empty (the
	// default) means no collector is configured, so telemetry can never
	// send even if TelemetryEnabled were somehow true. Same shape as
	// TranslateBackendURL/GrammarBackendURL/VoiceBackendURL: no
	// hardcoded vendor endpoint, a deployment that never configures
	// this never sends anything, and one that does is pointed at
	// whatever collector that deployer runs or trusts.
	TelemetryBackendURL string `json:"telemetryBackendURL"`

	// BrailleBackendURL is a gojiberry/brailleserver base URL (task
	// #180) -- empty (the default) means File > Export > Braille
	// (.brf) has no offline fallback to degrade to (unlike Translate's
	// own Google Translate tab, or Voice's own graceful no-op): real
	// Grade 1/Grade 2 transcription needs liblouis, which only runs
	// server-side, so exportBRF shows an explanatory alert instead of
	// attempting anything. Same shape as every other *BackendURL field
	// here: no hardcoded vendor endpoint, opt-in via configuration.
	BrailleBackendURL string `json:"brailleBackendURL"`

	// UILanguage is which of UILanguages' own Code values the app's own
	// chrome (toolbar, File menu, Settings panel heading/Save button --
	// see i18n.go's own doc comment for this v1 slice's exact scope)
	// renders in -- "" (the default) is English, needing no lookup at
	// all since it's simply whatever text ui/*.gox already ships.
	// Deliberately separate from SpellCheckLanguage above: which
	// language a *document's own content* is checked against and which
	// language the *app's own UI* renders in are independent choices --
	// someone spell-checking a Spanish-language document from an
	// English-language toolbar (or the reverse) is a completely
	// ordinary, expected combination, not a mismatch to reconcile.
	UILanguage string `json:"uiLanguage"`
}

// defaultGrammarBackendModel is GrammarBackendModel's own fallback --
// the same default model scripts/start-ollama.sh's own DEFAULT_MODEL
// pulls, so the two pieces of infrastructure agree out of the box
// without the user having to type a model name twice.
const defaultGrammarBackendModel = "llama3.2"

// EffectiveGrammarBackendModel is cfg.GrammarBackendModel with the
// empty-string fallback applied -- the one place grammarcheck.go
// needs to call, the same role EffectiveBulletSymbol plays for
// DefaultBulletSymbol.
func EffectiveGrammarBackendModel(cfg AppConfig) string {
	if cfg.GrammarBackendModel == "" {
		return defaultGrammarBackendModel
	}
	return cfg.GrammarBackendModel
}

// defaultBulletSymbol is defaultConfig's own starting value for
// DefaultBulletSymbol, and parseConfig/effectiveBulletSymbol's shared
// fallback for an empty one -- a plain bullet, matching what every
// BlockBulletItem rendered before this setting existed.
const defaultBulletSymbol = "•"

// EffectiveBulletSymbol is cfg.DefaultBulletSymbol with the
// empty-string fallback applied -- the one place drawBlockDecorations
// needs to call, rather than repeating the fallback check itself.
func EffectiveBulletSymbol(cfg AppConfig) string {
	if cfg.DefaultBulletSymbol == "" {
		return defaultBulletSymbol
	}
	return cfg.DefaultBulletSymbol
}

// defaultAutosaveDelayMs is how long save() waits, after the most
// recent call, before actually persisting to LocalStorage -- long
// enough that a fast typist's whole burst coalesces into one write
// instead of one per keystroke, short enough that "autosave" still
// feels instant. defaultConfig's own starting value; the settings
// panel's autosave-interval field overwrites appConfig.AutosaveDelayMs
// directly from then on.
const defaultAutosaveDelayMs = 1500

func DefaultConfig() AppConfig {
	return AppConfig{
		Theme:               "light",
		AutosaveDelayMs:     defaultAutosaveDelayMs,
		DefaultPageSize:     "letter",
		StorageBackend:      storage.DefaultBackend,
		DefaultBulletSymbol: defaultBulletSymbol,
		SpellCheckEnabled:   true,
		SpellCheckLanguage:  "en",
		GrammarCheckEnabled: true,
		TranslateTargetLang: "EN-US",
	}
}

// ParseConfig decodes raw (whatever config.go's saveConfig last wrote
// to LocalStorage) on top of defaultConfig's own values, so a saved
// object missing a field (an older save, from before that field
// existed) still gets a sane value for it rather than Go's own zero.
// Empty or invalid JSON (nothing saved yet, or a corrupt/truncated
// write) degrades to defaultConfig wholesale rather than erroring --
// the same "don't crash startup over a bad save" posture
// unmarshalDocument's own error handling uses.
func ParseConfig(raw string) AppConfig {
	cfg := DefaultConfig()
	if raw == "" {
		return cfg
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return DefaultConfig()
	}
	if !storage.IsValidBackend(cfg.StorageBackend) {
		cfg.StorageBackend = storage.DefaultBackend
	}
	if _, ok := LanguagePackByCode(cfg.SpellCheckLanguage); !ok {
		cfg.SpellCheckLanguage = "en"
	}
	if !IsValidUILanguage(cfg.UILanguage) {
		cfg.UILanguage = ""
	}
	return cfg
}

// IsValidUILanguage reports whether code is one of UILanguages' own
// Code values.
func IsValidUILanguage(code string) bool {
	for _, l := range UILanguages {
		if l.Code == code {
			return true
		}
	}
	return false
}

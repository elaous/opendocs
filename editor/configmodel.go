// configmodel.go holds the settings panel's pure data model --
// appConfig itself, its defaults, and JSON parsing -- with no js/wasm
// build tag, the same "pure logic gets a plain native unit test" split
// layoutmodel.go's own doc comment establishes for layout.go/main.gox.
// config.go (wasm-only) is the thin LocalStorage/DOM wiring on top.
package main

import "encoding/json"

// appConfig is the settings panel's own persisted state: Theme
// ("light"/"dark", config.go's applyConfig toggles a <body> class off
// it), AutosaveDelayMs (main.gox's save() debounce, milliseconds), and
// DefaultPageSize ("letter"/"a4", applied only at new-document
// creation -- see loadDocument's own doc comment). Its Go zero value
// is never actually used on its own -- defaultConfig fills in real
// defaults, and parseConfig falls back to them wholesale whenever
// nothing's saved yet or a saved value fails to parse.
type appConfig struct {
	Theme           string `json:"theme"`
	AutosaveDelayMs int    `json:"autosaveDelayMs"`
	DefaultPageSize string `json:"defaultPageSize"`

	// StorageBackend is the "default adapter" the document manager
	// config point in the roadmap refers to -- see storagemodel.go's
	// own doc comment for why this lives here (in the settings panel's
	// config) rather than in a document-manager config that doesn't
	// exist yet. One of storageBackendLocalStorage/IndexedDB/Remote.
	StorageBackend string `json:"storageBackend"`
	// StorageRemoteURL is the gojiberry/docstore server's base URL,
	// only meaningful when StorageBackend == storageBackendRemote.
	StorageRemoteURL string `json:"storageRemoteURL"`

	// DefaultBulletSymbol is what a BlockBulletItem renders in front of
	// its own text (drawBlockDecorations, main.gox) when it has no
	// per-block override of its own -- a user preference, the same
	// "outlives any one document" footing Theme/AutosaveDelayMs stand
	// on, not a per-document property. Falls back to defaultBulletSymbol
	// ("•", a plain bullet) whenever empty, the same way
	// StorageBackend falls back to storageBackendLocalStorage.
	DefaultBulletSymbol string `json:"defaultBulletSymbol"`
}

// defaultBulletSymbol is defaultConfig's own starting value for
// DefaultBulletSymbol, and parseConfig/effectiveBulletSymbol's shared
// fallback for an empty one -- a plain bullet, matching what every
// BlockBulletItem rendered before this setting existed.
const defaultBulletSymbol = "•"

// effectiveBulletSymbol is cfg.DefaultBulletSymbol with the
// empty-string fallback applied -- the one place drawBlockDecorations
// needs to call, rather than repeating the fallback check itself.
func effectiveBulletSymbol(cfg appConfig) string {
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

func defaultConfig() appConfig {
	return appConfig{
		Theme:               "light",
		AutosaveDelayMs:     defaultAutosaveDelayMs,
		DefaultPageSize:     "letter",
		StorageBackend:      defaultStorageBackend,
		DefaultBulletSymbol: defaultBulletSymbol,
	}
}

// parseConfig decodes raw (whatever config.go's saveConfig last wrote
// to LocalStorage) on top of defaultConfig's own values, so a saved
// object missing a field (an older save, from before that field
// existed) still gets a sane value for it rather than Go's own zero.
// Empty or invalid JSON (nothing saved yet, or a corrupt/truncated
// write) degrades to defaultConfig wholesale rather than erroring --
// the same "don't crash startup over a bad save" posture
// unmarshalDocument's own error handling uses.
func parseConfig(raw string) appConfig {
	cfg := defaultConfig()
	if raw == "" {
		return cfg
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return defaultConfig()
	}
	if !isValidStorageBackend(cfg.StorageBackend) {
		cfg.StorageBackend = defaultStorageBackend
	}
	return cfg
}

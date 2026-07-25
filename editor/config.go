//go:build js && wasm

// config.go is the browser-side settings panel: theme (light/dark),
// the autosave debounce interval (main.gox's save()), the default
// page size a brand new document starts with (main.gox's
// loadDocument), and the default bullet symbol a BlockBulletItem
// renders in front of its own text (drawBlockDecorations, main.gox).
// Persisted separately from the document itself
// (configStorageKey, not storageKey) since these are user/browser
// preferences that outlive any one document, the same reasoning
// draws the line between document.Styles and a document's own text.
// appConfig/defaultConfig/parseConfig themselves live in
// config.go, pure logic with no js/wasm dependency of its own.
// The spell checker's own enable toggle and language picker moved out
// of #settings-panel into their own #language-panel (openLanguagePanel/
// saveLanguagePanel below, ui/languagepanel.gox, opened from the File
// menu's "Language…" item) -- a real network download/IndexedDB cache
// (langpack.go) is enough of its own concern to deserve a dedicated
// panel rather than two more rows on this general form.
package editor

import (
	"encoding/json"
	"strconv"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/OnDesign/editor/storage"
	"github.com/elaous/gojiberry/domrt/browser"
)

const configStorageKey = "ondesign-editor-config"

// loadConfig restores settings saved by an earlier session via
// parseConfig -- see its own doc comment for the missing-field/
// corrupt-save fallback behavior.
func loadConfig() model.AppConfig {
	saved, _ := browser.LocalStorage.Get(configStorageKey)
	return model.ParseConfig(saved)
}

// saveConfig persists ed.config's current value -- called once the
// settings panel's own Save button writes a fresh value into it.
func (ed *editor) saveConfig() {
	if data, err := json.Marshal(ed.config); err == nil {
		browser.LocalStorage.Set(configStorageKey, string(data))
	}
}

// applyConfig pushes ed.config's current values onto the running
// editor: the autosave debounce delay, and the <body> theme class the
// index.html stylesheet's dark-mode rules key off of. DefaultPageSize
// isn't applied here -- it only ever matters at document creation
// (loadDocument, called once from newEditor), the same way creating a
// new named Style doesn't retroactively reformat text already on the
// page (see styleeditor.go's newStyleEditorStyle doc comment); there's
// no "resize the document I already have open" concept tied to this
// setting.
func (ed *editor) applyConfig() {
	ed.autosaveDelayMs = ed.config.AutosaveDelayMs
	if ed.config.Theme == "dark" {
		ed.document.Body().ClassListAdd("dark")
	} else {
		ed.document.Body().ClassListRemove("dark")
	}
	ed.applyUILanguage(ed.config.UILanguage)
}

// wireConfig hooks up the toolbar's Settings button and the panel's
// own Save/Close buttons. The Language panel (spell check enable +
// language picker, LanguagePanel) is opened from the File menu instead
// (filemenu.go) rather than this button, but shares this same file for
// its own open/save logic since both write into ed.config.
func (ed *editor) wireConfig() {
	ed.on("toolbar-settings", "click", ed.openSettingsPanel)
	ed.on("settings-close", "click", func() {
		ed.element("settings-panel").ClassListAdd("hidden")
	})
	ed.on("settings-save", "click", ed.saveSettingsPanel)

	ed.on("language-close", "click", func() {
		ed.element("language-panel").ClassListAdd("hidden")
	})
	ed.on("settings-spellcheck-save", "click", ed.saveLanguagePanel)
}

// openSettingsPanel loads the panel's fields fresh from ed.config
// every time it opens (rather than trusting whatever the form still
// holds from a previous open) so it can never show a stale value.
func (ed *editor) openSettingsPanel() {
	ed.element("settings-theme-dark").AsInput().SetChecked(ed.config.Theme == "dark")
	ed.element("settings-ui-language").SetValue(ed.config.UILanguage)
	ed.element("settings-autosave-seconds").SetValue(formatNumber(float64(ed.config.AutosaveDelayMs) / 1000))
	ed.element("settings-default-pagesize").SetValue(ed.config.DefaultPageSize)
	ed.element("settings-storage-backend").SetValue(ed.config.StorageBackend)
	ed.element("settings-storage-remote-url").SetValue(ed.config.StorageRemoteURL)
	ed.element("settings-default-bullet").SetValue(model.EffectiveBulletSymbol(ed.config))
	ed.element("settings-translate-backend-url").SetValue(ed.config.TranslateBackendURL)
	ed.element("settings-translate-target-lang").SetValue(ed.config.TranslateTargetLang)
	ed.element("settings-strip-image-metadata").AsInput().SetChecked(ed.config.StripImageMetadata)
	ed.element("settings-grammar-check-enabled").AsInput().SetChecked(ed.config.GrammarCheckEnabled)
	ed.element("settings-grammar-backend-url").SetValue(ed.config.GrammarBackendURL)
	ed.element("settings-grammar-backend-model").SetValue(model.EffectiveGrammarBackendModel(ed.config))
	ed.element("settings-voice-backend-url").SetValue(ed.config.VoiceBackendURL)
	ed.element("settings-telemetry-enabled").AsInput().SetChecked(ed.config.TelemetryEnabled)
	ed.element("settings-telemetry-backend-url").SetValue(ed.config.TelemetryBackendURL)
	ed.element("settings-braille-backend-url").SetValue(ed.config.BrailleBackendURL)
	ed.element("settings-panel").ClassListRemove("hidden")
	ed.refreshStorageQuota()
}

// refreshStorageQuota (task #177) fills #settings-storage-quota with
// the *currently saved* backend's own storage.QuotaReporter answer, if
// it has one -- storageAdapterFor(ed.config), not whatever the picker
// above happens to show unsaved, since that's the backend actually in
// effect right now. Runs the check itself in its own goroutine, the
// same tryBeginAsync-guarded shape openAccountPanel's own refresh
// already uses (identity.go): LocalStorage/IndexedDB's own check
// (the browser's Storage API) and especially Remote's (a real network
// round trip to the docstore server) can both genuinely block, so a
// synchronous call here would freeze the panel opening on it.
func (ed *editor) refreshStorageQuota() {
	el := ed.element("settings-storage-quota")
	el.SetTextContent("Storage: checking…")
	if !ed.tryBeginAsync("storage-quota") {
		return
	}
	go func() {
		defer ed.endAsync("storage-quota")
		reporter, ok := storageAdapterFor(ed.config).(storage.QuotaReporter)
		if !ok {
			el.SetTextContent("Storage: usage information isn't available for this backend")
			return
		}
		q, err := reporter.Quota()
		if err != nil {
			el.SetTextContent("Storage: usage information isn't available for this backend")
			return
		}
		el.SetTextContent("Storage: " + storage.FormatByteSize64(q.Used) + " used of " + storage.FormatByteSize64(q.Total))
	}()
}

// saveSettingsPanel reads the form back into ed.config, persists it,
// and applies the parts that take effect immediately. The autosave
// field keeps its prior value on an unparseable or non-positive entry
// (blank, "0", "-5") rather than silently zeroing the debounce out --
// the same "a bad number field doesn't clobber a good value" rule
// styleeditor.go's own readStyleEditorForm follows.
func (ed *editor) saveSettingsPanel() {
	ed.config.Theme = "light"
	if ed.element("settings-theme-dark").AsInput().Checked() {
		ed.config.Theme = "dark"
	}
	if lang := ed.element("settings-ui-language").GetValue(); model.IsValidUILanguage(lang) {
		ed.config.UILanguage = lang
	}
	secsStr := ed.element("settings-autosave-seconds").GetValue()
	if secs, err := strconv.ParseFloat(secsStr, 64); err == nil && secs > 0 {
		ed.config.AutosaveDelayMs = int(secs * 1000)
	}
	ed.config.DefaultPageSize = ed.element("settings-default-pagesize").GetValue()
	if backend := ed.element("settings-storage-backend").GetValue(); storage.IsValidBackend(backend) {
		ed.config.StorageBackend = backend
	}
	ed.config.StorageRemoteURL = ed.element("settings-storage-remote-url").GetValue()
	ed.config.DefaultBulletSymbol = ed.element("settings-default-bullet").GetValue()
	ed.config.TranslateBackendURL = ed.element("settings-translate-backend-url").GetValue()
	ed.config.TranslateTargetLang = ed.element("settings-translate-target-lang").GetValue()
	ed.config.StripImageMetadata = ed.element("settings-strip-image-metadata").AsInput().Checked()
	ed.config.GrammarCheckEnabled = ed.element("settings-grammar-check-enabled").AsInput().Checked()
	ed.config.GrammarBackendURL = ed.element("settings-grammar-backend-url").GetValue()
	ed.config.GrammarBackendModel = ed.element("settings-grammar-backend-model").GetValue()
	ed.config.VoiceBackendURL = ed.element("settings-voice-backend-url").GetValue()
	ed.config.TelemetryEnabled = ed.element("settings-telemetry-enabled").AsInput().Checked()
	ed.config.TelemetryBackendURL = ed.element("settings-telemetry-backend-url").GetValue()
	ed.config.BrailleBackendURL = ed.element("settings-braille-backend-url").GetValue()

	ed.saveConfig()
	ed.applyConfig()
	ed.applyTelemetryConfig()
	// Rebuild the storage adapter so a backend switch takes effect on
	// the very next autosave, not just after a reload -- storage.go's
	// storageAdapterFor's own doc comment.
	ed.storage = storageAdapterFor(ed.config)
	ed.element("settings-panel").ClassListAdd("hidden")
	// A bullet-symbol change should show up on any bullet item already
	// on screen immediately, not just after the next edit/reload.
	ed.redraw()
}

// openLanguagePanel loads #language-panel's fields fresh from
// ed.config every time it opens, the same "never show a stale value"
// rule openSettingsPanel follows -- called from filemenu.go's own
// File menu "Language…" item.
func (ed *editor) openLanguagePanel() {
	ed.element("settings-spellcheck-enabled").AsInput().SetChecked(ed.config.SpellCheckEnabled)
	ed.element("settings-spellcheck-language").SetValue(ed.config.SpellCheckLanguage)
	ed.refreshSpellLanguageStatus()
	ed.element("language-panel").ClassListRemove("hidden")
}

// saveLanguagePanel reads #language-panel's own two fields back into
// ed.config, persists them, and kicks off a download (langpack.go's
// ensureLanguageLoaded, a no-op for English or an already-loaded
// language) if the selected language actually changed.
func (ed *editor) saveLanguagePanel() {
	ed.config.SpellCheckEnabled = ed.element("settings-spellcheck-enabled").AsInput().Checked()
	if lang := ed.element("settings-spellcheck-language").GetValue(); lang != ed.config.SpellCheckLanguage {
		ed.config.SpellCheckLanguage = lang
		ed.spellLanguageError = ""
		ed.ensureLanguageLoaded(lang)
	}

	ed.saveConfig()
	ed.refreshSpellLanguageStatus()
	ed.element("language-panel").ClassListAdd("hidden")
	// Turning spell check off/on, or switching to a language whose
	// dictionary is already loaded, should show up immediately rather
	// than waiting for the next edit.
	ed.redraw()
}

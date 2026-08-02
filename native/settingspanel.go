// settingspanel.go mounts ui.SettingsPanel() (task #70) with real
// open/save behavior -- the panel this thread's own MOBILE.md
// deliberately deferred out of Phase 24 alongside `MarginsPanel`, now
// that Phase 24's own `goxgio.Renderer.SetValue` (and this phase's own
// `SetChecked`, its checkbox counterpart) exist to make it possible.
// Every real field is a direct port of `editor/config.go`'s own
// `openSettingsPanel`/`saveSettingsPanel`, calling the identical
// portable `editor/model.AppConfig` fields and validation helpers
// (`model.IsValidUILanguage`, `model.EffectiveBulletSymbol`,
// `model.EffectiveGrammarBackendModel`, `storage.IsValidBackend`) real
// wasm-only glue already used.
//
// This is the first native panel with real `<select>` controls in its
// own dynamic seeding: unlike a text input or checkbox, goxgio's own
// `layoutSelect` is a *controlled* component -- which `<option>` is
// selected is read fresh every frame from the tree's own `"selected"`
// attribute, never persisted internally (see that function's own doc
// comment) -- so a select needs no `SetValue`-style capability at all
// to re-seed on reopen; it just needs `SettingsPanelNode` to rebuild
// `ui.SettingsPanel()`'s own tree with the right option marked
// `"selected"` every frame, the identical tree-rewrite shape
// `findpanel.go`'s own `setNodeClassActive` already established for a
// different attribute.
//
// `settings-storage-quota` (task #177's own async per-backend usage
// check, `refreshStorageQuota`) is deliberately not attempted here:
// none of `editor/storage`'s own three backends are wired up on
// native, so there is nothing real to report a quota for -- an honest
// gap, not an oversight. `SettingsForm` itself still lives purely in
// memory (it's this panel's own transient "what the form currently
// shows" scratch state, not the source of truth), but `*model.AppConfig`
// itself now persists across restarts as of task #107 Phase 59
// (`configpersist.go`'s own `SaveConfig`/`LoadConfig`, mirroring
// `persist.go`'s real disk mechanism for `*model.Document` exactly) --
// `WireSettingsPanel`'s own `"settings-save"` handler calls
// `SaveConfig` right after writing the form back into `cfg`, and
// `cmd/native/main.go` calls `LoadConfig()` in place of a bare
// `model.DefaultConfig()` at startup.
package native

import (
	"strconv"

	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/OnDesign/editor/storage"
	"github.com/elaous/OnDesign/editor/ui"
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// SettingsForm holds every real SettingsPanel field's own currently
// displayed/edited value -- populated fresh from a real *model.AppConfig
// by OpenSettingsPanel, captured live via "change" events the same way
// MarginsState captures its own four fields, and committed back into
// the real config by WireSettingsPanel's own "settings-save" handler.
// Numeric/select/text fields are all plain strings (goxgio has no way
// to read a widget's current value back out except through the
// "change" event that already carries it); checkbox fields are plain
// bools, matching gox.Event's own Checked convention.
type SettingsForm struct {
	ThemeDark           bool
	UILanguage          string
	AutosaveSeconds     string
	DefaultPageSize     string
	StorageBackend      string
	StorageRemoteURL    string
	DefaultBulletSymbol string
	TranslateBackendURL string
	TranslateTargetLang string
	StripImageMetadata  bool
	GrammarCheckEnabled bool
	GrammarBackendURL   string
	GrammarBackendModel string
	VoiceBackendURL     string
	TelemetryEnabled    bool
	TelemetryBackendURL string
	BrailleBackendURL   string
}

// OpenSettingsPanel mirrors openSettingsPanel exactly: reads cfg's own
// current real values (applying the same EffectiveBulletSymbol/
// EffectiveGrammarBackendModel empty-string fallbacks the real web
// build applies) into form, then pushes every text/number field into
// its real widget via goxgio.Renderer.SetValue and every checkbox via
// the new SetChecked -- the two real fields need no push at all beyond
// what SettingsPanelNode(form) already does each frame from form
// itself.
func OpenSettingsPanel(r *goxgio.Renderer, cfg *model.AppConfig, form *SettingsForm) {
	form.ThemeDark = cfg.Theme == "dark"
	form.UILanguage = cfg.UILanguage
	form.AutosaveSeconds = strconv.FormatFloat(float64(cfg.AutosaveDelayMs)/1000, 'g', -1, 64)
	form.DefaultPageSize = cfg.DefaultPageSize
	form.StorageBackend = cfg.StorageBackend
	form.StorageRemoteURL = cfg.StorageRemoteURL
	form.DefaultBulletSymbol = model.EffectiveBulletSymbol(*cfg)
	form.TranslateBackendURL = cfg.TranslateBackendURL
	form.TranslateTargetLang = cfg.TranslateTargetLang
	form.StripImageMetadata = cfg.StripImageMetadata
	form.GrammarCheckEnabled = cfg.GrammarCheckEnabled
	form.GrammarBackendURL = cfg.GrammarBackendURL
	form.GrammarBackendModel = model.EffectiveGrammarBackendModel(*cfg)
	form.VoiceBackendURL = cfg.VoiceBackendURL
	form.TelemetryEnabled = cfg.TelemetryEnabled
	form.TelemetryBackendURL = cfg.TelemetryBackendURL
	form.BrailleBackendURL = cfg.BrailleBackendURL

	r.SetChecked("settings-theme-dark", form.ThemeDark)
	r.SetValue("settings-autosave-seconds", form.AutosaveSeconds)
	r.SetValue("settings-storage-remote-url", form.StorageRemoteURL)
	r.SetValue("settings-default-bullet", form.DefaultBulletSymbol)
	r.SetValue("settings-translate-backend-url", form.TranslateBackendURL)
	r.SetChecked("settings-strip-image-metadata", form.StripImageMetadata)
	r.SetChecked("settings-grammar-check-enabled", form.GrammarCheckEnabled)
	r.SetValue("settings-grammar-backend-url", form.GrammarBackendURL)
	r.SetValue("settings-grammar-backend-model", form.GrammarBackendModel)
	r.SetValue("settings-voice-backend-url", form.VoiceBackendURL)
	r.SetChecked("settings-telemetry-enabled", form.TelemetryEnabled)
	r.SetValue("settings-telemetry-backend-url", form.TelemetryBackendURL)
	r.SetValue("settings-braille-backend-url", form.BrailleBackendURL)
}

// attrValue reads n's own attribute named name, or "" if it has none --
// the same plain linear scan idOf (historypanel.go) already does for
// "id", generalized to any attribute name since setSelectedOption below
// needs an <option>'s own "value", not its id.
func attrValue(n gox.Node, name string) string {
	for _, a := range n.Attrs {
		if a.Name == name {
			return a.Value
		}
	}
	return ""
}

// setSelectedOption returns a copy of n with the descendant <select>
// whose own "id" attribute equals selectID given exactly one
// <option> child marked "selected" -- the one whose own "value"
// attribute equals value -- and every other <option> child's own
// "selected" attribute (if any) removed. Mirrors setNodeClassActive's
// own tree-rewrite shape (findpanel.go), rewriting a different
// attribute on a different tag.
func setSelectedOption(n gox.Node, selectID, value string) gox.Node {
	if idOf(n) == selectID {
		n.Children = withOptionSelected(n.Children, value)
		return n
	}
	if len(n.Children) == 0 {
		return n
	}
	children := make([]gox.Node, len(n.Children))
	for i, c := range n.Children {
		children[i] = setSelectedOption(c, selectID, value)
	}
	n.Children = children
	return n
}

func withOptionSelected(opts []gox.Node, value string) []gox.Node {
	out := make([]gox.Node, len(opts))
	for i, o := range opts {
		if o.Tag != "option" {
			out[i] = o
			continue
		}
		attrs := make([]gox.Attr, 0, len(o.Attrs)+1)
		for _, a := range o.Attrs {
			if a.Name != "selected" {
				attrs = append(attrs, a)
			}
		}
		if attrValue(o, "value") == value {
			attrs = append(attrs, gox.A("selected", "selected"))
		}
		o.Attrs = attrs
		out[i] = o
	}
	return out
}

// SettingsPanelNode returns ui.SettingsPanel()'s own real tree with
// every real <select>'s own currently-selected option driven by form --
// see this file's own package doc comment for why a <select> needs
// exactly this and nothing more (no SetValue-equivalent push) to show a
// fresh value every open.
func SettingsPanelNode(form *SettingsForm) gox.Node {
	n := ui.SettingsPanel()
	n = setSelectedOption(n, "settings-ui-language", form.UILanguage)
	n = setSelectedOption(n, "settings-default-pagesize", form.DefaultPageSize)
	n = setSelectedOption(n, "settings-storage-backend", form.StorageBackend)
	n = setSelectedOption(n, "settings-translate-target-lang", form.TranslateTargetLang)
	return n
}

// RenderSettingsPanel lays out SettingsPanelNode(form) via r.
func RenderSettingsPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer, form *SettingsForm) layout.Dimensions {
	return r.Layout(gtx, th, SettingsPanelNode(form))
}

// WireSettingsPanel wires every real control inside SettingsPanelNode:
// every field as a live "change" event into form, Close, and Save.
// Save mirrors saveSettingsPanel field for field, including its own
// validation gates (an invalid UI language/storage backend, or a
// blank/non-positive autosave value, is silently dropped rather than
// clobbering cfg's own current value -- the same "a bad field doesn't
// clobber a good value" rule parseMarginOr already applies for
// MarginsPanel) -- then calls onClose, the same split
// WireMarginsPanel/WireFindPanel already establish.
func WireSettingsPanel(r *goxgio.Renderer, cfg *model.AppConfig, form *SettingsForm, onClose func()) {
	r.On("settings-theme-dark", "change", func(e gox.Event) { form.ThemeDark = gox.EventValue[bool](e) })
	r.On("settings-strip-image-metadata", "change", func(e gox.Event) { form.StripImageMetadata = gox.EventValue[bool](e) })
	r.On("settings-grammar-check-enabled", "change", func(e gox.Event) { form.GrammarCheckEnabled = gox.EventValue[bool](e) })
	r.On("settings-telemetry-enabled", "change", func(e gox.Event) { form.TelemetryEnabled = gox.EventValue[bool](e) })

	r.On("settings-ui-language", "change", func(e gox.Event) { form.UILanguage = gox.EventValue[string](e) })
	r.On("settings-default-pagesize", "change", func(e gox.Event) { form.DefaultPageSize = gox.EventValue[string](e) })
	r.On("settings-storage-backend", "change", func(e gox.Event) { form.StorageBackend = gox.EventValue[string](e) })
	r.On("settings-translate-target-lang", "change", func(e gox.Event) { form.TranslateTargetLang = gox.EventValue[string](e) })

	r.On("settings-autosave-seconds", "change", func(e gox.Event) { form.AutosaveSeconds = gox.EventValue[string](e) })
	r.On("settings-storage-remote-url", "change", func(e gox.Event) { form.StorageRemoteURL = gox.EventValue[string](e) })
	r.On("settings-default-bullet", "change", func(e gox.Event) { form.DefaultBulletSymbol = gox.EventValue[string](e) })
	r.On("settings-translate-backend-url", "change", func(e gox.Event) { form.TranslateBackendURL = gox.EventValue[string](e) })
	r.On("settings-grammar-backend-url", "change", func(e gox.Event) { form.GrammarBackendURL = gox.EventValue[string](e) })
	r.On("settings-grammar-backend-model", "change", func(e gox.Event) { form.GrammarBackendModel = gox.EventValue[string](e) })
	r.On("settings-voice-backend-url", "change", func(e gox.Event) { form.VoiceBackendURL = gox.EventValue[string](e) })
	r.On("settings-telemetry-backend-url", "change", func(e gox.Event) { form.TelemetryBackendURL = gox.EventValue[string](e) })
	r.On("settings-braille-backend-url", "change", func(e gox.Event) { form.BrailleBackendURL = gox.EventValue[string](e) })

	r.On("settings-close", "click", func(gox.Event) { onClose() })

	r.On("settings-save", "click", func(gox.Event) {
		cfg.Theme = "light"
		if form.ThemeDark {
			cfg.Theme = "dark"
		}
		if model.IsValidUILanguage(form.UILanguage) {
			cfg.UILanguage = form.UILanguage
		}
		if secs, err := strconv.ParseFloat(form.AutosaveSeconds, 64); err == nil && secs > 0 {
			cfg.AutosaveDelayMs = int(secs * 1000)
		}
		cfg.DefaultPageSize = form.DefaultPageSize
		if storage.IsValidBackend(form.StorageBackend) {
			cfg.StorageBackend = form.StorageBackend
		}
		cfg.StorageRemoteURL = form.StorageRemoteURL
		cfg.DefaultBulletSymbol = form.DefaultBulletSymbol
		cfg.TranslateBackendURL = form.TranslateBackendURL
		cfg.TranslateTargetLang = form.TranslateTargetLang
		cfg.StripImageMetadata = form.StripImageMetadata
		cfg.GrammarCheckEnabled = form.GrammarCheckEnabled
		cfg.GrammarBackendURL = form.GrammarBackendURL
		cfg.GrammarBackendModel = form.GrammarBackendModel
		cfg.VoiceBackendURL = form.VoiceBackendURL
		cfg.TelemetryEnabled = form.TelemetryEnabled
		cfg.TelemetryBackendURL = form.TelemetryBackendURL
		cfg.BrailleBackendURL = form.BrailleBackendURL
		// SaveConfig (task #107, Phase 59) mirrors editor/config.go's own
		// saveSettingsPanel calling ed.saveConfig() right after reading
		// the form back into ed.config -- best-effort, the same "a failed
		// disk write shouldn't block the edit that triggered it" posture
		// doc.go's own RecordUndoPoint/Undo/Redo already take toward
		// persist(), see SaveConfig's own doc comment.
		SaveConfig(*cfg)
		onClose()
	})
}

// WireToolbarSettingsButton registers onOpen to fire when Toolbar's own
// "toolbar-settings" button is clicked, after a fresh OpenSettingsPanel
// call against cfg -- mirrors WireToolbarMarginsButton's own
// "seed fresh, then show" order.
func WireToolbarSettingsButton(r *goxgio.Renderer, cfg *model.AppConfig, form *SettingsForm, onOpen func()) {
	r.On("toolbar-settings", "click", func(gox.Event) {
		OpenSettingsPanel(r, cfg, form)
		onOpen()
	})
}

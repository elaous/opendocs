package native

import (
	"image"
	"testing"

	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// TestOpenSettingsPanelSeedsFormFromRealConfig proves OpenSettingsPanel
// reads a real *model.AppConfig's own current values into form -- not
// defaults -- including the EffectiveBulletSymbol/
// EffectiveGrammarBackendModel empty-string fallbacks
// saveSettingsPanel's own real web counterpart applies.
func TestOpenSettingsPanelSeedsFormFromRealConfig(t *testing.T) {
	cfg := model.DefaultConfig()
	cfg.Theme = "dark"
	cfg.UILanguage = "es"
	cfg.AutosaveDelayMs = 2500
	cfg.DefaultPageSize = "a4"
	cfg.StorageBackend = "remote"
	cfg.StorageRemoteURL = "https://example.com/docstore"
	cfg.DefaultBulletSymbol = "" // unset -- must fall back
	cfg.GrammarBackendModel = "" // unset -- must fall back
	cfg.TelemetryEnabled = true

	renderer := goxgio.New()
	form := &SettingsForm{}
	OpenSettingsPanel(renderer, &cfg, form)

	if !form.ThemeDark {
		t.Error("form.ThemeDark = false, want true (cfg.Theme == \"dark\")")
	}
	if form.UILanguage != "es" {
		t.Errorf("form.UILanguage = %q, want %q", form.UILanguage, "es")
	}
	if form.AutosaveSeconds != "2.5" {
		t.Errorf("form.AutosaveSeconds = %q, want %q", form.AutosaveSeconds, "2.5")
	}
	if form.DefaultPageSize != "a4" {
		t.Errorf("form.DefaultPageSize = %q, want %q", form.DefaultPageSize, "a4")
	}
	if form.StorageBackend != "remote" {
		t.Errorf("form.StorageBackend = %q, want %q", form.StorageBackend, "remote")
	}
	if form.StorageRemoteURL != "https://example.com/docstore" {
		t.Errorf("form.StorageRemoteURL = %q, want %q", form.StorageRemoteURL, "https://example.com/docstore")
	}
	if form.DefaultBulletSymbol != "•" {
		t.Errorf("form.DefaultBulletSymbol = %q, want %q (EffectiveBulletSymbol's own fallback)", form.DefaultBulletSymbol, "•")
	}
	if form.GrammarBackendModel != "llama3.2" {
		t.Errorf("form.GrammarBackendModel = %q, want %q (EffectiveGrammarBackendModel's own fallback)", form.GrammarBackendModel, "llama3.2")
	}
	if !form.TelemetryEnabled {
		t.Error("form.TelemetryEnabled = false, want true")
	}
}

// selectedOptionValue returns the "value" of sel's own single
// descendant <option> carrying a "selected" attribute, or "" (and
// fails the test) if none does -- pure tree inspection, exercising
// SettingsPanelNode's own setSelectedOption/withOptionSelected helpers
// from the outside the same way a real goxgio.Renderer would read them
// (see layoutSelect's own doc comment: a <select>'s selection is a
// plain attribute on the tree, not persisted widget state).
func selectedOptionValue(t *testing.T, sel gox.Node) string {
	t.Helper()
	var found string
	var count int
	for _, c := range sel.Children {
		if c.Tag != "option" {
			continue
		}
		if attrValue(c, "selected") != "" {
			found = attrValue(c, "value")
			count++
		}
	}
	if count != 1 {
		t.Fatalf("select %q has %d selected options, want exactly 1", idOf(sel), count)
	}
	return found
}

// TestSettingsPanelNodeReflectsSelectedOptions proves SettingsPanelNode
// marks the real <option> matching each field's own current value as
// "selected" -- and only that one -- across all four real <select>s,
// pure tree inspection (no GPU needed, a <select>'s own selection is a
// plain attribute, not persisted Gio widget state).
func TestSettingsPanelNodeReflectsSelectedOptions(t *testing.T) {
	form := &SettingsForm{
		UILanguage:          "es",
		DefaultPageSize:     "a4",
		StorageBackend:      "remote",
		TranslateTargetLang: "FR",
	}
	n := SettingsPanelNode(form)

	cases := []struct {
		selectID string
		want     string
	}{
		{"settings-ui-language", "es"},
		{"settings-default-pagesize", "a4"},
		{"settings-storage-backend", "remote"},
		{"settings-translate-target-lang", "FR"},
	}
	for _, c := range cases {
		sel, ok := findNodeByID(n, c.selectID)
		if !ok {
			t.Fatalf("no node with id %q", c.selectID)
		}
		if got := selectedOptionValue(t, sel); got != c.want {
			t.Errorf("%s: selected option value = %q, want %q", c.selectID, got, c.want)
		}
	}
}

// TestOpenSettingsPanelSeedsRealCheckboxBeforeFirstLayout proves
// OpenSettingsPanel's own SetChecked call actually reaches the real
// widget.Bool, even before the panel has ever been laid out (exactly
// how WireToolbarSettingsButton's own click handler calls it): seeds
// "settings-strip-image-metadata" to true from a config with it
// enabled, then toggles it via renderer.Toggle (which flips whatever
// the *current* Value is) and confirms the resulting onChange reports
// false -- if SetChecked hadn't taken effect, the checkbox would still
// be sitting at its default false (no "checked" attribute on the node)
// and Toggle would instead report true.
func TestOpenSettingsPanelSeedsRealCheckboxBeforeFirstLayout(t *testing.T) {
	w, err := headless.NewWindow(900, 900)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	cfg := model.DefaultConfig()
	cfg.StripImageMetadata = true
	form := &SettingsForm{}
	WireSettingsPanel(renderer, &cfg, form, func() {})

	// Called with no prior Layout of the panel at all.
	OpenSettingsPanel(renderer, &cfg, form)

	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 900)},
	}
	frame := func() {
		RenderSettingsPanel(gtx, th, renderer, form)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	if !renderer.Toggle("settings-strip-image-metadata") {
		t.Fatal(`Toggle("settings-strip-image-metadata"): no checkbox registered for that id after the first Layout`)
	}
	frame()

	if form.StripImageMetadata {
		t.Fatal("form.StripImageMetadata = true after one Toggle, want false (the checkbox should have started true via SetChecked, then flipped)")
	}
}

// TestOpenSettingsPanelSeedsRealTextFieldBeforeFirstLayout proves
// OpenSettingsPanel's own SetValue calls reach the real widget.Editor
// before any Layout, mirroring
// TestOpenMarginsPanelSeedsTheRealWidgetBeforeFirstLayout: typing "x"
// into the real "settings-storage-remote-url" field right after Open
// produces "xhttps://example.com", not just "x".
func TestOpenSettingsPanelSeedsRealTextFieldBeforeFirstLayout(t *testing.T) {
	w, err := headless.NewWindow(900, 900)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	cfg := model.DefaultConfig()
	cfg.StorageRemoteURL = "https://example.com"
	form := &SettingsForm{}
	WireSettingsPanel(renderer, &cfg, form, func() {})

	OpenSettingsPanel(renderer, &cfg, form)

	var router input.Router
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Source:      router.Source(),
		Constraints: layout.Constraints{Max: image.Pt(900, 900)},
	}
	frame := func() {
		RenderSettingsPanel(gtx, th, renderer, form)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	if !renderer.Focus("settings-storage-remote-url") {
		t.Fatal(`Focus("settings-storage-remote-url"): no editor registered for that id after the first Layout`)
	}
	gtx.Reset()
	frame()

	router.Queue(key.EditEvent{Text: "x"})
	gtx.Reset()
	frame()

	if form.StorageRemoteURL != "xhttps://example.com" {
		t.Fatalf("form.StorageRemoteURL after typing \"x\" = %q, want %q", form.StorageRemoteURL, "xhttps://example.com")
	}
}

// TestSettingsPanelCloseButtonFiresThroughRealClick mirrors
// TestMarginsPanelCloseButtonFiresThroughRealClick/
// TestFindPanelCloseButtonFiresThroughRealClick.
func TestSettingsPanelCloseButtonFiresThroughRealClick(t *testing.T) {
	w, err := headless.NewWindow(900, 900)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	cfg := model.DefaultConfig()
	form := &SettingsForm{}
	var closed int
	WireSettingsPanel(renderer, &cfg, form, func() { closed++ })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 900)},
		}
		RenderSettingsPanel(gtx, th, renderer, form)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()
	if closed != 0 {
		t.Fatal("onClose fired before any click")
	}

	if !renderer.Click("settings-close") {
		t.Fatal(`Click("settings-close"): no clickable registered for that id after the first Layout`)
	}
	frame()
	if closed != 1 {
		t.Fatalf("after clicking Close, closed = %d, want 1", closed)
	}
}

// TestToolbarSettingsButtonOpensAndSeedsSettingsPanel mirrors
// TestToolbarMarginsButtonOpensAndSeedsMarginsPanel: a real click on
// "toolbar-settings" fires onOpen and populates form from the real
// config.
func TestToolbarSettingsButtonOpensAndSeedsSettingsPanel(t *testing.T) {
	w, err := headless.NewWindow(900, 400)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	cfg := model.DefaultConfig()
	cfg.UILanguage = "es"
	form := &SettingsForm{}
	var opened bool
	WireToolbarSettingsButton(renderer, &cfg, form, func() { opened = true })

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 400)},
		}
		renderer.Layout(gtx, th, ToolbarNode())
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()
	if opened {
		t.Fatal("onOpen fired before any click")
	}

	if !renderer.Click("toolbar-settings") {
		t.Fatal(`Click("toolbar-settings"): no clickable registered for that id after the first Layout`)
	}
	frame()

	if !opened {
		t.Fatal("WireToolbarSettingsButton's onOpen never fired after a real click on \"toolbar-settings\"")
	}
	if form.UILanguage != "es" {
		t.Fatalf("form.UILanguage after the real toolbar-settings click = %q, want %q", form.UILanguage, "es")
	}
}

// TestSettingsSaveAppliesRealConfigValuesAndValidates proves
// settings-save fires through a real click, writes form's own values
// into the real cfg, and applies saveSettingsPanel's own validation
// gates: an invalid UI language/storage backend and a blank autosave
// value are all silently dropped rather than clobbering cfg's own
// prior value -- mirrors saveSettingsPanel's real "a bad field doesn't
// clobber a good value" rule.
func TestSettingsSaveAppliesRealConfigValuesAndValidates(t *testing.T) {
	w, err := headless.NewWindow(900, 900)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	cfg := model.DefaultConfig()
	form := &SettingsForm{
		ThemeDark:           true,
		UILanguage:          "not-a-real-language",
		AutosaveSeconds:     "",
		DefaultPageSize:     "a4",
		StorageBackend:      "not-a-real-backend",
		StorageRemoteURL:    "https://example.com",
		DefaultBulletSymbol: "-",
		TelemetryEnabled:    true,
		TelemetryBackendURL: "https://telemetry.example.com",
	}
	WireSettingsPanel(renderer, &cfg, form, func() {})

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 900)},
		}
		RenderSettingsPanel(gtx, th, renderer, form)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	prevUILanguage := cfg.UILanguage
	prevStorageBackend := cfg.StorageBackend
	prevAutosave := cfg.AutosaveDelayMs

	if !renderer.Click("settings-save") {
		t.Fatal(`Click("settings-save"): no clickable registered for that id after the first Layout`)
	}
	frame()

	if cfg.Theme != "dark" {
		t.Errorf("cfg.Theme = %q, want %q", cfg.Theme, "dark")
	}
	if cfg.DefaultPageSize != "a4" {
		t.Errorf("cfg.DefaultPageSize = %q, want %q", cfg.DefaultPageSize, "a4")
	}
	if cfg.StorageRemoteURL != "https://example.com" {
		t.Errorf("cfg.StorageRemoteURL = %q, want %q", cfg.StorageRemoteURL, "https://example.com")
	}
	if cfg.DefaultBulletSymbol != "-" {
		t.Errorf("cfg.DefaultBulletSymbol = %q, want %q", cfg.DefaultBulletSymbol, "-")
	}
	if !cfg.TelemetryEnabled {
		t.Error("cfg.TelemetryEnabled = false, want true")
	}
	if cfg.TelemetryBackendURL != "https://telemetry.example.com" {
		t.Errorf("cfg.TelemetryBackendURL = %q, want %q", cfg.TelemetryBackendURL, "https://telemetry.example.com")
	}

	if cfg.UILanguage != prevUILanguage {
		t.Errorf("cfg.UILanguage = %q, want unchanged %q (invalid language must be rejected)", cfg.UILanguage, prevUILanguage)
	}
	if cfg.StorageBackend != prevStorageBackend {
		t.Errorf("cfg.StorageBackend = %q, want unchanged %q (invalid backend must be rejected)", cfg.StorageBackend, prevStorageBackend)
	}
	if cfg.AutosaveDelayMs != prevAutosave {
		t.Errorf("cfg.AutosaveDelayMs = %d, want unchanged %d (blank field must be rejected)", cfg.AutosaveDelayMs, prevAutosave)
	}
}

// TestSettingsSavePersistsToRealDisk proves task #107 Phase 59's own
// new behavior specifically: a real click on "settings-save" doesn't
// just mutate cfg in memory (the previous test's own scope), it also
// reaches configpersist.go's own real SaveConfig -- confirmed by a
// wholly separate LoadConfig() call finding the same real value on
// disk, mirroring TestRecordUndoPointPersistsToDisk's own "a real edit
// reaches disk without persist() being called directly" shape for the
// document.
func TestSettingsSavePersistsToRealDisk(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	w, err := headless.NewWindow(900, 900)
	if err != nil {
		t.Fatalf("headless.NewWindow: %v", err)
	}
	defer w.Release()

	th := material.NewTheme()
	renderer := goxgio.New()
	cfg := model.DefaultConfig()
	form := &SettingsForm{ThemeDark: true, VoiceBackendURL: "https://voice.example.com"}
	WireSettingsPanel(renderer, &cfg, form, func() {})

	frame := func() {
		var ops op.Ops
		var router input.Router
		gtx := layout.Context{
			Ops:         &ops,
			Source:      router.Source(),
			Constraints: layout.Constraints{Max: image.Pt(900, 900)},
		}
		RenderSettingsPanel(gtx, th, renderer, form)
		router.Frame(gtx.Ops)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("Frame: %v", err)
		}
	}
	frame()

	if !renderer.Click("settings-save") {
		t.Fatal(`Click("settings-save"): no clickable registered for that id after the first Layout`)
	}
	frame()

	reloaded := LoadConfig()
	if reloaded.Theme != "dark" {
		t.Fatalf("LoadConfig().Theme after a real settings-save click = %q, want %q", reloaded.Theme, "dark")
	}
	if reloaded.VoiceBackendURL != "https://voice.example.com" {
		t.Fatalf("LoadConfig().VoiceBackendURL after a real settings-save click = %q, want %q", reloaded.VoiceBackendURL, "https://voice.example.com")
	}
}

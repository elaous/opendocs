package native

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/elaous/opendocs/editor/model"
)

// TestCfgPathCreatesAndReturnsAConsistentPath mirrors
// TestDocPathCreatesAndReturnsAConsistentPath exactly, for cfgPath
// instead of docPath -- confirms it resolves under TestMain's own
// overridden XDG_CONFIG_HOME, creates its own parent directory (shared
// with docPath's own, docDir's own doc comment), and returns the
// identical path on a second call.
func TestCfgPathCreatesAndReturnsAConsistentPath(t *testing.T) {
	p1, err := cfgPath()
	if err != nil {
		t.Fatalf("cfgPath: %v", err)
	}
	if filepath.Base(p1) != cfgFileName {
		t.Fatalf("cfgPath = %q, want a path ending in %q", p1, cfgFileName)
	}
	if _, err := os.Stat(filepath.Dir(p1)); err != nil {
		t.Fatalf("cfgPath's own parent directory wasn't created: %v", err)
	}
	p2, err := cfgPath()
	if err != nil {
		t.Fatalf("cfgPath (second call): %v", err)
	}
	if p1 != p2 {
		t.Fatalf("cfgPath returned different paths across calls: %q vs %q", p1, p2)
	}
}

// TestSaveConfigWritesARealFileParseConfigCanReadBack proves SaveConfig
// actually writes real, valid JSON to disk -- not just that it returns
// a nil error -- by reading the file back through model.ParseConfig and
// comparing the result against the original cfg, mirroring
// TestPersistWritesARealFileUnmarshalDocumentCanReadBack's own shape
// for the document.
func TestSaveConfigWritesARealFileParseConfigCanReadBack(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg := model.DefaultConfig()
	cfg.Theme = "dark"
	cfg.AutosaveDelayMs = 12345
	cfg.GrammarBackendURL = "https://grammar.example.com"

	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	path, err := cfgPath()
	if err != nil {
		t.Fatalf("cfgPath: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q): %v", path, err)
	}
	got := model.ParseConfig(string(data))
	if got.Theme != cfg.Theme || got.AutosaveDelayMs != cfg.AutosaveDelayMs || got.GrammarBackendURL != cfg.GrammarBackendURL {
		t.Fatalf("round-tripped config = %+v, want Theme/AutosaveDelayMs/GrammarBackendURL matching %+v", got, cfg)
	}
}

// TestLoadConfigReadsBackPersistedContent proves LoadConfig's own
// success path end to end: save a config with distinctive values, then
// confirm a wholly separate LoadConfig call returns those same real
// values -- not model.DefaultConfig()'s own unrelated defaults --
// mirroring TestLoadDocStateReadsBackPersistedContent's own shape.
func TestLoadConfigReadsBackPersistedContent(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	cfg := model.DefaultConfig()
	cfg.Theme = "dark"
	cfg.TelemetryEnabled = true
	cfg.TranslateBackendURL = "https://translate.example.com"
	if err := SaveConfig(cfg); err != nil {
		t.Fatalf("SaveConfig: %v", err)
	}

	got := LoadConfig()
	if got.Theme != "dark" {
		t.Fatalf("LoadConfig().Theme = %q, want %q", got.Theme, "dark")
	}
	if !got.TelemetryEnabled {
		t.Fatal("LoadConfig().TelemetryEnabled = false, want true")
	}
	if got.TranslateBackendURL != "https://translate.example.com" {
		t.Fatalf("LoadConfig().TranslateBackendURL = %q, want %q", got.TranslateBackendURL, "https://translate.example.com")
	}
}

// TestLoadConfigFallsBackWhenNoFileExistsYet mirrors
// TestLoadDocStateFallsBackWhenNoFileExistsYet: pointed at a fresh,
// empty XDG_CONFIG_HOME, LoadConfig returns the identical value
// model.DefaultConfig() itself would produce.
func TestLoadConfigFallsBackWhenNoFileExistsYet(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	got := LoadConfig()
	want := model.DefaultConfig()
	if got.Theme != want.Theme || got.AutosaveDelayMs != want.AutosaveDelayMs || got.StorageBackend != want.StorageBackend {
		t.Fatalf("LoadConfig with no persisted file = %+v, want model.DefaultConfig() %+v", got, want)
	}
}

// TestLoadConfigFallsBackOnCorruptFile mirrors
// TestLoadDocStateFallsBackOnCorruptFile: a file that exists but
// doesn't parse as JSON at all is treated the same safe way as "no
// file at all" -- model.DefaultConfig(), not a crash. (A file that
// *does* parse as JSON but is missing/wrong-typed fields is already
// covered by model.ParseConfig's own tests -- json.Unmarshal on a
// non-object payload is the one failure shape specific to this file's
// own LoadConfig/SaveConfig round trip.)
func TestLoadConfigFallsBackOnCorruptFile(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())

	path, err := cfgPath()
	if err != nil {
		t.Fatalf("cfgPath: %v", err)
	}
	if err := os.WriteFile(path, []byte("not valid json at all"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	got := LoadConfig()
	want := model.DefaultConfig()
	if got.Theme != want.Theme || got.AutosaveDelayMs != want.AutosaveDelayMs || got.StorageBackend != want.StorageBackend {
		t.Fatalf("LoadConfig with a corrupt file = %+v, want model.DefaultConfig() %+v", got, want)
	}
}

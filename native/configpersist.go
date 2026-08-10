// configpersist.go adds native's own real disk persistence for
// *model.AppConfig (task #107, Phase 59, MOBILE.md's own Tier B item 6
// gap) -- until now every launch started from a fresh
// model.DefaultConfig(), with nothing a user changed through Settings
// (theme, autosave interval, grammar/translate/telemetry backend URLs,
// ...) surviving a restart. Mirrors persist.go's own real disk
// mechanism for *model.Document exactly (same docDir, same temp-file-
// plus-os.Rename atomic-write shape, same "best-effort, swallow the
// error" posture at the real call site -- see RecordUndoPoint's own
// doc comment for why that's the deliberate choice here too, not an
// oversight), just for a second, independent file: mirrors
// editor/config.go's own configStorageKey being a wholly separate
// LocalStorage key from the document's own storageKey, for the
// identical reason that doc comment gives -- these are user/browser
// (here, user/machine) preferences that outlive any one document.
package native

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/elaous/opendocs/editor/model"
)

// cfgFileName is the single config file this preview build persists,
// alongside persist.go's own docFileName in the identical directory
// (docDir) -- one file per concern, not one combined file, the same
// separation editor/config.go's own two distinct LocalStorage keys
// already establish.
const cfgFileName = "config.json"

// cfgPath resolves the full path to the persisted config file.
func cfgPath() (string, error) {
	dir, err := docDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, cfgFileName), nil
}

// SaveConfig writes cfg to disk -- mirrors persist.go's own (*DocState).
// persist exactly: a temp file plus os.Rename for the same atomic-
// write reasoning that function's own doc comment gives, plain
// encoding/json (not model.MarshalDocument/UnmarshalDocument's own
// replica-aware document format -- AppConfig is a plain settings
// struct with no CRDT/replica concept of its own, the same "just
// json.Marshal it" mechanism editor/config.go's own saveConfig already
// uses). Returns its error rather than swallowing it, matching
// persist's own contract -- the caller (WireSettingsPanel's own
// "settings-save" handler) is the one that decides to ignore it, the
// same split doc.go's own RecordUndoPoint/Undo/Redo already make
// against persist().
func SaveConfig(cfg model.AppConfig) error {
	data, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	path, err := cfgPath()
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadConfig resolves SaveConfig's own file and, if it exists and
// parses, returns model.ParseConfig's own result built from its real
// saved content -- mirrors persist.go's own LoadDocState exactly,
// including its "any failure falls back to the same safe default"
// posture: a missing file (os.ReadFile's own os.IsNotExist, a fresh
// install) and a present-but-corrupt one (a partial write, disk
// corruption) both land on model.DefaultConfig() by construction --
// ParseConfig's own doc comment already explains why an unparseable
// raw string does the same, so passing its raw bytes straight through
// on a successful read needs no separate corrupt-JSON branch here.
func LoadConfig() model.AppConfig {
	path, err := cfgPath()
	if err != nil {
		return model.DefaultConfig()
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return model.DefaultConfig()
	}
	return model.ParseConfig(string(data))
}

//go:build js && wasm

// featureconfig.go is the client-side half of task #244's own
// deployment-time feature gating: cmd/ondesignserver parses a
// features.toml at process startup (once, before it ever serves "/")
// and injects the result as a JSON <script id="ondesign-features">
// tag into the index.html it serves; this file reads that tag back
// out and hides or disables each named feature's own toolbar/menu
// trigger accordingly. A page served any other way (make serve's
// plain python http.server, the e2e test harness's own
// http.FileServer, a static host with no server-side step at all)
// simply never has that tag, so loadFeatureConfig returns nil and
// every feature stays fully enabled -- the same "absent means
// default" convention every other opt-in config source in this app
// (?debug=1, ?sync=, ?versionAutosaveMs=) already follows.
//
// "hidden" removes a feature's own trigger from the toolbar/menu
// entirely (closest to how it'd look if the feature had never been
// built); "disabled" leaves it visible but sets the native `disabled`
// attribute -- a disabled control can't dispatch click at all
// (mutatingToolbarIDs' own doc comment, main.gox, already leans on
// this same fact for view-mode gating), so this is a real functional
// gate, not just a visual one, with no second guard needed inside
// each feature's own handler. Any other value (including "none", the
// default) leaves that feature's own element untouched. An
// unrecognized feature name in the config is silently ignored rather
// than treated as an error, so a config file can list a feature this
// build doesn't know about yet without failing the whole page load.
package editor

import (
	"encoding/json"
)

// featureElementIDs maps each gateable feature's own config key to the
// toolbar/menu element(s) whose presence toggles it. Deliberately a
// starting subset (task #244's own scope decision) chosen for each
// having exactly one primary UI trigger -- extending coverage later
// means adding one more map entry, not touching applyFeatureConfig.
var featureElementIDs = map[string][]string{
	"comments":  {"toolbar-comments"},
	"grammar":   {"toolbar-spellgrammar"},
	"signing":   {"file-menu-signing"},
	"snippets":  {"file-menu-snippets"},
	"voice":     {"toolbar-readaloud"},
	"dictation": {"toolbar-dictate"},
	"plugins":   {"toolbar-plugins"},
}

// loadFeatureConfig reads cmd/ondesignserver's own injected
// #ondesign-features script tag (a JSON object of feature name ->
// "hidden"/"disabled"/"none"). Returns nil if the tag is absent or
// doesn't parse as JSON.
func (ed *editor) loadFeatureConfig() map[string]string {
	// QuerySelector, not GetElementByID: the latter always returns a
	// non-nil *Element even when nothing matches (it wraps whatever
	// getElementById itself returns, including a JS null), so an
	// `== nil` check here would never trigger and GetTextContent would
	// panic calling into a null element. QuerySelector already does
	// the IsNull/IsUndefined check itself and returns a real nil.
	el := ed.document.QuerySelector("#ondesign-features")
	if el == nil {
		return nil
	}
	var cfg map[string]string
	if json.Unmarshal([]byte(el.GetTextContent()), &cfg) != nil {
		return nil
	}
	return cfg
}

// applyFeatureConfig hides or disables each configured feature's own
// element(s) per cfg's own "hidden"/"disabled" value.
func (ed *editor) applyFeatureConfig(cfg map[string]string) {
	for feature, mode := range cfg {
		ids, ok := featureElementIDs[feature]
		if !ok {
			continue
		}
		for _, id := range ids {
			el := ed.element(id)
			if el == nil {
				continue
			}
			switch mode {
			case "hidden":
				el.ClassListAdd("hidden")
			case "disabled":
				el.SetAttribute("disabled", "disabled")
			}
		}
	}
}

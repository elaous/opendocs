//go:build js && wasm

// featureconfig.go is the client-side half of task #244's own
// deployment-time feature gating: cmd/opendocsserver parses a
// features.toml at process startup (once, before it ever serves "/")
// and injects the result as a JSON <script id="opendocs-features">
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
// toolbar/menu element(s) whose presence toggles it. Extending
// coverage means adding one more map entry (or appending to an
// existing one's own slice), not touching applyFeatureConfig itself --
// works identically for a <select>/<input type=color> as for a
// <button>, since ClassListAdd("hidden")/the native disabled attribute
// both apply to any element type, not just buttons.
var featureElementIDs = map[string][]string{
	"comments":  {"toolbar-comments"},
	"grammar":   {"toolbar-spellgrammar"},
	"signing":   {"file-menu-signing"},
	"snippets":  {"file-menu-snippets"},
	"voice":     {"toolbar-readaloud"},
	"dictation": {"toolbar-dictate"},
	"plugins":   {"toolbar-plugins"},
	"docmanager": {
		"file-menu-open",
	},
	"printing": {
		"file-menu-print",
	},
	"papersize": {
		"toolbar-pagesize",
	},
	"images": {
		"toolbar-insert-image",
	},
	"tables": {
		"toolbar-insert-table",
	},
	// columns also covers the Design-mode/explode tools (task #37's
	// own Phase 2 stacked-but-linked frames), since both only ever
	// make sense together with a multi-column layout in the first
	// place.
	"columns": {
		"toolbar-columns-1", "toolbar-columns-2", "toolbar-columns-3", "toolbar-columns-4",
		"toolbar-columns-2-1", "toolbar-columns-1-2", "toolbar-columngap",
		"toolbar-design", "toolbar-explode",
	},
	// scrolling is task #51's own pageless (continuous-scroll) toggle
	// -- the one control that changes how the canvas itself scrolls,
	// as opposed to anything about a document's own content.
	"scrolling": {
		"toolbar-pageless",
	},
	"findreplace": {
		"toolbar-find",
	},
	"outline": {
		"toolbar-outline",
	},
	"history": {
		"toolbar-history",
	},
	"specialchar": {
		"toolbar-specialchar",
	},
	"link": {
		"toolbar-link",
	},
	"formfields": {
		"toolbar-insert-formfield",
	},
	"zoom": {
		"toolbar-zoom",
	},
	"margins": {
		"toolbar-margins",
	},
	"tag": {
		"toolbar-tag",
	},
	// toc covers both the Table of Contents and Index insert commands,
	// since they're presented together as one "reference" grouping in
	// the File menu and neither makes much sense gated without the
	// other.
	"toc": {
		"file-menu-toc", "file-menu-index",
	},
	"templates": {
		"file-menu-templates",
	},
	"share": {
		"file-menu-share",
	},
	"language": {
		"file-menu-language",
	},
	// formatting is every direct character/paragraph formatting
	// control -- font/style pickers, character formatting, color/
	// highlight, case transforms, lists/indentation/alignment/line
	// spacing -- but not Insert Image/Table (their own "images"/
	// "tables" entries above) or the column-layout tools ("columns").
	"formatting": {
		"toolbar-style", "toolbar-fontsize", "toolbar-fontfamily-btn",
		"toolbar-bold", "toolbar-italic", "toolbar-underline", "toolbar-strikethrough",
		"toolbar-superscript", "toolbar-subscript",
		"toolbar-clearformat", "toolbar-copyformat",
		"toolbar-color", "toolbar-color-clear", "toolbar-highlight", "toolbar-highlight-clear",
		"toolbar-titlecase", "toolbar-sentencecase",
		"toolbar-bullet", "toolbar-numbered", "toolbar-bulletlist",
		"toolbar-bullet-decrease", "toolbar-bullet-increase",
		"toolbar-lineheight",
		"toolbar-indent-decrease", "toolbar-indent-increase",
		"toolbar-indentright-decrease", "toolbar-indentright-increase",
		"toolbar-align-left", "toolbar-align-center", "toolbar-align-right", "toolbar-align-justify",
	},
}

// loadFeatureConfig reads cmd/opendocsserver's own injected
// #opendocs-features script tag (a JSON object of feature name ->
// "hidden"/"disabled"/"none"). Returns nil if the tag is absent or
// doesn't parse as JSON.
func (ed *editor) loadFeatureConfig() map[string]string {
	// QuerySelector, not GetElementByID: the latter always returns a
	// non-nil *Element even when nothing matches (it wraps whatever
	// getElementById itself returns, including a JS null), so an
	// `== nil` check here would never trigger and GetTextContent would
	// panic calling into a null element. QuerySelector already does
	// the IsNull/IsUndefined check itself and returns a real nil.
	el := ed.document.QuerySelector("#opendocs-features")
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

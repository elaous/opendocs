// Package featureserver is cmd/opendocsserver's own real logic (the
// same "thin cmd/ shim over a real, importable package" shape
// cmd/opendocs takes over editor.Main and cmd/genindex takes over
// editor/ui, so this package's own tests -- and, more importantly,
// editor's own e2e test suite -- can drive it directly through
// httptest.NewServer instead of needing to build and exec a real
// subprocess binary just to test HTTP handler logic).
//
// It serves the compiled OpenDocs client (index.html, main.wasm,
// wasm_exec.js) as static files -- the same docroot the Dockerfile's
// own nginx stage and `make serve`'s own `python3 -m http.server`
// already serve -- but injects task #244's own deployment-time
// feature config (a name -> "hidden"/"disabled"/"none" mapping,
// parsed once from a TOML file at process startup, before ever
// serving a single request) into every "/" response as a JSON
// <script id="opendocs-features"> tag. editor/featureconfig.go's own
// loadFeatureConfig reads that tag back out client-side to hide or
// disable each named feature's own toolbar/menu trigger. A nil config
// (LoadConfig's own result when no path is given) leaves index.html
// byte-for-byte unmodified: every feature stays fully enabled, the
// same behavior as the two simpler static servers above.
package featureserver

import (
	"encoding/json"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// init registers .css's own MIME type explicitly, overriding whatever
// (if anything) the deploying host's own /etc/mime.types provides --
// Go's mime package loads that file (Unix only, and only if present at
// all) *instead of* a hardcoded built-in table when resolving a static
// file's own Content-Type by extension, so a sufficiently minimal
// container image could genuinely lack a .css entry, and NewHandler
// below serves fonts.css/theme.css/app.css (task: split index.html's inline
// <style> into external files) through exactly the http.FileServer
// path that would affect. Every modern browser's own strict MIME-type
// checking refuses to apply a stylesheet served as anything other than
// a real CSS type, so this is worth closing even though it's
// defensive rather than a fix for a failure actually traced to this
// specific cause. mime.AddExtensionType is idempotent and safe to call
// unconditionally.
func init() {
	_ = mime.AddExtensionType(".css", "text/css; charset=utf-8")
}

// configFile is features.toml's own top-level shape: a single
// [features] table of feature name -> "hidden"/"disabled"/"none". See
// editor/featureconfig.go's own featureElementIDs for the current set
// of recognized feature names -- an unrecognized name here is
// harmless, just silently ignored client-side.
type configFile struct {
	Features map[string]string `toml:"features"`
}

// LoadConfig reads and parses path as TOML, returning a nil map (every
// feature enabled) if path is "".
func LoadConfig(path string) (map[string]string, error) {
	if path == "" {
		return nil, nil
	}
	var f configFile
	if _, err := toml.DecodeFile(path, &f); err != nil {
		return nil, err
	}
	return f.Features, nil
}

// featureScriptAnchor is where NewHandler splices its own injected
// <script> tag in -- immediately before index.html's own closing
// </head>, the same "generated content lives between two fixed
// markers" shape cmd/genindex's own GENERATED:BEGIN/END comment pair
// already establishes for editor/ui's own static markup, just via a
// single anchor instead of a pair since this injects rather than
// replaces.
const featureScriptAnchor = "</head>"

// NewHandler serves dir's own static files unmodified, except for "/"
// and "/index.html": those get cfg (already parsed once, e.g. by
// LoadConfig at process startup -- never re-read per request, so
// every response across this handler's own lifetime is identical)
// injected as a JSON <script> tag right before featureScriptAnchor.
func NewHandler(dir string, cfg map[string]string) http.Handler {
	cfgJSON, err := json.Marshal(cfg)
	if err != nil {
		cfgJSON = []byte("null")
	}
	script := `<script id="opendocs-features" type="application/json">` + string(cfgJSON) + `</script>` + featureScriptAnchor

	fileServer := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			fileServer.ServeHTTP(w, r)
			return
		}
		raw, err := os.ReadFile(filepath.Join(dir, "index.html"))
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		injected := strings.Replace(string(raw), featureScriptAnchor, script, 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(injected))
	})
}

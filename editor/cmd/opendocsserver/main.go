// Command opendocsserver is a thin shim over editor/featureserver (the
// same "package main exists only to satisfy Go's own build-a-binary
// rule" shape cmd/opendocs takes over editor.Main and cmd/genindex
// takes over editor/ui) -- see that package's own doc comment for
// what this server actually does and why.
package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/elaous/opendocs/editor/featureserver"
)

func main() {
	dir := flag.String("dir", ".", "directory containing index.html, main.wasm, and wasm_exec.js")
	configPath := flag.String("config", "", "path to a features.toml file (see docs/features.example.toml); omit to serve every feature enabled")
	addr := flag.String("addr", ":8080", "listen address")
	flag.Parse()

	cfg, err := featureserver.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("opendocsserver: %v", err)
	}
	log.Printf("opendocsserver: serving %s on %s (feature config: %q)", *dir, *addr, *configPath)
	log.Fatal(http.ListenAndServe(*addr, featureserver.NewHandler(*dir, cfg)))
}

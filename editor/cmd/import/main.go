// Command import is a native CLI for task #171's own document-import
// pipeline (editor/docximport -> export.Snapshot ->
// model.Document.ImportSnapshot) -- both of those are plain,
// no-build-tag Go, so this needs neither a browser nor the WASM
// runtime docximport_wire.go's own importDocxFile does to drive them,
// just a second entry point onto the identical pipeline (the same
// "thin main over a real package" shape editor/cmd/genindex already
// takes over editor/ui, see that command's own doc comment).
//
// Scoped today to whatever formats editor/docximport itself supports
// (.docx only, task #171's own real, documented scope limits) --
// formatFor below is where a second import format (a real Google
// Docs/Drive fetch path, still not started -- see docs/ROADMAP.md's
// own task #171 entry) becomes a second case, not a new tool.
//
// See docs/ROADMAP.md's own task #172 entry for the rest of that
// entry's scope not attempted here: moving a slow import (a future
// network-fetch-based one especially) to a real cancelable,
// progress-reporting long-running job. This command's own imports
// still run as a single synchronous call, the same footing
// importDocxFile's browser-side call already stands on -- the right
// scope for what .docx parsing alone needs.
package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/elaous/opendocs/editor/docximport"
	"github.com/elaous/opendocs/editor/export"
	"github.com/elaous/opendocs/editor/model"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "import:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	out := fs.String("out", "", "write the imported document's OnDesign-native JSON here (default: stdout)")
	remote := fs.String("remote", "", "PUT the imported document straight to a docstore server at this base URL (e.g. http://localhost:8090) instead of writing it out")
	docID := fs.String("docid", "", "document ID to use with -remote (default: a fresh generated one)")
	pageSize := fs.String("page-size", "letter", `page size for the new document: "letter" or "a4"`)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: import [flags] <file>")
	}
	if *out != "" && *remote != "" {
		return fmt.Errorf("-out and -remote are mutually exclusive -- pick one destination")
	}

	path := fs.Arg(0)
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	snap, err := formatFor(path, data)
	if err != nil {
		return err
	}

	d := model.NewDocumentWithReplica(newReplicaID())
	d.SetPageSize(*pageSize)
	d.ImportSnapshot(snap)
	marshaled, err := model.MarshalDocument(d)
	if err != nil {
		return fmt.Errorf("marshaling imported document: %w", err)
	}

	if *remote != "" {
		id := *docID
		if id == "" {
			id = model.NewDocumentID()
		}
		if err := putRemote(*remote, id, marshaled); err != nil {
			return err
		}
		_, err := fmt.Fprintln(stdout, id)
		return err
	}
	if *out == "" {
		_, err := fmt.Fprintln(stdout, marshaled)
		return err
	}
	return os.WriteFile(*out, []byte(marshaled), 0644)
}

// formatFor picks editor/docximport's own parser by path's extension
// -- the one dispatch point a second supported import format needs to
// extend, per this command's own doc comment above.
func formatFor(path string, data []byte) (export.Snapshot, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".docx":
		return docximport.FromBytes(data)
	default:
		return export.Snapshot{}, fmt.Errorf("unsupported file extension %q (only .docx is supported today)", filepath.Ext(path))
	}
}

// putRemote saves marshaled under id to a docstore server at
// baseURL -- docstore.Server's own PUT /docs/{id} route (server.go,
// gojiberry/docstore), the exact same request editor/storage's
// browser-only RemoteAdapter.Save makes from inside a running editor
// session. A plain net/http call, not a reuse of RemoteAdapter itself,
// since that type is built on gojiberry/domrt/browser's Fetch and
// only ever compiles under GOOS=js -- this command is a native
// binary, so it needs its own client, not a wasm-only one.
func putRemote(baseURL, id, marshaled string) error {
	url := strings.TrimSuffix(baseURL, "/") + "/docs/" + id
	req, err := http.NewRequest(http.MethodPut, url, strings.NewReader(marshaled))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("PUT %s: %w", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("PUT %s: %s: %s", url, resp.Status, strings.TrimSpace(string(body)))
	}
	return nil
}

// newReplicaID mirrors main.gox.go's own wasm-only newReplicaID --
// duplicated rather than shared since that one lives behind a
// //go:build js && wasm file this native binary can't import, and
// it's a one-line random-ID generator, not worth promoting into
// model just to share it with a single other caller.
func newReplicaID() string {
	return "r" + strconv.FormatInt(rand.Int63(), 36)
}

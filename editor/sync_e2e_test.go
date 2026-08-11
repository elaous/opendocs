//go:build e2e

package editor

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/elaous/gojiberry/crdt"
	"github.com/elaous/gojiberry/syncserver"
)

// TestSyncEndToEnd builds the WASM client (reusing TestEditorEndToEnd's
// own build), serves it over a real HTTP server, and runs a real
// gojiberry/syncserver relay (MergeCharCRDT -- see Config.Strategy's
// doc comment for why the strategy must match what the client uses)
// over a second HTTP server -- then drives e2e/verify_sync.ts, which
// opens *two separate, storage-isolated* browser contexts on the same
// editor URL with the same ?sync= param and confirms an edit in one
// genuinely appears in the other purely via the sync relay, not
// shared browser storage. Skips (doesn't fail) under the same
// conditions as TestEditorEndToEnd.
func TestSyncEndToEnd(t *testing.T) {
	t.Parallel()
	bunPath, chromiumPath := requirePlaywright(t)

	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	fileSrv := httptest.NewServer(http.FileServer(http.Dir(".")))
	defer fileSrv.Close()
	filePort := fileSrv.URL[strings.LastIndex(fileSrv.URL, ":")+1:]

	relay := syncserver.NewServer(syncserver.Config{Region: "test", Strategy: crdt.MergeCharCRDT})
	syncSrv := httptest.NewServer(relay.Handler())
	defer syncSrv.Close()

	cmd := exec.Command(bunPath, "e2e/verify_sync.ts")
	cmd.Env = append(os.Environ(),
		"PORT="+filePort,
		"SYNC_URL="+syncSrv.URL,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
	)
	out, err := cmd.CombinedOutput()
	t.Logf("verify_sync.ts output:\n%s", out)
	if err != nil {
		t.Fatalf("e2e/verify_sync.ts failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("e2e/verify_sync.ts did not report success")
	}
}

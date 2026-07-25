// Package electron holds task #175's own end-to-end coverage for the
// Electron desktop shell (main.js) -- launching the real, unmodified
// main.wasm/index.html bundle inside an actual Electron app via
// Playwright's own Electron-application support (`playwright._electron`),
// the same "drive the real thing, don't just check files exist" bar
// every other e2e test in this repo holds itself to.
//
// Runs its own driver script (e2e/verify_electron.ts) under plain
// node, not bun (every other e2e script in this repo's own
// convention -- see editor_test.go): Playwright's `_electron` support
// attaches by reading the launched Electron process's own stderr line
// by line (waiting for its own "Debugger listening on ws://..."/
// "DevTools listening on ws://..." startup announcements), and that
// wait hung indefinitely every time it was tried under bun's own
// child_process stdio implementation -- the exact same script,
// unchanged, works first try under node. bun's chromium.launch() path
// (every other e2e script here) never hits this: it talks to its own
// bundled browser over a dedicated pipe/websocket transport, not
// Node's readline-over-stderr.
package electron

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestElectronEndToEnd builds the WASM client (if it isn't already
// built -- editor's own `go test`/`make wasm` normally does this),
// then drives e2e/verify_electron.ts under Xvfb (this repo's dev
// sandbox has no real display) to launch the actual Electron app
// (main.js), type into the real canvas-rendered editor running inside
// it, and assert the typed text lands in #doc-state -- the same round
// trip testkit.ts's own launchEditor-based scripts assert against a
// plain browser tab, just through Electron's own app shell instead.
// Skips (doesn't fail) when node, xvfb-run, or either node_modules
// install this test depends on aren't available, mirroring every
// other e2e test's own posture in this repo.
func TestElectronEndToEnd(t *testing.T) {
	nodePath, xvfbRunPath := requireElectronInfra(t)

	editorDir, err := filepath.Abs("../editor")
	if err != nil {
		t.Fatalf("resolving ../editor: %v", err)
	}
	if err := buildWASM(t, editorDir); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}

	cmd := exec.Command(xvfbRunPath, "-a", nodePath, "e2e/verify_electron.ts")
	cmd.Env = os.Environ()
	out, err := cmd.CombinedOutput()
	t.Logf("verify_electron.ts output:\n%s", out)
	if err != nil {
		t.Fatalf("verify_electron.ts failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("verify_electron.ts did not report success")
	}
}

// requireElectronInfra skips the calling test when node, xvfb-run,
// electron/node_modules/electron (`npm install` in electron/), or
// electron/e2e/node_modules/playwright (`npm install` in
// electron/e2e/) aren't available.
func requireElectronInfra(t *testing.T) (nodePath, xvfbRunPath string) {
	t.Helper()
	var err error
	nodePath, err = exec.LookPath("node")
	if err != nil {
		t.Skip("node not found on PATH")
	}
	xvfbRunPath, err = exec.LookPath("xvfb-run")
	if err != nil {
		t.Skip("xvfb-run not found on PATH")
	}
	if _, err := os.Stat("node_modules/electron"); err != nil {
		t.Skipf("electron not installed in node_modules -- run `npm install` in electron: %v", err)
	}
	if _, err := os.Stat("e2e/node_modules/playwright"); err != nil {
		t.Skipf("playwright not installed in e2e/node_modules -- run `npm install` in electron/e2e: %v", err)
	}
	return nodePath, xvfbRunPath
}

// buildWASM cross-compiles editor/cmd/ondesign into editor/main.wasm
// if it isn't already built -- the same build editor_test.go's own
// buildWASM performs, duplicated rather than shared since it's this
// package's only user of it and importing an internal test helper
// across packages isn't possible in Go.
func buildWASM(t *testing.T, editorDir string) error {
	t.Helper()
	wasmPath := filepath.Join(editorDir, "main.wasm")
	if _, err := os.Stat(wasmPath); err == nil {
		return nil
	}
	cmd := exec.Command("go", "build", "-o", "main.wasm", "./cmd/ondesign")
	cmd.Dir = editorDir
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Logf("go build output:\n%s", out)
		return err
	}
	return nil
}

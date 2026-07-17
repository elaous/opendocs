package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// editorE2EScripts is the set of independent, parallel-runnable
// scripts a plain verify.js once was, split (per family: core
// editing/formatting, layout/pagination, toolbar-state/persistence)
// so `go test`'s own -parallel budget can run them concurrently
// instead of one ~2000-line, ~4-minute script end to end serially --
// see e2e/testkit.js's own doc comment for the shared helpers this
// split leans on. Each subtest launches its own headless Chromium
// instance against the one shared main.wasm/HTTP server this test
// builds/serves once for all of them.
var editorE2EScripts = []string{
	"e2e/verify_editing.js",
	"e2e/verify_layout.js",
	"e2e/verify_toolbar_state.js",
	"e2e/verify_export.js",
	"e2e/verify_docmanager.js",
}

// TestEditorEndToEnd builds the WASM client, serves this directory
// over a real HTTP server, and runs each of editorE2EScripts against
// it -- in parallel, as subtests -- through a real headless Chromium
// (via Playwright) each: driving the actual canvas-rendered editor
// through real keyboard/mouse/wheel input and asserting on
// #doc-state, since there's no DOM text to read a canvas-rendered
// document's content back from any other way. Skips (doesn't fail)
// when node, the playwright module, or the chromium executable aren't
// available, mirroring gojiberry/examples/canvas-editor-app's own
// test.
func TestEditorEndToEnd(t *testing.T) {
	requirePlaywright(t)

	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	srv := httptest.NewServer(http.FileServer(http.Dir(".")))
	// t.Cleanup, not a plain defer: a subtest that calls t.Parallel()
	// pauses and hands control straight back to this function, which
	// then immediately falls through to its own end -- a defer here
	// would fire (closing srv) right then, before any paused parallel
	// subtest actually resumes and tries to connect to it. t.Cleanup
	// registered on the parent *testing.T runs only after every one of
	// its subtests (including paused parallel ones) has truly finished.
	t.Cleanup(func() { srv.Close() })
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]

	for _, script := range editorE2EScripts {
		script := script
		t.Run(script, func(t *testing.T) {
			t.Parallel()
			// requirePlaywright's own skip/fatal calls are safe to
			// re-run per subtest (idempotent lookups, no shared
			// mutation) and keep each subtest's skip reasoning
			// self-contained.
			nodePath, nodePathEnv, chromiumPath := requirePlaywright(t)
			cmd := exec.Command(nodePath, script)
			cmd.Env = append(os.Environ(),
				"NODE_PATH="+nodePathEnv,
				"PORT="+port,
				"PLAYWRIGHT_CHROMIUM="+chromiumPath,
			)
			out, err := cmd.CombinedOutput()
			t.Logf("%s output:\n%s", script, out)
			if err != nil {
				t.Fatalf("%s failed: %v", script, err)
			}
			if !strings.Contains(string(out), "ALL CHECKS PASSED") {
				t.Fatalf("%s did not report success", script)
			}
		})
	}
}

// requirePlaywright skips the calling test (rather than failing it)
// when node, the playwright module, or the chromium executable aren't
// available, mirroring gojiberry/examples/canvas-editor-app's own
// test -- shared by every Playwright-driven e2e test in this package,
// since the preamble is identical regardless of which .js script or
// scenario the caller goes on to run.
func requirePlaywright(t *testing.T) (nodePath, nodePathEnv, chromiumPath string) {
	t.Helper()
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not found on PATH")
	}

	chromiumPath = os.Getenv("PLAYWRIGHT_CHROMIUM")
	if chromiumPath == "" {
		chromiumPath = "/opt/pw-browsers/chromium"
	}
	if _, err := os.Stat(chromiumPath); err != nil {
		t.Skipf("no chromium executable at %s: %v", chromiumPath, err)
	}

	npmRoot, err := exec.Command("npm", "root", "-g").Output()
	if err != nil {
		t.Skipf("npm root -g failed: %v", err)
	}
	nodePathEnv = strings.TrimSpace(string(npmRoot))
	probe := exec.Command(nodePath, "-e", "require('playwright')")
	probe.Env = append(os.Environ(), "NODE_PATH="+nodePathEnv)
	if out, err := probe.CombinedOutput(); err != nil {
		t.Skipf("playwright module not resolvable (NODE_PATH=%s): %v\n%s", nodePathEnv, err, out)
	}
	return nodePath, nodePathEnv, chromiumPath
}

// wasmBuildOnce/wasmBuildErr and wasmExecJSOnce/wasmExecJSErr guard
// buildWASM/ensureWasmExecJS so the actual build/copy work happens at
// most once per test binary run, however many of this package's own
// e2e Test functions (TestEditorEndToEnd, TestFontPickerEndToEnd,
// TestSpecialCharPickerFontBrowseEndToEnd) call them -- each still
// calls buildWASM/ensureWasmExecJS itself, since a test file shouldn't
// have to know whether some other file's test already did, but with
// `go test`'s own top-level tests (and now TestEditorEndToEnd's own
// subtests) able to run in parallel via t.Parallel(), two of them
// racing to `go build -o main.wasm .` at once would otherwise risk one
// truncating the file mid-read by an httptest server already serving
// it to a live browser page.
var (
	wasmBuildOnce sync.Once
	wasmBuildErr  error

	wasmExecJSOnce sync.Once
	wasmExecJSErr  error
)

// buildWASM cross-compiles this package for GOOS=js GOARCH=wasm into
// main.wasm, the same build a real `make wasm` performs.
func buildWASM(t *testing.T) error {
	t.Helper()
	wasmBuildOnce.Do(func() {
		cmd := exec.Command("go", "build", "-o", "main.wasm", ".")
		cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("go build output:\n%s", out)
		}
		wasmBuildErr = err
	})
	return wasmBuildErr
}

// ensureWasmExecJS copies the Go toolchain's own wasm_exec.js next to
// main.wasm if it isn't already there.
func ensureWasmExecJS(t *testing.T) error {
	t.Helper()
	wasmExecJSOnce.Do(func() {
		if _, err := os.Stat("wasm_exec.js"); err == nil {
			return
		}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			wasmExecJSErr = err
			return
		}
		src := filepath.Join(strings.TrimSpace(string(out)), "lib", "wasm", "wasm_exec.js")
		data, err := os.ReadFile(src)
		if err != nil {
			wasmExecJSErr = err
			return
		}
		wasmExecJSErr = os.WriteFile("wasm_exec.js", data, 0o644)
	})
	return wasmExecJSErr
}

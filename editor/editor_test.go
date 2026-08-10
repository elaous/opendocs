package editor

import (
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// init registers .css's own MIME type explicitly, overriding whatever
// (if anything) this host's own /etc/mime.types provides -- every one
// of this package's own e2e tests serves index.html plus its sibling
// fonts.css/style.css through a plain httptest.NewServer(http.
// FileServer(http.Dir("."))), which asks Go's mime package for each
// file's own Content-Type by extension. That package's own OS-specific
// initMime loads whichever system mime.types file(s) it finds (Unix
// only, and only if present at all) *instead of* a hardcoded built-in
// table, so a sufficiently minimal host's own mime.types could
// genuinely lack a .css entry -- http.FileServer would then fall back
// to content-sniffing, read plain CSS text, and serve it as
// "text/plain", which every modern browser's own strict MIME-type
// checking refuses to apply as a stylesheet at all. Defensive, not a
// fix for a failure actually traced to this cause here (this
// package's own e2e failures after fonts.css/style.css were
// introduced turned out to be a *different* bug, buildWASMVariant's
// own curated file-copy list not yet including them at all -- a plain
// 404, whose own response body also happens to read "text/plain",
// looking deceptively similar) -- kept anyway since it's a real,
// possible gap and costs nothing to close. mime.AddExtensionType is
// idempotent and safe to call unconditionally.
func init() {
	_ = mime.AddExtensionType(".css", "text/css; charset=utf-8")
}

// editorE2EScripts is the set of independent, parallel-runnable
// scripts a plain verify.js once was, split (per family: core
// editing/formatting, layout/pagination, toolbar-state/persistence)
// so `go test`'s own -parallel budget can run them concurrently
// instead of one ~2000-line, ~4-minute script end to end serially --
// see e2e/testkit.ts's own doc comment for the shared helpers this
// split leans on. Each subtest launches its own headless Chromium
// instance against the one shared main.wasm/HTTP server this test
// builds/serves once for all of them.
var editorE2EScripts = []string{
	"e2e/verify_editing.ts",
	"e2e/verify_layout.ts",
	"e2e/verify_toolbar_state.ts",
	"e2e/verify_export.ts",
	"e2e/verify_docmanager.ts",
	"e2e/verify_versions.ts",
	"e2e/verify_formfields.ts",
	"e2e/verify_signing.ts",
	"e2e/verify_canvascontextmenu.ts",
	"e2e/verify_spellcheck.ts",
	"e2e/verify_grammarcheck.ts",
	"e2e/verify_hyphenation.ts",
	"e2e/verify_tables.ts",
	"e2e/verify_comments.ts",
	"e2e/verify_background.ts",
	"e2e/verify_tags.ts",
	"e2e/verify_pageelements.ts",
	"e2e/verify_margins.ts",
	"e2e/verify_identity.ts",
	"e2e/verify_share.ts",
	"e2e/verify_collaborators.ts",
	"e2e/verify_keybindings.ts",
	"e2e/verify_guard.ts",
	"e2e/verify_toc.ts",
	"e2e/verify_a11y.ts",
	"e2e/verify_print.ts",
	"e2e/verify_spellgrammarv2.ts",
	"e2e/verify_templates.ts",
	"e2e/verify_snippets.ts",
	"e2e/verify_pluginexamples.ts",
	"e2e/verify_i18n_ui.ts",
	"e2e/verify_i18n.ts",
	"e2e/verify_voiceover.ts",
	"e2e/verify_dictation.ts",
	"e2e/verify_saveerror.ts",
	"e2e/verify_fetchtimeout.ts",
	"e2e/verify_selfhostedfonts.ts",
	"e2e/verify_storagequota.ts",
	"e2e/verify_telemetry.ts",
	"e2e/verify_braille.ts",
	"e2e/verify_debuglog.ts",
}

// TestEditorEndToEnd builds the WASM client, serves this directory
// over a real HTTP server, and runs each of editorE2EScripts against
// it -- in parallel, as subtests -- through a real headless Chromium
// (via Playwright) each: driving the actual canvas-rendered editor
// through real keyboard/mouse/wheel input and asserting on
// #doc-state, since there's no DOM text to read a canvas-rendered
// document's content back from any other way. Skips (doesn't fail)
// when bun, the playwright module, or the chromium executable aren't
// available, mirroring gojiberry/examples/canvas-editor-app's own
// test.
//
// Deliberately NOT t.Parallel() at this, its own top level (only its
// subtests are), and deliberately no concurrency cap on top of that
// either. Both were tried: declaring this test parallel too (so its
// five subtests and the three sibling top-level tests below all
// launch their own Chromium process at once, eight total), and a
// runtime.NumCPU()-sized semaphore on top of that. Neither measured
// faster than this plain two-phase version (this test's five subtests
// running together, then the three sibling top-level tests running
// together once this whole test -- including its own paused parallel
// subtests -- finishes) on this package's own 4-core sandbox --
// repeat runs of all three variants landed in the same rough 150-185s
// band with no variant consistently ahead, and later runs trended
// slower regardless of which variant was under test, pointing at
// cumulative load on the sandbox itself (eight real Chromium processes
// per run, run repeatedly back to back) rather than a real per-variant
// difference worth trusting to the second. What IS clear: none of the
// more-parallel variants was a clear win, and the plain two-phase
// shape is at least as good and simpler to reason about, so it's what
// stayed. Re-measure on quieter/idle, genuinely multi-core hardware
// before trying this again -- don't trust a single sandbox run either
// way. Reusing one already-launched Chromium instance across several
// pages was separately measured in isolation (not under full suite
// load) at only ~500ms saved per four pages versus launching
// separately -- real, but small next to any one script's own 15-125s
// runtime, since the actual bottleneck is CPU-bound rendering/
// interaction work inside each page, which a shared top-level browser
// process doesn't reduce. See ROADMAP.md's own "Further test-runtime
// improvements" entry for the fuller writeup, including why an actual
// shared-instance-across-processes approach (`chromium.connect()`) was
// ruled out entirely (hangs under bun) rather than just deprioritized.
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
			bunPath, chromiumPath := requirePlaywright(t)
			cmd := exec.Command(bunPath, script)
			cmd.Env = append(os.Environ(),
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

// playwrightProbeOnce/bunExePath/chromiumExePath/playwrightSkipReason
// cache requirePlaywright's own availability check across every call
// in this test binary run (up to eight, one per e2e Test
// function/subtest) behind a single sync.Once, rather than
// re-shelling out to check each time -- the previous node-based
// version re-ran `npm root -g` plus a `node -e "require('playwright')"`
// probe subprocess on every single call (~500ms combined), purely to
// resolve a *global* npm install; bun resolves the e2e/node_modules
// installed by `bun install` (see e2e/package.json) via ordinary
// same-directory module resolution, so the whole check collapses to a
// couple of os.Stat calls, cached once.
var (
	playwrightProbeOnce  sync.Once
	bunExePath           string
	chromiumExePath      string
	playwrightSkipReason string
)

// requirePlaywright skips the calling test (rather than failing it)
// when bun, its locally-installed playwright module (e2e/node_modules,
// via `bun install` run once in e2e/ -- see e2e/package.json), or the
// chromium executable aren't available, mirroring
// gojiberry/examples/canvas-editor-app's own test -- shared by every
// Playwright-driven e2e test in this package, since the preamble is
// identical regardless of which .ts script or scenario the caller goes
// on to run.
func requirePlaywright(t *testing.T) (bunPath, chromiumPath string) {
	t.Helper()
	playwrightProbeOnce.Do(func() {
		var err error
		bunExePath, err = exec.LookPath("bun")
		if err != nil {
			playwrightSkipReason = "bun not found on PATH"
			return
		}

		chromiumExePath = os.Getenv("PLAYWRIGHT_CHROMIUM")
		if chromiumExePath == "" {
			chromiumExePath = "/opt/pw-browsers/chromium"
		}
		if _, err := os.Stat(chromiumExePath); err != nil {
			playwrightSkipReason = fmt.Sprintf("no chromium executable at %s: %v", chromiumExePath, err)
			return
		}

		if _, err := os.Stat("e2e/node_modules/playwright"); err != nil {
			playwrightSkipReason = fmt.Sprintf("playwright not installed in e2e/node_modules -- run `bun install` in editor/e2e: %v", err)
			return
		}
	})
	if playwrightSkipReason != "" {
		t.Skip(playwrightSkipReason)
	}
	return bunExePath, chromiumExePath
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
// racing to `go build -o main.wasm ./cmd/ondesign` at once would otherwise risk one
// truncating the file mid-read by an httptest server already serving
// it to a live browser page.
var (
	wasmBuildOnce sync.Once
	wasmBuildErr  error

	wasmExecJSOnce sync.Once
	wasmExecJSErr  error
)

// buildWASM cross-compiles cmd/ondesign (the thin package main shim
// over this package) for GOOS=js GOARCH=wasm into main.wasm, the same
// build a real `make wasm` performs.
func buildWASM(t *testing.T) error {
	t.Helper()
	wasmBuildOnce.Do(func() {
		cmd := exec.Command("go", "build", "-o", "main.wasm", "./cmd/ondesign")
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

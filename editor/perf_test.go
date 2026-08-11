//go:build e2e

// perf_test.go: a memory-growth benchmark driven by
// e2e/perf_memory.ts -- see that file's own doc comment for why this
// has to drive a real browser rather than being computed natively.
// Mirrors gojiberry/examples/domrt-bench/bench_test.go's own shape
// (build wasm, serve it over httptest, spawn a companion e2e script,
// parse a "RESULT:<float>" trailer line, report via b.ReportMetric)
// but reports bytes of JS heap growth per iteration instead of
// ns/op, and reuses this package's own bun+PORT+PLAYWRIGHT_CHROMIUM
// e2e convention (see editor_test.go) rather than domrt-bench's
// node+NODE_PATH one.
//
// Run via `go test -run '^$' -bench=BenchmarkMemoryGrowth
// -benchtime=1x .` -- `-run '^$'` matters here specifically because,
// unlike domrt-bench's own package (which has no other tests), this
// package's TestEditorEndToEnd and friends take several minutes on
// their own; `go test -bench=...` alone still runs every Test function
// too unless told not to.
package editor

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
)

// perfIterations is how many clear/type/undo/clear cycles
// e2e/perf_memory.ts runs -- large enough that per-iteration
// browser/GC sampling noise averages out over the growth curve, small
// enough that one run stays in the tens-of-seconds range.
const perfIterations = 300

// perfSampleEvery is how many iterations pass between heap samples --
// sampling throughout the run (not just start/end) shows the *shape*
// of any growth (flat and GC'd vs. steadily linear), not just its net
// total.
const perfSampleEvery = 10

// BenchmarkMemoryGrowth reports average per-iteration JS heap growth
// (bytes) over perfIterations realistic edit/undo/clear cycles -- see
// e2e/perf_memory.ts for the actual browser-side script and
// ROADMAP.md's own "Performance/memory-leak testing" entry for the
// risk surfaces this is meant to catch (unreleased js.Func/
// addEventListener handlers, an unbounded undo/version-history stack,
// panel open/close handler leaks). Not part of `go test ./...`'s
// default run: Go's testing package only executes Benchmark functions
// when -bench matches, same as domrt-bench's own BenchmarkPatch*
// functions in gojiberry.
func BenchmarkMemoryGrowth(b *testing.B) {
	bunPath, chromiumPath := requirePlaywrightForBench(b)

	cmd := exec.Command("go", "build", "-o", "main.wasm", "./cmd/ondesign")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := cmd.CombinedOutput(); err != nil {
		b.Fatalf("building main.wasm: %v\n%s", err, out)
	}
	if err := ensureWasmExecJSForBench(b); err != nil {
		b.Fatalf("staging wasm_exec.js: %v", err)
	}

	srv := httptest.NewServer(http.FileServer(http.Dir(".")))
	defer srv.Close()
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]

	b.ResetTimer()
	perfCmd := exec.Command(bunPath, "e2e/perf_memory.ts")
	perfCmd.Env = append(os.Environ(),
		"PORT="+port,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
		"PERF_ITERATIONS="+strconv.Itoa(perfIterations),
		"PERF_SAMPLE_EVERY="+strconv.Itoa(perfSampleEvery),
	)
	out, err := perfCmd.CombinedOutput()
	b.StopTimer()
	b.Logf("e2e/perf_memory.ts output:\n%s", out)
	if err != nil {
		b.Fatalf("e2e/perf_memory.ts failed: %v", err)
	}

	growth, err := parseResultFloat(string(out))
	if err != nil {
		b.Fatalf("parsing e2e/perf_memory.ts output: %v", err)
	}
	b.ReportMetric(growth, "bytes/iter")
}

// parseResultFloat extracts the float64 off perf_memory.ts's own
// "RESULT:<float>" trailer line -- the same convention as gojiberry's
// domrt-bench/bench_test.go own parseResultNs.
func parseResultFloat(output string) (float64, error) {
	for _, line := range strings.Split(strings.TrimSpace(output), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(line), "RESULT:"); ok {
			return strconv.ParseFloat(v, 64)
		}
	}
	return 0, fmt.Errorf("no RESULT: line found")
}

// ensureWasmExecJS reuses editor_test.go's own copy (Once-cached
// there, harmless to call again here since it's a no-op once
// wasm_exec.js already exists on disk).
func ensureWasmExecJSForBench(b *testing.B) error {
	b.Helper()
	if _, err := os.Stat("wasm_exec.js"); err == nil {
		return nil
	}
	out, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return err
	}
	src := strings.TrimSpace(string(out)) + "/lib/wasm/wasm_exec.js"
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile("wasm_exec.js", data, 0o644)
}

// requirePlaywrightForBench mirrors editor_test.go's own
// requirePlaywright preflight (bun on PATH, a real chromium
// executable, the playwright module installed in e2e/node_modules)
// but skips the *benchmark*, not a test, when any of it is missing --
// b.Skip works the same way t.Skip does for a *testing.B. Not
// Once-cached like requirePlaywright: this benchmark is invoked on its
// own (via -bench), never alongside dozens of sibling subtests racing
// to resolve the same check.
func requirePlaywrightForBench(b *testing.B) (bunPath, chromiumPath string) {
	b.Helper()
	bunPath, err := exec.LookPath("bun")
	if err != nil {
		b.Skip("bun not found on PATH")
	}

	chromiumPath = os.Getenv("PLAYWRIGHT_CHROMIUM")
	if chromiumPath == "" {
		chromiumPath = "/opt/pw-browsers/chromium"
	}
	if _, err := os.Stat(chromiumPath); err != nil {
		b.Skipf("no chromium executable at %s: %v", chromiumPath, err)
	}

	if _, err := os.Stat("e2e/node_modules/playwright"); err != nil {
		b.Skipf("playwright not installed in e2e/node_modules -- run `bun install` in editor/e2e: %v", err)
	}
	return bunPath, chromiumPath
}

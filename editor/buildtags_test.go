//go:build test

package editor

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// buildtags_test.go covers task #181's own build-time feature config:
// a real Go build tag per excludable subsystem (ondesign_no_docx,
// ondesign_no_hyphenation), each paired with a matching stub file
// under the negated tag so cmd/ondesign never needs conditional logic
// of its own, the same "one file compiles in, a matching stub
// compiles out" shape task #170's own authgate.go established with
// ldflags-set build variables (buildWASMVariant, authgate_test.go),
// just via -tags here since the goal is excluding code from the
// binary entirely rather than gating behavior at runtime.
//
// These are plain compile checks, not full e2e runs: the flags are
// documented (this file's own doc comment, model/exportsnapshot_docx
// _stub.go, model/hyphenation_patterns_stub.go) with real measured
// main.wasm size deltas, and every stub is a small, pure function with
// no real behavioral branching worth a browser-driven test on top of
// the coverage its own case in exportAs/wireDocxImport already gets
// with the flag off. What a compile check does catch: a future change
// to the real implementation's own signature drifting out of sync
// with its stub, breaking a constrained build silently until someone
// actually tries it with the flag set.
func buildWASMTagged(t *testing.T, tags string) {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("go", "build", "-tags", tags, "-o", filepath.Join(dir, "main.wasm"), "./cmd/ondesign")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building main.wasm with -tags %q: %v\n%s", tags, err, out)
	}
}

func TestBuildTagsCompile(t *testing.T) {
	for _, tags := range []string{
		"ondesign_no_docx",
		"ondesign_no_hyphenation",
		"ondesign_no_docx ondesign_no_hyphenation",
	} {
		tags := tags
		t.Run(tags, func(t *testing.T) {
			t.Parallel()
			buildWASMTagged(t, tags)
		})
	}
}

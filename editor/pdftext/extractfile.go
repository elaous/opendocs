// extractfile.go is pdftext's own file-path, adapter-chain entry point
// -- used by the test suite (editor/export_cdp_test.go,
// editor/model/exportpdf_test.go) rather than pdfimport_wire.go's own
// in-app feature, which reads a picked File's bytes directly and calls
// ExtractBytes (pdftext.go) instead. Not guarded by a js/wasm build
// tag: os/exec itself compiles fine under GOOS=js (confirmed; nothing
// here is a real compile-time obstacle), it just can't fork a real
// process there -- PdftotextCLI would simply error out immediately if
// ever called from the wasm build, which nothing does. Keeping this tag
// off avoids excluding this file (and so undefined-symbol errors on
// ExtractFile/Adapters) from `golangci-lint`'s own GOOS=js pass over
// every package's test files, editor/model's included -- see
// editor/Makefile's own lint target for why that pass exists at all.
package pdftext

import (
	"fmt"
	"os/exec"
	"strings"
)

// Adapter extracts path's own plain text, or an error if it can't.
type Adapter func(path string) (string, error)

// Adapters is the ordered list ExtractFile tries, first success wins:
// DslipakPDF (pdftext.go's own default, no external binary needed) then
// PdftotextCLI (Poppler's CLI, a cross-check/fallback for whichever
// environment has poppler-utils installed and dslipak/pdf's own
// considerably simpler parser trips on).
var Adapters = []struct {
	Name string
	Fn   Adapter
}{
	{"dslipak/pdf", DslipakPDF},
	{"pdftotext", PdftotextCLI},
}

// PdftotextCLI shells out to Poppler's own pdftotext -layout --
// Adapters' second option, tried only if DslipakPDF itself errors (a
// $PATH miss for the pdftotext binary is exactly that kind of error,
// and is expected -- see ExtractFile's own doc comment).
func PdftotextCLI(path string) (string, error) {
	out, err := exec.Command("pdftotext", "-layout", path, "-").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// ExtractFile runs Adapters in order against path, returning the first
// one's successful output. Fails only if every adapter itself errored
// out -- DslipakPDF never needs a $PATH lookup and is expected to
// always succeed first; PdftotextCLI's own "executable file not found"
// is a normal, silently-tolerated outcome in any environment without
// poppler-utils installed, not a failure worth surfacing on its own.
func ExtractFile(path string) (string, error) {
	var errs []string
	for _, a := range Adapters {
		text, err := a.Fn(path)
		if err == nil {
			return text, nil
		}
		errs = append(errs, fmt.Sprintf("%s: %v", a.Name, err))
	}
	return "", fmt.Errorf("every PDF text adapter failed: %s", strings.Join(errs, "; "))
}

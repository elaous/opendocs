// Package pdftext extracts a PDF file's own plain text via an
// adapter-pattern chain: dslipak/pdf (github.com/dslipak/pdf, a
// pure-Go, BSD-3-Clause-licensed fork of Russ Cox's rsc.io/pdf) as the
// default, always-available backend, with pdftotext (Poppler's own
// CLI) kept as a cross-check/fallback option for whichever environment
// has poppler-utils installed and dslipak/pdf's own considerably
// simpler parser trips on. Native-Go only -- exec.Command has no
// js/wasm equivalent, and dslipak/pdf itself has no reason to run
// inside the editor's own wasm build either, since nothing in the app
// reads a PDF back in (only editor/export writes one out via gopdf) --
// this package exists for editor/export_cdp_test.go's own PDF-export
// round-trip check (verify_export.ts's own pdftotext assertion) to
// import, not for main.gox's own Main() to ever reach.
package pdftext

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/dslipak/pdf"
)

// Adapter extracts path's own plain text, or an error if it can't.
type Adapter func(path string) (string, error)

// Adapters is the ordered list Extract tries, first success wins.
var Adapters = []struct {
	Name string
	Fn   Adapter
}{
	{"dslipak/pdf", DslipakPDF},
	{"pdftotext", PdftotextCLI},
}

// DslipakPDF is Adapters' own default: opens path via dslipak/pdf's
// Reader and concatenates every page's own GetPlainText output. Unlike
// PdftotextCLI's own -layout flag, dslipak/pdf's parser doesn't
// reconstruct inter-glyph whitespace from PDF positioning data -- a
// bullet glyph immediately followed by a word (no literal space
// character between them in the PDF's own content stream) comes back
// with no space, where PdftotextCLI's own -layout pass would insert
// one. Callers matching exact substrings across both adapters need to
// account for that gap themselves (see export_cdp_test.go's own
// comment on its own bullet-item assertion).
func DslipakPDF(path string) (string, error) {
	r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	var buf strings.Builder
	for i := 1; i <= r.NumPage(); i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			return "", fmt.Errorf("page %d: %w", i, err)
		}
		buf.WriteString(text)
	}
	return buf.String(), nil
}

// PdftotextCLI shells out to Poppler's own pdftotext -layout -- Adapters'
// second option, tried only if DslipakPDF itself errors (a $PATH miss
// for the pdftotext binary is exactly that kind of error, and is
// expected -- see Extract's own doc comment).
func PdftotextCLI(path string) (string, error) {
	out, err := exec.Command("pdftotext", "-layout", path, "-").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// Extract runs Adapters in order against path, returning the first
// one's successful output. Fails only if every adapter itself errored
// out -- DslipakPDF never needs a $PATH lookup and is expected to
// always succeed first; PdftotextCLI's own "executable file not found"
// is a normal, silently-tolerated outcome in any environment without
// poppler-utils installed, not a failure worth surfacing on its own.
func Extract(path string) (string, error) {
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

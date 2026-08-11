// Package pdftext extracts a PDF's own plain text. ExtractBytes and
// ExtractPagesBytes (this file) are the package's wasm-safe entry
// points: pure Go, in-memory, no external binary or filesystem access
// -- dslipak/pdf (github.com/dslipak/pdf, a BSD-3-Clause-licensed fork
// of Russ Cox's rsc.io/pdf) parses PDF bytes directly out of a
// bytes.Reader. This is what pdfimport_wire.go's own Import PDF…
// feature calls from inside the editor's wasm build, and what
// extractfile.go's own adapter chain (ExtractFile's second option,
// pdftotext -- Poppler's CLI, a cross-check where installed) is
// layered on top of for the test suite's own use.
package pdftext

import (
	"bytes"
	"fmt"

	"github.com/dslipak/pdf"
)

// ExtractPagesBytes parses data (a whole PDF file's own bytes, already
// read into memory -- e.g. via a browser File's ReadAsArrayBuffer) and
// returns each page's own plain text, in order. dslipak/pdf's parser
// doesn't reconstruct inter-glyph whitespace from PDF positioning data
// the way Poppler's pdftotext -layout does -- a bullet glyph
// immediately followed by a word (no literal space character between
// them in the PDF's own content stream) comes back with no space in
// between. Callers matching exact substrings, or wanting readable
// prose out of pdfimport_wire.go's own Import PDF… feature, need to
// account for that gap themselves.
func ExtractPagesBytes(data []byte) ([]string, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	return extractPages(r)
}

// ExtractBytes is ExtractPagesBytes with every page's own text
// concatenated into one string.
func ExtractBytes(data []byte) (string, error) {
	pages, err := ExtractPagesBytes(data)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	for _, p := range pages {
		buf.WriteString(p)
	}
	return buf.String(), nil
}

// DslipakPDF opens path directly (os.Open, so native-only in practice,
// though nothing here is itself js/wasm-unsafe) and returns its
// concatenated plain text -- extractfile.go's own default adapter, and
// any native caller that already has a file path rather than bytes in
// hand.
func DslipakPDF(path string) (string, error) {
	r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	pages, err := extractPages(r)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	for _, p := range pages {
		buf.WriteString(p)
	}
	return buf.String(), nil
}

// extractPages walks every page in r, in order, collecting each one's
// own GetPlainText output -- the shared core ExtractPagesBytes/
// DslipakPDF both build on, whether r was opened from bytes or a file.
func extractPages(r *pdf.Reader) ([]string, error) {
	pages := make([]string, 0, r.NumPage())
	for i := 1; i <= r.NumPage(); i++ {
		page := r.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			return nil, fmt.Errorf("page %d: %w", i, err)
		}
		pages = append(pages, text)
	}
	return pages, nil
}

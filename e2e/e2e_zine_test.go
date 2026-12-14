//go:build e2e && !(js && wasm)

package e2e

import (
	"bytes"
	"strings"
	"testing"

	"github.com/elaous/gojiberry/e2etest"
)

func TestASaddleStitchBookletExportsAsAnImposedPDF(t *testing.T) {
	exportImposed(t, "pdf-saddle-stitch")
}

func TestAPerfectBoundBookExportsAsAnImposedPDF(t *testing.T) {
	exportImposed(t, "pdf-perfect-bound")
}

func TestAMiniZineExportsAsAnImposedPDF(t *testing.T) {
	exportImposed(t, "pdf-mini-zine")
}

func exportImposed(t *testing.T, format string) {
	t.Helper()
	d := e2etest.NewSite(t).Open(t, "?lang=en")
	importMarkdown(d, "# Zine\n\nFirst page words.", "First page words")

	d.Select("#gj-fidelity-format", format)
	d.WaitFor("the report", `document.querySelectorAll('.gj-fidelity-item').length > 0`)
	d.OK(d.Has(`.gj-fidelity-item[data-feature="page-size"][data-treatment="simplified"]`), d.Text("#gj-fidelity-list"))
	d.OK(strings.Contains(d.Text("#impose-note"), "not in reading order"), "the panel says what imposition changes: "+d.Text("#impose-note"))

	if format == "pdf-perfect-bound" {
		d.OK(strings.Contains(d.Text("#impose-note"), "signatures"), d.Text("#impose-note"))
	}

	if format == "pdf-mini-zine" {
		d.OK(strings.Contains(d.Text("#impose-note"), "slit"), d.Text("#impose-note"))
	}

	name, data := d.Download(func() { d.Click(`.gj-transfer-button[data-kind="export"][data-format="` + format + `"]`) })
	d.OK(strings.HasSuffix(name, ".pdf"), name)
	d.OK(bytes.HasPrefix(data, []byte("%PDF-")), "the file is a PDF")
	d.WaitFor("the message", `document.getElementById('transfer-message').textContent.startsWith('Exported')`)
	d.NoErrors()
}

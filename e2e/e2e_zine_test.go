//go:build e2e && !(js && wasm)

package e2e

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/elaous/gojiberry/e2etest"
	"github.com/elaous/opendocs/internal/zine"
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

func TestPrintOptionsGrowTheImposedSheet(t *testing.T) {
	d := e2etest.NewSite(t).Open(t, "?lang=en")
	importMarkdown(d, "# Zine\n\nFirst page words.", "First page words")
	d.Select("#gj-fidelity-format", "pdf")
	d.OK(!d.Has("#zine-options"), "a plain PDF has no print options")
	d.Select("#gj-fidelity-format", "pdf-saddle-stitch")
	d.WaitFor("the options", `!!document.getElementById('zine-options')`)
	export := `.gj-transfer-button[data-kind="export"][data-format="pdf-saddle-stitch"]`
	sheet := func() [2]float64 {
		_, data := d.Download(func() { d.Click(export) })
		sizes, err := zine.SheetSizes(data)
		d.OK(err == nil && len(sizes) == 2, "two sides of one sheet")
		return sizes[0]
	}
	plain := sheet()

	d.Fill("#zine-bleed", "3")
	d.Dispatch("#zine-bleed", "change")
	d.Fill("#zine-gutter", "6")
	d.Dispatch("#zine-gutter", "change")
	d.Click("#zine-marks input")
	marked := sheet()

	margin := 2 * (3 + 1 + 4) * 72 / 25.4 // bleed, mark gap and mark length, on both sides
	d.OK(math.Abs(marked[0]-plain[0]-margin) < 0.05 && math.Abs(marked[1]-plain[1]-margin) < 0.05, fmt.Sprint(plain, marked, margin))
	for _, v := range d.Axe("#zine-options", axeDisabled...) {
		t.Errorf("the print options: %s", v)
	}
	d.NoErrors()
}

func TestThePreviewShowsTheImposedSides(t *testing.T) {
	d := e2etest.NewSite(t).Open(t, "?lang=en")
	importMarkdown(d, "# Zine\n\nFirst page words.", "First page words")
	d.Select("#gj-fidelity-format", "pdf")
	d.OK(!d.Has("#zine-preview"), "a plain PDF has no preview")

	d.Select("#gj-fidelity-format", "pdf-saddle-stitch")
	d.WaitFor("the preview", `document.querySelectorAll('#zine-preview .gj-zine-side').length === 2`)
	d.OK(strings.Contains(d.Text("#zine-preview .gj-zine-caption"), "Side 1: pages blank, 1"), d.Text("#zine-preview"))
	d.Click("#zine-marks input")
	d.WaitFor("marks in the preview", `document.querySelectorAll('#zine-preview .gj-zine-side:first-child > div > div').length > 4`)
	for _, v := range d.Axe("#zine-preview", axeDisabled...) {
		t.Errorf("the preview: %s", v)
	}

	d.Select("#gj-fidelity-format", "pdf-mini-zine")
	d.WaitFor("one sheet", `document.querySelectorAll('#zine-preview .gj-zine-side').length === 1`)
	d.OK(strings.Contains(d.Text("#zine-preview .gj-zine-caption"), "(upside down)"), d.Text("#zine-preview"))
	d.NoErrors()
}

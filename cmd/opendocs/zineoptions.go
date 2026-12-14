//go:build js && wasm

package main

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/elaous/gojiberry/components"
	"github.com/elaous/opendocs/internal/zine"
	"github.com/elaous/xango"
)

// zineOptions are the print settings of the imposed PDF formats.
func zineOptions(u *ui, format string, renderUI func()) xango.Node {
	if _, ok := zine.LayoutOf(format); !ok {
		return xango.Text("")
	}
	number := func(id, label string, max float64, value *float64) xango.Node {
		return xango.El("label", []xango.Attr{xango.A("class", "gj-pagesetup-field")},
			xango.El("span", nil, xango.Text(label)),
			xango.El("input", []xango.Attr{xango.A("type", "number"), xango.A("id", id), xango.A("min", "0"),
				xango.A("max", strconv.FormatFloat(max, 'f', -1, 64)), xango.A("step", "0.5"),
				xango.A("value", strconv.FormatFloat(*value, 'f', -1, 64)),
				xango.On("change", func(e xango.Event) {
					v, err := strconv.ParseFloat(strings.TrimSpace(xango.EventValue[string](e)), 64)
					if err != nil {
						v = 0
					}
					*value = v
					u.zineOpts = u.zineOpts.Normalized()
					if el := js.Global().Get("document").Call("getElementById", id); el.Truthy() {
						el.Set("value", strconv.FormatFloat(*value, 'f', -1, 64))
					}
					renderUI()
				})}))
	}
	return xango.El("section", []xango.Attr{xango.A("class", "gj-zine-options"), xango.A("id", "zine-options"),
		xango.A("aria-label", T("zine.options", "Print options for the imposed PDF"))},
		xango.El("h3", nil, xango.Text(T("zine.options", "Print options for the imposed PDF"))),
		number("zine-bleed", T("zine.bleed", "Bleed (mm)"), zine.MaxBleedMM, &u.zineOpts.BleedMM),
		number("zine-gutter", T("zine.gutter", "Inner margin (mm)"), zine.MaxGutterMM, &u.zineOpts.GutterMM),
		xango.El("div", []xango.Attr{xango.A("id", "zine-marks")}, components.Checkbox(components.CheckboxProps{
			Label:    T("zine.marks", "Crop marks"),
			Checked:  u.zineOpts.CropMarks,
			OnChange: func(on bool) { u.zineOpts.CropMarks = on; renderUI() },
		})),
		xango.El("p", []xango.Attr{xango.A("class", "gj-print-help"), xango.A("style", "font-size:12px;margin:0.4em 0")},
			xango.Text(T("zine.help", "Bleed carries the page colour of the document's theme past the trim; with white paper there is nothing to carry. The inner margin keeps each page clear of its fold and shrinks the page to fit. Crop marks sit outside the bleed at the corners of the trimmed block."))))
}

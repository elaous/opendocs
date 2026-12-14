//go:build js && wasm

package main

import (
	"fmt"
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

// zinePreview draws the first imposed sides to scale.
func zinePreview(format string, o zine.Options, pages int, pageW, pageH float64) xango.Node {
	l, ok := zine.LayoutOf(format)
	if !ok {
		return xango.Text("")
	}
	// The page is in CSS pixels; the plan is in points.
	sides, total := zine.Preview(max(pages, 1), l, o, pageW*0.75, pageH*0.75)
	if len(sides) == 0 {
		return xango.Text("")
	}
	const width = 180.0
	pct := func(r zine.PercentRect, style string) string {
		return fmt.Sprintf("position:absolute;left:%.3f%%;top:%.3f%%;width:%.3f%%;height:%.3f%%;%s", r.X, r.Y, r.W, r.H, style)
	}
	var items []xango.Node
	for i, s := range sides {
		var kids []xango.Node
		kids = append(kids,
			xango.El("div", []xango.Attr{xango.A("style", pct(s.Bleed, "background:#d9e6f5"))}),
			xango.El("div", []xango.Attr{xango.A("style", pct(s.Trim, "background:#fff;outline:1px solid #777"))}))
		for _, b := range s.Boxes {
			style := "background:#f1f1f1;border:1px solid #999;box-sizing:border-box;display:flex;align-items:center;justify-content:center;color:#000;font:600 14px sans-serif;"
			if b.Turned {
				style += "transform:rotate(180deg);"
			}
			kids = append(kids, xango.El("div", []xango.Attr{xango.A("style", pct(b.Rect, style))}, xango.Text(strconv.Itoa(b.Page))))
		}
		for _, m := range s.Marks {
			kids = append(kids, xango.El("div", []xango.Attr{xango.A("style", pct(m, "background:#000;min-width:1px;min-height:1px"))}))
		}
		items = append(items, xango.El("li", []xango.Attr{xango.A("class", "gj-zine-side"), xango.A("style", "margin:0.6em 0;list-style:none")},
			xango.El("div", []xango.Attr{xango.A("aria-hidden", "true"),
				xango.A("style", fmt.Sprintf("position:relative;overflow:hidden;width:%.0fpx;height:%.0fpx", width, width*s.Aspect))}, kids...),
			xango.El("div", []xango.Attr{xango.A("class", "gj-zine-caption"), xango.A("style", "font-size:12px")},
				xango.Text(sideCaption(i+1, s.Side)))))
	}
	children := []xango.Node{
		xango.El("h3", nil, xango.Text(T("zine.preview", "Preview of the imposed PDF"))),
		xango.El("ol", []xango.Attr{xango.A("style", "padding:0;margin:0")}, items...),
	}
	if total > len(sides) {
		children = append(children, xango.El("p", []xango.Attr{xango.A("id", "zine-preview-more"), xango.A("style", "font-size:12px")},
			xango.Text(T("zine.previewMore", "Showing the first %d of %d sides.", len(sides), total))))
	}
	return xango.El("section", []xango.Attr{xango.A("class", "gj-zine-preview"), xango.A("id", "zine-preview"),
		xango.A("aria-label", T("zine.preview", "Preview of the imposed PDF"))}, children...)
}

// sideCaption lists the pages of a side in words.
func sideCaption(n int, s zine.Side) string {
	rows := make([][]string, s.Rows)
	turned := make([]bool, s.Rows)
	for _, c := range s.Cells {
		page := strconv.Itoa(c.Page)
		if c.Page == 0 {
			page = T("zine.blank", "blank")
		}
		rows[c.Row] = append(rows[c.Row], page)
		turned[c.Row] = c.Turned
	}
	var parts []string
	for r, pages := range rows {
		text := strings.Join(pages, ", ")
		if len(rows) == 2 {
			name := T("zine.row.top", "top row")
			if r == 1 {
				name = T("zine.row.bottom", "bottom row")
			}
			text = name + " " + text
		}
		if turned[r] {
			text += " " + T("zine.upsideDown", "(upside down)")
		}
		parts = append(parts, text)
	}
	return T("zine.side", "Side %d: pages", n) + " " + strings.Join(parts, "; ")
}

//go:build js && wasm && !experimental && !exp_forms

package main

import (
	"slices"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/components"
	"github.com/elaous/opendocs/internal/canvasdoc"
	"github.com/elaous/xango"
)

// Form fields are an experiment (build tag exp_forms, or experimental): without it the page has no Forms tab, no
// Insert > Form fields, and nothing draws or fills a field. A document that holds fields still keeps them, so saving it
// from a build with the tag loses nothing.

type formsHolder struct{}

type formsUI struct{ formsHolder }

func (fu *formsUI) reset() {}

func newFormsUI(*ui) *formsUI { return &formsUI{} }

func init() { sideTabs = slices.DeleteFunc(sideTabs, func(t string) bool { return t == "forms" }) }

// An empty text, not an empty Frag: a Frag with nothing in it upset the diff of the row of tabs and the focus on a tab was lost.
func formsTab(*ui, string, func()) xango.Node { return xango.Text("") }

// formsMenuItem is an item with nothing in it: withoutBlank drops it.
func (*formsUI) formsMenuItem(func() *canvas.TextFlow, func(), func()) components.MenuItem {
	return components.MenuItem{}
}

func (fu *formsUI) wireForms(*canvas.TextFlow, func(), func()) { fu.formsHolder = formsHolder{} }

func (*formsUI) formsPanel(*canvasdoc.State, func() *canvas.TextFlow, func(), func()) xango.Node {
	return xango.Frag()
}

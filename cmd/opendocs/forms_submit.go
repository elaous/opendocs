//go:build js && wasm && (experimental || (exp_forms && exp_forms_submit))

package main

import (
	"strings"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/docfile"
	"github.com/elaous/gojiberry/export"
	"github.com/elaous/gojiberry/transfer"
	"github.com/elaous/xango"
)

// Submitting is its own experiment (build tag exp_forms_submit, or experimental): a form is for filling in, printing,
// sharing or sending filled; naming an address a web form sends its answers to is not part of the default product.

// submitNodes is the address box and the button that saves the document as a web form.
func (fu *formsUI) submitNodes(fl *canvas.TextFlow, renderUI func()) []xango.Node {
	return []xango.Node{
		xango.El("label", nil, xango.Text(T("forms.submitTo", "Address for the answers of a web form (https or mailto)")),
			lineInput("forms-submit-to", T("forms.submitTo", "Address for the answers of a web form (https or mailto)"), fu.forms.submitTo, "https://", func(v string) { fu.forms.submitTo = strings.TrimSpace(v) })),
		btn("forms-webform", T("forms.webForm", "Download as a web form"), func() { fu.downloadWebForm(fl, renderUI) }, fl == nil || len(fl.FormFields()) == 0),
	}
}

// downloadWebForm saves the document as a web page whose form fields send their answers to the address given.
func (fu *formsUI) downloadWebForm(fl *canvas.TextFlow, renderUI func()) {
	if fl == nil {
		return
	}
	data, err := export.HTML{SubmitTo: fu.forms.submitTo, SubmitLabel: T("forms.send", "Send")}.Export(export.FromDocument(docfile.FromFlow(fu.deps.Title(), fl)))
	if err != nil {
		fu.forms.msg = T("forms.webFormBad", "The address must start with https:// or mailto: and have no spaces.")
	} else {
		transfer.Download("form.html", "text/html", data)
		fu.forms.msg = T("forms.webFormSaved", "The web form was saved.")
	}
	fu.deps.Announce(fu.forms.msg)
	renderUI()
}

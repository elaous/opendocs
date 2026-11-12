//go:build js && wasm && !experimental && exp_forms && !exp_forms_submit

package main

import (
	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/xango"
)

// Without the exp_forms_submit tag nothing offers to send answers anywhere.
type submitState struct{}

func submitNodes(u *ui, _ *canvas.TextFlow, _ func()) []xango.Node {
	u.forms.submitState = submitState{} // keeps the embedded field used
	return nil
}

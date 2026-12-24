package formusage

import (
	"testing"

	"github.com/elaous/gojiberry/canvas"
)

func TestEventHoldsTheShapeAlone(t *testing.T) {
	for _, c := range []struct {
		kind  canvas.FormKind
		value string
		want  string
	}{
		{canvas.FormNumber, "1,5", "form|pt-BR|0,0"},
		{canvas.FormNumber, " 1,5 ", "form|pt-BR|0,0"},
		{canvas.FormDate, "24/12/2026", "form|pt-BR|dd/mm/yyyy"},
		{canvas.FormNumber, "15", ""},
		{canvas.FormNumber, "", ""},
		{canvas.FormEmail, "maria", ""},
	} {
		e, ok := Event(&canvas.FormFieldObject{Kind: c.kind, Value: c.value}, "pt-BR")
		if ok != (c.want != "") || e.Value != c.want || ok && !e.Valid() {
			t.Errorf("%s %q: %q %v, want %q", c.kind, c.value, e.Value, ok, c.want)
		}
	}
}

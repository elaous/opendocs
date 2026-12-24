// Package formusage turns a form field that could not be read into a usage count.
package formusage

import (
	"strings"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/telemetry"
)

// Event is the count for a number or date field with an unreadable value.
func Event(f *canvas.FormFieldObject, language string) (telemetry.Event, bool) {
	var name telemetry.Name
	switch f.Problem() {
	case canvas.FormProblemNumber:
		name = telemetry.Number
	case canvas.FormProblemDate:
		name = telemetry.Date
	default:
		return telemetry.Event{}, false
	}
	return telemetry.Format(name, "form", language, strings.TrimSpace(f.Value)), true
}

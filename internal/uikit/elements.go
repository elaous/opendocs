package uikit

import (
	"time"

	"github.com/elaous/xango"
)

// Button is a keybindings-styled button; it is disabled when on is nil.
func Button(id, label string, on func(), disabled bool) xango.Node {
	attrs := []xango.Attr{xango.A("type", "button"), xango.A("class", "gj-keybindings-button"), xango.A("id", id)}
	if disabled || on == nil {
		attrs = append(attrs, xango.A("disabled", "disabled"))
	} else {
		attrs = append(attrs, xango.On("click", func(xango.Event) { on() }))
	}
	return xango.El("button", attrs, xango.Text(label))
}

// Textarea is a monospace multi-line text field.
func Textarea(id, label, value, placeholder string, rows string, on func(string)) xango.Node {
	return xango.El("textarea", []xango.Attr{xango.A("id", id), xango.A("rows", rows), xango.A("value", value), xango.A("spellcheck", "false"),
		xango.A("aria-label", label), xango.A("placeholder", placeholder), xango.A("style", "width:100%;box-sizing:border-box;font-family:monospace;font-size:12px"),
		xango.On("input", func(ev xango.Event) { on(xango.EventValue[string](ev)) })}, xango.Text(value))
}

// Para is a paragraph of panel text; an alert one is announced and styled as an error.
func Para(id string, text string, alert bool) xango.Node {
	attrs := []xango.Attr{xango.A("id", id), xango.A("style", "font-size:13px;margin:0.4em 0")}
	if alert {
		attrs = append(attrs, xango.A("role", "alert"), xango.A("class", "gj-doc-error"))
	}
	return xango.El("p", attrs, xango.Text(text))
}

// LineInput is a one-line text field.
func LineInput(id, label, value, placeholder string, on func(string)) xango.Node {
	return xango.El("input", []xango.Attr{xango.A("id", id), xango.A("type", "text"), xango.A("value", value), xango.A("spellcheck", "false"),
		xango.A("aria-label", label), xango.A("placeholder", placeholder), xango.A("style", "width:100%;box-sizing:border-box;font-size:13px"),
		xango.On("input", func(ev xango.Event) { on(xango.EventValue[string](ev)) })})
}

// SelectOf is a labelled drop-down of [value, label] pairs with current selected.
func SelectOf(id, label string, current string, values [][2]string, on func(string)) xango.Node {
	var opts []xango.Node
	for _, v := range values {
		attrs := []xango.Attr{xango.A("value", v[0])}
		if v[0] == current {
			attrs = append(attrs, xango.A("selected", "selected"))
		}
		opts = append(opts, xango.El("option", attrs, xango.Text(v[1])))
	}
	return xango.El("label", []xango.Attr{xango.A("style", "display:block;margin:4px 0")}, xango.Text(label+" "),
		xango.El("select", []xango.Attr{xango.A("id", id), xango.On("change", func(e xango.Event) { on(xango.EventValue[string](e)) })}, opts...))
}

// When writes a deadline for a person: date and time to the minute.
func When(t time.Time) string { return t.Local().Format("2 Jan 2006 15:04") }

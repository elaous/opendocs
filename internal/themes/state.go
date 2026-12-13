// Package themes holds the document's theme while it is edited and the person's saved themes: on this
// device always and, when a server is confirmed, on the server too.
package themes

import (
	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/docfile"
	"github.com/elaous/gojiberry/tokens"
)

// State is the document's theme while it is edited. Until the person changes something the document
// has no theme and exports are as they were; from then on a theme without problems goes with the document
// (in its metadata) and into the HTML export.
type State struct {
	Set tokens.Set
	On  bool
}

// Current is the set being edited (the default one before any edit).
func (t *State) Current() tokens.Set {
	if t.Set.Colors == nil {
		t.Set = tokens.Default()
	}
	return t.Set
}

// Into writes the theme into d when there is one and it can be read comfortably.
func (t *State) Into(d *docfile.Document) {
	if !t.On {
		d.SetTheme("")
		return
	}
	if css, err := t.Set.CSS(); err == nil {
		d.SetTheme(css)
	}
}

// Canvas is what the sheets are drawn in: the theme when there is one that can be read comfortably, else
// nothing (the canvas's own colours).
func (t *State) Canvas() *canvas.FlowTheme {
	if !t.On || len(t.Set.Validate()) > 0 {
		return nil
	}
	c := t.Set.Colors
	return &canvas.FlowTheme{Text: c[tokens.Text], Background: c[tokens.Background], Link: c[tokens.Link]}
}

// Load takes the theme of an opened document (none: the default, switched off).
func (t *State) Load(d docfile.Document) {
	*t = State{}
	if css := d.Theme(); css != "" {
		if set, ok := tokens.FromCSS(css); ok {
			*t = State{Set: set, On: true}
		}
	}
}

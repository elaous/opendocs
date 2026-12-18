//go:build js && wasm

package main

import (
	"github.com/elaous/gojiberry/components"
	"github.com/elaous/gojiberry/tokens"
	"github.com/elaous/opendocs/internal/canvasdoc"
	"github.com/elaous/opendocs/internal/themes"
	"github.com/elaous/xango"
)

// themePanel is the theme editor of the Styles tab.
func themePanel(u *ui, state *canvasdoc.State, renderCanvas, renderUI func()) xango.Node {
	apply := func() {
		state.Theme = u.theme.Canvas()
		renderCanvas()
		renderUI()
	}
	return xango.Frag(components.ThemeEditor(components.ThemeEditorProps{
		Set: u.theme.Current(),
		OnChange: func(s tokens.Set) {
			u.theme.Set, u.theme.On = s, true
			apply()
		},
		OnReset: func() {
			u.theme = themes.State{}
			apply()
		},
	}), u.themeLib.Panel(func(s tokens.Set) {
		u.theme.Set, u.theme.On = s, true
		apply()
	}, renderUI), u.prefsUI.fontSections(renderUI))
}

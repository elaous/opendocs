//go:build js && wasm

package main

import (
	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/components"
	"github.com/elaous/opendocs/internal/prefsdata"
	"github.com/elaous/opendocs/internal/readaloud"
)

func init() {
	readaloud.Prefs = func() prefsdata.Prefs { return curPrefs }
	readaloud.SetPrefs = setPrefs
}

func (u *ui) readHost() readaloud.Host {
	return readaloud.Host{
		Announce: u.announce,
		DocLang:  func() string { return u.docLang },
		SetTab:   func(tab string) { u.tab = tab },
		Blocks:   func(flow *canvas.TextFlow) []components.A11yBlock { return u.a11yUI.a11yBlocks(flow, u.title) },
	}
}

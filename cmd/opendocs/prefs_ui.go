//go:build js && wasm

package main

import (
	"github.com/elaous/gojiberry/components"
	"github.com/elaous/gojiberry/fonts"
	"github.com/elaous/opendocs/internal/enc"
	"github.com/elaous/opendocs/internal/themes"
)

type prefsUI struct {
	deps prefsDeps

	prefsQuery  string // what is typed in the Preferences tab's search box
	cfgx        configExtra
	typing      components.TypingAnnouncer // what is said of typing and of the caret (preferences), see typing.go
	typingTimer bool
}

type prefsDeps struct {
	Announce   func(string)
	SetTab     func(string)
	Enc        func() *enc.UI
	ThemeLib   func() *themes.Library
	Catalog    func() []fonts.Font
	SetCatalog func([]fonts.Font)
	LogFont    func(string)
	TypingSaid func(string)
}

func newPrefsUI(deps prefsDeps) *prefsUI { return &prefsUI{deps: deps} }

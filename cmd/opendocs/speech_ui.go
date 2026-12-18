//go:build js && wasm

package main

import (
	"github.com/elaous/opendocs/internal/enc"
	"github.com/elaous/opendocs/internal/speech"
)

type speechUI struct {
	deps   speechDeps
	speech *speech.UI // the Speech tab: phrases to record, and dictation through a recogniser the person names
}

type speechDeps struct {
	Enc func() *enc.UI
}

func newSpeechUI(deps speechDeps) *speechUI { return &speechUI{deps: deps} }

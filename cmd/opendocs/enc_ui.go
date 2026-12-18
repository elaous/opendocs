//go:build js && wasm

package main

import (
	"github.com/elaous/gojiberry/saver"
	"github.com/elaous/opendocs/internal/enc"
)

type encUI struct {
	deps encDeps
	enc  *enc.UI // the encrypted browser store: off unless the person turns it on
}

type encDeps struct {
	Saver func() *saver.Session
}

func newEncUI(deps encDeps) *encUI { return &encUI{deps: deps} }

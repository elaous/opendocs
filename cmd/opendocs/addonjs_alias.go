//go:build js && wasm

package main

import "github.com/elaous/opendocs/internal/addonjs"

var (
	addon    = addonjs.Get
	hasAddon = addonjs.Has
)

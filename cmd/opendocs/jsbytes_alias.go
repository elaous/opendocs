//go:build js && wasm

package main

import "github.com/elaous/opendocs/internal/jsbytes"

var (
	bytesOf = jsbytes.Of
	u8      = jsbytes.From
)

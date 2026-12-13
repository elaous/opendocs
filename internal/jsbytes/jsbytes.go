//go:build js && wasm

// Package jsbytes copies bytes between Go and Uint8Array values.
package jsbytes

import "syscall/js"

// Of copies a Uint8Array into Go.
func Of(v js.Value) []byte {
	b := make([]byte, v.Get("length").Int())
	js.CopyBytesToGo(b, v)
	return b
}

// From copies bytes into a new Uint8Array.
func From(b []byte) js.Value {
	a := js.Global().Get("Uint8Array").New(len(b))
	js.CopyBytesToJS(a, b)
	return a
}

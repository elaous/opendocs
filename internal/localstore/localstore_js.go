//go:build js && wasm

// Package localstore reads and writes the browser's localStorage; natively it is an in-memory map.
package localstore

import "syscall/js"

// Get is the value kept under key, or "" when there is none or localStorage is unavailable.
func Get(key string) string {
	defer func() { _ = recover() }()
	v := js.Global().Get("localStorage").Call("getItem", key)
	if v.IsNull() || v.IsUndefined() {
		return ""
	}
	return v.String()
}

// Set keeps val under key; an empty val removes the key.
func Set(key, val string) {
	defer func() { _ = recover() }()
	ls := js.Global().Get("localStorage")
	if val == "" {
		ls.Call("removeItem", key)
		return
	}
	ls.Call("setItem", key, val)
}

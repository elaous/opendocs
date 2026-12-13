//go:build js && wasm

package main

import (
	"strings"
	"syscall/js"
)

// takeFragment reads a share token from the address (#share=<token>) and removes the fragment from the
// address bar, so the secret does not stay in the history, a screenshot or a copied address. It returns ""
// when there is none. Nothing is applied: the token is only offered (see offer).
func takeFragment() string {
	loc := js.Global().Get("location")
	hash := loc.Get("hash").String()
	token, ok := strings.CutPrefix(hash, "#share=")
	if !ok || strings.TrimSpace(token) == "" {
		return ""
	}
	if h := js.Global().Get("history"); !h.IsUndefined() {
		h.Call("replaceState", js.Null(), "", loc.Get("pathname").String()+loc.Get("search").String())
	}
	return strings.TrimSpace(token)
}

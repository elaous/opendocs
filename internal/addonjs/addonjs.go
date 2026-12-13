//go:build js && wasm

// Package addonjs reads the page's add-on registry, window.addons.
package addonjs

import "syscall/js"

// Get is window.addons[name], or undefined when the page has no such add-on.
func Get(name string) js.Value {
	all := js.Global().Get("addons")
	if !all.Truthy() {
		return js.Undefined()
	}
	return all.Get(name)
}

// Has says the page has the add-on and it offers the method.
func Has(name, method string) bool {
	a := Get(name)
	return a.Truthy() && a.Get(method).Type() == js.TypeFunction
}

//go:build js && wasm

// Command opendocs is the WASM binary's own real entry point -- a
// thin shim satisfying Go's "the buildable binary's own package must
// be named main" rule, so editor itself can stay an ordinary,
// importable package (idiomatic Go keeps package main this thin;
// every real line of logic lives in editor instead, exactly like
// editor/cmd/genindex is a thin shim over editor/ui). make wasm/
// editor_test.go's own buildWASM build this directory, not editor/
// itself.
package main

import "github.com/elaous/opendocs/editor"

func main() {
	editor.Main()
}

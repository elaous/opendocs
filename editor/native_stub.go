//go:build !(js && wasm)

package main

// genindex regenerates index.html's <body> (everything between its
// GENERATED:BEGIN/GENERATED:END markers) from editor/ui's component
// tree -- see cmd/genindex's own doc comment. Placed on this file,
// not main.gox, so a plain host-side `go generate ./...` actually
// runs it: main.gox carries a js/wasm-only build tag, which would
// exclude it (and any //go:generate directive on it) from an ordinary
// non-wasm `go generate` invocation entirely.
//go:generate go run ./cmd/genindex

// main is a no-op stand-in so this package -- whose real entry point,
// main.gox's func main, is js/wasm-only -- still satisfies "package
// main" on other platforms. This is what lets model.go/blocks.go/
// linewise.go's pure document logic (multi-cursor editing, block-kind
// tracking, line/word commands) be unit-tested natively via a plain
// `go test`, fast and without needing GOOS=js GOARCH=wasm or a
// browser: editor_test.go (also native) still separately builds and
// drives the real WASM binary through Playwright for true end-to-end
// coverage.
func main() {}

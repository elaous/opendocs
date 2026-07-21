//go:build !(js && wasm)

package editor

// genindex regenerates index.html's <body> (everything between its
// GENERATED:BEGIN/GENERATED:END markers) from editor/ui's component
// tree -- see cmd/genindex's own doc comment. Placed on this file,
// not main.gox, so a plain host-side `go generate ./...` actually
// runs it: main.gox carries a js/wasm-only build tag, which would
// exclude it (and any //go:generate directive on it) from an ordinary
// non-wasm `go generate` invocation entirely. No `func main` stand-in
// needed here (this file used to carry one, back when this whole
// package was itself `package main`): now that document.go/blocks.go/
// linewise.go's pure document logic lives in an ordinary importable
// package (editor), a plain `go test`/`go generate` on it needs
// nothing but the build tag above to exclude this one file's own
// directive from a wasm build.
//go:generate go run ./cmd/genindex

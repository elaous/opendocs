# `editor/` — architecture notes

A file-by-file walkthrough of OnDesign's editor package: the
document model, layout engine, rendering, and every feature built
on top of them. See the top-level [README](../README.md) for the
project overview, [TESTING.md](TESTING.md) for how this is
verified, and [ROADMAP.md](ROADMAP.md) for what's next.

`editor/` is a subpackage of this repo's own root Go module (the
root `go.mod` `replace`s `github.com/elaous/gojiberry` with
`../gojiberry`) — assumes gojiberry is checked out as a sibling
directory of this repo, the same convention `legacy/` (which *does*
have its own separate `go.mod`) uses and gojiberry's own README
documents for external consumers.

This walkthrough is split into three parts, in the order a request
actually flows through them — data in, features on top, rendered to
the screen:

1. **[architecture/document-model.md](architecture/document-model.md)**
   — the document buffer (`document.go`), CRDT sync bridge (`sync.go`),
   block-kind commands (`blocks.go`), line/word commands
   (`linewise.go`), the layout/word-wrap engine
   (`layout.go`/`model/layout.go`), multi-column frames (`frames.go`),
   and named styles (`styles.go`).
2. **[architecture/feature-panels.md](architecture/feature-panels.md)**
   — every toolbar/panel feature built on top of the above: fonts,
   the style editor, settings, storage, find & replace, links,
   plugins/scripting, word count, outline, bullet lists, special
   characters, and undo/redo.
3. **[architecture/rendering-shell.md](architecture/rendering-shell.md)**
   — `main.gox` (wiring everything above to a real canvas and DOM
   input), `native_stub.go` (the non-wasm build's no-op entry point),
   and `ui/`/`cmd/genindex` (the gox components and generator that
   produce `index.html`'s `<body>`).

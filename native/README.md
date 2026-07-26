# native

The first genuine (not just proven-in-isolation) consumer of
[`gojiberry/goxgio`](https://github.com/elaous/gojiberry/tree/main/goxgio):
it mounts a real, unmodified `editor/ui/*.gox` component --
`ui.OutlinePanel()`, the smallest real panel in `editor/ui` -- through
`goxgio.Renderer`, proving the actual cross-repo design works end to
end for OnDesign's own UI, not just for `gojiberry`'s own
`gio-counter-demo` example or synthetic test nodes.

It's a separate Go module from the rest of OnDesign (mirroring
OnDesign's own existing `legacy/` module, which isolates a different
dependency profile the same way), `replace`-ing both
`github.com/elaous/OnDesign` (to reach `editor/ui`) and
`github.com/elaous/gojiberry/goxgio` with local sibling checkouts, so
`gioui.org` (and the cgo/EGL/Vulkan/X11/Wayland bindings that pulls in)
never lands in OnDesign's own root `go.mod` -- every other OnDesign
build (the real web/wasm app, Electron, CLI tools, ...) stays exactly
as light as it already is.

## Why `ui.OutlinePanel()`

The smallest real panel in `editor/ui` (13 lines): a close button, a
heading, and an empty `div` `main.gox` itself populates with outline
entries at runtime. Deliberately narrow -- the point isn't outline-panel
functionality on native, it's proving zero changes to a real `.gox`
component are needed for it to render through `goxgio`, the whole
premise this cross-repo design rests on. `render.go`'s
`OutlinePanelNode()` returns the exact node `ui.OutlinePanel()` itself
produces, unmodified; `RenderOutlinePanel` just lays it out via a given
`goxgio.Renderer`.

## Verified

`render_test.go` drives `OutlinePanelNode()` through Gio's own headless
GPU backend (`gioui.org/gpu/headless`), so it runs without a display
server or compositor: an empty `div` establishes what a real "nothing
painted" frame looks like here (whatever the headless backend's own
clear color is), then the real panel is rendered and diffed against
that baseline -- not a guess at a specific expected color, and not just
checking that `Dimensions` came back non-zero.

```
go test ./...
```

In a container without a real GPU (no `/dev/dri`), `gpu/headless` still
works via Mesa's software rasterizer -- set
`LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless` before `go test` if
`NewWindow` fails with `eglInitialize failed`. This isn't needed on a
machine with a real GPU or display.

## Running it

`cmd/native/main.go` mounts the same `OutlinePanelNode()` into a real
Gio window, the way `gio-counter-demo`'s own `main.go` mounts
`shared.Counter`. On a machine with a display:

```
go run ./cmd/native
```

There's no display in this development sandbox, so this has only been
verified to build (`go build ./...`), not run -- the headless test in
`render_test.go` is what actually proves the render is correct here.

## Not yet done

This proves one panel renders -- it's not a real native app yet.
`ui.OutlinePanel()`'s own close button doesn't actually close anything
(no state wiring beyond what `goxgio` already provides for a generic
button), and none of `editor/ui`'s other ~30 panels or the actual
document-editing canvas have been tried. See OnDesign's own
`docs/ROADMAP.md`, task #107, for the fuller mobile-backend picture and
what's still open.

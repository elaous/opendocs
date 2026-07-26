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

## Panels tried so far

- **`ui.OutlinePanel()`** -- the smallest real panel in `editor/ui` (13
  lines): a close button, a heading, and an empty `div` `main.gox`
  itself populates with outline entries at runtime. Deliberately
  narrow -- the point isn't outline-panel functionality on native, it's
  proving zero changes to a real `.gox` component are needed for it to
  render through `goxgio`, the whole premise this cross-repo design
  rests on. Only exercises `div`/`button`/`h3`.
- **`ui.SpecialCharPanel()`** -- the special-character/symbol picker
  (21 lines), chosen second specifically because it exercises the two
  tags `OutlinePanel` never touched: a real `<select>`+`<option>`
  (`goxgio`'s own custom dropdown widget, the one tag with no
  `widget/material` equivalent) and an `<input type="text">`
  (`goxgio`'s editor-backed text field).

`render.go`'s `OutlinePanelNode()`/`SpecialCharPanelNode()` return the
exact nodes `ui.OutlinePanel()`/`ui.SpecialCharPanel()` themselves
produce, unmodified; `RenderOutlinePanel`/`RenderSpecialCharPanel` just
lay them out via a given `goxgio.Renderer`.

## Real interactivity

None of `OutlinePanel`'s close button (id `outline-close`),
`SpecialCharPanel`'s font picker (id `specialchar-font`), or its search
input (id `specialchar-search`) has an `onClick`/`onChange` prop --
like every real `editor/ui/*.gox` component, their interactivity is
meant to be wired externally, by ID, the same way `main.gox`'s own
`wire()` and `specialchar.go`'s own `ed.on(...)` do for the real web
app. `WireOutlinePanelClose(r, onClose)`, `WireSpecialCharPanelFont(r,
onFontChange)`, and `WireSpecialCharPanelSearch(r, onSearch)` register
those handlers against their real ids via `goxgio.Renderer.On` (see
gojiberry's own `goxgio/README.md`), so a real interaction on the
button/select/input -- still completely unmodified -- fires them. The
search input additionally needs `goxgio.Renderer.Focus("specialchar-search")`
called first (a text field, unlike a button or select, only receives
input focus from a real pointer click or a `Focus` call -- see
`render_test.go`'s own `TestSpecialCharSearchFiresThroughRealTyping`
for the full sequence). `cmd/native/main.go` uses `WireOutlinePanelClose`
to actually hide the panel on close, the first control on `native` that
does something; the two `SpecialCharPanel` wirings aren't hooked into
`main.go` yet, since the panel ships with only one font option and no
actual symbol-filtering logic until something reimplements
`populateSpecialCharFontOptions`/the real search-filter logic here.

## Verified

`render_test.go` drives each panel node through Gio's own headless GPU
backend (`gioui.org/gpu/headless`), so it runs without a display server
or compositor: an empty `div` establishes what a real "nothing painted"
frame looks like here (whatever the headless backend's own clear color
is), then the real panel is rendered and diffed against that baseline
-- not a guess at a specific expected color, and not just checking that
`Dimensions` came back non-zero.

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

This proves two panels render and three controls fire real handlers --
it's not a real native app yet. Nothing actually reacts to those
handlers beyond `WireOutlinePanelClose` (the special-char panel's own
font/search plumbing fires but has no application logic behind it --
no real font switch, no real symbol filtering), there's no way to bring
`OutlinePanel` back once closed, and none of `editor/ui`'s other ~29
panels or the actual document-editing canvas have been tried. See
OnDesign's own `docs/ROADMAP.md`, task #107, for the fuller picture.

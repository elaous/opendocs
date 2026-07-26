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
- **`ui.LanguagePanel()`** -- the spell checker's enable toggle and
  language picker (46 lines), chosen third because it exercises what
  neither earlier panel did: a real `<input type="checkbox">` inside a
  `<label>` (an untested tag combination), and a `<select>` with four
  genuinely distinct options (`SpecialCharPanel`'s own font picker only
  ever ships one, so it can't prove picking a *different* option
  actually changes anything).
- **`ui.Toolbar()`** -- the app's real primary toolbar (317 lines),
  chosen fourth as the first proof that `goxgio`'s tag coverage holds
  up against a tree this large and dense, not just a handful of small,
  hand-picked panels -- confirmed by grepping every `gox.El` call in
  `toolbar.gox` before mounting it (all within the already-supported
  set: `button`/`div`/`input`/`label`/`option`/`select`/`span`). Its
  own icons render as their literal Material Symbols ligature name
  (e.g. `"toc"`, `"undo"`) rather than a glyph, since there's no web
  font loaded on native -- `iconSpan`'s own doc comment already designs
  for exactly this fallback, so it's expected degradation, not a new
  bug.

`render.go`'s `OutlinePanelNode()`/`SpecialCharPanelNode()`/
`LanguagePanelNode()`/`ToolbarNode()` return the exact nodes their
`ui.*` counterparts themselves produce, unmodified;
`RenderOutlinePanel`/`RenderSpecialCharPanel`/`RenderLanguagePanel`/
`RenderToolbar` just lay them out via a given `goxgio.Renderer`.

## Every other panel

`panels.go` mounts the other 27 exported `editor/ui` panel constructors
too -- `AccountPanel`, `BackgroundPanel`, `BulletListPanel`,
`CommentPanel`/`CommentsPanel`/`CommentPreview`,
`SpellGrammarPreview`, `DocManagerPanel`, `FileMenu`, `FindPanel`,
`FormFieldPanel`, `HistoryPanel`, `LinkPanel`/`LinkPreview`,
`MarginsPanel`, `PageElementsPanel`, `PluginsPanel`, `SettingsPanel`,
`SharePanel`, `ShortcutsPanel`, `SignInGate`, `SigningPanel`,
`SnippetsPanel`, `SpellGrammarPanel`, `StyleEditorPanel`,
`TablePanel`, `TemplatesPanel`, `VersionPanel` -- every one still in
`editor/ui` and not already individually featured above. Confirmed
first that the tags these panels add beyond `table`/`select`/`option`
(`table`/`tr`/`td`/`th`, `textarea`, `code`, `h1`/`h2`) all fall to
`goxgio`'s safe unrecognized-tag default (still lays out children,
just without the tag's own real semantics -- a `<table>` renders as a
plain vertical stack, not a grid). Only `NodeFunc`s, no paired
`RenderX`/wiring, and none of them are mounted in `cmd/native/main.go`
-- see `panels.go`'s own doc comment for the fuller reasoning. `ui.Body()`
(`shell.gox`, the master aggregate that composes literally everything,
including the `<canvas>`/`<audio>`/bootstrap `<script>` this repo has
no equivalent for) is deliberately not included -- see `panels.go`'s
own doc comment for why mounting it wouldn't prove anything these 27
functions don't already.

## Real interactivity

None of the controls above has an `onClick`/`onChange` prop -- like
every real `editor/ui/*.gox` component, their interactivity is meant to
be wired externally, by ID, the same way `main.gox`'s own `wire()` and
`specialchar.go`'s/`outline.go`'s own `ed.on(...)` do for the real web
app. `WireOutlinePanelClose`, `WireSpecialCharPanelFont`/
`WireSpecialCharPanelSearch`, `WireLanguagePanel`, and
`WireToolbarOutlineButton` register handlers against their real ids via
`goxgio.Renderer.On` (see gojiberry's own `goxgio/README.md`), so a
real interaction on the button/select/input/checkbox -- still
completely unmodified -- fires them. `SpecialCharPanel`'s search input
additionally needs `goxgio.Renderer.Focus("specialchar-search")` called
first (a text field only receives input focus from a real pointer
click or a `Focus` call), and `LanguagePanel`'s checkbox needs
`goxgio.Renderer.Toggle("settings-spellcheck-enabled")` (a checkbox has
no `Click`-equivalent shortcut of its own) -- see `render_test.go`'s
own tests for the full sequence of each.

`cmd/native/main.go` mounts `Toolbar` above `OutlinePanel` and wires
both `WireToolbarOutlineButton` and `WireOutlinePanelClose` against a
single `outlineVisible` flag -- the toolbar's own "Document outline"
button (id `toolbar-outline`) brings the panel back, its own close
button hides it again, using the toolbar's real trigger rather than a
synthetic native-only button. This closes the "no way to reopen
OutlinePanel" gap every earlier phase's own "not yet done" section
flagged. It also wires `WireToolbarUndoRedo` (ids `toolbar-undo`/
`toolbar-redo`, mirroring `main.gox`'s own `ed.on("toolbar-undo",
"click", ed.undo)`/`ed.on("toolbar-redo", "click", ed.redo)`) to log
lines -- `native` has no document/history model of its own yet (that
lives in `editor/model`, not `editor/ui`), so this proves the buttons'
own plumbing fires against the real toolbar, not real undo/redo
behavior.

`WireToolbarButtons(r, onClick func(id string))` and
`WireToolbarValueChanges(r, onChange func(id, value string))` cover
every *other* real interactive id in `Toolbar` -- 59 plain click
buttons and 12 change-based controls (10 `<select>`s plus the two
`type="color"` inputs) -- via one table-driven pair of functions
rather than one named function per control the way `WireOutlinePanelClose`/
`WireToolbarUndoRedo` are: at this scale (71 more ids) that shape stops
being readable, and none of them has real behavior behind it yet
anyway (each one's real counterpart in `main.gox`/`formatting.go`/etc.
calls into `ed.doc`, the real document model, which nothing here
mounts). `render_test.go`'s own
`TestToolbarButtonsAllFireThroughRealClicks`/
`TestToolbarSelectsAllFireThroughRealPicks`/
`TestToolbarColorInputsFireThroughRealTyping` verify every single one
of those 71 ids exhaustively against the real, unmodified `Toolbar`
tree -- not a hand-picked sample -- which caught two real bugs while
writing them (see "Bugs found" below). Neither table's wiring is
hooked into `cmd/native/main.go` yet, along with `SpecialCharPanel`'s/
`LanguagePanel`'s, since none of them has real application logic
behind its controls here either (no real font switch, no real symbol
filtering, no real spellcheck-language download).

### Bugs found while wiring this exhaustively

- **`goxgio`: a `<span>`/`<p>` with element children (not just text)
  silently dropped them.** `toolbar-fontfamily-btn` (a real button
  nested inside a `<span class="font-picker-wrap">`, alongside a
  hidden `<div>`) never registered a clickable at all --
  `TestToolbarButtonsAllFireThroughRealClicks` caught it immediately
  (`Click() found no registered clickable for 1/59 button ids`).
  `goxgio`'s `span`/`p` handling only ever concatenated text children;
  fixed there to fall back to the same child-layout path `div` uses
  whenever any child isn't text (see gojiberry's own `goxgio/README.md`).
- **Not a bug, a wrong test assumption:** the first draft of
  `TestToolbarColorInputsFireThroughRealTyping` expected a typed
  keystroke to produce just that keystroke's own text. Both color
  inputs carry a real seeded `value` attribute from `toolbar.gox`
  (`#111827`/`#fff59d`), and `widget.Editor.SetText` explicitly resets
  the caret to position 0 after seeding, so a typed character lands
  *before* the seed, not into an empty field the way every other
  text-field test in this thread gets to assume. Fixed the test's own
  expectation, not the renderer.

## Verified

`render_test.go` drives each panel node through Gio's own headless GPU
backend (`gioui.org/gpu/headless`), so it runs without a display server
or compositor: an empty `div` establishes what a real "nothing painted"
frame looks like here (whatever the headless backend's own clear color
is), then the real panel is rendered and diffed against that baseline
-- not a guess at a specific expected color, and not just checking that
`Dimensions` came back non-zero.

`TestAllRemainingPanelsRenderThroughGoxgio` covers all 27 `panels.go`
components the same way, one `t.Run` subtest per panel (so a single
panel's own failure is individually attributable) rather than 27
near-identical top-level test functions. Three of them
(`CommentPreview`/`SpellGrammarPreview`/`LinkPreview`) are genuinely,
permanently empty `<div id="...">` placeholders in the real source --
their content is injected as raw innerHTML by the web build's own
hover-preview code, entirely outside this tree -- so the test expects
*those specific three* to render identically to a blank frame, not
treating that as a failure the way it would for every other panel.

```
go test ./...
```

In a container without a real GPU (no `/dev/dri`), `gpu/headless` still
works via Mesa's software rasterizer -- set
`LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless` before `go test` if
`NewWindow` fails with `eglInitialize failed`. This isn't needed on a
machine with a real GPU or display.

## Running it

`cmd/native/main.go` mounts `Toolbar` above `OutlinePanel` into a real
Gio window, the way `gio-counter-demo`'s own `main.go` mounts
`shared.Counter`. On a machine with a display:

```
go run ./cmd/native
```

There's no display in this development sandbox, so this has only been
verified to build (`go build ./...`), not run -- the headless tests in
`render_test.go` are what actually prove the render is correct here.

## Not yet done

Every exported `editor/ui` panel constructor now renders through
`goxgio` (31 of them: the 4 individually featured above plus all 27 in
`panels.go`), and every real interactive id across the four featured
ones (81 total) fires a real handler -- but nothing actually reacts to
any of them with real application behavior except the outline
open/close pair (Undo/Redo and all 71 of the table-wired `Toolbar`
controls just log or record which id fired -- no real font switch, no
real symbol filtering, no real spellcheck-language download, no real
formatting/alignment/zoom/etc.), the 27 `panels.go` panels have no
interactivity wired at all yet, and the actual document-editing canvas
(everything `main.gox` draws with `Context2D`, not one of these
`editor/ui` panels) hasn't been tried. See OnDesign's own
`docs/ROADMAP.md`, task #107, for the fuller picture.

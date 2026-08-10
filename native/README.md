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
`github.com/elaous/opendocs` (to reach `editor/ui`) and
`github.com/elaous/gojiberry/goxgio` with local sibling checkouts, so
`gioui.org` (and the cgo/EGL/Vulkan/X11/Wayland bindings that pulls in)
never lands in OnDesign's own root `go.mod` -- every other OnDesign
build (the real web/wasm app, Electron, CLI tools, ...) stays exactly
as light as it already is.

Two genuinely different real dependencies feed this module, not one:
`editor/ui/*.gox` components render through `goxgio.Renderer` (above),
while `editor/model` -- the portable document/layout/undo logic, no
`.gox` involved -- is imported directly and driven through a real
Gio-backed canvas (`canvas.go`/`render_document.go`, "Real
document-editing canvas" below) and a real undo/redo history
(`doc.go`, "Real Undo/Redo" below).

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
"click", ed.undo)`/`ed.on("toolbar-redo", "click", ed.redo)`) to a real
`native.DocState`'s own `Undo`/`Redo` methods -- see "Real Undo/Redo"
below.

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

## Real Undo/Redo

`doc.go`'s `DocState` is native's first genuinely real application
state -- not plumbing that only logs which id fired, but an actual
`*model.Document` with a real `*model.UndoState` behind it, imported
directly from `editor/model` (confirmed to carry zero `//go:build js`
tags across all 110 of its files, so it's plain, portable Go --
importable here exactly like `editor/ui` already is, without pulling
any wasm-only dependency along; it does pull in `editor/model`'s own
real dependency graph, `github.com/gomutex/godocx` and
`github.com/signintech/gopdf` among them, via `exportsnapshot.go`'s own
`editor/export` import -- `go mod tidy` picked those up, nothing to
work around).

`DocState.initUndo`/`recordUndoPoint`/`Undo`/`Redo`/`restoreSnapshot`
mirror `editor/undo.go`'s real wasm-only glue method for method (same
names, same shape), rather than reinventing the integration -- see
that file's own doc comment for why each step is shaped the way it is
(snapshot-based undo, reusing the current document's own replica
identity on restore, etc). `NewDocState(replica string)` seeds a fresh
`model.NewDocumentWithReplica(replica)`, calls `initUndo`, performs one
real edit through `Document.Insert` ("Hello from native!"), and records
it -- so the toolbar's real Undo button has something genuine to revert
on the very first frame. `cmd/native/main.go` passes `doc.Undo`/
`doc.Redo` straight into `WireToolbarUndoRedo`, so a real click on the
real, unmodified `toolbar-undo`/`toolbar-redo` buttons now genuinely
reverts/reapplies a real edit, not just fires a logged closure.

A native-only status line (`DocState.StatusLineNode`/`RenderStatusLine`
-- deliberately built with plain `gox.El`/`gox.Text`, not borrowed from
any real `editor/ui/*.gox` component, since no `.gox` source shows raw
document text as a standalone line the way native needs to here to
make Undo/Redo's effect visible) renders `doc.String()` below
`OutlinePanel` in `cmd/native/main.go`'s own layout stack, so a real
Undo/Redo's effect is actually observable on screen.

`model.UndoState`'s own 700ms `undoCoalesceWindow` is real, load-
bearing behavior here too: two `Record` calls that land within 700ms
of each other merge into one undo step (the same coarse per-burst
granularity a fast typist benefits from in the real web app), which is
exactly why `doc_test.go`'s `TestDocStateUndoRedoRevertsRealContent`
and `render_test.go`'s `TestToolbarUndoRedoRevertsRealDocument` both
sleep 750ms between `NewDocState`'s own seed edit and their own second
edit -- without that, the two edits would coalesce into a single
checkpoint in a fast-running test, same as they would for a fast typist
in the real app.

One more real property both of those tests walk through explicitly:
`initUndo` seeds `history.Current` with the document's own truly-blank
starting state *before* the seed edit's own `recordUndoPoint` call
runs, so that blank starting state itself becomes a real, poppable
checkpoint the first time anything is recorded on top of it -- Undo
genuinely has one step further to go than "back to the seed text",
exactly like it would for a freshly loaded real document with no edits
yet.

## Real document-editing canvas

`canvas.go`/`render_document.go` paint `DocState`'s own real document
as a real page -- gray backdrop, white page rect(s), every real
character's own real glyph -- through `model.LayoutDocument`, the same
measuring/flowing algorithm the real web build's own `layoutDocument`
uses, not a native-only reimplementation of layout.

Getting there required one real architectural fix, not just new native
code: `layoutDocument` (`editor/layout.go`) had lived in the wasm-gated
`editor` package since it was written, taking `html.Canvas2D` --
gojiberry's own real Context2D interface, itself entirely wasm-gated
(`domrt/html`'s whole package carries `//go:build js && wasm`, and its
`DrawImage*` methods take a raw `js.Value` image parameter with no
portable equivalent) -- as a parameter. But the function body itself
never actually called anything on that parameter except
`SetFont`/`MeasureTextWidth`; every other dependency was already
`editor/model` types and functions. `editor/model/textlayout.go` (new)
declares `TextMeasurer`, an interface with just those two methods, and
hosts the real function, renamed `LayoutDocument` and moved verbatim
(same logic, same local closures, only `ctx html.Canvas2D` narrowed to
`ctx TextMeasurer`) -- zero build tag, so it's portable. `editor/layout.go`
keeps its own unexported `layoutDocument` as a one-line wrapper
delegating to `model.LayoutDocument`, so every existing real call site
(`indexmarks.go`, `main.gox`, `toc.go`) needed no change at all --
`*html.Context2D` already satisfies `TextMeasurer` structurally. Verified
both directions: `go build`/`vet` clean under both plain `go build` and
`GOOS=js GOARCH=wasm`, and the full existing `editor`/`editor/model`
test suite (`go test ./...`, ~280s) still passes unchanged.

`GioCanvas` (`canvas.go`) is what actually satisfies `TextMeasurer`
here: a real `gioui.org/text.Shaper`-backed canvas, reusing the same
shaper `material.Theme` already carries (so it shares the exact glyph
metrics/font matching every other real Gio text widget in this module
already uses) rather than constructing a second one. `SetFont` parses
`model.FontFor`'s own CSS shorthand (`"[italic ][bold ]SIZEpx family"`)
directly -- `gioui.org/font.Font.Typeface` accepts CSS generic family
keywords (`serif`/`sans-serif`/`monospace`) natively, so `FontFor`'s
non-custom-family output needs no name-mapping table at all.
`MeasureTextWidth`/`FillText` both shape through `shaper.LayoutString`/
`NextGlyph`, the same real glyph-shaping pipeline
`gioui.org/widget.Label`'s own `paintGlyph` uses (see that function's
own doc comment for the translate-then-`Shape`-then-paint sequence this
mirrors for `FillText`). `GioCanvas` only implements the two
`TextMeasurer` methods plus the handful `RenderDocument` itself calls
directly (`SetFillStyle`/`ClearRect`/`FillRect`/`FillText`) -- not
`html.Canvas2D`'s full ~29-method surface, since nothing here ever
needs to satisfy that specific interface type (unlike `TextMeasurer`,
which `model.LayoutDocument`'s own parameter type requires).

`RenderDocument` is deliberately narrower than `main.gox`'s own real
`redrawImpl`: that function stays wasm-only and tightly coupled to
`*editor`'s full browser-only state (scroll position, zoom mode,
spellcheck squiggles, comments, presence cursors, floating images) --
reusing it wholesale isn't attempted here. `RenderDocument` mirrors
only the two layers every one of those extras draws on top of: the
backdrop/page-rect fill and the plain per-character glyph loop, using
the same hardcoded fill styles (`rgb(229, 231, 235)`/`rgb(255, 255,
255)`/`rgb(17, 24, 39)`) `redrawImpl` itself uses. No cursor, no
selection, no editing -- the canvas only ever shows `DocState`'s own
current document, read-only; a real click/keystroke reaching it is
unstarted work (see "Not yet done" below).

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

`doc_test.go` covers `DocState` directly (no Gio/headless dependency --
plain `model.Document`/`model.UndoState` logic): seeding, a real second
edit, walking all three real checkpoints back and forth via `Undo`/
`Redo`, and confirming the status line's own text tracks `Doc.String()`
after an edit. `render_test.go`'s own
`TestToolbarUndoRedoRevertsRealDocument` goes further, driving a real
`DocState` through the real, unmodified `Toolbar` tree end to end: a
real click on `toolbar-undo`/`toolbar-redo` is proven to revert/reapply
the document's own real content, not just fire a counted closure the
way `TestToolbarUndoRedoFireThroughRealClicks` (still kept, since it's
the one exhaustively proving the click plumbing itself) does.

`textlayout_test.go` (in `editor/model`) covers `LayoutDocument` itself
against a fake `fixedWidthMeasurer` -- no Gio/GPU dependency, proving
the moved algorithm still runs correctly against a portable
`TextMeasurer`: a fresh document's first character lands exactly on
the page's own top-left content origin, and text wide enough to
overflow the page's own content width genuinely wraps onto a second
`Line`. `render_document_test.go` (in `native`) is the real GPU proof:
`TestRenderDocumentPaintsARealPageAndRealGlyphs` diffs a real
`RenderDocument` frame against a blank baseline the same way
`TestOutlinePanelRendersThroughGoxgio` does, and
`TestRenderDocumentPaintsMoreForLongerText` confirms a document with
real inserted text paints differently than an empty one -- not just
that *something* non-blank always paints regardless of content.

```
go test ./...
```

In a container without a real GPU (no `/dev/dri`), `gpu/headless` still
works via Mesa's software rasterizer -- set
`LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless` before `go test` if
`NewWindow` fails with `eglInitialize failed`. This isn't needed on a
machine with a real GPU or display.

## Running it

`cmd/native/main.go` mounts `Toolbar` above `OutlinePanel` above a real-
document status line above the real document canvas
(`RenderDocumentWidget`) into a real Gio window, the way
`gio-counter-demo`'s own `main.go` mounts `shared.Counter`. On a
machine with a display:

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
ones (81 total) fires a real handler -- but the outline open/close pair
and Undo/Redo (`DocState`, see "Real Undo/Redo" above) are the only
ones with real application behavior behind them so far. The other 69
table-wired `Toolbar` controls still just record which id fired -- no
real font switch, no real symbol filtering, no real spellcheck-language
download, no real formatting/alignment/zoom/etc, and none of them touch
`DocState`'s own real document yet (Undo/Redo is the only `Toolbar`
control wired to it). The 27 `panels.go` panels have no interactivity
wired at all yet, and `DocState`'s own document has no real text-input
path of its own (only the one hardcoded seed edit `NewDocState`
performs). The real document canvas (`RenderDocument`) now genuinely
paints `DocState`'s own document through the real
`model.LayoutDocument` math -- but it's read-only: no cursor, no
click-to-place-caret, no keyboard typing, no selection, and none of
`redrawImpl`'s other real layers (spellcheck squiggles, comments,
presence cursors, floating images, hyphen glyphs) paint here either.
See OnDesign's own `docs/ROADMAP.md`, task #107, for the fuller
picture.

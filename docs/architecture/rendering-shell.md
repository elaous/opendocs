# Rendering shell

Part of [ARCHITECTURE.md](../ARCHITECTURE.md)'s file-by-file
walkthrough of `editor/`: how the 
[document model](document-model.md) and
[feature panels](feature-panels.md) above get wired to a real
canvas and a real page.

Every file this page names lives directly in `editor/`, as described,
*except* `model.go`/`blocks.go`/`linewise.go`/`layoutmodel.go`/
`styles.go`/`undomodel.go`/`frames.go`/`sync.go` -- those moved into
their own `editor/model` subpackage (see
[document-model.md](document-model.md)'s own top note, and
`docs/CHANGELOG.md`'s "package main everywhere" entry for why); a
wiring file reaches into that package via `model.X` today rather than
a bare, same-package reference, and `document` itself is exported
`Document`. This page's own prose hasn't been re-audited for that
either.

- **`(*editor).element`/`(*editor).on`** (`main.gox`) — two small
  helpers every `wireX`-style function in this file and every feature
  file (`fontpicker.go`, `styleeditor.go`, `config.go`,
  `findreplace.go`, `plugin.go`, `outline.go`, `bulletlist.go`,
  `specialchar.go`, `link.go`, `wordcount.go`) builds its DOM wiring
  from: `element(id)` aliases `ed.document.GetElementByID(id)`, and
  `on(id, event, fn)` wraps `element(id).AddEventListener(event,
  jsFuncOf(fn))` -- collapsing the
  `ed.document.GetElementByID("toolbar-undo").AddEventListener("click",
  jsFuncOf(func() { ed.undo() }))` shape that used to repeat at
  roughly 90 call sites down to `ed.on("toolbar-undo", "click",
  ed.undo)`. A dynamically created element with no id of its own (a
  font-picker list item, a style-editor list entry) still wires up via
  plain `AddEventListener`/`jsFuncOf` -- `on`'s whole value is the id
  lookup `element` does, and there's no id to look up for something
  just built in memory.
- **`main.gox`** — wires it all to a real canvas, a hidden `<input>`
  for real keyboard/IME/paste capture, mouse for click/drag-select
  (Alt+Click adds another simultaneous cursor; Escape collapses back to
  one), and wheel for scrolling (auto-following the cursor on edits, but
  not fighting a manual scroll — see `redraw` vs
  `redrawPreservingScroll`'s doc comments). Formatting shortcuts:
  Ctrl/Cmd+B/I/U toggle Bold/Italic/Underline, Ctrl/Cmd+. toggles
  Superscript, Ctrl/Cmd+Shift+U/L upper/lowercase the selection (Title
  Case/Sentence case are toolbar-button-only, to avoid the browser-chrome
  collisions a keyboard shortcut risks), Shift+Enter inserts a soft line
  break (see `softLineBreak` in `model.go`). The toolbar mirrors all of
  this plus direct Bullet/Numbered List toggle buttons
  (`toggleListKind`), Columns:1-4 buttons (`SetColumnCount`), a
  paragraph-style picker (`<select id="toolbar-style">`, `document.
  SetBlockStyle`) whose options are rebuilt from `document.
  AllStyleNames()` (`refreshStyleOptions`, `styleeditor.go`) rather than
  the fixed Normal/Title/Subtitle/Heading 1-6 list this used to be a
  static HTML `<option>` set for -- a custom style created through the
  Style Editor (below) becomes choosable here immediately, a deleted
  one stops being. A Link button (`document.toggleCharacterStyleAllCursors`)
  applies that one built-in character-scoped style to the selection, a
  Strike button (`formatStrikethrough`) toggles Strikethrough the same
  way the Bold/Italic/Underline buttons do, and Color/Highlight are two
  `<input type="color">` pickers plus their own Clear buttons
  (`setSelectionColor/HighlightAllCursors`) -- Clear rather than a
  blank placeholder entry, since a color input always has *some*
  swatch value and can't itself represent "no override" the way the
  Size picker's own "0" entry does. A Size picker
  (`setSelectionFontSizeAllCursors`, a Default entry clearing the
  override back to inherit) sits next to the Font button, which opens
  the font picker (below) targeting the selection.
  A Pageless
  toggle (`document.Pageless` — see the paged-vs-pageless discussion in
  the layout section above), and a Page Size picker (Letter/A4/Custom
  — Custom prompting for width/height in inches, the same
  prompt-then-parse-then-clamp shape the Explode tool's own dialog
  uses). `resizeCanvas` sizes the canvas's backing
  store width to exactly match the current page's own width
  (`document.pageDimensions`) and its height to fill the browser window
  below the toolbar, since a US Letter page is 816px wide and the old
  fixed 720x640 markup default could never show one whole. Centering
  the page on screen is deliberately *not* this function's job: it's a
  single plain CSS rule in `index.html` (`margin: 0 auto` on the
  canvas element, inside a `#canvas-wrap` container that supplies the
  gray backdrop above/below a shorter canvas), rather than an internal
  offset the app computes and then has to thread through hit-testing.
  An earlier attempt centered the page by translating the Context2D
  draw pass and subtracting the same offset in `canvasLocal`, which
  worked but broke the assumption — relied on throughout the `e2e/`
  Playwright scripts — that canvas-local pixel positions are already document-space
  positions; it was dropped in favor of the CSS approach specifically
  because a non-zero canvas-vs-page offset is a problem that never
  needs solving anywhere else in the codebase. Because the canvas IS
  the page (no extra width for a gray backdrop or an offset to
  reconcile), `canvasLocal` stays almost the trivial
  `x - rect.Left, y - rect.Top` it always was — divided by `ed.zoom`,
  the one addition zoom (below) needed. `resizeCanvas` re-runs on
  startup, on every window `resize` event, whenever the page size
  itself changes (both branches of the `#toolbar-pagesize` change
  handler), and whenever the zoom picker itself changes.

  **Zoom** (`#toolbar-zoom`: Fit Width/Fit Height/100%/50%) turned out
  to need only two things, exactly as anticipated above: `resizeCanvas`
  sizes the canvas's backing store to `pageWidth * ed.zoom` (the actual
  "what should the zoom number be" decision is `resolveZoom` in
  `layoutmodel.go`, split out the same way every other sizing helper in
  that file is, purely so it has a plain native unit test: Fit
  Width/Fit Height divide the space actually available — the page
  body's own content width, or `resizeCanvas`'s own just-computed
  available height, respectively — by the page's matching dimension;
  100%/50% leave `ed.zoom` exactly as picked; an unlaid-out `0` width
  or a `0` page dimension leaves it unchanged rather than dividing by
  zero), and `redrawImpl` applies one
  `ctx.SetTransform(zoom, 0, 0, zoom, 0, 0)` (set fresh each frame, not
  compounded via `Scale`) before its very first draw call.
  `layoutDocument` and everything it measures through
  (`Context2D.MeasureTextWidth`) needs to know nothing about zoom at
  all: a canvas's text-measurement API reports widths for the font
  size as configured (`ctx.font`), unaffected by the current
  transform — only where subsequent `fillText`/`fillRect`/etc. calls
  actually land on the physical pixel grid is. So layout, `drawPages`,
  `drawBlockDecorations`, and `drawDesignOverlay` all stay entirely in
  *document* space, oblivious to zoom, exactly like `resizeCanvas`'s
  own doc comment predicted; the handful of places already computing a
  document-space viewport height from `ed.canvas.Height()` directly
  (`scrollToCursor`/`clampScroll`'s callers, the Design-mode hit-test
  setup, `drawBlockDecorations`'s own off-screen-row cull) divide by
  `ed.zoom` for the same reason `canvasLocal` does — a raw backing-store
  pixel count is no longer the same thing as a document-space
  viewport height once zoom isn't 1. `OnWheel`'s own `scrollY +=
  evt.DeltaY` gained the same division, since `DeltaY` arrives in
  screen pixels but `scrollY` is document units — without it, the same
  physical wheel motion would scroll a zoomed-in page faster than its
  content visually moves.

  **The toolbar reflects live selection/cursor state**, the same way
  Google Docs' own does: `updateToolbarState`, called every redraw
  right alongside `updateDebugState`, reads `document.currentFormat`/
  `currentBlockFormat` (`model.go`/`blocks.go`) and applies them to the
  controls. A toggle button (Bold/Italic/Underline/Strikethrough/
  Superscript/Link) gets an `active` CSS class (`#toolbar button.active`
  in `index.html`, the same look `style-editor-item.active` already
  used) only when its property is uniformly on across the current
  selection (or the character to the cursor's left, with none); it's
  removed the instant the selection spans both on and off. A `<select>`
  picker (Style/Size/Line spacing) is set to the uniform value via
  `SetValue`, or to `""` when mixed — which a native `<select>` with no
  matching `<option>` renders as no option highlighted (`selectedIndex
  -1`), so "blank" needs no placeholder option of its own beyond the
  ones the Size/Line-spacing pickers already had for "clear the
  override". The Font button (not a `<select>`, since its panel is a
  searchable list) shows the family name as its own text label when
  uniform, or resets to the default "Font" label when mixed or unset.
  Color/Highlight are the one deliberate exception: a native `<input
  type="color">` always has *some* swatch value and can't represent
  "mixed" or "no override" the way a `<select>` can, so
  `updateToolbarState` only ever writes a new swatch value when the
  property *is* uniform and non-empty, leaving it showing whatever it
  last did otherwise — a documented, practical compromise rather than
  an attempt to fake a blank color. Indent has no "current value"
  widget (Increase/Decrease are relative-step buttons, not a picker), so
  it's the one paragraph property this deliberately doesn't reflect.
  `document.currentFormat` and `blocks.go`'s `currentBlockFormat` are
  built on a small shared primitive, `uniform[T comparable]`
  (`Value`/`OK`) plus `selectionUniform`/`blockUniform`: scan a range
  (characters or blocks) through a `get` closure, return the shared
  value if every element agrees, or the zero value with `OK=false`
  ("mixed") the moment one differs — the exact "if more than one
  formatting option or style is present, show empty" rule stated
  outright. `currentBlockFormat` calls `spannedBlockRange`, not
  `spannedBlocks`, specifically because the latter's
  `collapseCursors()` call would silently discard multi-cursor state on
  every single redraw if a read-only query used it.

  **Autosave** is a debounce, not a per-keystroke write: `save()` --
  still called after every mutating action, no call site changed --
  now just marks the document dirty (`#save-status` flips to
  "Saving…") and (re)starts a `window.SetTimeout(ed.autosaveDelayMs)`
  timer via `window.ClearTimeout`/`SetTimeout`, so a fast typist's
  whole burst coalesces into one `LocalStorage.Set` (`flushSave`,
  which also flips the indicator back to "Saved") instead of one per
  character. `ed.autosaveDelayMs` defaults to `defaultAutosaveDelayMs`
  (1.5s) and is the one field a future autosave-interval config
  control needs to overwrite. A `beforeunload` listener calls
  `flushSave` directly as a last-few-keystrokes safety net for a tab
  closing mid-debounce -- `flushSave` re-marshals and re-writes
  unconditionally, so calling it with nothing actually pending is just
  a harmless redundant write, not a state check it can get wrong.

  `drawBlockDecorations` paints each line's gutter (a bullet/number, a
  quote bar) or background (a code block's tint) before its text, using
  that *specific line's* own effective column count
  (`columnCountsByLine(ed.doc.Blocks)`, computed once up front) to
  position it — a page can mix a two-column region with a one-column
  one, so there's no single page-wide count every line could share.
  It's also where a light gutter divider gets drawn, one short segment
  per row spanning just that row's own height, for any line whose own
  column count is more than 1 — `drawPages` itself stays column-count-
  agnostic (just page rectangles) for the same mixed-region reason: a
  full-page-height divider would be wrong wherever a page's later rows
  switch to a different column count. `#doc-state`'s `columns=` field
  reports the effective count *at the cursor's own block*
  (`effectiveColumnCount`), not a single document-wide value, since
  there no longer is one. The selection-highlight and caret-drawing
  passes loop over every live cursor, each with its own kind-aware row
  height. Underline
  is drawn manually (canvas text has no native text-decoration) as a
  short stroke under each underlined character, sized from the same
  layout `X` positions the selection highlight already uses; Superscript
  shrinks the font (baked into `fontFor` so layout's own
  `MeasureTextWidth` call reserves the right width) and raises the glyph
  visually at draw time only, without moving its stored baseline `Y` —
  cursor placement and hit-testing stay tied to the normal line, not the
  raised glyph. CRDT collaboration
  is opt-in via a `?sync=<url>` query param on the page's own URL
  (matching gojiberry's own `examples/collab-editor-app`'s `?role=`
  convention) — when present, a `docSync` is created and a 1.2s timer
  pushes local changes (`browser.FetchOpts`, `POST /ops`) and pulls
  everyone else's (`browser.Fetch`, `GET /ops`) against a
  `gojiberry/syncserver` relay; when absent, zero extra cost at all —
  no timer, no network call, no `crdt.Doc` even allocated. The demo
  welcome text is skipped whenever syncing is enabled and nothing's
  saved locally yet, since every participant injecting their own
  "Welcome to OnDesign..." intro would genuinely corrupt a shared
  document, not just look untidy.

  Design mode (the toolbar's own toggle button, `editor.designMode`) is
  a wholly separate interaction mode from ordinary text editing, kept
  that way deliberately: every other mouse gesture in this file places
  a text cursor or drag-selects, and mixing "move an object" into that
  would risk moving a frame by accident while typing. `drawDesignOverlay`
  paints every visible frame's border and four corner-handle squares
  (`visibleFrameInstances` discovers them straight from the document's
  own laid-out content, since column count/frame geometry are per-block
  now, not something to guess independently of content). `designHitTest`
  finds which frame -- and which part of it (body/edge/corner, via
  `designEdgeZone`'s hit-zone tolerance) -- the pointer is over;
  `cursorForHandle` picks the matching CSS cursor (`move`/`ns-resize`/
  `ew-resize`/`nwse-resize`/`nesw-resize`) so hovering previews what a
  drag from there would do before committing to one. A drag itself
  (`dragFrameState`, set on `OnMouseDown`, applied every `OnMouseMove`,
  cleared on `OnMouseUp`) snapshots the whole chain's frames once at
  drag-start and recomputes from that fixed baseline plus the total
  delta so far (`applyHandleDelta`, frames.go) -- not by compounding
  each individual mouse-move event's own small delta, which would drift
  under any rounding. Ctrl held at drag-start (captured once, not
  re-read mid-drag) decides whether the result is written to
  `ColumnFrames` (every page) or `PageFrames` (just this one) via
  `document.setFramesForColumn`. The Explode tool (`explodeMode`, a
  second, independent toggle that doesn't leave Design mode) turns the
  next frame click into a `window.Prompt` asking how many boxes, then
  `explodeColumn` re-partitions that column's current total extent into
  that many equal stacked frames, replacing whatever chain existed
  before.
- **`native_stub.go`** — a no-op `func main` for non-js/wasm platforms,
  the same trick `canvas-editor-app` uses: `model.go`/`blocks.go`/
  `linewise.go` carry no js/wasm-only dependency, so they build and
  unit-test natively via a plain `go test` (`model_test.go`), fast and
  without a browser, while `editor_test.go` separately drives the real
  `GOOS=js GOARCH=wasm`-built binary through Playwright. Also carries
  this package's `//go:generate go run ./cmd/genindex` directive (see
  the next bullet) -- placed here rather than on `main.gox` since a
  plain host-side `go generate ./...` skips any file `main.gox`'s own
  `js && wasm` build tag excludes, directive included.
- **`ui/`** (package `ui`, no js/wasm build tag -- it only ever runs
  host-side, during generation, never in the browser) — `index.html`'s
  entire `<body>` (the toolbar and every floating/modal panel) as gox
  component functions instead of one flat, ever-growing static HTML
  file: `toolbar.gox`, one file per panel (`findpanel.gox`,
  `linkpanel.gox`, `shortcutspanel.gox`, `outlinepanel.gox`,
  `specialcharpanel.gox`, `bulletlistpanel.gox`, `settingspanel.gox`,
  `pluginspanel.gox`, `styleeditorpanel.gox` -- the same feature
  boundaries `docs/architecture/feature-panels.md` already uses),
  `common.gox` (the shared `closeButton`/`modalPanel`/`panelHeading`
  helpers every simple single-column panel is built from), and
  `shell.gox`'s `Body()`, which composes all of the above into the
  full tree `cmd/genindex` renders. Every id/class here has to keep
  matching what `main.gox` and each feature's own wiring file
  (`fontpicker.go`, `styleeditor.go`, ...) already look up by string —
  there's no compiler check tying them together, only the e2e suite
  actually exercising every one of these elements through a real
  browser, which is what caught this split being correct (id-for-id,
  class-for-class) against the file it replaced.
- **`cmd/genindex`** — a small generator binary: renders `ui.Body()`
  via `gox.RenderString` and splices the result into `index.html`
  between a `GENERATED:BEGIN`/`GENERATED:END` marker pair, replacing
  only what's between them. `index.html` still has to exist as a real
  checked-in file either way -- `editor_test.go`'s own
  `httptest.FileServer` (and any other static-file server) can only
  serve what's actually on disk, so unlike a request-time SSR handler
  this renders once, ahead of time, the same "checked-in, regenerate
  on change" relationship `goxc`'s own `main.gox` -> `main.gox.go`
  transpilation already has. Everything *outside* the markers --
  doctype, `<title>`, the Google Fonts preconnect/`<link>`, the inline
  theme `<style>` block, and the `wasm_exec.js` `<script>` tag --
  stays hand-written directly in `index.html`, since none of it is
  interactive UI looked up by element id the way the toolbar/panels
  are. Wired into `make generate`/`go generate ./...` (via
  `native_stub.go`'s directive above), and confirmed idempotent
  (re-running it twice produces byte-identical output) and behavior-
  preserving (every id and class in the generated file matches the
  static file it replaced 1:1, and the full e2e suite -- which
  exercises essentially every element here -- passes unchanged).


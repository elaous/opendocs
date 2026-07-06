# OnDesign

An "Open IDE for Publishing": a block-based editor (Notion/Google Docs
-style writing) with a design/layout layer on top (the "InDesign"
half), aimed at RPG rulebooks/adventures and technical documentation.
Built on [gojiberry](https://github.com/elaous/gojiberry)'s `gox`
(one component tree renders to SSR HTML, a WASM-mounted DOM, or a
native Gio window) and, for the editor specifically, its
canvas-rendered text engine (`domrt/html`'s `Context2D`, the way
Google Docs' own editor renders — not `contenteditable`, not a
`<textarea>`).

## Where things stand

The project has gone through two directions so far — captured
honestly below rather than pretending only the current one ever
existed:

1. **`legacy/`** — the original direction: a server-rendered RPG
   content viewer (Encore + Atlas + Postgres + Gin, gox pages over
   static seed content). Still builds and its tests still pass; kept
   as a working reference, not deleted. See `legacy/README.md`.
2. **`editor/`** (current) — the actual "Open IDE" bet: a canvas
   -rendered, WASM-driven block editor, ported from and generalizing
   gojiberry's `examples/canvas-editor-app`.

## `editor/`

A separate Go module (`go.mod` here `replace`s
`github.com/elaous/gojiberry` with `../gojiberry`) — assumes gojiberry
is checked out as a sibling directory of this repo, the same
convention `legacy/` uses and gojiberry's own README documents for
external consumers.

- **`model.go`** — the document buffer: a flat sequence of characters,
  each with its own `Bold`/`Italic` format, a cursor/selection, and one
  `BlockMeta` per logical line (see `blocks.go`). `Chars`/`Fmt` being
  flat (not a rope/piece-table) is a known scaling limit, not an
  oversight — see "What's next" below.
- **`blocks.go`** — the actual "generic block model" this milestone was
  about: `BlockKind` (`Paragraph`, `Heading1`/`2`/`3`, `BulletItem`,
  `NumberedItem`, `Quote`, `Code`), one per logical line, with
  Markdown-style shortcuts that convert a line as you type it — `"# "`,
  `"## "`, `"### "` for headings, `"- "`/`"* "` for a bullet item,
  `"1. "` for a numbered item, `"> "` for a quote, `` ``` `` for code —
  the same "type a prefix + space" convention Notion and Google Docs
  use, consuming the typed prefix on conversion. `newlineSmart` (the
  dedicated Enter-key handler, distinct from a plain multi-line paste
  through `insert`) continues a list item's kind into a new line, or
  exits the list back to a plain paragraph when Enter is pressed on an
  already-empty item — matching those editors' actual behavior, not
  just inserting a line break.
- **`linewise.go`** — VSCode-style commands ported from
  `canvas-editor-app`: Alt+Up/Down (move the logical line), Shift+Alt
  +Down (duplicate it), Ctrl/Cmd+Left/Right with Shift to select by
  word boundary, Ctrl/Cmd+Shift+U/L (case transform) — all updated to
  move/keep each line's `BlockMeta` in sync with its text.
  `document`'s invariant, maintained by every mutating method across
  both files: `len(Blocks) == len(logicalLines())`, always.
- **`layout.go`** — word-wrap/hit-testing against the canvas's own
  `MeasureTextWidth` (so layout always matches what's actually drawn),
  now kind-aware: a heading gets a bigger font and taller row, a list
  item/quote/code block gets extra left indent for its gutter
  decoration. `hitTest`/`moveVertical` find a target row from the
  actual per-character `Y` layout computed, not a fixed-line-height
  guess, since row heights vary once headings are involved.
- **`main.gox`** — wires it all to a real canvas, a hidden `<input>`
  for real keyboard/IME/paste capture, mouse for click/drag-select, and
  wheel for scrolling (auto-following the cursor on edits, but not
  fighting a manual scroll — see `redraw` vs `redrawPreservingScroll`'s
  doc comments). `drawBlockDecorations` paints each line's gutter
  (a bullet/number, a quote bar) or background (a code block's tint)
  before its text.

### Running it

```
cd editor
go test .          # builds main.wasm, runs it through a real headless
                    # Chromium via Playwright, asserts on every block
                    # kind, shortcut, and regression -- see e2e/verify.js
```

Or in a browser:

```
cd editor
make wasm
python3 -m http.server 8080
# open http://localhost:8080/
```

### What's verified, and how

`editor/editor_test.go` + `editor/e2e/verify.js` (skips gracefully
without node/playwright/chromium): every Markdown shortcut actually
converting the right block kind and consuming its own trigger text,
Enter continuing a list item's kind and exiting an empty one back to
paragraph, Alt+Up/Down carrying a line's block kind along with its
text, and regression coverage for everything ported from
`canvas-editor-app` (click-to-position, drag-select, Bold/Italic,
word-boundary selection, case transform, scrolling with clamping).
Also confirmed by hand via a real screenshot: headings render at
distinct sizes, bullets/numbers/quote bar/code background all paint
correctly together in one document.

### What's next (known gaps, not oversights)

- **Rope/piece-table buffer.** `Chars`/`Fmt` are flat slices — fine at
  demo scale, not the "500+ pages without dropping below 60fps" a real
  document needs. This is gojiberry-side work (the buffer, not
  anything OnDesign-specific), tracked as the next step after this one.
- **Multi-cursor.** Also gojiberry-side, also next: every operation
  here assumes exactly one `Cursor`/`Anchor` pair.
- **CRDT-based collaboration.** Depends on both of the above landing
  first — a remote edit needs to rebase every local cursor's position
  correctly, which compounds directly with multi-cursor's own
  rebasing problem.
- **The layout/design ("InDesign") layer, semantic tags, and the
  sandboxed scripting engine** from the original product brief are all
  intentionally still ahead of this milestone, not forgotten.

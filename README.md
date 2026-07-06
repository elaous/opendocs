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

- **`model.go`** — the document buffer: a `buffer.GapBuffer` of `char`
  (rune + its own format together in one element, ported from
  gojiberry's `canvas-editor-app`) for O(1)-amortized insert/delete even
  in a large document, one or more simultaneous cursors (a primary
  `Cursor`/`Anchor` plus `ExtraCursors`), and one `BlockMeta` per
  logical line (see `blocks.go`). `charFormat` carries `Bold`/`Italic`/
  `Underline`/`Superscript`; `toggleSelectionFormat(AllCursors)` flips
  whichever one a `formatKind` selects via `fieldOf`, a pointer-to-field
  lookup instead of an if/else chain repeated per kind. `caseKind`
  generalizes upper/lowercase into four transforms
  (`transformCaseRange`): `caseUpper`/`caseLower` (flat per-character),
  `caseTitle` (capitalize each word), `caseSentence` (capitalize after
  `.`/`!`/`?`). `softLineBreak` (U+2028 LINE SEPARATOR) is Shift+Enter's
  character — a forced visual wrap that, unlike `'\n'`, never grows
  `Blocks` or splits the logical line, so (unlike `newlineSmart`) it
  fans out across every live cursor with no special-casing needed at
  all: `countRune`'s own `'\n'` count (what drives `Blocks` growth)
  simply never matches it. Every buffer-mutating command (`insert`,
  `backspace`, `delete`, format/case toggling) fans out across all live
  cursors via `forEachCursorDescending` — processes highest-to-lowest
  position so an edit never invalidates a not-yet-processed cursor,
  then rebases every already-processed cursor by each subsequent edit's
  length delta. The same descending order keeps the `Blocks` invariant
  correct for free: a lower character position always maps to a
  same-or-lower logical line index, so each cursor's own line-index
  math (recomputed fresh from `logicalLines()` right before its edit)
  only ever needs the document as it stands after all higher-position
  edits already applied. `BlockMeta` also carries a stable `ID`
  (`document.nextBlockID`, prefixed by a per-document `replica`
  identity) — sync.go's reason for existing: it's the key a
  `gojiberry/crdt.Block` registers under, so a remote peer's edit to
  "this exact line" still resolves correctly even after local
  inserts/deletes/reorders have changed that line's numeric index.
- **`sync.go`** — bridges `document`'s line-oriented buffer to
  `gojiberry/crdt`'s block-registry CRDT: each logical line becomes one
  `crdt.Block`, merged with `MergeCharCRDT` so concurrent edits to
  different parts of the same line's text both survive instead of one
  clobbering the other. `pushLocalChanges` diffs the document's current
  lines against what was last pushed and only registers what actually
  changed; `pullRemoteChanges` applies incoming ops and rebuilds *only*
  the lines whose merged content/kind actually differ from what's
  already shown — every untouched line keeps its exact
  Bold/Italic-formatted characters, since `crdt.Block.Content` has no
  concept of per-character formatting at all (a remotely-touched line's
  own formatting resets to plain — a deliberate, narrowly-scoped trade-
  off, not an oversight). Every live cursor is rebased by (line ID,
  column, line-index fallback) rather than a raw absolute offset, since
  a remote edit can insert/delete/reorder whole lines out from under a
  stale offset. `docSync`/its tests are fully native (no browser
  needed) — `main.gox` is only the thin transport layer on top (see
  below).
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
  just inserting a line break. `toggleListKind` is the toolbar Bullet/
  Numbered List buttons' direct alternative to typing `"- "`/`"1. "`:
  converts the primary line to the given kind, or back to `Paragraph`
  if it's already that kind. `newlineSmart`, the Markdown shortcuts, and
  `toggleListKind` are all single-line, single-cursor operations by
  nature — they collapse any active multi-cursor state to the primary
  first (the Markdown shortcut only when it actually fires, so plain
  multi-cursor typing that never matches a trigger is unaffected)
  rather than risk corrupting another cursor's position mid-conversion.
- **`linewise.go`** — VSCode-style commands ported from
  `canvas-editor-app`: Alt+Up/Down (move the logical line), Shift+Alt
  +Down (duplicate it), Ctrl/Cmd+Left/Right with Shift to select by
  word boundary, Ctrl/Cmd+Shift+U/L (case transform, now
  `transformSelectionCaseAllCursors` and fanning out across every
  cursor) — all updated to move/keep each line's `BlockMeta` in sync
  with its text. Move/duplicate-line collapse to the primary cursor
  first, same reasoning as `blocks.go`'s Enter/Markdown-shortcut
  handling. `document`'s invariant, maintained by every mutating method
  across both files: `len(Blocks) == len(logicalLines())`, always.
- **`layout.go`**/**`layoutmodel.go`** — word-wrap/hit-testing against
  the canvas's own `MeasureTextWidth` (so layout always matches what's
  actually drawn), kind-aware: a heading gets a bigger font and taller
  row, a list item/quote/code block gets extra left indent for its
  gutter decoration. `hitTest`/`moveVertical` find a target row from
  the actual per-character `Y` layout computed, not a fixed-line-height
  guess, since row heights vary once headings are involved. Split
  across two files so the pure-logic half (`layoutmodel.go`: the sizing
  helpers, `hitTest`, the `layout`/`charLayout` types, and the page-math
  below) carries no js/wasm build tag — only `layoutDocument` itself
  genuinely needs a real `Context2D` to measure text.

  Content is laid out onto discrete, fixed-size **pages** (`pageWidth`/
  `pageHeight`/margins/`pageGap`, prototype proportions, not yet
  configurable or DPI-accurate) rather than one indefinitely tall single
  column — the minimal pagination the staged multi-column layout item
  below depends on, since "text continues onto the next page" only
  means something once a real page exists to continue onto. The whole
  document lays out as one tall vertical strip of pages stacked with a
  visible gap between them (`pageTop`) — the same "continuous scroll,
  discrete pages" model Google Docs' page view or Word's print layout
  use — so `hitTest`/`moveVertical`/cursor math need no page-awareness
  at all: a character's `Y` is already its true position in that one
  tall coordinate space. `layoutDocument`'s own row-advance
  (`advanceRow`) is where pagination actually happens: a row that
  wouldn't fit within the current page's content bottom
  (`pageContentBottom`) starts the next page instead of the next row.
  `pagesSpanning` tells `main.gox`'s `drawPages` which page rectangles
  (white, bordered, against a gray backdrop) are worth painting for the
  current scroll position, so an off-screen page costs nothing to
  render.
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
  (`toggleListKind`). `drawBlockDecorations` paints each line's gutter (a
  bullet/number, a quote bar) or background (a code block's tint) before
  its text; the selection-highlight and caret-drawing passes loop over
  every live cursor, each with its own kind-aware row height. Underline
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
- **`native_stub.go`** — a no-op `func main` for non-js/wasm platforms,
  the same trick `canvas-editor-app` uses: `model.go`/`blocks.go`/
  `linewise.go` carry no js/wasm-only dependency, so they build and
  unit-test natively via a plain `go test` (`model_test.go`), fast and
  without a browser, while `editor_test.go` separately drives the real
  `GOOS=js GOARCH=wasm`-built binary through Playwright.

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

To try live collaboration, run a `gojiberry/syncserver` relay
alongside it (`Strategy: crdt.MergeCharCRDT` — it must match what the
client uses, or edits merge incorrectly, see `syncserver.Config`'s doc
comment) and open the same page with the same `?sync=` value in two
tabs (or two separate browser profiles, so they don't share
`localStorage`):

```
GOJIBERRY_SYNC_ADDR=:8081 go run ./cmd/syncserver   # from gojiberry's root, once Config.Strategy is set there
# then, with editor/ served as above:
# http://localhost:8080/?sync=http://localhost:8081  in two separate browser profiles
```

### What's verified, and how

`editor/editor_test.go` + `editor/e2e/verify.js` (skips gracefully
without node/playwright/chromium): every Markdown shortcut actually
converting the right block kind and consuming its own trigger text,
Enter continuing a list item's kind and exiting an empty one back to
paragraph, Alt+Up/Down carrying a line's block kind along with its
text, multi-cursor editing end to end (Alt+Click adding a second caret,
a single keystroke inserting at both, Escape collapsing back to one),
Ctrl/Cmd+B/I/U/. keyboard shortcuts and their toolbar-button
equivalents (plus toolbar-only Title Case/Sentence case and Bullet/
Numbered List toggle buttons), Shift+Enter's soft break landing as a
real U+2028 between two words without starting a new block, a short
document fitting on a single page and typing enough content flowing
onto a real second page (`pages=2`) with the text intact across the
break, and regression coverage for everything ported from
`canvas-editor-app` (click-to-position, drag-select, Bold/Italic,
word-boundary selection, case transform, scrolling with clamping).
`editor/model_test.go` covers the cursor and block-kind model natively
(no browser needed), including the rebasing-correctness case that
matters most: simultaneous edits at different cursors whose length
deltas differ, and multi-cursor edits that insert/remove lines, keeping
`len(Blocks) == len(logicalLines())` intact, plus Underline/Superscript
toggling, Title/Sentence case transforms, a soft break staying within
one block (and fanning out across multi-cursor, unlike `newlineSmart`),
and `toggleListKind` converting and reverting.
`editor/layoutmodel_test.go` covers the page-math helpers natively:
`pageTop`'s spacing, `pageContentBottom` always landing before the next
page's own top, and `pagesSpanning` covering exactly the visible range.
Also confirmed by hand via real screenshots: headings render at
distinct sizes, bullets/numbers/quote bar/code background all paint
correctly together in one document, and typing past a page's content
bottom visibly starts a new white, bordered page after a gray gap, with
the break landing between the exact two lines the debug state said it
would.

CRDT collaboration has its own two-tier verification. Natively (no
browser, `editor/sync_test.go`): two independent `document`+`docSync`
pairs exchanging Ops converge to identical text whether their edits
were disjoint or genuinely concurrent to the same line; a remote edit
never flattens an untouched line's Bold/Italic; a live cursor rebases
correctly by (line ID, column) when a remote edit inserts a line above
it, and falls back sanely when a remote edit deletes its own line
outright; `pushLocalChanges` only ever sends what actually changed.
End to end (`editor/sync_e2e_test.go` + `e2e/verify_sync.js`, also
skips gracefully without node/playwright/chromium): two genuinely
separate, storage-isolated browser contexts open the same document URL
against a real `gojiberry/syncserver` relay (`httptest`-backed, no
mocking) — an edit in one appears in the other, a second participant's
new line merges in alongside the first's rather than clobbering it,
and a Markdown-shortcut block-kind conversion on one side is visible
on the other, all purely through the sync relay, never shared
`localStorage`. Confirmed this suite genuinely exercises the network
path (not a false positive): it failed with the browser's own CORS
error before gojiberry/syncserver gained CORS headers, and passed once
that landed.

### What's next (known gaps, not oversights)

- **CRDT collaboration's own known limits.** `crdt.Block.Content` has
  no concept of per-character formatting, so a remotely-touched line's
  Bold/Italic resets to plain (untouched lines keep theirs exactly —
  see `sync.go`'s own doc comment). Block `Order` is recomputed as a
  plain line index on every push rather than preserved via
  `crdt.OrderBetween`, so inserting or removing a line looks like an
  `Order` change (and therefore a `Put`) for every line after it, not
  just the one that moved — correct, but chattier than a real
  gap-preserving scheme would be over a metered connection.
- **Multi-column layout**, staged in three phases (part of the
  layout/design "InDesign" layer below). Its prerequisite —
  `editor/`'s canvas laying out onto real, discrete, fixed-size pages
  (`pageWidth`/`pageHeight`, `layout.go`/`layoutmodel.go`) instead of
  one indefinitely tall single column — is now done, so "continues onto
  the next page" is literal, not a placeholder for future pagination:
  1. **Not yet started.** Connected vertical text columns side by side
     on a page (the user picks a count, up to 4) — text flows from
     column 1 into column 2, ..., into column *N*, then continues onto
     the next page once it overflows the last column, the same reading
     order a newspaper/magazine layout uses.
  2. Breaking an individual column into multiple stacked-but-linked
     text boxes (still one continuous text flow, just split across
     several repositionable frames) so a layout designer can move each
     piece around independently, InDesign's linked-text-frame model.
  3. Reshaping a column/text box's frame by dragging its vertices
     (arbitrary polygon shapes text wraps into, not just a rectangle),
     appliable to all columns at once or only a selected subset.
- **Typography.** Font size as a per-character/selection property
  (`charFormat` currently has no size field — every character uses the
  same `fontSize`, scaled only by block kind). Custom fonts: Google
  Fonts and other free web font sources first (loaded the same way any
  page loads a web font — no new architecture needed, just a font
  picker and `@font-face`/`FontFace` wiring), then, once an Electron
  desktop build exists, local machine fonts too (a browser tab can't
  read the filesystem for this; Electron's main process can).
- **Text elements**: images, tables, formulas, and a horizontal rule
  (`<hr>`-equivalent) — none of these fit the current `BlockKind` model
  (a single formatted-rune line) as-is; each needs its own kind of
  content (an image reference, a grid of cells, a math expression) with
  its own layout rules, not just another font/case transform.
- **Page elements**: running headers/footers, page numbers, and
  footnotes — none of these are part of the document's own linear text
  flow (a footnote's *marker* sits inline, but its *content* renders
  elsewhere, on the same page it's referenced from); they depend on
  pagination (done) but need their own per-page rendering pass on top
  of it.
- **Document elements**: an index (and, per the fuller structural list
  below, a glossary, appendices, and similar reference sections) —
  structural content generated *from* the rest of the document (an
  index's entries are page-number references collected across every
  page) rather than typed in at one place, closer to a build step than
  a block kind.
- **The layout/design ("InDesign") layer** — the other major piece from
  the original product brief, sketched out in more detail after
  discussing it directly: a layer *on top of* the text editor, the same
  way 3D software separates a build/modeling phase from a render phase.
  "Build" is authoring content against the semantic structure below;
  "render" is producing the actual paginated, styled output for a
  chosen template — the same separation a LaTeX document class or
  InDesign's own book/template tooling makes between content and the
  rules that lay it out. Print-design-aware specifically: it should
  know what a real book/magazine/zine/comic/RPG document actually needs
  (front matter — introduction, dedication, a letter to the reader;
  structural sections — index, glossary, appendices; chapter openings;
  page numbers; images; footnotes; headers/footers; RPG-specific
  content like stat blocks/character sheets) and guide the user toward
  filling those in — a wizard mode where the user checks off which
  structure templates apply (book, magazine, zine, comic book, RPG,
  ...) rather than starting from a blank page and having to know what a
  finished book needs. Templates themselves configurable the same way
  text styles already are in the editor, not hardcoded. Given the size
  of this, the plan is to validate the build/render split on a single
  minimal template (front matter + chapters + page numbers) before
  generalizing to the rest — designing the full template system against
  nothing real would be a lot of upfront speculation.
- **The sandboxed scripting engine** from the original product brief is
  intentionally still ahead of this milestone, not forgotten.

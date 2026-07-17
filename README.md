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
  `Underline`/`Strikethrough`/`Superscript`; `toggleSelectionFormat
  (AllCursors)` flips whichever one a `formatKind` selects via
  `fieldOf`, a pointer-to-field lookup instead of an if/else chain
  repeated per kind. `charFormat` also carries the typography
  overrides, the cascade's most specific layer: `FontSize` (absolute
  CSS px; 0 = inherit the block style's own multiplier-derived size),
  `FontFamily` ("" = inherit sans-serif, or code's monospace), and
  `Color`/`Highlight` (CSS color strings — in practice always an
  `<input type="color">`'s `#rrggbb`; "" = the default text fill / no
  highlight background), applied by `setSelectionFontSize/FontFamily/
  Color/Highlight(AllCursors)` — *sets*, not toggles, since a size or
  color picker names a target state ("24" twice still means 24), with
  the zero/empty value clearing back to inherit. Unlike Bold/Italic/
  size/family, Underline/Strikethrough/Highlight never touch `fontFor`'s
  CSS font string at all -- canvas text has no native text-decoration
  or background paint, so `main.gox`'s draw pass renders all three by
  hand: a manual stroke under (Underline) or through (Strikethrough)
  each run in the run's own resolved text color, and a filled rect
  painted before the glyph (Highlight), sized to that row's own height
  the same way the selection-highlight pass already is. `uniform[T
  comparable]` (`Value`/`OK`) plus `selectionUniform` report whether a
  given `charFormat` field is the same across every character in a
  range, or "mixed" (`OK=false`, the zero value) if it differs
  anywhere -- Google Docs' own convention for a toolbar control that
  spans more than one value. `document.currentFormat` builds one
  `formatState` (Bold/Italic/Underline/Strikethrough/Superscript/
  StyleName/FontSize/FontFamily/Color/Highlight, each a `uniform[T]`)
  for the primary cursor's own selection, or -- with none -- for the
  single character immediately to its left, the same "typing here
  inherits from the left" rule `insert` itself applies at `pos-1`, so
  an empty cursor position still reports the format that would apply
  if you started typing. `caseKind`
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
  `BlockMeta` also carries `ColumnCount`, the multi-column layout item's
  data model: column count is a page property that can change partway
  through a document ("half a page in two columns, the rest in one"),
  not a single document-wide setting, so it's encoded sparsely on
  whichever block actually changes it -- `0` means "inherit whatever
  was in effect at the previous block". `effectiveColumnCount` resolves
  that by scanning backward from an arbitrary block (used by
  `SetColumnCount` to find "what was in effect before this edit");
  `columnCountsByLine` computes the same thing for every line in one
  forward pass instead (used by `layoutDocument`/`main.gox`'s
  rendering, which need it for every line at once). `SetColumnCount` --
  the toolbar Columns:1-4 buttons' effect -- writes an open-ended
  marker on the cursor's own block when there's no selection (a mode
  switch: stays in effect for every following block until something
  else changes it), or a bounded one when there is: a closing marker
  restoring whatever value was in effect just past the selection gets
  written to the block right after it (unless that block already has a
  marker of its own), so the change can't leak past the selection.
  `resetBlockIfEmptyDoc` clears a stray `ColumnCount` the same way it
  already resets `Kind` when the whole document is deleted, for the
  same reason: an empty document should be a clean slate, not carry
  forward a layout mode from content that no longer exists. This is
  deliberately not an inline marker language threaded through the
  character buffer (ANSI-color-code style) -- encoding it as a plain,
  flat, per-block array instead keeps it compatible with the same
  per-character CRDT merge and O(1)-per-keystroke edit math the rest of
  this file depends on.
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

  Content is laid out onto discrete, fixed-size **pages** rather than
  one indefinitely tall single column — the minimal pagination
  multi-column layout depends on, since "text continues onto the next
  page" only means something once a real page exists to continue onto.
  The default page is **US Letter at CSS 96dpi** — 8.5in x 11in =
  816 x 1056 px, with the classic 1in (96px) margin on every side
  (fixed regardless of page size — a page-size picker changes the
  sheet, not the margin convention). Page size is a **per-document
  choice** (`document.PageSize`: "letter"/"a4"/"custom", the toolbar
  Page Size picker — a custom size prompts for width/height in
  inches), resolved by `pageDimensions()`; every page-geometry
  function (`columnContentWidth`/`columnLeft`/`pageForY`/`pageTop`/
  `pageContentBottom`/`pagesSpanning`/`defaultFrame`) is a `document`
  method that reads the document's own size, not a package constant,
  so two open documents can genuinely use different page sizes at
  once. The whole document lays out as
  one tall vertical strip of pages stacked with a visible gap between
  them (`pageTop`) — the same "continuous scroll, discrete pages" model
  Google Docs' page view or Word's print layout use. `layoutDocument`'s
  own row-advance (`advanceRow`) is where pagination actually happens: a
  row that wouldn't fit within the current page's content bottom
  (`pageContentBottom`) starts the next page instead of the next row.
  `pagesSpanning` tells `main.gox`'s `drawPages` which page rectangles
  (white, bordered, against a gray backdrop) are worth painting for the
  current scroll position, so an off-screen page costs nothing to
  render.

  The paged view has a per-document alternative: **pageless**
  (`document.Pageless`, the toolbar's Pageless toggle — Google Docs'
  own paged-vs-pageless choice, and like there a property of the
  document rather than a transient UI preference, since collaborators
  should see the same pagination). Pageless lays the whole document out
  as one continuous flow with no page breaks: `layoutDocument` swaps
  the per-page frame chains for a single effectively-bottomless frame,
  `drawPages` paints one endless sheet instead of page rectangles, and
  scrolling clamps against where the last character actually laid out
  rather than a page-count-derived height. Per-block column counts are
  ignored while pageless (a column only ever ends where a page bottom
  forces it to — with no page bottom, text would never reach a second
  column) and Design mode's frames don't apply, both matching the real
  product this mirrors; `document.pageAt` maps every click to "page 0"
  there, since a paged-view page-number guess would point past every
  character in a tall continuous document.

  A page's content area divides into `columnLeft`/`columnContentWidth`
  side-by-side columns (`columnGap` of whitespace between them, up to
  4), text flowing column 0 top-to-bottom, then column 1, ..., the same
  reading order a newspaper/magazine layout uses — degenerating exactly
  to the pre-columns single-column layout when a block's own column
  count is 1. Column count is per-block (`BlockMeta.ColumnCount`, see
  `blocks.go`), not a single page-wide setting, so `layoutDocument`
  tracks it via `columnCountsByLine` and re-derives its column grid at
  every block whose count actually changes rather than fixing one for
  the whole document. A region transition (the point where a block's
  column count differs from the block before it) always starts a fresh
  row, and either continues on the *same* page or forces a *new* one,
  depending on where the outgoing region left off: if it's still within
  column 0's own band, that band has room left on this page and the new
  region can pick up right where it stopped; if it had already
  overflowed into a later column, column 0's own band is necessarily
  packed solid to the page's bottom (that's the only way flow reaches a
  later column at all), so there's no safe room left without
  overlapping it, and the new region starts on a fresh page instead.
  This is what makes "half a page in two columns, the rest in one"
  actually renderable rather than mixing across a page while leaving
  overlapping content. A region that starts partway down a page also
  clips every column's frame chain on that one page to begin at the
  region's own first row (`regionTop`/`clampFrameChainTop`, frames.go):
  a column's default frame spans the full page height, so without the
  clip, the region's *later* columns would start at the page's very
  top — laying their text straight over the previous region's rows (a
  two-column region following a one-column intro used to paint its
  second column over the intro's full-width lines exactly this way).

  `hitTest` no longer takes a column parameter: since column count can
  vary per block, there's no single page-wide count left to resolve a
  click's X against ahead of time. Two side-by-side columns share the
  same Y range (column 2's row 5 sits at the same Y as column 1's row
  5), so a plain "nearest Y" search could pick the wrong column if the
  caller doesn't also know which one the click's X falls into — instead
  of requiring that up front, ties on Y distance are broken by X
  distance directly against the actual character positions
  `layoutDocument` already computed. Columns never overlap in X
  (`columnGap` always separates them), so whichever column's characters
  are actually under the click always wins that tie-break, with no need
  to know how many columns exist at all. `moveVertical` still checks
  that an ArrowUp/Down target shares the same `Page`/`Column` as the
  cursor's current position before moving there — `Line` increases
  monotonically as text flows column to column then page to page, so
  "the next `Line` index" can legitimately belong to a different column
  entirely; failing that check clamps in place instead of jumping the
  cursor sideways.

  **Paragraph spacing/first-line indent** (`Style.SpaceBefore`/
  `SpaceAfter`/`FirstLineIndent`) needed two small pieces of pending
  state inside `layoutDocument` itself, both consumed the instant a row
  is actually committed rather than eagerly, so a candidate row
  `advanceRow`'s own float-retry loop ends up discarding never burns
  either: `pendingBlockGap` (the outgoing block's `SpaceAfter` plus the
  incoming block's `SpaceBefore`, `+=`'d rather than `=`'d at each `\n`
  transition so a floating image's own line -- which commits no row of
  its own -- can't silently swallow an earlier block's `SpaceAfter`) is
  added into exactly one `advanceRow` call's `nextY`, then dropped;
  landing on a fresh frame/column/page always discards it outright (no
  orphaned gap at the top of a new page). `firstLineIndentPending` (set
  whenever `ind`/`firstLineExtra` are recomputed for a new block) makes
  `rowIntervalsHere` add `firstLineExtra` on top of `ind` for exactly
  the next row actually established by `startRow`/`advanceRow` -- a
  read-only check inside `rowIntervalsHere` itself, cleared only once a
  row is genuinely committed, not on every candidate `advanceRow`'s
  retry loop considers. Both default to zero-effect (no gap, first line
  matches the rest of the paragraph) for every built-in `Style` and a
  document's very first block never gets `SpaceBefore` applied at all
  (there's nothing above the page's own top margin to space away from,
  and dozens of `e2e/verify_layout.js`'s own hand-computed "content
  starts at 96, 96" assertions depend on that staying true) -- so this is a
  purely additive change with no effect on any document that's never
  touched these fields.
- **`frames.go`** — multi-column layout phase 2's data model: a `Frame`
  (`X, Y, W, H`, absolute document coordinates, the same space
  `charLayout.Y` uses) is what a column becomes once Design mode
  explicitly repositions/resizes/reshapes/splits it, replacing the
  purely computed `columnLeft`/`columnContentWidth`/`pageTop`/
  `pageContentBottom` rect (`defaultFrame` synthesizes that same rect
  as a `Frame`, so "never touched" and "explicitly overridden" are
  handled identically everywhere else). Column count already varies
  per block (`BlockMeta.ColumnCount`); frame geometry adds a second,
  independent axis on top of it — column *N* still flows top-to-bottom
  then on to column *N+1*, but *where* column *N* actually sits, and
  whether it's one rectangle or several stacked ones, can now be
  explicit instead of always page-geometry math. Two maps hold that:
  `ColumnFrames` (keyed by column index) is a *template* applying to
  every page using that column, the default for a Ctrl-less Design-mode
  edit — the same way editing a paragraph style changes every paragraph
  using it; `PageFrames` (keyed by `frameKey{Page, Column}`) is a
  one-off override for a *single* page, a Ctrl-held edit, taking
  precedence over the template (InDesign's per-page override on top of
  a master-page template). `effectiveFrames` resolves both into
  "whatever chain is actually in effect", always at least one `Frame`.
  Both maps round-trip through `marshalDocument`/`unmarshalDocument` as
  sorted slices (`serializedColumnFrame`/`serializedPageFrame`), since a
  struct map key like `frameKey` isn't valid JSON and map iteration
  order isn't deterministic. `applyHandleDelta` is the actual resize/
  reshape math for a Design-mode drag started on a frame's body, one
  edge, or one corner (both adjoining edges at once) — clamped to
  `minFrameSize` so a drag can't collapse or invert a frame, keeping
  whichever edge is supposed to stay fixed actually fixed rather than
  silently drifting. Deliberately a known, documented scope limit: a
  frame override is keyed by (page, column index), not by which
  multi-column *region* on that page it belongs to, so a page mixing
  two regions that each have their own "column 0" (phase 1 and phase 2
  both in play on the same page, an advanced combination) would have
  both regions share one override.
- **`styles.go`** — named paragraph/character styles: a document-level
  style sheet (`document.Styles`) a block (`BlockMeta.StyleName`) or a
  character run (`charFormat.StyleName`) references instead of picking
  raw font/size/weight/indent directly, the way real word processors
  and InDesign separate "what role does this text play" from "what
  does that role look like". `Style` carries paragraph-level fields
  (`IndentExtra`, `LineHeightMultiplier`, `SpaceBefore`/`SpaceAfter`,
  and `FirstLineIndent` -- extra indent for just a block's own first
  visual row, on top of `IndentExtra`, which applies to every row;
  positive is the traditional "indent the first line" look, negative a
  hanging indent) and character-level ones (`Bold`/`Italic`/`Underline`,
  `CharacterStyle: true` for a style like Link that applies to a run
  of characters rather than a whole block, and `FontFamily`, a
  style-level font override `fontFor` falls back to after the block
  `Kind`'s own intrinsic default but before a character's own explicit
  `charFormat.FontFamily`, which still wins outright as the cascade's
  most specific layer -- set through the Style Editor's own font field,
  see `styleeditor.go` below). `builtinStyles` ships
  Normal/Title/Subtitle/Heading 1-6/Link out of the box — Heading 1-3's
  multipliers deliberately match this system's pre-migration hardcoded
  values exactly, so a document that's never touched styles renders
  identically to before this file existed. `resolveStyle` looks in the
  document's own overrides first, then the built-in table, then falls
  back to `Normal` for a stale/unrecognized name (a saved reference to
  a since-deleted custom style, say) rather than erroring — the same
  "degrade gracefully" convention `parseBlockKind` already uses.
  `styleForBlock` resolves a block's own explicit style or the default
  implied by its `Kind` (`defaultStyleNameForKind`: Heading 1/2/3 for
  the matching `BlockKind`, Normal otherwise — what lets "Heading 4"
  through "Heading 6" exist as styles at all, even though only three
  heading `BlockKind`s and only `"#"`/`"##"`/`"###"` Markdown shortcuts
  exist: a block's `Kind` can stay `BlockParagraph` while its `Style`
  is "Heading 5", the same way a real word processor lets any
  paragraph style apply regardless of how the paragraph is
  structured) — with `BlockMeta`'s own direct
  `LineHeightMultiplier`/`IndentExtra`/`SpaceBefore`/`FirstLineIndent`
  overrides (0 = inherit, same footing as `charFormat.FontSize` --
  `SpaceAfter` has no `BlockMeta` override, Style Editor-only) merged
  on top, the
  paragraph-formatting cascade's most specific layer: every caller of
  `styleForBlock` (`indentFor`/`lineHeightFor`/`rowHeightForLine` via
  `layoutDocument`, `drawBlockDecorations`, `effectiveStyle`, ...)
  picks this up for free, the same way they already pick up a
  `StyleName` change with no changes of their own. `effectiveStyle` cascades a character style's own
  Bold/Italic/Underline onto the block style's ("more specific wins",
  the same rule CSS's own cascade uses) for the specific character a
  caller's asking about. `layoutmodel.go`'s `fontFor`/`indentFor`/
  `lineHeightFor` all resolve through a `Style` now instead of
  switching on `BlockKind` directly — each keeps only the sizing quirks
  that are genuinely intrinsic to a block's structural `Kind` rather
  than part of the named-style system: `BlockCode`'s monospace font
  family and `BlockQuote`'s always-italic text (`gutterIndentFor`,
  `indentFor`'s renamed former self, similarly keeps the bullet/
  numbered/quote/code gutter-reservation switch, with `style.
  IndentExtra` now added on top rather than replacing it).
  `SetBlockStyle` (the toolbar style picker's effect) sets `StyleName`
  on every block a selection spans (or just the cursor's own block with
  none) — direct and bounded, unlike `SetColumnCount`'s open-ended
  "from here on" default, since a paragraph style is a per-block
  property, not a page-wide mode. `spannedBlocks` factors that same
  span resolution out for `SetBlockLineHeightMultiplier`/
  `SetBlockSpaceBefore`/`SetBlockFirstLineIndent` (the toolbar's Line
  Spacing/Space Before/First-Line Indent pickers, each set-not-toggle
  like the Size picker: "0" is every one's own placeholder entry,
  clearing back to inherit -- `SetBlockFirstLineIndent` is the one
  exception where a *negative* value, a hanging indent, is a real,
  intentionally supported setting rather than something to clamp away)
  and `IncreaseBlockIndent`/`DecreaseBlockIndent` (the Indent buttons) --
  the latter two step every spanned block's own *current effective*
  indent (`styleForBlock(li).IndentExtra`, already merging any prior
  override with whatever the block's `Style` contributes) by
  `indentStepPx` (20px, matching `gutterIndentFor`'s own list-item
  gutter width), clamped to never go negative, rather than setting one
  uniform value across the whole span -- a selection spanning blocks at
  different indents should each step from *their own* starting point,
  the same way Word/Docs' own indent buttons behave. This is what lets
  a selection get its own line spacing/indent/space-before/first-line-
  indent directly, without a named `Style` at all -- the Style Editor's
  own matching fields remain a different, reusable target, not a
  replacement for this. `IncreaseBlockIndentRight`/
  `DecreaseBlockIndentRight` (the toolbar's own Right Indent buttons)
  are `IncreaseBlockIndent`/`DecreaseBlockIndent`'s mirror image for a
  new, independent `Style`/`BlockMeta.IndentRight` field -- a
  paragraph indented from the right edge separately from its own left
  indent, the same stepping/clamping behavior, just narrowing a row's
  *right* edge instead of pushing its left one in. Unlike
  `IndentExtra`, `IndentRight` has no `gutterIndentFor`-style
  intrinsic-per-`Kind` component to add on top of (no `BlockKind`
  reserves a gutter on the right side), so `indentFor` stays untouched
  -- `layoutDocument` (`layout.go`) instead tracks the current block's
  own resolved `IndentRight` (`indR`, alongside `ind`, refreshed at
  every block transition the same way) and subtracts it everywhere a
  row's right bound feeds into word-wrap (`rowIntervalsHere`'s own
  span, `startRow`'s empty-interval fallback) and into
  `applyRowAlignment`'s own row width (`openRow`) -- so right indent
  correctly narrows what a centered/right/justified row has to work
  with, not just what a plain left-aligned one wraps against.
  `spannedBlocks` collapses extra cursors first (a paragraph-format
  command is inherently primary-cursor-only), which makes it unsafe to
  call from a read-only query that runs on every redraw; `currentBlockFormat`
  (the toolbar's paragraph-side reflection, alongside `model.go`'s
  `currentFormat`) instead calls `spannedBlockRange`, `spannedBlocks`
  minus that mutation, and `blockUniform` (the block-level counterpart
  to `selectionUniform`) to report a `blockFormatState` -- the spanned
  blocks' *resolved* `StyleName` (`defaultStyleNameForKind`'s fallback
  already applied, since that's the concrete option the Style picker
  itself offers) and `styleForBlock`'s own resolved
  `LineHeightMultiplier`/`IndentExtra`/`SpaceBefore`/`FirstLineIndent`,
  each "mixed" if it differs across the span.
  `toggleCharacterStyle(AllCursors)`
  (the toolbar Link button's effect) mirrors `toggleSelectionFormat`'s
  own first-character-decides toggle rule, just writing a `Style` name
  instead of flipping one bool field. `SetStyle`/`DeleteStyle` are the
  write paths `styleeditor.go`'s own Save/New/Delete actions go
  through -- the only ones that ever populate/mutate `document.Styles`
  beyond loading an already-saved document, since nothing before this
  existed to create or edit a style at all, only apply an existing
  one. `AllStyleNames` returns every name `resolveStyle` can resolve
  (`styleOrder`'s fixed built-in order, then custom names
  alphabetical), the list both the toolbar's style `<select>`
  (`refreshStyleOptions`) and the Style Editor's own picker render
  from, so a style created in one place is immediately choosable in
  the other. `isBuiltinStyleName` is just `styleOrder` membership,
  letting the Style Editor's Delete button say "Reset to Default" for
  a built-in versus "Delete Style" for a wholly custom name, even
  though `DeleteStyle` itself does the identical `delete(d.Styles,
  name)` either way.
- **`fontpicker.go`** (wasm-only) — a searchable panel (`#font-picker`
  in `index.html`, opened from the toolbar's Font button) that renders
  each candidate family in its own face, live-preview style: the four
  always-available builtins (Default/serif/monospace/Lora) plus,
  opt-in via a `?fonts=<url>` page-URL param (the same convention
  `?sync=` already uses for `gojiberry/syncserver`), whatever a
  [`gojiberry/fontserver`](https://github.com/elaous/gojiberry)
  instance at that URL reports for its local font directory and the
  Google Fonts catalog (`loadFonts`, fetched in a goroutine since
  `browser.Fetch` blocks on `domrt.Await`). `renderFontPickerList`
  search-filters and caps what's actually rendered
  (`fontPickerPreviewCap = 50`) so a large Google catalog doesn't try
  to load hundreds of font files just because the panel opened --
  narrowing the search reaches anything past the cap.
  `ensureFontFaceLoaded` lazily injects, once per family: one
  `@font-face` rule per local variant for a local-repo font (so the
  browser picks the matching weight/style face the same way it would
  for any ordinarily-declared font, preserving Bold/Italic fidelity),
  or a Google `css2` `<link>` (the same convention `index.html`'s own
  Lora `<link>` already uses, no API key needed) for a Google font.
  `onFontPicked` decouples "a font was picked" from "where it goes" --
  `wire` points it at `applyFontToSelection` by default;
  `styleeditor.go`'s own font field retargets it for the duration of
  one pick instead of needing a second picker implementation.
- **`styleeditor.go`** (wasm-only) — a modal panel (`#style-editor`)
  listing every name `document.AllStyleNames()` returns; clicking one
  loads its current properties (`loadStyleIntoEditor`) into a form the
  user can edit and `saveStyleEditorStyle` writes back via
  `document.SetStyle`, redrawing immediately since every block/
  character referencing that style needs to reflect the edit right
  away. `newStyleEditorStyle` prompts for a name (the same
  prompt-then-parse shape the Explode tool's own dialog and the custom
  page-size dialog already use) and seeds Normal-like defaults; it
  does not apply itself to the current selection, the same way
  creating a paragraph style in a real word processor doesn't
  retroactively reformat whatever you were typing. The form's own Font
  field opens the shared font picker with `onFontPicked` repointed at
  `pickFontForStyleEditor`, which writes into the in-progress edit
  instead of the selection and restores the default destination
  immediately after. The font picker's own CSS `z-index` sits above
  the style editor's full-viewport modal backdrop specifically so this
  works -- opened from inside the modal, it would otherwise render
  underneath it.
- **`configmodel.go`**/**`config.go`** — the settings panel
  (`#settings-panel`): theme (light/dark), the autosave debounce
  interval (`main.gox`'s `save()`), and the default page size a brand
  new document starts with. Split the same way `layout.go`/
  `layoutmodel.go` are: `configmodel.go` carries `appConfig` itself,
  `defaultConfig`, and `parseConfig` (JSON decoded on top of
  `defaultConfig`'s own values, so a saved object missing a field --
  an older save, from before that field existed -- still gets a sane
  value for it instead of Go's own zero; empty or corrupt JSON
  degrades to `defaultConfig` wholesale) with no js/wasm dependency of
  its own, so it gets a plain native unit test; `config.go`
  (wasm-only) is the thin `LocalStorage`/DOM layer on top --
  `loadConfig`/`saveConfig` read/write a *separate* key
  (`configStorageKey`) from the document's own `storageKey`, since
  these are browser/user preferences that outlive any one document,
  not part of a document's own content. `applyConfig` pushes the
  current config onto the running editor: `ed.autosaveDelayMs` and a
  `dark` class toggled on `<body>` that `index.html`'s CSS variables
  key off of -- deliberately only the app's own *chrome* (toolbar,
  panels, backdrop, debug text), never the canvas/page itself, which
  stays white paper regardless of theme the same way Google Docs'/
  Word's own dark modes leave the document alone. `DefaultPageSize`
  only ever reaches `loadDocument` at the moment a *genuinely new*
  document is created (nothing saved yet, or collaboration is pulling
  a shared one) -- opening an already-saved document keeps whatever
  page size it was saved with, the same way a preference change
  doesn't retroactively resize a file you already have open.
  `DefaultBulletSymbol` is the settings panel's own "Default bullet
  symbol" field: what `drawBlockDecorations` (`main.gox`) paints in
  front of a `BlockBulletItem`'s own text, resolved through
  `effectiveBulletSymbol` (empty degrades to `defaultBulletSymbol`,
  a plain "•", the same fallback shape `isValidStorageBackend`'s own
  degrade-to-default gives `StorageBackend`) rather than the prior
  hardcoded literal -- unlike `DefaultPageSize`, this genuinely is a
  live rendering input, not a creation-time-only default, so
  `saveSettingsPanel` redraws immediately on Save the same way a
  theme change already does, rather than waiting for the next edit or
  reload.
- **`storagemodel.go`**/**`storage.go`** — the storage-adapter
  abstraction the settings panel's "Storage backend" picker exposes,
  split the same way `configmodel.go`/`config.go` are:
  `storagemodel.go` (no js/wasm dependency) carries the `StorageAdapter`
  interface (`Save`/`Load`/`Delete`/`List`, all keyed by document ID),
  `StorageMeta`, and the three backend-name constants
  (`storageBackendLocalStorage`/`IndexedDB`/`Remote`) plus
  `isValidStorageBackend`, the same "a corrupt or outdated saved value
  degrades to a safe default rather than erroring" posture
  `parseConfig` already has for the rest of `appConfig`.
  `configmodel.go`'s `appConfig` gained two fields for this --
  `StorageBackend` (the "default adapter" a document manager's own
  config would otherwise carry, until task 81 exists to hold it) and
  `StorageRemoteURL` -- both surfaced in `#settings-panel` next to the
  existing theme/autosave/page-size fields. `storage.go` (wasm-only)
  implements the three backends `storageAdapterFor(cfg)` chooses
  between:
  - **LocalStorage** (`localStorageAdapter`, still the default --
    upgrading this editor never silently switches an existing user's
    storage) -- `storageDefaultDocID` (today's one and only document
    ID) maps onto `storageKey`, the exact same unprefixed key this
    editor always saved under, so nothing needs migrating; any other
    ID gets its own `"ondesign-doc-"`-prefixed key instead, ready for a
    future document manager to use without a redesign.
  - **IndexedDB** (`indexedDBAdapter`) -- built directly on
    `gojiberry/domrt/browser`'s existing `OpenDatabase`/`Database`/
    `Transaction`/`ObjectStore` wrapper (a single `documents` object
    store, keyed by `id`), opened lazily on first use so picking this
    backend in Settings without ever saving never prompts the browser
    for anything. `ObjectStore.GetAll` (added to `gojiberry` alongside
    this) backs `List`.
  - **Remote** (`remoteAdapter`) -- a plain `fetch`-based HTTP client
    (`browser.Fetch`/`FetchOpts`, the same blocking-via-channel
    convention `awaitIDBRequest` already uses) for a
    `gojiberry/docstore` server's API (`PUT`/`GET`/`DELETE /docs/{id}`,
    `GET /docs`). This is the adapter that makes Postgres/MongoDB/S3/
    local-filesystem storage reachable at all: a browser can't speak
    any of those wire protocols directly, so `docstore`'s own
    `Adapter` (Memory/LocalFS/Postgres/MongoDB/S3, see
    `gojiberry`'s own README) lives entirely server-side, chosen by
    the server operator's `GOJIBERRY_DOCSTORE_BACKEND`, completely
    independent of which client-side adapter (`LocalStorage`/
    `IndexedDB`/`Remote`) any given browser picks. Switching *either*
    side's backend is a config change, never a rebuild.
  `main.gox`'s `flushSave`/`loadDocument` now go through `ed.storage`
  (an interface field, rebuilt by `saveSettingsPanel` the moment a
  backend switch is saved, so it takes effect on the very next
  autosave without a reload) instead of calling `browser.LocalStorage`
  directly -- the only change to either function beyond the interface
  indirection itself.
- **`findreplacemodel.go`**/**`findreplace.go`** — Find & Replace
  (`#find-panel`, opened by the toolbar's Find button or Ctrl+F), split
  the same way `undomodel.go`/`undo.go` are: `findreplacemodel.go` (no
  js/wasm dependency) carries `findMatch`/`findMatches` (a plain
  substring scan honoring `matchCase`/`wholeWord`, non-overlapping the
  same way `pluginapi.go`'s own `findReplace` already is), its
  regex-mode counterpart `findMatchesRegex` (a Go `regexp` pattern
  instead of a literal substring, `(?i)` prepended for
  case-insensitivity rather than lowercasing text/pattern the way
  `findMatches` does -- a lowercase transform doesn't survive
  character classes/quantifiers the way a literal string does; byte
  offsets from Go's own `regexp` are converted to rune offsets since
  `findMatch` indexes by rune everywhere else), `scopeMatches` ("search
  within selection": a plain filter to matches entirely within
  `[lo, hi)`, applied over the otherwise-identical whole-document match
  list rather than re-deriving matches from a narrowed substring, so
  every surviving match's own `Start`/`End` needs no rebasing), and the
  document methods built on all three (`findAll`/`findAllRegex`,
  `selectMatch`, `replaceMatch`, `replaceAllMatches`) -- all natively
  unit tested. This is a distinct code path from `pluginapi.go`'s
  `findReplace`: that one is an always-case-sensitive whole-document
  replace-all with no notion of individual match positions, built for a
  plugin script with no cursor of its own; the panel needs to highlight
  and step between individual matches, so it needs their positions kept
  around between redraws. `findreplace.go` (wasm-only) is the panel
  wiring: search-as-you-type (an `input` listener recomputes matches on
  every keystroke, the same pattern the font picker's own search field
  already uses) with a live "current/total" counter (or a regex compile
  error in `#find-error`, `"--"` standing in for the count while one's
  showing), Enter/Shift+Enter or the panel's own arrow buttons stepping
  between matches (wrapping at either end), and Replace/Replace All
  (the latter reusing `replaceAllMatches`'s highest-position-first
  application so an earlier replace's length change never invalidates a
  later one's still-pending position). Match Case/Whole Word/Regex/Find
  in Selection are VSCode-style icon *toggle buttons* (`.active` class,
  the same convention the toolbar's own alignment buttons use), not
  checkboxes -- `toggleFindToggle`/`toggleFindRegex`/`toggleFindScope`
  each flip one, shared between the button's own click handler and a
  matching keyboard shortcut on the query field (Alt+C/Alt+W/Alt+R,
  VSCode's own bindings for the same three; Find in Selection is
  mouse-only, matching VSCode). Turning Regex on disables (and
  un-presses) Whole Word -- a regex author writes their own `\b`
  boundary rather than composing the two automatically. Find in
  Selection captures the current selection's own bounds once, at the
  moment it's switched on (not re-read live on every recompute, which
  would silently move the scope out from under a search already in
  progress as the panel stays open and the document keeps changing) --
  and does nothing if there's no selection to capture; it resets when
  the panel closes (unlike the other three toggles, which persist
  between opens the way VSCode's own find widget does), since a frozen
  range tied to a selection that may no longer exist by the next open
  would silently search the wrong text with no visible reason why.
  Every match is highlighted directly on the canvas (`
  drawFindHighlights`, called from `redrawImpl`) using the same
  per-character rect-painting technique the selection-highlight loop
  already does, with the current match in a stronger color than the
  rest. Unlike the style editor/settings/plugins panels, `#find-panel`
  is a floating bar with no full-viewport backdrop -- the whole point
  of live highlighting is seeing it land on the document underneath,
  which a modal's dark overlay would hide.
- **`linkmodel.go`**/**`link.go`** — Insert Link (`#link-panel`, opened
  by the toolbar's Link button) and its hover-preview tooltip
  (`#link-preview`), split the same way `undomodel.go`/`undo.go` are.
  `charFormat` gained a real `Href` field alongside the pre-existing
  `StyleName == "Link"` character style (round-tripped through
  `run`/`marshalDocument`/`unmarshalDocument` like every other
  per-character field) -- before this, the toolbar Link button only
  ever toggled the visual style with nowhere for a destination to
  live at all. `linkmodel.go` (no js/wasm dependency, natively tested)
  carries `document.insertLink(label, href)`, which replaces the
  primary cursor's own selection (or inserts fresh text at its
  collapsed position) with `label`, styled `Link` with `Href` set to
  `href`, then collapses to a single cursor right after it -- a
  single-target dialog action, the same collapse-to-primary posture
  `findreplacemodel.go`'s own `selectMatch` takes, not a per-cursor
  multi-cursor one; and `document.linkAt(pos)`, which reports the href
  of the character immediately before `pos` if it's a non-empty Link
  run, the same "character immediately before" convention `insert`'s
  own formatting-inheritance already uses. `link.go` (wasm-only) is
  the panel wiring: `openLinkPanel` prefills the label field from the
  current selection's own text (empty for a collapsed cursor) and
  rebuilds a "link to a heading in this document" dropdown from
  `outlinemodel.go`'s `document.outline()` -- a lightweight,
  no-navigation-required stand-in for a real cross-document link
  search, since picking a heading just fills the href field with an
  internal anchor (`outline:<pos>`) a hover preview shows like any
  other href, with no actual jump-on-click wired up. The hover
  preview itself hooks into the canvas's existing `OnMouseMove`
  handler: whenever the pointer sits over a `linkAt`-positive
  position and no drag/selection is in progress, `showLinkPreview`
  positions a small `position: fixed` tooltip just below-right of the
  pointer with the href as its text; moving off the link (or off the
  canvas entirely, via a `mouseleave` listener) hides it again.
- **Text alignment** (`Style`/`BlockMeta.Alignment`, the toolbar's
  Align Left/Center/Right/Justify buttons) — left/center/right/justify,
  on the same `""`-means-inherit footing `StyleName` itself uses (not
  `IndentExtra`'s 0-means-inherit, since `"left"` -- the meaningful
  default -- isn't Go's own zero value for a string); `normalizeAlignment`
  (`layoutmodel.go`) degrades an unset or unrecognized value to `alignLeft`
  the same way `parsePageSizeName` degrades an unrecognized page size.
  `SetBlockAlignment` (`blocks.go`) sets it across every block a
  selection spans, the same `spannedBlocks`-based pattern
  `SetBlockLineHeightMultiplier`/`IncreaseBlockIndent` already use.
  Actually shifting a row's characters is a genuinely separate second
  pass, `applyRowAlignment` (`layoutmodel.go`, pure and natively
  tested): `layoutDocument` (`layout.go`) itself only ever produces a
  left-aligned position (text starting flush at a row's own available
  left edge) in its single character-by-character streaming pass, so
  rather than teach that already-dense loop to redistribute space
  mid-stream (before a row's own full width is even known), it threads
  through a small amount of *extra* per-row bookkeeping alongside the
  existing left-aligned `charLayout` output -- each row's own actual
  start X, the X immediately past its own last character, and the
  frame's full available width -- and a `rowOpen`-guarded open/close
  pair (`openRow`/`closeRow`) at every point a row genuinely begins or
  ends (a `\n`, a soft break, a mid-word wrap, a column-region
  transition, or the document's own end), so a floating image's own
  row-less line contributes neither a stray open nor an unmatched
  close. `applyRowAlignment` then runs once as a clean second pass
  over the finished `lay.Chars`: center/right shift a whole row by a
  fixed offset; justify (`justifyRange`) stretches only the row's own
  *interior space characters* (InDesign/Word's own convention --
  stretching the letters themselves, not just the gaps between words,
  would visibly distort them), skipping a row with no interior space
  at all (one long word -- nothing to stretch) and, deliberately,
  every paragraph's own last row (a short final line stretched flush
  to the margin reads as a mistake in every real word processor, not a
  deliberate choice). Known, documented scope limit: the available
  width used is always a row's full frame width, never narrowed for a
  row a floating image's exclusion rect actually split into more than
  one horizontal interval -- floats combined with non-left alignment
  is a rare enough combination that this is an accepted gap rather
  than a reason to thread interval-level tracking through
  `applyRowAlignment` too.
- **`pluginapi.go`**/**`plugin.go`** — the scripting/plugin system
  (`#plugins-panel`): a user pastes plain JavaScript, which runs in a
  real, isolated dedicated Worker (`domrt/browser.Worker`), not eval'd
  in the main thread. This is what makes "only the exposed API,
  nothing else" an actual property of the browser's own process/thread
  isolation rather than just a convention a plugin is expected to
  follow -- a Worker has no access to this page's DOM, `window`, or
  WASM memory at all; the *only* way it can affect the document is by
  posting one of a small, fixed set of API calls across the
  `postMessage` boundary. `pluginShimJS` (a Go string constant,
  prepended to whatever the user pastes before it becomes the Worker's
  own script) wraps the raw `postMessage` protocol in an async,
  Promise-based `OnDesign.*` API a plugin author calls directly --
  `await OnDesign.insertText("hi")` -- without needing to know
  `postMessage` exists; `self.<name> = async function () {...}` is how
  a plugin defines a runnable command, announced to the host via
  `OnDesign.registerCommand(name, label)` (rendered as a "Run: label"
  button in the panel) and invoked by a `{type: "run", command: name}`
  message when clicked. `pluginAPIDispatch` (`plugin.go`) is the
  whitelist itself: `toggleFormat`/`transformCase`/`applyStyle`/
  `insertText`/`getText` each just reuse a toolbar command that already
  existed (`toggleSelectionFormatAllCursors`, ...); `findReplace` is
  the one document-level primitive that didn't exist before this
  (`pluginapi.go`, pure and natively tested like every other model
  file) -- literal, case-sensitive, whole-document (not
  selection-scoped, since a plugin's call has no cursor of its own),
  matches found once against an immutable text snapshot then applied
  highest-position-first with every live cursor rebased
  (`rebasePosition`) against each match, the same descending-order
  reasoning `forEachCursorDescending`'s own doc comment gives.
  `old`/`new` may not contain `'\n'` -- a match can then never span
  more than one logical line, so there's no `BlockMeta` bookkeeping to
  do at all, a deliberate scope limit rather than teaching this
  function to split/merge blocks the way `newlineSmart`/`deleteRange`
  already have to. An unrecognized method or kind name comes back as a
  rejected Promise (`apiError`) on the plugin's own side, not a silent
  no-op -- a plugin author sees their own mistake immediately, the same
  way a bad number field in the Style Editor is reported rather than
  swallowed. One plugin loaded at a time is a deliberate, documented UI
  scope limit, not a technical ceiling -- nothing here prevents running
  several Workers, there's just one slot's worth of panel today.
  `loadPlugin` appends a trailing `self.postMessage({type:'ready'})` to
  the Worker's own script, after the user's own top-level code (where
  `OnDesign.registerCommand` calls actually happen) -- `"plugin
  loaded"` is only logged once that `"ready"` message arrives
  (`handlePluginMessage`'s own case for it), not synchronously inside
  `loadPlugin` itself. `postMessage` preserves delivery order within
  one Worker, so this guarantees every `registerCommand` message a
  plugin posts at load time is already processed by the time the log
  says so; logging it synchronously instead raced the Worker's own
  necessarily-asynchronous first message, intermittently showing
  `"plugin loaded"` before a single command had actually registered.
- **`wordcountmodel.go`**/**`wordcount.go`** — the word/character/page
  count readout (`#wc-count`, next to `#save-status`), split the same
  way `undomodel.go`/`undo.go` are: `wordcountmodel.go` (no js/wasm
  dependency) carries `countWords`/`countCharacters`, both natively
  tested; `wordcount.go` (wasm-only) decides *what* text gets counted
  and writes the result, called once per redraw so it never needs its
  own dirty-tracking. `countWords` counts maximal runs of non-
  whitespace runes, treating `'\n'` (a block boundary) and
  `softLineBreak` (Shift+Enter's own forced line wrap) as word breaks
  too, even though neither is ordinary whitespace; `countCharacters`
  counts every rune except those same two structural separators
  (plain spaces still count, matching Google Docs'/Word's own
  "characters," not "characters, no spaces"). With an active
  selection, the readout switches to that selection's own word/
  character counts (dropping the page count, which has no
  per-selection meaning) instead of the whole document's --
  `document.hasSelection()`/`textRange` already existed for exactly
  this kind of selection-scoped read.
- **View Margins** (`main.gox`'s `showMargins` field, toggled by the
  toolbar's View Margins button) — a light guide rectangle drawn at
  each visible page's fixed 1in margin boundary (`drawPages`), purely
  a rendering aid for seeing where the margin actually falls. It's
  intentionally not the (not yet built) Margins Editor that would let
  the margin itself be changed -- just a way to see the existing
  fixed `leftMargin`/`topMargin`/`pageMarginRight`/`pageMarginBottom`
  constants (`layoutmodel.go`) at a glance. Pageless view has no page
  rectangles to draw a per-page guide against, so `drawPages` skips
  the guide there regardless of the flag; toggling it never affects
  pagination itself, only what gets painted on top.
- **Keyboard shortcut reference panel** (`#shortcuts-panel`, opened by
  the toolbar's Shortcuts button) — a static, modal cheat-sheet
  listing the editor's actual bound shortcuts (formatting, undo/redo,
  Find & Replace, cursor/selection movement, multi-cursor, the
  Markdown block shortcuts) in a plain table. No document state of
  its own -- open/close (`#shortcuts-close`) is the whole feature.
- **`outlinemodel.go`**/**`outline.go`** — the document outline/
  navigator (`#outline-panel`, opened by the toolbar's Outline
  button), split the same way `undomodel.go`/`undo.go` are:
  `outlinemodel.go` (no js/wasm dependency) carries `document.outline()`,
  natively tested, which walks `d.Blocks` for heading blocks
  (`BlockHeading1`/`2`/`3`) and returns one `outlineEntry` per heading
  (its level, its own text via `logicalLines()`/`textRange`, and the
  position its first character starts at) in document order.
  `outline.go` (wasm-only) is the panel wiring: `renderOutline`
  rebuilds `#outline-list` from scratch against the current
  `outline()` (an empty-state message when there are no headings yet,
  the same "don't just show a blank panel" posture the font picker's
  own "No matching fonts" empty state takes), and clicking an entry
  moves the cursor (and collapses any selection/multi-cursor state) to
  that heading's own start, then closes the panel. This is editor
  chrome for navigating an already-written document by its heading
  structure, distinct from a generated table of contents (real
  document content inserted into the document itself, task #87,
  still pending) -- closer to an IDE's own outline view.
- **`bulletlistmodel.go`**/**`bulletlist.go`** — nested bullet lists:
  per-level indent and symbol, split the same way `outlinemodel.go`/
  `outline.go` are. `BlockMeta` gained a `Level` field (0 = top level,
  meaningless for every `Kind` but `BlockBulletItem`), stepped by
  `IncreaseBulletLevel`/`DecreaseBulletLevel` -- Tab/Shift+Tab while
  the cursor is inside a bullet item, or the toolbar's own Level
  buttons, clamped to `[0, maxBulletLevel]` and silently skipping any
  spanned block that isn't a `BlockBulletItem` (a selection spanning a
  list item and an ordinary paragraph should only ever nest the item).
  `gutterIndentFor`/`indentFor` (`layoutmodel.go`) gained a `level`
  parameter: a `BlockBulletItem`'s own gutter reservation now steps by
  `bulletLevelIndentPx` (20px, matching the existing paragraph-indent
  step) per level on top of its base 20px, so level 0 -- every bullet
  item before nesting existed -- renders with exactly the indent it
  always has. `drawBlockDecorations` (`main.gox`) shifts the bullet
  glyph itself right by the same per-level amount (so it nests
  alongside its own text, not just the text past it), and resolves
  which glyph to paint through `bulletSymbolForLevel`: a document's own
  `BulletSymbols[level]` override first (customized via the Bullet
  List Editor panel, `#bulletlist-panel`, `bulletlist.go`'s
  `openBulletListEditor`/`saveBulletListEditor`), falling back to the
  app-wide `DefaultBulletSymbol` (task #73) at level 0 and
  `builtinBulletSymbols` ("•"/"◦"/"▪", cycling via modulo past level 2)
  for every deeper level with no override of its own. Per-level
  *indent* is deliberately not itself user-configurable -- only the
  glyph is -- the same way a numbered list's own numbering scheme
  isn't configurable either; the Bullet List Editor's own fields are
  four fixed level-symbol slots (`bulletListEditorLevels`), not an
  open-ended list, since nesting past that still works (up to
  `maxBulletLevel`), it just keeps cycling the built-in glyphs with no
  customization of its own past level 4.
- **`specialcharmodel.go`**/**`specialchar.go`** — the special-
  character/symbol picker (`#specialchar-panel`), split the same way
  `outlinemodel.go`/`outline.go` are. `specialcharmodel.go` carries a
  fixed, curated `specialChars` table (typographic punctuation, common
  symbols/currency/arrows/math, and the Greek alphabet -- deliberately
  not an exhaustive Unicode browser, the same "reasonable UI surface"
  tradeoff the Bullet List Editor's own four-level cap takes) and
  `filterSpecialChars` (a case-insensitive substring match against each
  entry's own human-readable `Name`, natively tested), both with no
  js/wasm dependency. `specialchar.go` (wasm-only) renders the grid via
  `renderSpecialCharGrid`, re-run on every keystroke in the search box
  (the font picker's own search-as-you-type pattern) -- clicking an
  entry inserts its `Char` at every live cursor (`document.insert`
  already fans out across all of them) and, deliberately unlike Insert
  Link or the Outline panel, leaves the panel open afterward: inserting
  several special characters in a row without reopening each time is
  the point, the same way a real word processor's own symbol dialog
  behaves.
  A second mode sits alongside the curated table: the panel's own
  `#specialchar-font` picker (populated from the same `ed.fonts` list
  `fontpicker.go` already loads, filtered to `Source == "local"` --
  only a font gojiberry/fontserver actually has a file for locally has
  anything for this to fetch) lets a user browse one specific font's
  own *real* character repertoire instead of the fixed curated list,
  fetched from fontserver's new `GET /local/symbols?family=` endpoint
  (`renderFontSymbols`) and cached per family for the rest of the
  session (`ed.symbolCache`, a plain in-memory map -- not persisted
  across reloads; re-fetching once per session is cheap enough not to
  need LocalStorage/IndexedDB involved). `symbolRange`
  (`specialcharmodel.go`) mirrors fontserver's own `{"lo":N,"hi":N}`
  wire format, and `expandSymbolRanges` flattens the returned ranges
  into individual grid entries -- capped (`specialCharFontBrowseCap`,
  300) so browsing a CJK font with tens of thousands of glyphs doesn't
  try to render them all at once, the same tradeoff
  `fontPickerPreviewCap` already makes for the font picker's own list
  -- with each entry's own "name" falling back to a `U+XXXX` codepoint
  label, since a font-derived symbol has no human-readable name the
  way the curated table's own entries do (the search box disables
  itself in this mode as a result -- nothing meaningful to filter by).
  Switching back to "Common Symbols" restores the original
  search-filtered curated grid unchanged. See gojiberry's own README
  for the server-side half (`cmap.go`'s `sfntCmapRanges`) -- scoped to
  locally scanned fonts only for now; browsing a *remote* registry's
  own fonts (Google Fonts, or any other) this way is known future
  work, since fontserver has no local file to read a `cmap` from
  without fetching and decompressing the actual font binary first (see
  that repo's own README for the fuller reasoning, including "Google
  Fonts" itself being just the one remote registry this server happens
  to speak today, not the only one that could exist).
- **`undomodel.go`**/**`undo.go`** — undo/redo, split the same way
  `layoutmodel.go`/`layout.go` and `configmodel.go`/`config.go` already
  are. Snapshot-based, not command/operation-based: rather than
  teaching every one of this package's dozens of mutating methods to
  record its own inverse, undo works off whole-document JSON snapshots
  -- the same serialization autosave already uses -- taken after each
  meaningful edit. That trades a little memory (one serialized copy of
  the document per undo step, `maxUndoDepth` capping how many
  accumulate) for touching zero existing call sites: `main.gox`'s
  `save()` -- already called after every mutating action in this
  package, no exception -- is the *one* place that calls
  `recordUndoPoint`, so every edit gets undo coverage automatically
  rather than requiring each mutating method to remember to wire
  itself in. `undoState.record` (`undomodel.go`, pure, natively
  tested) decides, given a fresh snapshot and the current time, whether
  it coalesces into the in-progress edit group (within
  `undoCoalesceWindow`, 700ms, of the last edit -- a fast typist's
  whole burst undoes in one step, not one keystroke at a time) or
  starts a fresh checkpoint (pushing the prior state onto the undo
  stack and clearing the redo stack, since a new edit branches away
  from whatever redo history existed). Deliberately time-based only,
  not aware of *what* kind of edit each one is -- an Enter press within
  the window coalesces with the typing around it same as any other
  character, a documented simplification rather than Word/Docs' own
  more elaborate boundary rules. `undo.go`'s `restoreSnapshot` swaps
  `ed.doc` wholesale for the popped snapshot (reusing the current
  document's own `replica` identity, so CRDT sync isn't disturbed),
  then flushes to `LocalStorage` immediately (`flushSave`, not `save`'s
  own debounce -- undo/redo is a single decisive action, not a typing
  burst that benefits from coalescing writes) and clears
  `lastEditAt` so the very next edit after an undo always starts a
  fresh group rather than silently merging into whatever was happening
  before the undo. Toolbar Undo/Redo buttons (disabled with nothing to
  undo/redo, `updateToolbarState`) and Ctrl/Cmd+Z, Ctrl/Cmd+Shift+Z, and
  Ctrl/Cmd+Y (both spellings for redo, covering both common
  conventions) are the toolbar/keyboard surface.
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
  `GOOS=js GOARCH=wasm`-built binary through Playwright.

### Running it

```
cd editor
go test .          # builds main.wasm, runs it through a real headless
                    # Chromium via Playwright (in parallel across
                    # several scripts), asserting on every block kind,
                    # shortcut, and regression -- see e2e/testkit.js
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

`editor/editor_test.go` + `editor/e2e/verify_editing.js`/
`verify_layout.js`/`verify_toolbar_state.js` (skips gracefully without
node/playwright/chromium): what one ~2000-line `verify.js` used to
cover in a single serial script is now three independent files (core
editing/formatting, layout/pagination, toolbar-state/persistence),
each launching its own headless Chromium instance and run as a
`t.Parallel()` subtest of `TestEditorEndToEnd` -- cutting this
package's own full `go test ./...` wall-clock roughly in half, since
every top-level e2e `Test...EndToEnd` function (`TestFontPickerEndToEnd`,
`TestSpecialCharPickerFontBrowseEndToEnd`, `TestSyncEndToEnd`) is
`t.Parallel()` too now. `e2e/testkit.js` carries the helpers every one
of those files (plus `verify_fontpicker.js`/`verify_specialchar.js`/
`verify_sync.js`) shares -- `assert`/`docState`/`field` (the last with
real special-casing for the `text`/`selStyleName`/`blockStyleName`
fields, whose own values can contain the space that otherwise
delimits `#doc-state`'s "key=value ..." pairs -- a bug class that had
already crept into two of these files' own independent, simpler
copies of `field` before this consolidation), `clearDoc`/`clickCanvas`/
`pickFont`/`resetScroll`/`hasActiveClass`/`refocus`, and
`launchEditor`/`report` for the standard browser-launch and final
pass/fail-summary boilerplate. `buildWASM`/`ensureWasmExecJS`
(`editor_test.go`) are `sync.Once`-guarded so the one shared
`main.wasm`/`wasm_exec.js` is only actually built/staged once
regardless of how many of these now-parallel top-level tests call
them -- and `TestEditorEndToEnd`'s own httptest server is closed via
`t.Cleanup`, not a plain `defer`: a `t.Parallel()` subtest pauses and
hands control straight back to the parent function, which then
immediately reaches its own end, so a plain `defer` there would close
the server before any paused subtest actually resumed and tried to
connect to it.

Every Markdown shortcut actually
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
Multi-column coverage in the same suite: the toolbar Columns:N buttons
setting the effective count at the cursor; a page's per-column
capacity actually doubling when set to 2 columns (the same content
that overflowed to a second page in 1 column now fits on page 1); a
click resolving to the column its X actually falls under even though
two columns share the same Y range; applying a column-count change to
a selection staying bounded to exactly the blocks it touches (the
block right after picks up a closing marker restoring the prior value,
the block before is untouched); a two-column region starting partway
down a page keeping its second column *below* the region's own top
(clicking column 1's band up among the full-width intro lines resolves
to the intro, not to overlapping column text — the regression test for
the `regionTop` clip described above) while still holding its own
overflow content below that top; and ArrowUp at the very start of the
document clamping in place rather than jumping into a different
column. `editor/frames_test.go` also covers `clampFrameChainTop`
natively (clip/drop/no-op cases, plus its ">= 1 frame" guarantee).
Images in the same e2e suite: a real PNG (drawn on an in-page canvas
and encoded by the browser, not hand-typed bytes) chosen through the
real hidden `<input type=file>`, splitting the line into
paragraph/image/paragraph, and a click at the exact Y the image's
200px row height implies landing on the trailing paragraph — the row
really took the image's height. Float + wrap: center-floating a
mid-document image via the Float picker (`imageFloat=` in
`#doc-state`), then clicking beside it at the image's own Y band
landing in *wrapped paragraph text*, not on the image — the float
left the linear flow and the text really flowed around it.
`images_test.go` also covers `rowIntervals` (full span with no
exclusions, left-float subtraction with standoff, a centered float
splitting a row in two, out-of-band exclusions ignored, sliver
dropping, and the legitimately-empty full-width-float case),
`floatExclusion`'s left/right/center placement, `SetImageFloat`
refusing non-image lines, and `ImageFloat` surviving the
marshal/unmarshal round trip. Contour wrap in the e2e suite: the
circle PNG's bounding-box corners are transparent, so a click inside
the box's top-left corner snaps left of the whole box under Box wrap
(`cursorX` — a new `#doc-state` field — below the box's left edge) but
lands on real text *inside* the corner once the Wrap picker switches
the same float to Contour, the alpha bands having been scanned from
the real decoded pixels. Natively, `contourExclusions` is covered for
band scaling/offsetting, transparent-band skipping (text flows
straight through fully transparent slices), and the no-bands
bounding-box fallback, plus `SetImageWrapContour`'s image-line-only
guard and `WrapContour`'s serialization round trip. `editor/images_test.go` covers the
model natively: `InsertImage`'s convert-empty-paragraph vs
split-around cases (cursor landing after, `len(Blocks)` invariant
held), invalid-input rejection, `imageDisplaySize`'s
scale-down-never-up math and `imageRowHeight`'s `lineHeight` floor,
the image fields' marshal/unmarshal round trip, `resetBlockIfEmptyDoc`
clearing them, and `BlockImage`'s kind-string round trip.
Typography in the same e2e suite: the Size/Font pickers setting (and
their Default entries clearing) `selFontSize`/`selFontFamily` on a
keyboard-selected word, and 31 rows that fit one Letter page at the
default size overflowing onto a second page once set to 32px — the row
actually grew, not just the glyphs. `editor/typography_test.go` covers
the model natively: an explicit `FontSize` replacing the style-derived
size outright (Superscript's shrink still applying on top), an
explicit family winning over both sans-serif and code's monospace,
`cssFontFamily` quoting names with spaces while leaving generic
families bare, `rowHeightForLine` growing with oversized runs but
never shrinking below the style height, `maxFontSizeByLine`'s
per-line scan, set-and-clear semantics of the selection setters, the
full marshal/unmarshal round trip, and the overrides staying omitted
from JSON while unused.
Pageless view in the same e2e suite: the toolbar toggle switching the
same content between two Letter pages and one break-free continuous
flow (`pages=1`) and back, Design mode refusing to turn on while
pageless, wheel-scrolling reaching content deeper than a page height
and still clamping back to 0, and a click deep in the continuous flow
resolving to the row actually under the pointer rather than the
end-of-document fallback a paged page-number guess would degrade to
(the `document.pageAt` regression). Natively, `model_test.go` covers
`Pageless` round-tripping through `marshalDocument`/`unmarshalDocument`
(and staying omitted from the JSON entirely while off, so older saves
are unchanged), and `layoutmodel_test.go` covers `pageAt` pinning every
Y to page 0 while pageless.
Page size in the same e2e suite (checked before Design mode ever runs,
so column 0 is still on the computed default rather than an explicit
frame override): a fresh document starting on Letter with the expected
default frame width, switching to A4 narrowing it, a Custom entry
answering two sequential `window.Prompt` dialogs (width then height)
and narrowing it further, and switching back to Letter restoring the
original width. Natively, `layoutmodel_test.go` covers
`pageDimensions()` defaulting to Letter, resolving A4 and a set
custom size, and falling back to Letter when `PageSize` is "custom"
but the dimensions were never actually set (never a degenerate 0x0
page); `parsePageSizeName` degrading any unrecognized value to Letter;
and `model_test.go` covers `SetPageSize`/`SetCustomPageSize` (switching
presets, preserving a custom size across a preset detour and back,
rejecting non-positive dimensions) and the full serialization round
trip (omitted from JSON for the default Letter document).
`editor/model_test.go` covers the cursor and block-kind model natively
(no browser needed), including the rebasing-correctness case that
matters most: simultaneous edits at different cursors whose length
deltas differ, and multi-cursor edits that insert/remove lines, keeping
`len(Blocks) == len(logicalLines())` intact, plus Underline/Superscript
toggling, Title/Sentence case transforms, a soft break staying within
one block (and fanning out across multi-cursor, unlike `newlineSmart`),
`toggleListKind` converting and reverting, `effectiveColumnCount`/
`columnCountsByLine` resolving a sparse marker's backward inheritance
correctly, `SetColumnCount`'s open-ended-vs-bounded marker behavior
(including never overwriting a later block's own existing marker), and
`resetBlockIfEmptyDoc` clearing a stray `ColumnCount` the same way it
already clears `Kind`.
`editor/layoutmodel_test.go` covers the page-math helpers natively:
`pageTop`'s spacing, `pageContentBottom` always landing before the next
page's own top, `pagesSpanning` covering exactly the visible range, and
`hitTest` breaking a same-Y tie between two columns by X distance
against actual character positions rather than a pre-resolved column
index.
Also confirmed by hand via real screenshots: headings render at
distinct sizes, bullets/numbers/quote bar/code background all paint
correctly together in one document, typing past a page's content
bottom visibly starts a new white, bordered page after a gray gap, with
the break landing between the exact two lines the debug state said it
would, and a document mixing a 1-column intro, a 3-column region (with
visible gutter dividers, overflowing from column 0 into column 1 once
it has enough content), and a 1-column ending renders each region
correctly on the same page — with the 1-column region forced onto a
fresh page when the 3-column region it follows had already overflowed
past column 0. Design mode's own borders/handles and a moved/resized
frame were likewise confirmed by hand via screenshots, and its drag
math was traced end to end during development (a canvas-local click
position, the resolved handle, and the resulting frame geometry all
cross-checked against the actual on-screen result) before being
distilled into the automated e2e assertions below.

Multi-column phase 2 (Design mode) in the same e2e suite: the toolbar
button toggling `designMode`; a frame's reported geometry matching the
default computed rect before it's ever touched; dragging a frame's body
moving its position by exactly the drag delta while leaving its size
untouched; dragging a corner resizing both dimensions from that corner
while the opposite corner stays fixed; the Explode tool (answered via a
real `window.Prompt` dialog, not a mock) splitting a frame's total
extent into equal stacked boxes. `editor/frames_test.go` covers the
underlying data model and math natively: `defaultFrame` matching the
existing column-geometry helpers exactly, `framesForColumn`/
`effectiveFrames` falling back to that default until Design mode sets
an override, a `ColumnFrames` template applying to every page while a
`PageFrames` override wins for just the one page it's scoped to (and
never clobbers a different page's own template), `applyHandleDelta`'s
full handle set (body/each edge/each corner) including its
minimum-size clamp keeping the correct opposite edge fixed rather than
inverting or drifting, and both frame maps round-tripping through
`marshalDocument`/`unmarshalDocument` with deterministic
(sorted-by-key) output regardless of Go's own randomized map iteration
order.

Named styles in the same e2e suite: the toolbar style picker setting
`blockStyleName` (a new `#doc-state` field) without touching the
block's own structural `blocks=` kind, switching back to Normal, and
the Link toolbar button applying then re-toggling off the Link
character style on a keyboard-selected word (`selStyleName`, anchored
in `field()`'s parsing the same way `text` already is, since style
names like "Heading 2" contain spaces a plain space-delimited field
can't handle). `editor/styles_test.go` covers the style model natively:
`resolveStyle`'s override → built-in → Normal fallback chain,
`defaultStyleNameForKind`'s heading-vs-Normal mapping,
`styleForBlock`/`effectiveStyle`'s explicit-vs-inherited resolution and
character-style cascade (Bold ORed on top, not replaced), `SetBlockStyle`'s
open-selection-vs-single-block scope (mirroring `SetColumnCount`'s own
tests), `toggleCharacterStyleAllCursors`'s apply-then-clear toggle, full
`Styles`/`StyleName` round-tripping through `marshalDocument`/
`unmarshalDocument` (including a user-defined custom style), and
confirming a document that's never touched styles omits `"styles"`/
`"styleName"` from its saved JSON entirely. `editor/layoutmodel_test.go`
covers `fontFor`/`gutterIndentFor`/`indentFor`/`lineHeightFor` resolving
through a `Style` instead of switching on `BlockKind` directly, while
still confirming `BlockQuote`'s always-italic and `BlockCode`'s
monospace family (the two quirks that stayed Kind-intrinsic) hold
regardless of the style in effect.

Native statement coverage across `editor/*.go` (excluding the
js/wasm-only `layout.go`/`main.gox`, which native `go test` doesn't
compile at all) is 95.0% (`go test -cover`), up from 67.4% before an
explicit audit closed the gaps that mattered: full `runs`/
`marshalDocument`/`unmarshalDocument` round-tripping (text, per-
character formatting, block kinds, column-count markers, and Design
mode's frame overrides all surviving a save/load cycle, plus loading a
pre-ID save and a corrupt/truncated one), `BlockKind.String`/
`parseBlockKind` round-tripping every kind, `moveLineUp`/
`moveLineDown`/`duplicateLine`/`swapLines`, `wordBoundaryForward`/
`wordBoundaryBackward`, the `` ``` `` code-block Markdown shortcut,
`delete()`'s line-merge and end-of-document branches, the sizing
helpers (`fontFor`/`indentFor`/`lineHeightFor`) directly rather than
only indirectly through a rendered screenshot, and frames.go's frame
resolution/resize math. The remaining gap is almost entirely defensive/
unreachable branches (an `encoding/json` marshal error that can't
actually occur for this struct shape, `native_stub.go`'s no-op `main`)
rather than untested product behavior.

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
  layout/design "InDesign" layer below):
  1. **Done.** Connected vertical text columns side by side on a page
     (the user picks a count, up to 4) — text flows from column 1 into
     column 2, ..., into column *N*, then continues onto the next page
     once it overflows the last column, the same reading order a
     newspaper/magazine layout uses. Column count is a per-block
     property (`BlockMeta.ColumnCount`), not a page-wide setting, so a
     single page can mix a two-column region with a one-column one —
     see `blocks.go`/`layout.go`'s own doc comments above for the data
     model and the region-transition rule that keeps mixed regions from
     overlapping.
  2. **Done.** Breaking a column into multiple stacked-but-linked text
     frames a layout designer can independently move, resize, or
     reshape by its corners (still one continuous text flow, split
     across several repositionable rectangles) — the toolbar's Design
     mode button makes every visible frame's border/corner handles
     appear, and drag interactions move/resize/corner-resize a frame
     exactly like a real drawing app's selection handles, with a
     separate Explode tool to divide one frame into *N* equal stacked
     boxes via a prompt. See `frames.go`'s own doc comment for the
     `Frame`/`ColumnFrames`/`PageFrames` data model, and `main.gox`'s
     `designHitTest`/`applyHandleDelta`/`explodeColumn` for the
     interactions themselves. Holding Ctrl during any of these scopes
     the change to just the current page (`PageFrames`, a one-off
     override) instead of every page that uses this column
     (`ColumnFrames`, the default: a template, the same way editing a
     paragraph style changes every paragraph using it). Corner-dragging
     here still only produces rectangles (the actual arbitrary-polygon
     reshaping phase 3 below describes is a further step).
  3. Deliberately paused (not abandoned): reshaping a column/text box's
     frame into an arbitrary polygon (not just the rectangle phase 2's
     corner-drag produces), appliable to all columns at once or only a
     selected subset. Frame manipulation (drag/resize/reshape/explode)
     is a *design*-layer feature; text-editing features (styles,
     typography, scrolling/pagination correctness) are the higher
     priority right now, so this and any further frame-feature work is
     on hold until those catch up.
- **Named paragraph/character styles.** **Done**: Title, Subtitle,
  Heading 1-6, Normal, Link out of the box, plus user-defined ones — a
  document-level style sheet (`document.Styles`) a block/selection
  references instead of picking raw font/size/weight directly, the way
  real word processors and InDesign itself separate "what role does
  this text play" from "what does that role look like". The schema is
  a cascade — document default → named style → character-level direct
  override, the same resolution CSS or Word's own paragraph-then-
  character formatting uses — not literal inline markers threaded
  through the character buffer (an ANSI-escape-code-style stream of
  "start bold, start style X, reset" directives was considered and
  rejected: it would fight the same per-character CRDT merge and O(1)
  cursor-edit math `charFormat`'s current flat, resolved-per-character
  design depends on). `fontFor`/`indentFor`/`lineHeightFor`'s
  hardcoded `BlockKind` switches are now a data-driven lookup into that
  style sheet instead (see `styles.go`'s own doc comment above), and
  the toolbar carries a style picker plus a Link toggle button, and a
  Style Editor panel (`styleeditor.go`) for *defining/editing* a custom
  style directly, rather than only programmatically/via a saved
  document. `Style.SpaceBefore`/`SpaceAfter` are consumed by
  `layoutDocument` now too (see Paragraph formatting below) -- Still
  open: nothing left in this item.
- **Typography.** **Done** for the browser: font size and font family
  as per-character/selection properties (`charFormat.FontSize`/
  `FontFamily`, the formatting cascade's most specific layer — an
  explicit size replaces the style-derived one outright, an explicit
  family wins over both the sans-serif default and code's monospace),
  toolbar Size/Font pickers, a real Google Font (Lora) loaded the same
  way any page loads a web font (a `<link>` plus a hidden preloader
  span, since a `@font-face` is only fetched once rendered text uses
  it and canvas text doesn't count; offline, the browser falls back to
  the next family and the blink-timer repaint re-measures once the
  font arrives), and rows that grow to fit the largest run on the line
  (`rowHeightForLine`/`maxFontSizeByLine` — the "tallest thing on the
  line sets the line's height" rule every text engine uses; a smaller
  run never shrinks a row below its style's own height). Still open: a
  fuller font *catalog* (today's picker is a fixed short list), and
  local machine fonts once an Electron desktop build exists (a browser
  tab can't read the filesystem for this; Electron's main process
  can).
- **Paragraph formatting**: **Done**. `Style.IndentExtra` (left-margin
  indent, additive on top of `gutterIndentFor`'s fixed per-kind gutter
  reservation), `LineHeightMultiplier`, `SpaceBefore`/`SpaceAfter`
  (extra vertical space `layoutDocument` now adds before/after a
  block's own flow -- see `layout.go`'s `pendingBlockGap`), and
  `FirstLineIndent` (extra indent for just a block's own first visual
  row, positive for the traditional "indent the first line" look or
  negative for a hanging indent -- `layout.go`'s
  `firstLineIndentPending`) are all real `Style` fields `indentFor`/
  `lineHeightFor`/`layoutDocument` resolve through, editable via the
  Style Editor. `IndentExtra`/`LineHeightMultiplier`/`SpaceBefore`/
  `FirstLineIndent` additionally have `BlockMeta` overrides
  (`styleForBlock` merges them on top of the resolved `Style`, see the
  `blocks.go` bullet above) so they're also settable directly on a
  selection with no named `Style` involved -- `SpaceAfter` is the one
  exception, Style Editor-only, since "space after paragraph" reads
  more like a style-level consistency knob than a per-selection one.
- **Page size picker**: **Done** — `document.PageSize` ("letter"/"a4"/
  "custom", serialized like `Pageless`) plus `PageW`/`PageH` for the
  custom case, resolved by `pageDimensions()` (falling back to Letter
  for an empty/unrecognized choice or an unset custom size, the same
  "never a degenerate page" guarantee `resolveStyle`'s Normal fallback
  gives styles). `pageWidth`/`pageHeight` are gone as package
  constants: every page-geometry function that read them
  (`columnContentWidth`, `columnLeft`, `pageForY`, `pageTop`,
  `pageContentBottom`, `pagesSpanning`, `defaultFrame`) is now a
  `document` method that resolves the document's own size instead,
  so two documents open side by side can genuinely use different page
  sizes. Margins stay fixed at 1in regardless of size (a page-size
  picker changes the sheet, not the margin convention). The toolbar
  Page Size picker offers Letter/A4 directly and a Custom entry that
  prompts for width/height in inches (`SetPageSize`/
  `SetCustomPageSize`, the same prompt-then-parse-then-clamp shape the
  Explode tool's own dialog uses).
- **Custom style editing UI**: `document.Styles` (the override half of
  the named-styles cascade above) can only be populated
  programmatically or via a saved document today — a dialog for
  defining a new named style or redefining a built-in (pick base
  style, size multiplier, bold/italic, indent, line height,
  space before/after) is what makes the cascade a user-facing feature
  rather than an internal one. Everything below the dialog already
  exists: `resolveStyle` checks the override map first, and edits to
  it re-render every block referencing that name on the next redraw.
- **Images**, staged the way the rest of layout has been:
  1. **Done — Insert image**: `BlockImage`, a block whose logical line
     stays empty (so every text command degrades sanely) while its
     `BlockMeta` carries `ImageSrc` (a data URL — self-contained in
     the saved document; real asset management later) plus the natural
     pixel dimensions, captured once at insert so layout stays pure
     math with no decode needed. `InsertImage` converts an empty
     paragraph in place or splits the current line around a fresh
     image line (cursor landing on the paragraph after); the row takes
     the image's height, scaled down to fit its column
     (`imageRowHeight`/`imageDisplaySize`), and the renderer draws the
     cached decoded `<img>` via `DrawImageScaled` (repainting once an
     async decode completes). Getting tall rows right surfaced a
     latent inconsistency whose fix also covers oversized text runs:
     layout reserves a row's space *above* its baseline, so every
     row-box computation (selection, caret, decorations, image,
     scroll-into-view) now goes through `rowBoxTop` instead of the old
     downward-from-`baseline-fontSize` rule — identical for default
     rows, correct for tall ones.
  2. **Done — Float placement**: `BlockMeta.ImageFloat`
     (none/left/right/center, the toolbar Float picker +
     `SetImageFloat` with the cursor on an image). A floating image
     contributes no row of its own: layout anchors an exclusion rect
     (`floatExclusion`) at the flow position its line would have
     occupied — against the frame's left or right edge, or centered —
     and the flow continues as if the line weren't there, its `'\n'`
     laid out at the rect's top-left so clicking the image still puts
     the cursor on its line.
  3. **Done — Wrap around the bounding box**: rows flow through a
     per-row *list of horizontal intervals* (`rowIntervals`: the frame
     span minus every exclusion overlapping the row's band, padded by
     `floatStandoff`, slivers under `minWrapSpan` dropped) instead of
     a single `x`/`rightEdge` pair — text overflows span to span
     before moving to the next row, so a centered float gets text down
     BOTH sides, and a row band a float swallows entirely is skipped
     band by band. A float-free row gets exactly one interval, the
     full span, so ordinary documents lay out identically to before
     intervals existed; and the subtraction happens against whatever
     frame band a row is already flowing through, so it composes with
     columns and pagination for free.
  4. **Done — Wrap around the image's actual shape (alpha channel)**:
     for a PNG with transparency — a circle on a transparent
     background, say — the wrap contour hugs the *opaque pixels*, not
     the rectangular bounds: InDesign's "wrap around object shape,
     contour: alpha channel". `BlockMeta.WrapContour` (the toolbar
     Wrap picker, `SetImageWrapContour`) switches a float's wrap from
     the bounding box to per-band rects: the image is drawn once to an
     offscreen canvas and read back (`scanAlphaBands` in main.gox —
     `GetImageData`, up to 64 horizontal bands, each recording its
     opaque min/max X above an alpha threshold; a fully transparent
     band contributes nothing, so text flows straight through it),
     cached per `ImageSrc` on `document.contours` (runtime render
     data, unexported, never serialized — rebuilt on decode), and
     `contourExclusions` scales the bands to display size — exactly
     the tighter per-band rects step 3's `rowIntervals` was built to
     consume unchanged, making contour wrap the promised data upgrade
     rather than a second layout engine. Text flows around the
     circle's curve: wider spans beside its narrow top and bottom,
     narrower beside the bulge, in one column or several.
  5. **Still open — Clip/rotate**: crop-to-region and rotation, shown
     as toolbar tools whenever the cursor is on an image (the same
     "context-sensitive toolbar section" the Float/Wrap pickers already
     are). Would extend `BlockMeta`'s existing image fields with clip
     bounds and a rotation angle, with matching changes to
     `imageDisplaySize`/the draw pass and, for a rotated float, to
     `floatExclusion`'s own rectangle math.
- **Other text elements**: tables, formulas, and a horizontal rule
  (`<hr>`-equivalent) — like images, none of these fit the current
  `BlockKind` model (a single formatted-rune line) as-is; each needs
  its own kind of content (a grid of cells, a math expression) with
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
  **Done** -- a real Worker-isolated plugin system (see
  `pluginapi.go`/`plugin.go` above), not just eval'd code in the main
  thread. Still open: more than one plugin loaded at a time, and a
  richer exposed API surface than the six methods it ships with today
  (both straightforward extensions of the same design, not open
  questions about the approach itself).

The rest of this section is a wider backlog assembled during PR #18's
own review -- none of it started yet, grouped by what naturally
depends on what:

- **Editing fundamentals.** Undo/redo is **Done** (see
  `undomodel.go`/`undo.go` above). Find & Replace is also **Done**
  (see `findreplacemodel.go`/`findreplace.go` above) -- Ctrl+F,
  search-as-you-type highlighting, next/prev (wrapping),
  Replace/Replace All, and Match Case/Whole Word/Regex/Find in
  Selection VSCode-style toggle buttons (Alt+C/Alt+W/Alt+R). Regex
  mode and scoping a search to the current selection are both also
  **Done** now (see `findreplacemodel.go`/`findreplace.go` above) --
  the two natural follow-ons flagged when Find & Replace first
  shipped. Word/character/page count is
  also **Done** (see `wordcountmodel.go`/`wordcount.go` above) --
  `#wc-count`, live in the toolbar area near `#save-status`, switching
  to a selection-only count whenever there is one.
- **Lists.** A default bullet symbol (today's marker is hardcoded in
  `drawBlockDecorations`); a bullet list editor for nested levels --
  per-level text indent, per-level bullet indent, and a "bullet symbol
  tree" (level 1 disc, level 2 circle, level 3 square, the way Word's
  own multilevel lists work) -- which needs a nesting-level concept on
  `BlockBulletItem` blocks that doesn't exist yet (today's lists are
  flat).
- **Structural content that doesn't fit today's block model.** Tables
  (a full editor -- insert/delete rows/columns, cell merge, per-cell
  formatting) and formulas are both part of the "tables, formulas, hr"
  gap flagged earlier in this section; snippets (dictionary,
  bibliography, reference, and quote entries, among others) are
  smaller, reusable pre-formatted block templates, closer in spirit to
  the document-templates item below than to tables/formulas.
- **Language.** A spell checker (the hidden capture `<input>` could get
  native `spellcheck`, but the canvas itself has no browser spellcheck
  hook of its own -- likely needs an explicit dictionary check per word
  plus a red-squiggle draw pass) plus the language packs it would need
  beyond one built-in dictionary; hyphenization (a language-dependent
  algorithm feeding into `layout.go`'s own word-wrap); translation
  through a configurable external backend (DeepL, Google Translate,
  etc.) -- an API-key config slot plus a translate action that posts
  text out and replaces/inserts the result, similar in shape to how the
  font picker already talks to an external `?fonts=` server.
- **Collaboration beyond live sync.** Inline comments anchored to a
  text range, a track-changes mode (insertions/deletions shown, not
  applied, until accepted/rejected), and revision history/restore --
  all building on the CRDT sync `sync.go` already has. Collaborator
  presence (live cursors/names for other replicas) needs per-replica
  cursor broadcast over the sync relay plus a rendered label/color per
  remote cursor. Share (a link with view/edit permission levels) needs
  a real backend to mint/check that link against -- storage no longer
  blocks this the way it used to (the `Remote` adapter/`docstore`
  server, `storagemodel.go`/`storage.go`, gives every document a
  server-reachable home), but the permission model and the link/access
  flow itself are still unbuilt.
- **Document lifecycle.** A real document manager -- storage itself is
  no longer the blocker (`StorageAdapter`'s `List`/`Save`/`Load`/
  `Delete` are already keyed by document ID, and every backend --
  `LocalStorage`, `IndexedDB`, or `Remote` talking to `docstore`'s
  Postgres/MongoDB/S3/LocalFS -- already implements them); what's
  missing is the manager UI itself: a list/switcher, and duplicate/
  delete/upload/download/convert/"New Document" actions, plus the
  activity/sort/filter/star/tag/rename/offline-mode/trash-view/
  document-info features flagged earlier in this section, and a
  document-manager-level "default adapter" setting (today it lives in
  the general settings panel, `appConfig.StorageBackend`, since no
  manager exists yet to own it). "Upload"/"convert" specifically means
  *importing* plain TXT, Markdown, RTF, and DOCX into OnDesign's own
  block model (parsing each format's own structure back into
  `Blocks`/`charFormat`, the reverse direction of task #72's Export --
  that task covers OnDesign -> those formats, not the way back), not
  yet broken out as its own line item anywhere in this file. Document
  templates (start from pre-filled content+styles rather than a blank
  page, plus saving the current document as one) feed the manager's
  own "New Document from Template."
- **Forms.** Insertable form fields (text, number, checkbox, select,
  number range), each with their own properties (text: min/max length,
  autocomplete; number: min/max/step) -- a new content kind, the same
  "doesn't fit a single formatted-line `BlockKind`" situation tables/
  formulas are in. A fill-out mode for actually entering/collecting
  data into those fields, distinct from editing them, follows once the
  fields themselves exist.
- **Links** are **Done** (see the `linkmodel.go`/`link.go` entry
  above): a real `href` field on `charFormat`, an Insert Link dialog
  (label + href directly, `#link-panel`), a search-assisted flow for
  an in-document heading target (the dialog's own heading dropdown,
  built from `outlinemodel.go`'s `document.outline()`), and a hover
  preview of the target (`#link-preview`). Still open: a *web* search
  flow for an external target (today's dialog only searches this
  document's own headings) and any actual jump-on-click navigation
  (an in-document heading anchor doesn't yet move the cursor there
  when clicked -- the dialog's own anchor scheme is stored and shown
  by the hover preview, not acted on).
- **Page/document structure.** Page numbers, running headers/footers,
  and footnotes (the "page elements" gap flagged earlier in this
  section) all depend on pagination (done) but need their own per-page
  rendering pass on top of it; a margins editor (today's 1in/96px
  margin is still a fixed constant regardless of page size -- **View
  Margins**, a toggleable guide rectangle showing where that fixed
  margin falls, is **Done**, see the entry above, but changing the
  margin itself is not yet built); background images (a single fixed
  image, one chosen randomly from a list, or selected by a page's own
  tag); a tag system on pages/blocks/documents, which
  background-images-by-tag and a future document manager filter would
  both build on; a table of contents (auto-generated from headings) is
  still open, though a **document outline/navigator** covering the
  in-app "jump to a heading" need is **Done** (see
  `outlinemodel.go`/`outline.go` above) -- that's editor chrome, not
  real document content, so a generated table of contents inserted
  into the document itself remains a distinct, separate gap; a
  back-of-book index (page-number references collected across the
  document) is also still open -- both closer to a build step than a
  block kind, the index half already flagged earlier in this section.
- **Signing.** Digital signatures via both a web-standard signing path
  and regional signature systems reached through the plugin API (not
  baked into the core app, since those systems vary a lot by
  jurisdiction).
- **Platform and polish.** Accessibility (a canvas-rendered document has
  no screen-reader story at all today -- needs an ARIA-live/shadow-DOM
  text mirror or similar on top of the existing rendering); an in-app
  keyboard shortcut reference panel is **Done** (see the "Keyboard
  shortcut reference panel" entry above -- `#shortcuts-panel`, opened
  by the toolbar's Shortcuts button); paste/drag-drop image insertion
  (today's `InsertImage` is file-picker-only); a special-character/
  symbol picker is **Done** (see the `specialcharmodel.go`/
  `specialchar.go` entry above -- a curated table plus browsing a
  locally-registered font's own real symbols; browsing a *remote*
  registry's fonts this way remains open, tracked in gojiberry's own
  README, whose fontserver already treats "Google Fonts" as just one
  registry implementation among others it could support). The same
  remote-registry idea applies to the font picker itself, not just the
  symbol picker: today both selectors only ever see gojiberry's own
  configured registries, with no way for a user to add their own --
  an eventual "[add web fonts]" option in the font/symbol selector UI,
  prompting for a registry URL/config and adding it to a per-user list
  gojiberry's fontserver then queries alongside its built-in ones, is
  the planned shape once the backend side of pluggable registries
  above is built; print/print-preview
  styling (`@media print`/`window.print()`, distinct from PDF export --
  a canvas doesn't print natively at the right resolution/pagination); a
  native mobile backend eventually, alongside (not replacing) today's
  browser/WASM one.
- **Later, explicitly lower priority:** full user-facing app
  documentation with screenshots (distinct from this file's own
  developer-oriented architecture notes), and a handful of real example
  plugins built on the scripting API to show it off in practice --
  including one just-for-fun idea, a Clippy-style helper offering
  unsolicited tips through the same `OnDesign.*` API any other plugin
  uses.
- **Maintenance/tooling debt, not a user-facing feature:** this file
  has grown large enough (1700+ lines) that some readers/tools
  reportedly see it truncated -- splitting it into multiple docs (a
  short top-level README plus per-area architecture notes it links
  out to, rather than one ever-growing file) would fix that and make
  any one section easier to find. The parallel problem on the test
  side -- one single ~2000-line `e2e/verify.js` Playwright script that
  every native `go test ./...` run drove serially end to end -- is
  **Done**: it's now `e2e/testkit.js` (shared helpers) plus
  `verify_editing.js`/`verify_layout.js`/`verify_toolbar_state.js`
  (and the pre-existing `verify_fontpicker.js`/`verify_specialchar.js`/
  `verify_sync.js`), each running as its own `t.Parallel()` subtest --
  see "What's verified, and how" above.

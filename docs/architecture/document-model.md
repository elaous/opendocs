# Document model & layout

Part of [ARCHITECTURE.md](../ARCHITECTURE.md)'s file-by-file
walkthrough of `editor/`: the document buffer, block-kind
commands, and the layout/word-wrap engine. See
[feature-panels.md](feature-panels.md) for the toolbar/panel
features built on top of this, and
[rendering-shell.md](rendering-shell.md) for how it all gets
wired to a real canvas.

Every file this page describes (`model.go`, `blocks.go`,
`linewise.go`, `layoutmodel.go`, `styles.go`, `undomodel.go`,
`frames.go`, `sync.go`) now lives in `editor/model`, a real,
independently importable subpackage -- not `editor/` directly, as
this page (predating that move) still describes throughout. `document`
itself is exported `Document`, and every method/function this page
names in lowercase is correspondingly capitalized in the actual code
today (`toggleSelectionFormat` is `ToggleSelectionFormat`, `blocks.go`
is `editor/model/blocks.go`, and so on) -- see `docs/CHANGELOG.md`'s
own "package main everywhere" entry for the full history of that
split and why it happened. This page's own prose hasn't been
re-audited name-by-name since; treat it as accurate on architecture
and behavior, not as a literal reference for today's exact
capitalization or file paths.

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
  and dozens of `e2e/verify_layout.ts`'s own hand-computed "content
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

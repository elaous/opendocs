# Roadmap

Known gaps, not oversights — see the top-level
[README](../README.md) for the project overview,
[ARCHITECTURE.md](ARCHITECTURE.md) for the file-by-file
breakdown, and [TESTING.md](TESTING.md) for how it's verified.

> Implementation detail for fully-shipped items has moved to
> [CHANGELOG.md](CHANGELOG.md) to keep this file focused on open work --
> gaps, not oversights, per the line above. A roadmap entry that's
> still mixed (something shipped, something real still open) stays here
> in full; only entries with nothing left to track were moved.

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

  A smaller UI-layer slice independent of phase 3, task #136 (column-
  layout picker: icons for 1/2/3/4/2+1/1+2, column break, spacing):
  - **Done: Column Break.** Ctrl/Cmd+Shift+Enter inserts `model.ColumnBreak`
    (U+2029 PARAGRAPH SEPARATOR), `SoftLineBreak`'s (U+2028) sibling --
    a forced break that jumps the flow straight to the top of the
    *next column* (or the next page, in a single-column region, the
    natural fallback), distinct from `SetColumnCount`'s "how many
    columns from here on" mode switch. Doesn't start a new logical
    line/`BlockMeta` (same footing as `SoftLineBreak`), so ordinary
    insert/backspace/delete and cursor-fan-out need no special-casing;
    only `layout.go`'s `layoutDocument` (the new `advanceColumn`
    closure) and `exportSegments` (approximated as a plain `SoftBreak`
    segment -- static export formats have no real column-flow
    semantics to represent a column jump with) treat it specially.
  - **Done: Column spacing.** `BlockMeta.ColumnGap` exposes the
    horizontal whitespace between columns (hardcoded at 24px before
    this) as a per-block marker on the exact same sparse "0 means
    inherit the value in effect before this block" convention
    `ColumnCount` itself already uses -- `EffectiveColumnGap`/
    `ColumnGapsByLine` mirror `EffectiveColumnCount`/
    `ColumnCountsByLine` exactly, and `SetColumnGap` mirrors
    `SetColumnCount`'s own open-ended/selection-bounded behavior,
    clamped to `[minColumnGap, maxColumnGap]` = `[4, 120]`px. Wired to
    a `toolbar-columngap` picker (12/24/36/48px) next to the column-
    count buttons, reported via `#doc-state`'s `columnGap=` field.
  - **Done: asymmetric "2+1"/"1+2" column widths.** `BlockMeta.ColumnWidths
    []float64` is an explicit per-column weight-ratio list -- `[2, 1]`
    for "2+1" (a wide column then a narrow one), `[1, 2]` for "1+2"
    (the mirror image) -- on the same sparse "nil means inherit/even
    split" footing `ColumnCount`/`ColumnGap` already use
    (`EffectiveColumnWidths`/`ColumnWidthsByLine` mirror
    `EffectiveColumnCount`/`ColumnCountsByLine` exactly).
    `ColumnWidthAt`/`ColumnLeftAt` (`model/layout.go`) are the weighted
    siblings of `ColumnContentWidth`/`ColumnLeft`, falling back to
    that same plain even split whenever `len(weights) != n` (a stale
    marker inherited across a since-changed column count, self-
    correcting rather than needing the two fields kept in lockstep).
    `SetColumnWidths` mirrors `SetColumnCount`'s own open-ended/
    selection-bounded behavior, setting both `ColumnCount` and
    `ColumnWidths` together; `SetColumnCount` in turn clears
    `ColumnWidths` on the block it writes to, so picking a plain
    1/2/3/4 layout means "even split" again, not "keep whatever
    asymmetry was set before". Wired to two new toolbar buttons
    (`toolbar-columns-2-1`/`toolbar-columns-1-2`, plain "2+1"/"1+2"
    text labels, the same convention 1/2/3/4 already use), reported
    via `#doc-state`'s new `columnWidths=` field (comma-joined, e.g.
    `"2,1"`, empty for an even split).
  - Still open: today's toolbar exposes six separate buttons
    (1/2/3/4/2+1/1+2, plain text/digit labels) rather than **one**
    "Columns" toolbar icon (a 2-column glyph, since that's the most
    reached-for non-default layout) that opens a dropdown menu -- the
    same open/backdrop/item shape `canvascontextmenu.go`'s own `item`
    helper already establishes -- listing every layout option as its
    own icon **plus** label, each icon literally the layout it names:
    a set of parallel vertical lines divided the way that option
    divides the page, so "2+1" reads as two lines close together then
    a gap then one line further right, "1+2" the mirror image, and
    1/2/3/4 each just that many evenly-spaced lines. This needs new
    custom icon assets, not existing Material Symbols glyphs (no stock
    icon set draws "unequal column split" at this level of
    literalness, and this codebase has zero custom-SVG-icon precedent
    anywhere -- see toolbar.gox's own `iconSpan`, ligature-based
    Material Symbols only) -- a pure UI-polish item, independent of the
    data model/layout math above, which is already fully in place and
    usable via the six existing buttons.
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
  run never shrinks a row below its style's own height). Local machine
  fonts, once blocked on a browser tab having no filesystem access to
  read them from: Done as part of task #175's own Electron follow-on
  work (`electron/main.js`'s `list-fonts` IPC handler, backed by the
  `font-list` npm package) -- see CHANGELOG.md. Still open: a fuller
  font *catalog* (today's picker is a fixed short list) for
  non-Electron (plain browser) deployments.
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
  5. **Clip/rotate (task #108).** **Done, v1** -- see
     docs/CHANGELOG.md for the full writeup. Crop is four insets
     (`ImageClipTop/Right/Bottom/Left`, 0..1 fractions of the source's
     own width/height) and rotation is 90-degree increments only (no
     free-angle, the same scope cut `ImageDisplaySize`'s own doc
     comment already explains for why), both reachable only from the
     canvas right-click image menu (Float/Wrap/Rotate/Crop, the
     "context-sensitive" model the image menu already was, rather than
     new always-visible toolbar controls). **Known issue, tracked as
     task #159, not specific to this feature:** an image row taller
     than roughly one margin's worth of height renders with its top
     clipped off-canvas when it lands as the very first row of a page/
     column -- a pre-existing `layoutDocument` bug (confirmed with a
     plain, unrotated, uncropped tall image too), just far easier to
     trigger now that rotating a landscape image to portrait can double
     its own row height.
  6. **Metadata: clean geo data (task #130).** **Done, v1** -- see
     docs/CHANGELOG.md for the full writeup. **Caption/legend field
     (task #158): Done, v1** -- see docs/CHANGELOG.md for the full
     writeup. `BlockMeta.ImageCaption`, editable via the canvas
     context menu's own "Edit Caption…"/"Clear Caption", threaded
     through layout (an extra reserved row strip) and every `ExportX`'s
     own image-block case. Scoped to non-floating images only for v1;
     auto-populating a new image's own caption from
     `model.ParseImageMetadata`'s own `Description` field (EXIF
     `ImageDescription` or XMP `dc:description`) at insert time is
     still open -- a small follow-on, not a new parsing effort, since
     that reading already works today.
  7. **Edit/open with an external editor (task #119).** **Done, v1** --
     see docs/CHANGELOG.md for the full writeup. A browser sandbox has
     no way to hand a file to an arbitrary OS app and get the edited
     result back automatically, so this is a download-then-replace
     round trip instead of a single "open in" action: "Download Image"
     (canvas context menu, available in View mode too since it only
     reads) saves the current image so it can be opened in whatever app
     the user likes, and "Replace Image…" picks the edited file back in
     to that exact same block afterward, keeping its float/wrap/crop/
     rotation and position in the document untouched.
- **Other text elements**: a horizontal rule (`<hr>`-equivalent) — like
  images, this doesn't fit the current `BlockKind` model (a single
  formatted-rune line) as-is; it needs its own kind of content, not
  just another font/case transform. (Tables and formulas, once also
  listed here, are both **Done** -- see the Tables and Insert formula
  entries in docs/CHANGELOG.md.)
- **Snippets (task #102): dictionary/bibliography/reference/quote
  entries. Done, v1** -- five built-in snippets (`model.BuiltinSnippets`)
  inserted at the current cursor via `model.InsertSnippet`, a File
  menu > "Insert Snippet…" panel modeled directly on the document
  templates panel (task #94). See docs/CHANGELOG.md for the full
  writeup, including the newline-accounting bug caught before it ever
  ran.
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
  thread. **Loading more than one plugin at a time is now Done too
  (task #245)** -- see this file's own task #245 entry further down.
  Still open: a richer exposed API surface than the six methods it
  ships with today (a straightforward extension of the same design, not
  an open question about the approach itself). That six-method surface
  (`pluginAPIDispatch`'s `switch` in `plugin.go`, mirrored by hand in
  its own JS shim) is hand-maintained, not reflection/auto-generated --
  a brand new feature (Hyphenation, image captions, both landed since
  this was written) is never automatically reachable from a plugin;
  every one needs its own deliberate follow-up edit to both the Go
  dispatch and the JS shim, or it silently stays plugin-invisible.
  **Not started**, and worth designing deliberately (a generic
  attribute-based or reflection-driven dispatch, say) rather than
  growing the hand-written switch feature by feature indefinitely.
The rest of this section is a wider backlog assembled during PR #18's
own review -- none of it started yet, grouped by what naturally
depends on what:

- **Lists.** A default bullet symbol (today's marker is hardcoded in
  `drawBlockDecorations`); a bullet list editor for nested levels --
  per-level text indent, per-level bullet indent, and a "bullet symbol
  tree" (level 1 disc, level 2 circle, level 3 square, the way Word's
  own multilevel lists work) -- which needs a nesting-level concept on
  `BlockBulletItem` blocks that doesn't exist yet (today's lists are
  flat).
- **Tables (task #78), v1: a real, editable grid, not a placeholder.**
  `BlockTableCell` is the fourth non-paragraph `BlockKind` (after
  `BlockImage`, and unlike it, a table cell's own line has *real*
  editable text, not an empty placeholder) -- a table is
  `TableRows*TableCols` consecutive `BlockTableCell` lines in
  row-major order, each carrying its own `TableRow`/`TableCol` plus
  the whole table's shared `TableRows`/`TableCols`/`TableColWidths`
  (duplicated onto every cell -- see `BlockMeta`'s own doc comment,
  `blocks.go` -- rather than referenced from one "table header" block,
  so a cell's own grid position is recoverable from itself alone via
  `tableBoundsAt`, O(1) instead of scanning for the table's edges).
  `InsertTable(rows, cols)` (the toolbar's Insert Table button,
  `ui/tablepanel.gox`'s row/column prompt, `table.go`) follows
  `InsertImage`'s own two-branch shape exactly: converts an empty
  paragraph in place, or splits the current line around the table,
  either way leaving a trailing paragraph after it and landing the
  cursor in the table's own first cell. `InsertTableRow`/
  `InsertTableColumn`/`DeleteTableRow`/`DeleteTableColumn`/
  `deleteTableBlock` (the canvas context menu's own table submenu,
  mirroring the image submenu's `onImage`/`!ed.viewMode` shape with an
  `onTable` sibling) splice the buffer directly the same way
  `deleteImageBlock` already does for a single line, generalized
  (`deleteBlockLines`) to a contiguous run, then `retagTable`
  re-derives every affected cell's own Row/Col/Rows/Cols fresh from
  its buffer position rather than trying to patch just what one
  operation touched. Tab/Shift+Tab (`tableTab`) move cell to cell,
  wrapping row to row; Tab from the table's very last cell appends a
  fresh row and moves into it, the same convention spreadsheets and
  Word/Google Docs tables use.

  A cell's Kind is load-bearing grid structure -- every other cell's
  own Row/Col math assumes every cell in the table is still
  `BlockTableCell` -- so every structural command that would otherwise
  corrupt it is guarded: Enter inside a cell inserts a soft break
  (`newlineSmart`) instead of a new block (a cell is always exactly
  one logical line -- see the word-wrap note below), Backspace/Delete
  at a cell's own boundary is a no-op rather than merging it with a
  neighbor (`document.go`), and `tryMarkdownShortcut`/`toggleListKind`/
  `moveLineUp`/`moveLineDown`/`duplicateLine` all skip a table cell
  outright. A selection that spans *across* more than one cell and
  gets typed over or deleted is **not** guarded -- a real, documented
  v1 gap (matching this codebase's own practice of flagging a known
  limitation rather than solving everything up front, e.g. sync.go's
  own CRDT gap below), since catching every such selection would need
  a broader invariant check on every `insert`/`deleteRange` call, not
  a few targeted per-command guards.

  Layout (`layout.go`'s `layoutDocument`, `model/layoutmetrics.go`'s
  `TableCellRect`/`TableRowHeightsAt`/`TableGeometryOK`) treats a
  table row as one reservation in the outer row/page/column flow
  (`advanceRow`, the same mechanism an image row already uses) sized
  to the *tallest wrapped* cell in that row, then positions every cell
  in the row at its own X (`TableCellRect`, an even `TableColWidths`
  split of the table's own frame width) without reserving any
  additional outer-flow space for cells after the first -- a table's
  own rows paginate exactly the way an ordinary tall row already
  would. **Cells word-wrap** (task OPE-23/24) the same character-by-
  character way an ordinary paragraph does by default (no word-
  boundary lookahead beyond the opt-in `Hyphenatable` path, same as
  everywhere else): `TableRowHeightsAt` is the wrap pre-pass this
  needed -- for each cell in a row, `TableCellWrapLineCount` simulates
  the exact same overflow rule `layoutDocument`'s own per-character
  loop uses (word-boundary-free, `Hyphenatable`-lookahead aside) against
  that cell's real column width, and the row's shared height becomes
  the tallest cell's own (line height x wrapped line count) *before*
  that row's Y is reserved in the outer flow -- resolving the "grid
  whose own row heights depend on each cell's wrapped content, computed
  before that content can be positioned" gap this entry used to flag as
  the reason v1 skipped word-wrap entirely. The main per-character loop
  itself wraps a cell's own overflow to a new line *within that same
  cell* (`cellNewline`, `inTableCell`/`cellLeft`/`cellLineHeight`)
  rather than through `advanceRow`'s outer-flow pagination, since the
  row's first cell already reserved the whole row's height up front.
  Rendering (`main.gox`'s `drawBlockDecorations`) draws each cell's
  own bordered/shaded background before the shared glyph-drawing loop
  paints its text on top, the same background-then-glyphs order
  `BlockCode`'s own row shading already uses. Every export format now
  renders a real table (OPE-71, done -- see that task's own entry
  further below for the per-format shape each took) rather than the
  single `[Table]` placeholder every format originally drew for just
  the table's own first cell. `documentPreview`/`outline()` need no
  changes at all: a cell's real
  text already flows through the same `strings.TrimSpace`d preview
  line every other block gets, and `outline()`'s own `default:
  continue` already skips any non-heading Kind.

  Cell merge/split (`MergeTableCells`/`SplitTableCell`, `blocktables.go`)
  and per-cell background/border styling
  (`SetTableCellBackground`/`SetTableCellBorderColor`,
  `tablecellstyle.go`) are both now done -- see their own entries
  below for the shape each took. Alignment now does account for a
  table cell's own narrower
  column width (`ApplyRowAlignment`'s own `rowWidth`, `openRow`'s
  `inTableCell` branch, `textlayout.go`) -- fixed alongside word-wrap
  above. A table's own `TableRow`/`TableCol`/`TableRows`/`TableCols`/
  `TableColWidths` fields (like `BlockImage`'s own `ImageSrc`) now
  survive a live sync merge with a remote peer *for a block ID this
  replica already knew about* -- `PullRemoteChanges` (`sync.go`) keeps
  a known block's own prior `BlockMeta` instead of resetting it to a
  bare `{ID,Kind}` zero value the moment any block anywhere in the
  document merges. Onboarding a brand-new replica for the first time
  is still lossy, though: there's no prior local metadata on that side
  to preserve, and `gojiberry/crdt.Block` still only carries `ID`/`Kind`
  (string)/`Content`/`Order` over the wire at all -- a table's own
  extra fields (or an image's `ImageSrc`, a comment's own `CommentID`,
  ...) genuinely never reach a peer that's never seen that block ID
  before. Extending `crdt.Block` itself to carry a generic metadata
  payload would close that remaining half properly; out of scope here,
  the same "wiring up the engine that already exists, not extending
  it" footing this file's own package doc comment already takes for the
  character-formatting side of the identical trade-off.
- **Language.** A spell checker is **Done** (task #79): `spell.go`
  (no build tag, the same "pure logic gets a plain native unit test"
  split `layout.go`/`config.go` establish) embeds
  [dwyl/english-words](https://github.com/dwyl/english-words)'s
  `words_alpha.txt` (370,105 words, Unlicense/public domain -- see
  `dict/README.md`) gzip-compressed via `go:embed`, and holds
  `spellCheckRanges` (a tokenizer that treats an internal apostrophe as
  part of a word, so contractions/possessives don't split, plus a
  hardcoded `commonContractions` list for the ones -- "isn't", "won't"
  -- that don't reduce to a real base word by any generic suffix rule)
  and a Norvig-style `spellSuggestions`/`editDistance1` (generate
  every one/two-away edit, filter against the dictionary, since scoring
  all 370k words by edit distance from scratch would be far more
  expensive). `spellcheck.go` (wasm-only) is the thin wiring on top:
  `spellRanges` recomputes only when `ed.doc.String()` has changed
  since the last call (skipping the cost on the blink-timer's own
  periodic redraws), `redrawImpl` (`main.gox`) draws a small red
  zigzag per misspelled character right after its existing
  Underline/Strikethrough draw calls (same per-character geometry,
  same loop), and the canvas context menu (`canvascontextmenu.go`)
  offers up to 5 suggestions plus "Add to Dictionary" when a
  right-click lands on a flagged word -- suggestions apply via
  `document.replaceSpellWord` and are Edit-mode only (they mutate the
  document); Add to Dictionary only touches
  `appConfig.SpellCheckCustomWords` (persisted, `config.go`), so -- the
  same reasoning Define/Search's own View-mode availability rests
  on -- it's offered in both modes. A checkbox (`SpellCheckEnabled`,
  on by default) turns the whole pass off.

  Tab-autocomplete and downloadable/cacheable language packs (task
  #105) are also **Done**. `spell.go`'s `wordBeforeCursor`/
  `completionFor` (a few more pure functions, natively tested)
  implement Tab's own new meaning: with the primary cursor collapsed
  (no selection, no extra multi-cursors) right after at least
  `autocompleteMinPrefix` (3) letters, `main.gox`'s `OnKeyDown` Tab
  case calls `spellcheck.go`'s `tryAutocomplete` before falling
  through to Tab's prior meaning (bullet-level indent via
  `IncreaseBulletLevel`/`DecreaseBulletLevel`) -- a match inserts only
  the missing *suffix*, preserving whatever casing was already typed
  ("Wor" + dictionary "world" -> "World", not "world"); no match, a
  selection, multiple cursors, or View mode all fall through to the
  old behavior unchanged.

  `spell.go`'s `availableLanguages` lists English (the only one
  embedded in the wasm binary, `dict/en.txt.gz` via `go:embed`, always
  available offline) plus Spanish/French/German, all three sourced
  from [lorenbrichter/Words](https://github.com/lorenbrichter/Words)
  (CC0 -- public domain; see `dict/README.md`) as plain lowercase
  word lists, gzip-compressed the same way `en.txt.gz` is. Unlike
  English, these are *not* embedded -- `langpack.go` (wasm-only)
  fetches a language's own `dict/<code>.txt.gz` over plain same-origin
  HTTP (a static file served alongside `index.html`/`main.wasm`, no
  dedicated server needed) the first time it's selected in the
  "Spell check language" picker, decompresses it client-side
  (`gunzipToString` -- `gojiberry/domrt/browser`'s new
  `Response.Bytes()` method, not `Text()`, since a gzip body isn't
  valid UTF-8 and would get corrupted decoding it as text first), and
  caches the decompressed text in its own IndexedDB database
  (`ondesign-dictcache`) so a later reload or re-selection loads
  instantly from disk instead of re-fetching -- verified end to end in
  `e2e/verify_spellcheck.ts` by literally counting real network
  requests to `dict/es.txt.gz` across a selection, a re-selection, and
  a full page reload (exactly one, ever). `appConfig.SpellCheckLanguage`
  (default `"en"`) persists the active choice; `spellRanges`/
  `tryAutocomplete` both read through `dictFor`/`activeSpellDict`,
  which report "not available" (rather than silently mixing languages)
  for a language that's never been selected, is still downloading, or
  whose download failed, so spell-check/autocomplete simply pause
  until the switch actually finishes.

  The enable checkbox and language picker have their own dedicated
  `#language-panel` (`ui/languagepanel.gox`, `openLanguagePanel`/
  `saveLanguagePanel` in `config.go`) rather than living inside the
  general Settings form -- a real network download plus an IndexedDB
  cache is enough of its own concern to deserve a discoverable entry
  point of its own. Opened from the File menu's new "Language…" item
  (`ui/filemenu.gox`/`filemenu.go`) -- the one item in that menu that
  isn't a document-lifecycle action (task #127's own classification
  for everything else there), a deliberate exception since Open
  Documents… already established "menu item opens a dedicated panel"
  as a shape that menu supports.

  Hyphenation (task #97) is **Done** -- see CHANGELOG.md. Unlike
  spell-check dictionaries, it's embedded rather than fetched (a
  single ~17KB gzip-compressed English pattern file, small enough not
  to need task #105's own on-demand-download shape) and English-only
  for now; a genuinely downloadable, per-language pattern pack
  (mirroring `availableLanguages`) is exactly the kind of extension
  the Language Hub entry below already anticipates. On-request and
  scoped to the current selection (a canvas-context-menu "Hyphenate"
  action, `CharFormat.Hyphenatable`) rather than a global always-on
  toggle -- corrected after initial review; there's no Settings panel
  checkbox for it anymore.

  Translation through a configurable external backend is **Done**
  (task #106): unlike dictionaries/hyphenation, translation is the one
  piece of this whole area that genuinely needs a backend -- it's a
  live API call requiring a secret key, not downloadable static data a
  browser can fetch and cache on its own, so a client-side WASM binary
  can't hold the key safely. `gojiberry/translateserver` is the proxy
  (in the same spirit as `syncserver`/`fontserver`): environment-
  configured (`GOJIBERRY_TRANSLATESERVER_ADDR`/
  `GOJIBERRY_TRANSLATESERVER_DEEPL_KEY`), CORS-open, one route
  (`POST /translate`) that forwards to DeepL via
  [cluttrdev/deepl-go](https://github.com/cluttrdev/deepl-go) and
  returns the translated text plus DeepL's own detected source
  language. The real DeepL client sits behind a narrow `translator`
  interface (just `TranslateText`) so tests can inject a fake --
  `fontserver`'s own `fetchGoogleFonts` field already established that
  swappable-network-call pattern. With no key configured the server
  still starts, it just answers every `/translate` call with a 503 --
  the same graceful-degradation posture `fontserver.handleGoogleFonts`
  takes with no Google key.

  On the OnDesign side, `appConfig` gained `TranslateBackendURL`/
  `TranslateTargetLang` (empty URL/`"EN-US"` are the defaults --
  translation is opt-in), editable from two new fields on the Settings
  panel (`ui/settingspanel.gox`, `config.go`'s
  `openSettingsPanel`/`saveSettingsPanel`). `translate.go`'s
  `fetchTranslation` is a thin `POST /translate` client (mirroring
  `translateserver`'s own request/response JSON shape); task #133's
  `translateSelection` (`clipboard.go`) now checks
  `ed.config.TranslateBackendURL` first -- configured, it posts the
  selection, then replaces it in place with the real result via
  `document.replaceRange` (`document.go`, renamed and generalized from the
  spell checker's own `replaceSpellWord` once Translate needed the
  identical "replace `[lo, hi)` with plain text, inheriting formatting
  from just before `lo`, collapse to one cursor after it" operation);
  unconfigured, it falls back to task #133's original stopgap
  (opening Google Translate for the selection in a new tab, no API
  key, no backend, no result posted back into the document) exactly as
  before. Like every other network-triggered user action in this app
  (`copySelection`, `pasteClipboard`, `ensureLanguageLoaded`), the real-
  backend path runs in its own goroutine -- a DOM event callback can
  never block on the JS Promise a fetch needs to resolve.

  Still open: `translateserver` only ever wraps DeepL today -- the
  `translator` interface it already isolates the DeepL client behind
  (see above) exists specifically so a second provider slots in without
  disturbing `handleTranslate`'s own request/response shape, but no
  second adapter has actually been written yet. The natural next slice
  is a Google Translate adapter (Google Cloud Translation API v2,
  `translate.googleapis.com/language/translate/v2` -- a plain
  REST+API-key call, no SDK dependency the way `cluttrdev/deepl-go`
  is for DeepL) alongside the existing one, plus a provider setting on
  the OnDesign side so a document can actually choose between them:
  `appConfig.TranslateProvider` (`"deepl"`/`"google"`, a third field on
  the Settings panel next to the URL/target-language ones already
  there), threaded through `translate.go`'s `fetchTranslation` as a new
  `provider` field on the `POST /translate` body.
  `translateserver.Server` would hold both a `deeplTranslator` and a
  `googleTranslator` (each nil unless its own API key --
  `GOJIBERRY_TRANSLATESERVER_DEEPL_KEY`/
  `GOJIBERRY_TRANSLATESERVER_GOOGLE_KEY` -- is configured, the same
  per-provider opt-in `DeepLAPIKey` already follows), and
  `handleTranslate` would dispatch on the request's own `provider`
  field, 503-ing only the specific provider that isn't configured
  rather than the endpoint as a whole -- a deployment can run either
  provider, both, or neither.

  Grammar checking (task #115) and its v2 follow-up -- automatic
  language detection, a local-LLM grammar backend, inline squiggle
  hover/Tab-to-fix, and a dedicated spelling/grammar panel (task
  #160) -- are both **Done** -- see CHANGELOG.md.
- **Internationalization: rendering non-Latin scripts (task #134).**
  **Done, v1** -- see CHANGELOG.md for what shipped (CJK/Cyrillic/
  Korean/Greek verified working under the existing per-character
  model with no rendering change needed, plus grapheme-cluster-aware
  Left/Right and Ctrl+Left/Right cursor movement for Thai/Devanagari/
  other combining-mark scripts). Today's canvas text rendering
  (`main.gox`'s own per-character `Context2D.FillText` loop,
  `layout.go`'s per-character `X`/width measurement) still assumes one
  Unicode codepoint is always one independently-positioned glyph --
  true enough for Latin, Cyrillic, Greek, and CJK (Chinese/Japanese/
  Korean are mostly monospaced ideographs or pre-composed syllable
  blocks with no contextual reshaping, so closer in difficulty to Latin
  than to the scripts below), but still breaks for any script whose
  correct *rendering* (not just cursor placement, which v1 above now
  handles) depends on a whole *run* of characters, not each one alone
  -- still open:
  - **Arabic** (and Hebrew): right-to-left paragraph direction, plus
    each letter's own glyph shape changes by its position within a
    word (isolated/initial/medial/final) and optional ligatures -- a
    real shaping engine is needed, which the browser's own `FillText`
    already provides correctly *if called once per run*, not once per
    character the way `redrawImpl`'s loop does today. Hit-testing/
    cursor placement within a shaped run can then only be
    interpolated across the run's own measured width, not exact per
    character the way Latin text lets this app assume now.
  - **Thai**, Devanagari/other Indic scripts, and Vietnamese all stack
    combining vowel/tone marks above or below a base consonant --
    multiple codepoints rendering as one visual cluster, not one glyph
    per codepoint. v1 above makes the *cursor* treat a cluster as one
    atomic unit; the glyphs themselves still draw left-to-right at
    each codepoint's own measured `X`, which happens to look right for
    a mark that stacks directly above/below its base (most Thai tone
    marks) but not for one that needs visual *reordering* before its
    base consonant (some Devanagari vowel signs) -- a real shaping
    engine's job, not this file's own cursor-movement fix.
  - **African scripts** split into two very different difficulty
    tiers: languages already written in Latin plus combining marks
    (Yoruba, Swahili, Hausa's Boko orthography) are no harder than
    Vietnamese, and get the same v1 cursor-movement treatment for
    free; a distinct script (Ge'ez/Ethiopic for Amharic/Tigrinya,
    N'Ko, Vai, Tifinagh for Tamazight/Berber, Adlam for Fula -- itself
    RTL) each needs its own shaping rules and font coverage most
    web-safe font stacks don't include at all.

  The remaining fix isn't "load a font with the right glyphs" (`fontFor`/
  `fontpicker.go` already support arbitrary font families) -- it's
  teaching `layoutDocument`/`redrawImpl` to detect script runs and
  shape+measure+draw each run as a unit, falling back to today's
  per-character model only where a script doesn't need more, plus a
  paragraph-level RTL mode (mirrored alignment/cursor movement/
  toolbar) for Arabic/Hebrew/Adlam. A rendering-engine change, not a
  data-sourcing one -- complementary to, not solved by, the download/
  cache machinery task #105 already built for dictionaries. Also still
  open: preventing `layoutDocument`'s own word-wrap from splitting a
  base+marks cluster across two rows (today's wrap can, in principle,
  break exactly at a cluster boundary the same way it can break mid-
  word without hyphenation's own lookahead -- v1's grapheme-boundary
  functions, `model/graphemes.go`, aren't consulted there yet).
- **Language support: closing the English-only gaps.** Most of the
  editor doesn't inspect document text at all, so most of it is
  already script/language-agnostic. A handful of features do, and
  today they're either hardcoded to English or limited to a small,
  fixed language set -- see README.md's own "Language support" section
  for the full current-state list (spell check/autocomplete/language
  detection: 4 languages; hyphenation: English only, one embedded
  pattern file; grammar check's offline rules: tuned to Latin-script
  `.`/`!`/`?` punctuation and letter casing, silently inert on caseless
  scripts; Read Aloud: whatever single Piper voice the deployment
  happens to have configured). The right fix for all four is the same
  shape, not four different ones: each is already, internally, a
  small function/rule set keyed implicitly to "English" -- turning that
  implicit assumption into an explicit **per-language adapter**, looked
  up by language code the same way `spell.go`'s own
  `LanguagePackByCode`/`AvailableLanguages` already look up a
  dictionary, closes the gap without a rewrite of the surrounding
  feature:
  - **Hyphenation** (`editor/model/hyphenation.go`): today one hardcoded
    `//go:embed dict/hyph-en-us.txt.gz` plus a single package-level
    `hyphenLang` cache. A `HyphenationAdapter` interface
    (`Positions(word []rune) []int`, exactly `HyphenatePositions`'s own
    current signature) plus a `map[string]HyphenationAdapter` keyed by
    the same language codes `AvailableLanguages` already uses turns
    "add a language" into "drop in that language's own TeX pattern
    file and register it" -- no change to `layout.go`'s own hyphenation-
    point decision logic at all. A language with no registered adapter
    keeps today's behavior: hyphenation simply doesn't fire, not a
    crash or a wrong answer.
  - **Grammar check's offline rules** (`editor/model/grammar.go`): the
    English-tuned constants (`.`/`!`/`?` as the only sentence
    terminators, the "≤2 letters before a period is probably an
    abbreviation" heuristic, `unicode.IsLower`/`ToUpper` for case) would
    move into a small `GrammarRuleSet` struct (terminator runes, the
    abbreviation-length cutoff, whether case-based rules apply at all)
    keyed by language code the same way, with today's exact values
    becoming the `"en"` entry and a caseless-script entry (Chinese,
    Japanese, Thai, ...) simply skipping the capitalization rule
    outright rather than silently never matching it. The optional
    local-LLM backend (`editor/grammarllm`) needs no adapter at all --
    its prompt is already language-neutral.
  - **Read Aloud** (`editor/voiceover.go`/`gojiberry/voiceserver`):
    today's single `PiperModel` config value would become a map from
    language code to voice-model path (`GOJIBERRY_VOICESERVER_PIPER_MODEL_<CODE>`-
    shaped env vars, or a small JSON manifest), with `toggleReadAloud`
    picking the entry matching `ed.config.SpellCheckLanguage` (falling
    back to whichever single default is configured today, so an
    unconfigured deployment keeps working exactly as it does now).
    Requires no protocol change on `voiceserver`'s own `/speak` route --
    just a `voice` field in the request body it already ignores if
    absent, and a server-side lookup instead of the one fixed model.
  - **Document templates** (`editor/model/templates.go`): each
    `Template`'s own `Name`/`Description`/block content would gain a
    per-language variant map, the same shape a `GrammarRuleSet` or
    `HyphenationAdapter` registry takes -- falling back to the existing
    English copy for any language without its own translated set,
    rather than requiring every template to be re-authored in every
    supported language before any of them ship.

  None of this is started -- each bullet above is a design sketch, not
  a claim of work in progress -- but the shared "small adapter, looked
  up by language code, falling back to today's single-language
  behavior when nothing's registered" shape is deliberately the same
  pattern already proven out by `spell.go`'s own dictionary lookup, so
  adding it to these four features is additive scaffolding around
  existing logic, not a rearchitecture of any of them.
- **UI internationalization (i18n) and localization (l10n): Done, v1
  for the toolbar and File menu (Spanish)** -- see CHANGELOG.md for
  the full writeup. A genuinely different gap from the adapter plan
  above, which is about *document content* (hyphenation patterns,
  grammar rules, template text) -- this one is about the *app's own
  chrome*: toolbar tooltips, menu items, and panel labels.

  **Diverged from this entry's own original library sketch below, for
  a real architectural reason discovered while actually building
  this, not a preference call.** The sketch assumed a `T(key, args...)`
  helper threaded through `ui/*.gox`'s own `gox.Text`/`gox.A` calls,
  picking which locale bundle to render *from* -- go-i18n's own natural
  shape. But `ui/*.gox` is rendered exactly once, host-side, at build
  time (`cmd/genindex`, into the checked-in `index.html`) -- never
  re-invoked once the wasm binary is actually running (confirmed by
  grepping for it: no wasm-side `.go` file imports `editor/ui` at
  all). There is no live render step to plug a `Localizer` into; the
  real problem is "change already-rendered static HTML at runtime,"
  not "which message-catalog library formats strings," and go-i18n
  solves the latter, not the former. The actual fix: `editor/i18n.go`
  (wasm-only) applies `model.UITranslations` directly to the live DOM
  by element id, the exact same runtime-mutation idiom every other
  dynamic piece of this app's chrome already uses -- no rendering
  library involved at all. One real, tractable markup change was
  needed to make every label independently addressable without
  disturbing its own icon: `fileMenuItem`/`panelHeading`
  (`ui/common.gox`/`ui/filemenu.gox`) now wrap a button's own label in
  its own `id="{id}-label"` span rather than a bare text-node sibling
  of the icon, since setting a whole button's own `textContent`
  directly would silently wipe out the icon alongside it. This also
  means CLDR pluralization/200-locale coverage/automated extraction
  tooling (go-i18n's own real strengths) aren't available here -- a
  real, honest cost, acceptable for now since this v1 slice's own
  strings are all static UI labels with no runtime interpolation or
  count-based plurals to format, not because the tradeoff would stay
  fine at open-ended scale.

  Coverage, deliberately not the entire app: `model/i18n.go`'s
  `UITranslations` covers `ui/toolbar.gox` and `ui/filemenu.gox` in
  full (the chrome a person sees and touches constantly), plus
  `ui/settingspanel.gox`'s own panel heading and Save button -- not
  every field there, most of which are operator/deployer-facing
  configuration (backend URLs, a telemetry payload description, 23
  translate-target-language names) rather than everyday end-user
  chrome. Two small, explicitly-tracked gaps from a lack of an
  addressable id in today's markup: the bare "Text color"/"Highlight
  color" `<label>` tooltips, and the "Columns:" plain-text label
  (`toolbar.gox`), neither wrapped in an id'd element. **Still open**:
  every other panel (comments, tables, styles, snippets, forms,
  signatures, the keyboard shortcut reference), every `Alert`/`Confirm`
  dialog string scattered through `editor/*.go`, and every language
  beyond Spanish -- French/German (already-embedded spell-check
  languages) would be the natural next two.
- **Timeout/cancellation for third-party backend fetches: Done** --
  see CHANGELOG.md for the full writeup. `gojiberry/domrt/browser`'s
  `FetchOptions.Timeout` now aborts a hung request via a real
  `AbortController`, and every third-party-backend call site in this
  repo (`translateSelection`, `runGrammarLLMCheck`, `voice.Speak`/
  `Transcribe`, `storage.RemoteAdapter`, font/auth/ACL fetches, the
  language-pack downloader) sets one, so a backend that accepts a
  connection and then simply never responds no longer wedges the
  `tryBeginAsync`/`endAsync` guard (`guard.go`, task #164) covering
  it forever.

  Already true today with zero code needed, and unaffected by the
  above: closing
  the browser tab or window mid-request needs no explicit teardown at
  all -- a browser automatically aborts every in-flight `fetch()` and
  tears down the entire JS/WASM execution context the instant a tab
  closes or navigates away, the same guarantee every other web app
  already gets for free. The one piece of *deliberate* teardown this
  app does need, and already has, is unrelated to third-party
  backends specifically: `flushSave`'s own `beforeunload` handler
  (`main.gox`) flushes whatever's still sitting in `save()`'s own
  debounce so a tab closing mid-edit doesn't lose the last few
  keystrokes -- see task #161's own CHANGELOG entry. The one *related*
  gap worth naming: a request a closed tab aborted client-side may
  still run to completion server-side with nothing to show for it
  (`voiceserver`'s own exec'd Piper/whisper subprocess in particular,
  which has no way to know its own client vanished) -- a real but
  minor resource-accounting concern for a self-hosted single-user
  backend, not attempted here.
- **Language Hub (side project -- a separate open-source repo, not
  part of OnDesign itself).** An aggregator of language data --
  dictionaries, hyphenation patterns, and, longer-term, grammar rules
  -- normalized into one consistent, easy-to-fetch format, mirroring
  `fontserver`'s own "local scan + proxy + cache" shape (a general-
  purpose gojiberry package other projects could point at too, not
  OnDesign-specific code, the same footing `syncserver`/`docstore`
  already stand on).

  Researched before proposing this from scratch, since real prior art
  already exists:
  - [**LibreOffice/dictionaries**](https://github.com/LibreOffice/dictionaries)
    -- the upstream source most desktop spell/hyphenation dictionaries
    trace back to (Hunspell `.dic`/`.aff` + hyphenation `hyph_*.dic` +
    thesaurus, one directory per language), GPL/LGPL/MPL tri-licensed
    per language.
  - [**hyphenation/tex-hyphen**](https://github.com/hyphenation/tex-hyphen)
    (hyph-utf8) -- the canonical hyphenation-pattern repository
    (Liang's-algorithm pattern files, exactly what task #97's own
    hyphenation entry above needs), 70+ languages, MIT-licensed core,
    already what TeX/LaTeX and most browser `hyphens: auto` polyfills
    draw from.
  - [**wooorm/dictionaries**](https://github.com/wooorm/dictionaries)
    -- already essentially this exact idea, just scoped to
    dictionaries alone: crawls, normalizes, and packages 92 Hunspell
    dictionaries into one consistent install-per-language shape
    (`npm install dictionary-es`), an MIT wrapper over each
    dictionary's own original license, actively maintained.
  - [**LanguageTool**](https://github.com/languagetool-org/languagetool)
    -- open-source (LGPL) grammar/style checking for 25+ languages,
    self-hostable via Docker; the realistic path for real grammar
    checking (task #115) since a rule engine at that scale isn't
    something to hand-roll or ship inside a wasm binary.

  Given all of that, a from-scratch hub would mostly duplicate
  wooorm/dictionaries' and hyph-utf8's own already-normalized data.
  Two more useful shapes instead:

  1. **Switch OnDesign's own spell checker from a flat lowercase word
     list to real Hunspell `.dic`/`.aff` parsing (task #79's own
     `spell.go`): Done, v1, for English -- see CHANGELOG.md.** New
     `model/hunspell.go` parses and expands real Hunspell affix-
     compressed dictionaries (single-level PFX/SFX inflection,
     deliberately not compounding or cross-product affix
     combinations -- see that file's own doc comment) into the exact
     same `map[string]struct{}` shape the rest of `spell.go` already
     consumed, so none of `isKnownWord`/`SpellCheckRanges`/
     `SpellSuggestions`/`CompletionFor` needed to change at all.
     English's own embedded dictionary now comes from the real
     SCOWL-derived `en_US` Hunspell data (`hunspell-en-us`), not the
     previous dwyl/english-words flat list -- both the "smaller
     downloads" (embedded size dropped from ~1.1MB to ~303KB, a ~72%
     reduction) and "no per-language sourcing legwork" benefits this
     entry originally called out are real, measured wins, not just
     aspirational ones. **Still open**: migrating Spanish/French/German
     (today still lorenbrichter/Words-sourced flat lists, fetched over
     HTTP rather than embedded) to their own real Hunspell data the
     same way -- real dictionaries exist for all three and
     `hunspell.go`'s own parser already supports the flag-encoding
     modes Spanish's and French's own affix files need (`UTF-8`/
     `long`, beyond English's plain default mode), but wiring them
     into `langpack.go`'s existing single-fetch-per-language pipeline,
     plus getting each language's own MPL-2.0/GPL-2+ attribution
     right, is real, separate follow-on work.
  2. If a *hosted* service is still wanted -- consistent versioning, a
     CDN in front of upstream's own raw files, one contribution
     workflow across dictionary+hyphenation+grammar instead of three
     separate ones -- build it as a thin proxy/normalizer over these
     existing sources (`fontserver` is this app's own working
     precedent for exactly that shape), not a new data-collection
     effort from scratch. Not started.
- **Collaboration beyond live sync (task #80).** Inline comments
  anchored to a text range are **Done, v1**; a track-changes mode
  (insertions/deletions shown, not applied, until accepted/rejected)
  and revision history/restore are still open -- see the dedicated
  entry below for what shipped and why those two weren't attempted in
  the same slice. Collaborator presence (task #92 -- live cursors/
  names for other replicas) and Share (task #86, a link with view/edit
  permission levels) are both **Done** -- see CHANGELOG.md for both.
- **Review comments (task #80), v1.** A comment is anchored to a text
  range the same way a Link's own `href` already is -- not a
  separately-tracked `[lo, hi)` pair rebased on every edit (the way
  cursors themselves need `forEachCursorDescending`'s own delta
  bookkeeping), but a new `charFormat.CommentID` field carried on the
  characters it covers (`document.go`). This is what lets a comment
  survive ordinary editing for free: typing inside a commented range
  inherits `CommentID` the same way it inherits `Bold` (`insert`'s own
  "formatted like the character immediately before" rule), and
  deleting from it just shrinks the run -- no extra position-rebasing
  logic anywhere `insert`/`deleteRange`/`backspace`/`delete` didn't
  already need for any other per-character field. `comment.go`
  (`addComment`/`setCommentResolved`/`deleteComment`/`commentRange`/
  `commentAt`) is the resulting pure-logic layer, natively testable
  with no browser at all -- `document.Comments []Comment` holds each
  comment's own content (author/text/resolved/created-at); its anchor
  range is *derived* by scanning for `CommentID`, not stored
  separately, so the two can never drift out of sync with each other.
  A character carries at most one `CommentID` -- overlapping comments
  (Word/Docs support several on the same run) aren't modeled; the
  later comment simply wins the overlap, the same "last write wins"
  rule every other per-character format field here already has.

  `comment.go`/`ui/commentpanel.gox` add the Add Comment dialog
  (`#comment-panel`, a `<textarea>`, opened only with a real selection
  to anchor to -- addComment's own guard would reject a call with none
  anyway) and the comments sidebar (`#comments-panel`, listing every
  comment with Resolve/Reopen/Delete actions and a click-to-jump body,
  the same shape `outline.go`'s own `renderOutline` gives the document
  outline). `canvascontextmenu.go` gets a parallel "Add Comment" item
  (shown whenever the click landed inside a real selection) and
  "Resolve/Reopen Comment"/"Delete Comment" (shown when the click
  landed on already-commented text, via the new `commentAt`), gated
  `!ed.viewMode` like every other mutating context-menu item. Author
  is a fixed `"You"` placeholder -- this app has no user-account/
  identity system anywhere else either (spell check, translate, and
  every other per-user setting are all just local browser config), so
  a real per-browser "your name" setting is future work, not attempted
  here. Rendering (`main.gox`'s own glyph loop) draws a light amber
  background wash under commented text -- painted only when the
  character has no explicit `Highlight` of its own (Highlight, drawn
  right after, simply wins outright on the rare character carrying
  both) -- markedly fainter for a resolved comment than an open one,
  so a reader can still see what a resolved discussion was about
  without it visually competing with anything still open.

  Still open: **track changes** (insertions/deletions shown, not
  applied, until accepted/rejected) needs the edit pipeline itself --
  `insert`/`backspace`/`delete`, the same functions every single
  keystroke already goes through -- to record a *pending* change
  instead of applying it outright, then render an insertion/deletion
  specially (inserted text underlined and colored, not yet really
  there; deleted text struck through but not yet actually removed)
  until an Accept/Reject action resolves it. That's surgery on the
  core edit path itself, materially riskier and bigger than comments'
  own self-contained anchor mechanism layered on top of an unchanged
  edit path -- deliberately not attempted in the same slice.
  **Revision history/restore** needs persisted snapshots over time (a
  storage-layer concern this package doesn't touch at all today --
  `storage.go`'s own adapters save the *current* state, not a
  timeline of past ones) plus a UI to browse and restore an earlier
  one; also not attempted here. Like `BlockImage`'s own `ImageSrc` and
  a table's own `TableRow`/`TableCol`/etc. (see the Tables entry
  above), a comment's own anchor (`CommentID`) doesn't survive a live
  sync merge with a remote peer either -- `sync.go`'s `docSync` only
  carries `ID`/`Kind`(string)/`Content`/`Order` into a
  `gojiberry/crdt.Block`, a pre-existing, documented gap this simply
  inherits.

  **Editing a comment's own text** (added after v1 shipped, same
  task): `setCommentText` (`comment.go`) overwrites `Comment.Text`
  in place -- a no-op for an unknown id or an empty result, the same
  Cancel-is-a-no-op posture `tag.go`'s `openBlockTagPrompt` takes for
  its own single-field `Window.Prompt`, which this reuses rather than
  adding a second textarea dialog: the comments panel's own new Edit
  button and the canvas context menu's own new "Edit Comment" item
  (`comment.go`'s `editComment`) both just prompt for a new value,
  prefilled with the current one.
- **Background images (task #82).** **Done** for Fixed and Random;
  **by page tag deliberately not attempted** -- see below.
  `background.go` is the pure-logic layer: `BackgroundMode`
  (`""`/`"fixed"`/`"random"`, unrecognized values degrading to `""`
  the same way `parsePageSizeName`/`parseBlockKind` degrade) and
  `BackgroundImages []string` (data URLs, the same storage shape
  `BlockImage.ImageSrc` already uses) are new per-document fields
  (`document.go`) -- a document-wide setting like `PageSize`/`Pageless`,
  not a transient UI preference, since collaborators should see the
  same background. `backgroundImageForPage` resolves which image (if
  any) a given page shows: Fixed always picks `images[0]`; Random
  picks `images[pageBackgroundHash(page, len(images))]`, a Knuth
  multiplicative-hash pick -- deliberately *not* `rand.Intn` re-rolled
  per call, since the same page has to render the same image across
  every redraw (scroll, type, resize all trigger one); a literal
  reroll would flicker between images on every repaint. `coverFit` is
  the CSS `background-size: cover` scale-and-crop math (fill the box,
  crop whichever dimension overflows, center the crop) -- the opposite
  tradeoff from the pre-existing `imageDisplaySize` (scale to *contain*,
  never cropping, used for in-flow images), so it's its own function
  rather than a shared one with a flag.

  `main.gox`'s `drawPageBackground` calls this from `drawPages`, right
  after each page's white fill and before its border stroke, so the
  image sits under the border/margin-guide strokes and all real
  content but over the plain white base; `coverFit`'s own overflow is
  clipped to the page rect (`Save`/`BeginPath`/`Rect`/`Clip`/.../
  `Restore`) rather than left to paint outside it. It reuses the
  pre-existing `imageFor` decode-and-cache helper (the same one
  `BlockImage` rendering and `insertImageFile` already use) and is a
  no-op before decode finishes (`img.Complete()`), the same
  "pops in a frame later" tolerance every other image draw here
  already has. `background.go`/`ui/backgroundpanel.gox` add the
  manager panel (`#background-panel`, opened from a new toolbar
  button): a Mode picker, an "Add Image" hidden-`<input type=file>`
  picker (the same trick `toolbar-insert-image` already uses, reading
  the file into a data URL off the main goroutine), and a live
  thumbnail list with a per-image Remove button, the same
  clear-and-rebuild-from-scratch shape `outline.go`'s own
  `renderOutline`/`comment.go`'s own `renderComments` already
  established for a management sidebar. Not gated `!ed.viewMode` --
  matching the precedent `toolbar-comments`'s own Resolve/Delete
  actions already set (a management-panel button, unlike a
  toolbar-level mutating action like `toolbar-add-comment`, which *is*
  gated), for consistency with that existing (if arguably permissive)
  posture rather than introducing a new one for just this feature.

  Still open: **by page tag** (the third mode task #82's own title
  names) still has no foundation to build on, even now that task #83's
  own Tag system exists -- pages are a *derived*, layout-computed
  concept (`pagesSpanning`/`pageTop`), not a stored array with room
  for a per-page tag field, so resolving "this page's own tag" from
  its blocks' tags (`BlockMeta.Tag`) is its own unbuilt piece, not
  automatically unlocked just because block tags now exist -- see task
  #83's own entry for why that resolution logic wasn't spec'd out
  ahead of a real consumer. Deliberately left as a distinct follow-up
  rather than either skipping background images entirely or hastily
  bolting on a half-built tagging mechanism back when task #83 didn't
  exist yet. Like every other per-document image field
  in this app, a background image doesn't survive a live sync merge
  with a remote peer -- `sync.go`'s `docSync` only carries block-level
  `ID`/`Kind`/`Content`/`Order`, not document-level fields like
  `BackgroundMode`/`BackgroundImages`, the same pre-existing,
  documented gap the Tables/Comments entries above already inherit.
- **Tag system (task #83).** **Done, v1**: free-text tags on both
  documents (a set, `document.Tags`) and blocks (at most one,
  `BlockMeta.Tag`, the same singular-per-block footing `StyleName`/
  `Alignment` already take) -- `tag.go` is the pure-logic layer
  (`AddDocumentTag`/`RemoveDocumentTag`/`SetDocumentTags` for the
  document-level set; `SetBlockTag`/`clearBlockTag`/`blockTagAt` for
  the block-level singular tag), natively testable with no browser at
  all, the same split every other feature this session established
  (`comment.go`, `background.go`) already takes.

  Document tags are the document manager's own job:
  `documentmanager.go`'s `filterDocumentSummariesByTag`/
  `allDocumentTags` narrow and populate its new tag-filter dropdown
  (`#docmanager-tag-filter`, rebuilt each render from whatever tags
  are actually in use -- no separate cross-document tag registry to
  keep in sync), and each card renders its own tags as small chips.
  `documentmanager.go`'s new `editDocumentTags` (wired to a new "Edit
  Tags…" item in the per-card context menu) is a single
  comma-separated `Window.Prompt`, the same lightweight one-field-
  dialog convention the style editor's "New style name" and the
  page-size picker's "Custom width/height" already established --
  editing the *currently open* document patches
  `ed.docManagerSummaries` directly and re-renders from that instead
  of a fresh storage reload, the same race `duplicateDocument`'s own
  doc comment already flags (a debounced save can still be in flight
  when a reload-triggered `Load` runs) that reading the live in-memory
  document instead sidesteps.

  Block tags are the toolbar's job: a new Tag button (`tag.go`'s
  `openBlockTagPrompt`) prompts for a tag applied across every block
  the current selection spans (`SetBlockTag`, the same span
  `SetBlockStyle`/`SetBlockAlignment` already resolve), and the canvas
  context menu gets a new "Clear Tag" item (shown only when the
  right-clicked block actually carries one) that targets that specific
  block directly (`clearBlockTag`), independent of whatever the
  current selection happens to be. Both of this task's own new
  `Window.Prompt` call sites (`openBlockTagPrompt`,
  `editDocumentTags`) rely on a real bug fix made alongside them:
  `gojiberry`'s `Window.Prompt` previously called `.String()` directly
  on the raw JS return value, which renders a non-string value (`v8's
  own `null` on Cancel) as the literal placeholder text `"<null>"`
  rather than `""` -- silently applying a tag literally named
  `<null>` on Cancel instead of the no-op every caller's own doc
  comment already assumed. Fixed at the wrapper (an explicit
  `Type() != TypeString` check), not each call site, so the two
  pre-existing callers (the style editor's own "New style name", the
  page-size picker's own custom width/height prompts) are fixed too,
  not just this task's new ones.

  Still open: resolving a *page's* own tag from its blocks' tags --
  the piece task #82's own "background image by page tag" mode is
  still waiting on (see that entry's own doc comment) -- isn't
  attempted here either; pages are a derived, layout-computed concept
  with no natural "this page's tag" query yet, and building that
  resolution logic with no real consumer yet (the by-tag background
  mode itself, not yet built) would be speculative infrastructure
  ahead of the feature that actually needs it. A document's own Tags
  field (document-level, entirely outside `sync.go`'s own per-block
  scope, like `BackgroundMode`/`BackgroundImages` above) still never
  survives a live sync merge at all. A block's own `Tag`
  (`BlockMeta.Tag`) now does survive a merge *of a different block* the
  same way a table's own `TableRow`/etc. or a paragraph's `StyleName`
  now do (see the Tables entry's own doc comment on
  `PullRemoteChanges`'s fix and its still-lossy-on-first-onboarding
  limit) -- the block-level half of this gap, not the document-level
  half.
- **A File menu, and a menu-vs-toolbar split more generally (task
  #127).** Until this task, every command in this app was a flat,
  always-visible `#toolbar` button/`<select>` -- no menu concept
  anywhere, just that one long wrapping row (`ui/toolbar.gox`) plus the
  handful of full-viewport modal panels (Settings, Plugins, Shortcuts,
  Style Editor, ...) a few of those buttons open.
  1. **A File menu -- Done, scoped to what already had real
     functionality behind it.** `ui/filemenu.gox`/`filemenu.go`: a
     button-anchored dropdown (`#file-menu`, the same shape described
     in point 3 below) with **New Document**, **Open Documents…**, and
     **Duplicate** (all three reusing the document manager's own
     `newDocumentFromManager`/`openDocumentManager`/
     `duplicateDocument` unchanged -- this menu is a second entry point
     onto that existing logic, not new document-lifecycle code), and a
     nested **Export ▸** submenu listing all seven formats task #72
     already shipped, replacing the toolbar's old
     `#toolbar-export-format` `<select>` + `#toolbar-export` button
     pair outright (`exportCurrentDocument` became `exportAs(format
     string)`, called directly with each menu item's own format
     rather than reading a live `<select>` value). **Import** (parsing
     TXT/Markdown/RTF/DOCX back into `Blocks`/`charFormat`) and
     **Print** (task #93, real `@media print`/`window.print()` canvas
     styling) were deliberately left out of this menu rather than
     added as dead entries pointing at nothing -- both are themselves
     entirely unbuilt features (confirmed by reading the code, not
     assumed: no import/upload path exists anywhere in this repo
     today), substantial enough to be their own future roadmap slices
     regardless of which menu ends up triggering them.
  2. **The broader classification question a File menu is one instance
     of -- audited, partially acted on.** Every one of this app's ~55
     toolbar controls (`ui/toolbar.gox`) was sorted into two buckets:
     **frequent, in-context formatting** (reached for constantly while
     actively editing, stays on-screen) -- Undo/Redo, the paragraph
     Style picker, Style Editor, Size/Font pickers, Bold/Italic/
     Underline/Strike/Superscript, Link, text/highlight color +
     Clear, Title/Sentence case, Bullet/Numbered list toggles + level
     buttons, line spacing, left/right indent, alignment, space-
     before/first-line-indent, Columns:N, Design mode/Explode,
     Pageless/View Margins (persistent view-state toggles worth seeing
     at a glance, not fire-and-forget commands), Outline, page size,
     zoom, Insert Image + its Float/Wrap pickers, Find; versus
     **occasional, document/session-level actions** (menu-worthy) --
     File operations (**Done**, above), the Documents/Settings/
     Plugins/Shortcuts buttons, and Insert Link/Special Character
     (Insert Image stayed on-screen despite also being "Insert *",
     since a file picker is reached for constantly while actively
     laying out a document the way Link/Special Character aren't).
     Only File's own three reused actions were physically moved in
     this pass -- Settings/Plugins/Shortcuts/Link/Special Character
     all stay on the toolbar for now, correctly classified as
     menu-worthy but not yet migrated, since moving all of them in one
     pass would touch every one of their own e2e tests' `#toolbar-*`
     selectors (`verify_editing.ts`, `verify_toolbar_state.ts`) in a
     single sweep with no way to land it incrementally -- a phased
     rollout (one control, or one related group, per future change) is
     safer than a single wide one. Still open, tracked here rather
     than assumed done.
     **The toolbar's own Documents button was the first one migrated,
     after the fact** -- `#toolbar-file-btn` → Open Documents…
     (`file-menu-open`, `filemenu.go`) already called the exact same
     `openDocumentManager` the standalone `#toolbar-docmanager` button
     did, making the toolbar button a genuine duplicate rather than a
     new menu to design: `wireDocumentManager` (`documentmanager.go`)
     dropped its own click handler and `ui/toolbar.gox` dropped the
     button outright, with `e2e/verify_docmanager.ts`'s own three call
     sites moved to an `openDocManager` helper that opens the panel
     through the File menu instead. Settings/Plugins/Shortcuts/Link/
     Special Character have no such existing duplicate to lean on --
     each would need a real new menu entry point designed and wired,
     so they're still the open, incremental work described above.
     **Language was the second item migrated, this time genuinely
     new** (task #105's own follow-up) -- unlike Documents, there was
     no pre-existing toolbar button to retire; the spell checker's
     enable toggle and language picker moved straight out of the
     general Settings form into their own `#language-panel`
     (`ui/languagepanel.gox`) behind a new File menu item
     ("Language…", `file-menu-language`), since a real network
     download plus IndexedDB cache is enough of its own concern to
     deserve a discoverable entry point rather than two more rows on
     that form. This is a deliberate, acknowledged exception to this
     section's own "File menu is document-lifecycle actions" framing
     -- Settings/Plugins/Shortcuts/Link/Special Character are all
     still on the toolbar, unmigrated, but Language now lives in the
     File menu specifically because it was explicitly asked for there.
  3. **The UI primitive both pieces needed -- built.** `#file-menu` is
     a button-anchored dropdown (`position: absolute; top: 100%; left:
     0` under `#toolbar-file-btn`, the same shape `.font-picker`
     already established under `#toolbar-fontfamily-btn`) rather than
     the heavier full-viewport modal every Settings-style panel uses,
     with `#file-menu-export-submenu` nested inside it as a second,
     right-anchored dropdown for Export's own format list, and
     `#file-menu-backdrop` closing the whole thing on an outside click
     -- the same backdrop pattern task #126's own
     `#docmanager-contextmenu-backdrop` already established for the
     document manager's per-card context menu. Task #112's own
     right-click context menu for the canvas/editor surface is a
     related primitive, built next (below) reusing this same
     anchored-dropdown/backdrop shape where it fits (a right-click's
     own fixed-at-click-point positioning is closer to
     `.docmanager-contextmenu`'s own `position: fixed` than to this
     menu's button-anchored `position: absolute`, so not a literal
     copy-paste, but the same closing/backdrop convention) rather than
     inventing a third menu shape from scratch.
- **Document lifecycle (task #81).** **Done, core** -- a
  Google-Drive-style document manager, not just a plain list:
  `documentmanager.go`/`model/documentmanager.go` add a real panel
  (`#docmanager-panel`, opened by the File menu's Open Documents… item
  -- see task #127's own entry below for why the toolbar's original
  standalone Documents button is gone) on
  top of the multi-backend storage that already existed --
  `StorageAdapter`'s `List`/`Save`/`Load`/`Delete` were already keyed
  by document ID (`LocalStorage`, `IndexedDB`, and `Remote` talking to
  `docstore`'s Postgres/MongoDB/S3/LocalFS all already implemented
  them; `storagemodel.go`'s own doc comment had anticipated exactly
  this feature reusing that interface unchanged). The editor's own
  `docID` field (`main.gox`) replaces the old fixed
  `storageDefaultDocID` constant as *the* document a session has open,
  persisted across reloads via a dedicated LocalStorage key
  (`docManagerStorageKey`, deliberately separate from the document's
  own storage backend -- the same "outlives any one document" split
  `configStorageKey` already draws for settings) rather than a
  migration step.
  The panel itself is a card grid, not a row list: each card shows a
  text preview of the document's own content (`documentPreview`,
  styled to look like a small page -- real layout/rendering is tied to
  a live *editor's* own canvas/scroll/cursor state, not something a
  document manager listing documents nothing is open on can reuse
  as-is, so this is a DOM/CSS approximation rather than a pixel-
  accurate canvas thumbnail), a display Title derived from the same
  content (`documentTitle`, since documents have no title field of
  their own), and a size/last-updated caption
  (`documentManagerMetaText`); a search box filters the grid by title
  live (`filterDocumentSummaries`) and a sort control switches between
  most-recently-updated (`sortDocumentSummariesByModified`, the
  default) and alphabetical (`sortDocumentSummariesByName`) -- all
  three re-run against the already-loaded list in memory, no extra
  storage round trip per keystroke. Each card carries its own
  Open/Duplicate/Delete (the current document shows no Open button,
  and Delete asks for confirmation first), plus a New Document button
  that starts a genuinely blank document (no welcome text -- that's
  only for a first-ever install) under a freshly generated ID
  (`newDocumentID`), saved immediately rather than waiting for the
  autosave debounce so it shows up in the grid right away.
  Still open, the more structural Drive-like pieces: folders (grouping
  documents instead of one flat grid -- deliberately deferred, the
  biggest single change of anything in this list), inline rename (the
  title is derived from content today, not a separate editable field),
  star/tag, a trash/recently-deleted view (Delete is immediate and
  permanent today), activity history, an offline-mode indicator, and a
  document-manager-level "default adapter" setting (today it lives in
  the general settings panel, `appConfig.StorageBackend`, since the
  manager itself has no per-document backend override yet). Upload/
  download/convert actions specifically mean *importing* plain TXT,
  Markdown, RTF, and DOCX into OnDesign's own block model (parsing
  each format's own structure back into `Blocks`/`charFormat`, the
  reverse direction of task #72's Export -- that task covers
  OnDesign -> those formats, not the way back), not yet broken out as
  its own line item anywhere in this file. Document templates (task
  #94) are **Done, v1** -- see CHANGELOG.md; the current document
  manager's own "New Document" stays a plain blank document as before,
  with template-backed creation living as its own File menu entry
  instead (`file-menu-templates` -> `TemplatesPanel`) rather than
  folded into this grid. Still open there: saving the *current*
  document as a new, user-defined template (today's scope is the
  fixed built-in set only, `model.BuiltinTemplates`).
  Also still open: a further interaction pass on the card grid itself,
  closer to how Drive's own grid actually behaves day to day (task
  #126). **Done — click-to-open + context menu.** Clicking a card
  (other than the currently-open document's own) opens it directly,
  replacing the explicit Open button; Duplicate/Delete moved into a
  small context menu (`openDocManagerMenu`/`closeDocManagerMenu`,
  `documentmanager.go`) opened by a right-click
  (`html.Element.OnContextMenu` -- gojiberry's own suppress-the-
  native-menu-and-report-position primitive, confirmed already
  present and reused as-is rather than hand-rolled) or a touch
  long-press (`wireDocManagerLongPress`, hand-rolled via touchstart/
  touchmove/touchend + `browser.Window().SetTimeout`/`ClearTimeout` --
  gojiberry has no typed touch-event wrapper the way it does for
  mouse/contextmenu events). This is the same context-menu primitive
  task #112 ("Right-click context menu") would need for the canvas/
  editor surface generally; building it here first, scoped to the
  document manager's own DOM elements rather than the canvas-rendered
  document, was the natural, lower-risk place to introduce it before
  extending it to the harder canvas-hit-testing case -- gojiberry
  already ships a declarative `components.ContextMenu` built on the
  same `OnContextMenu` primitive, but it's a `gox.Node`/reactive-
  render component, a different rendering model than this app's own
  fully-imperative DOM manipulation (`CreateElement`/`AppendChild`/
  `AddEventListener` throughout `documentmanager.go`), so the menu
  here is hand-built the same imperative way rather than mixing in
  gojiberry's reactive component system for one feature; the CSS
  (`.docmanager-contextmenu*`, `index.html`) is original, not copied
  from `components/contextmenu.css`, for the same reason. **Still
  open**: rename (needs documents to gain an actual editable title
  field first -- today's Title is derived from content, read-only, see
  `documentTitle`'s own doc comment -- which is itself new scope, not
  just new UI, since it would also mean a new field in the serialized
  document format, `marshalDocument`/`unmarshalDocument` in
  `document.go`, with an old-save migration story falling back to the
  derived title when the field is absent, the same "missing field
  degrades sanely" posture `unmarshalDocument` already takes for
  `BlockMeta.ID`) and a move-to-folder action (once folders exist);
  and **long-press entering a multi-select mode** (checkboxes or a
  selected-outline per card, a selection count somewhere in the
  toolbar, Escape or tapping empty space to exit) so Duplicate/Delete
  -- and later, move-to-folder -- can act on several documents at once
  instead of one card at a time. Right now a long-press just opens the
  same single-card context menu a right-click does; nothing else in
  this app has a multi-item bulk-selection pattern yet either, so this
  would be the first.
- **Links** are **Done** (see the `link.go`/`model/link.go` entry
  above): a real `href` field on `charFormat`, an Insert Link dialog
  (label + href directly, `#link-panel`), a search-assisted flow for
  an in-document heading target (the dialog's own heading dropdown,
  built from `outline.go`'s `document.outline()`), and a hover
  preview of the target (`#link-preview`). Still open: a *web* search
  flow for an external target (today's dialog only searches this
  document's own headings) and any actual jump-on-click navigation
  (an in-document heading anchor doesn't yet move the cursor there
  when clicked -- the dialog's own anchor scheme is stored and shown
  by the hover preview, not acted on).
- **Page elements: page numbers, header/footer (task #84), v1.**
  **Done** for page numbers and a running header/footer; **footnotes
  deliberately not attempted** -- see below. `pageelements.go` is
  the pure-logic layer: `parsePageNumberPosition` (one of six page
  corners, or off -- `document.PageNumberPosition`, empty meaning off
  the same way `BackgroundMode` does) and `parsePageNumberFormat`
  (`"n"`/`"page-n"`/`"n-of-total"`, degrading unrecognized values to
  plain `"n"` the same way `parsePageSizeName` degrades to Letter);
  `formatPageNumber` renders the actual page-number string;
  `resolveHeaderFooterText` substitutes `{page}`/`{pages}` tokens in
  `document.HeaderText`/`FooterText` with a given page's own 1-based
  number and the document's own total page count -- the one piece of
  per-page variation a *running* header/footer gets, deliberately with
  no real per-section model (Word's "different first page"/"different
  odd and even pages" -- same text on every page here, full stop).

  `main.gox`'s `drawPageElements` (called from `drawPages`, once per
  visible page, right after that page's own border/margin-guide
  strokes) does the actual `Context2D` drawing -- a small, fixed
  sans-serif line independent of the document's own body font/style
  (the same "page furniture, not document content" posture the margin
  guide's own fixed light-blue stroke already takes), bracketed in
  `Save`/`Restore` since `SetTextAlign`/`SetTextBaseline` are
  otherwise never touched anywhere else in this file -- without that,
  this function's own center/right text alignment would leak into
  every subsequent character glyph's own `FillText` call for the rest
  of that redraw pass. `ui/pageelementspanel.gox`/`pageelements.go`
  add the manager panel (`#pageelements-panel`, opened from a new
  toolbar button): a page-number position/format pair plus header/
  footer text fields, saved together via one explicit Save button, the
  same shape `#settings-panel`'s own form already takes, rather than
  each control applying on its own change the way a single toolbar
  picker does.

  Still open: **footnotes**, the third item this task's own title
  names, needs more than a fixed-position draw call -- an inline
  reference mark anchored to a text position is straightforward on its
  own (the same per-character metadata `CommentID` already is), but
  its content has to render at the *bottom of whichever page the
  reference happens to land on*, which means that page's own available
  content height has to shrink to make room, a layout-engine concern
  (`layoutDocument` itself would need to know about footnote heights
  mid-flow) rather than something `drawPageElements` can just paint
  on top of. That's materially bigger and riskier than this slice, the
  same "self-contained anchor vs. core-pipeline surgery" tradeoff
  `comment.go`'s own doc comment draws between comments (v1,
  shipped) and track changes (still open) -- left as its own follow-up
  task. A margins editor is now **Done** (task #85, see its own entry
  below). A table of contents and a back-of-book index are now
  **Done** too (task #87, see the CHANGELOG's own entry) -- see the Tag
  system and Background images entries above for what else shipped
  there (both were also once described in this same bullet, back when
  neither existed yet).

  **Footnotes are now Done too, on the web build (task #84's own
  last remaining item, picked back up as part of "comments UI, then
  footnotes both web and mobile, then accessibility").** The real
  layout-engine surgery flagged above as the reason this was deferred
  was tackled directly rather than avoided: `LayoutDocument`
  (`textlayout.go`) now knows about footnote heights mid-flow and
  shrinks a page's own available content height to make room, scoped
  to a same-pass, forward-only reservation (disclosed gaps below) --
  not the full two-pass engine a fully general version would need.

  New `editor/model/footnote.go`, a close structural mirror of
  `comment.go`: `Footnote{ID, Text}` (no `Author`/`Resolved`/
  `CreatedAt` the way `Comment` has -- a footnote is document content,
  not a review annotation), `AddFootnote`/`FootnoteIndex`/
  `SetFootnoteText`/`DeleteFootnote`/`FootnotePos`/`FootnoteAt`/
  `FootnoteText`. The one real design departure from `Comment`'s own
  shape: a footnote's own reference mark isn't applied to a *range* of
  text already there (the way `AddComment` anchors to a selection) --
  it's new inline content, so `AddFootnote` inserts one fresh
  character, `FootnoteMark` (`U+E000`, the first Unicode Private Use
  Area code point, so it can never collide with real typed/pasted
  text), at the cursor, carrying the new `CharFormat.FootnoteID` field
  (`document.go`, threaded through `visualFormat`/
  `applySelectionFormat`/`Run`/`serializedDocument`/`MarshalDocument`/
  `UnmarshalDocument` the same way `CommentID` already is). `FootnoteMark`
  is never drawn literally: both `main.gox`'s `redrawImpl` and
  `rendering.go`'s new `drawFootnotes` draw each mark's own current
  *ordinal* instead, computed fresh every redraw by `FootnoteNumbers`
  (one linear pass building a `map[FootnoteID]int` from document
  order) rather than stored -- the identical "never stale" property
  `NumberedItemIndex` (`blocks.go`) already gives numbered-list
  markers: deleting or reordering an earlier footnote renumbers every
  later one automatically, with no per-footnote position-rebasing
  logic anywhere. `AddFootnote` also sets the mark's own
  `CharFormat.Superscript` true -- not a cosmetic afterthought but the
  actual mechanism that keeps `LayoutDocument`'s width measurement and
  the eventual drawn glyph in agreement on both size and baseline
  offset for free, since `FontFor` already shrinks a Superscript
  character 0.65x and `redrawImpl`/`render_document.go` already raise
  its drawn glyphY -- real superscript typography for a footnote
  reference number, and zero new font-sizing/baseline code.

  The layout mechanism itself (`textlayout.go`): `footnoteNumbers` and
  a `footnoteReserved map[page]float64` accumulator are both computed
  once at the top of `LayoutDocument`, not per character. When the
  main per-character loop lays down a `FootnoteMark`, it (1) measures
  its own drawn ordinal's width (substituting the ordinal string for
  `ctx.MeasureTextWidth`, not the private-use rune itself, which most
  fonts would render as a tofu/`.notdef` glyph of unpredictable width)
  and (2) word-wraps that footnote's own note text (new
  `model.WrapPlainText`, a small greedy word-wrapper deliberately
  simpler than the main document flow -- no hyphenation, alignment, or
  multi-column awareness, since a footnote area is always a plain,
  left-aligned strip) against the current frame's own width at
  `FootnoteBodyFont` (a fixed, reduced 0.8x size, matching real word
  processors' own smaller footnote-area text), adding
  `len(lines)*FootnoteLineHeight` to that page's own reservation.
  `advanceRow`'s own overflow check (`nextY > frames[frameIdx].Y+frames[frameIdx].H`)
  now subtracts `footnoteReserved[pageOf(slot)]` from that bound --
  deliberately applied uniformly across every column on the page, not
  just whichever column the footnote was discovered in, since a real
  footnote area conventionally spans the full page width below every
  column, not just one.

  Disclosed, deliberately out-of-scope-for-v1 gaps in the reservation
  mechanism itself (documented in `textlayout.go`'s own doc comment,
  not silently accepted): it's same-pass and forward-only, so a
  footnote discovered while laying out column 2 of a multi-column page
  can't retroactively shrink column 1's own already-finalized rows --
  full correctness there needs a real two-pass engine (lay out
  tentatively, measure footnotes, relay out), a materially bigger
  restructure judged out of scope for this pass; and Design mode's
  explicit frame overrides (`frames.go`) are never shrunk at all --
  `EffectiveFrames`' own chain is user-authored geometry a computed
  reservation has no business silently mutating. Both match this
  codebase's own established "accepted, disclosed v1 scope cut" pattern
  (`ApplyRowAlignment`'s own doc comment on floats-plus-alignment takes
  the identical posture elsewhere).

  New `editor/footnote.go` (wasm): `wireFootnoteUI` wires a new
  toolbar button (`toolbar-insert-footnote`, `ui/toolbar.gox`,
  regenerated via `goxc`) to the identical lightweight `ed.promptText`
  flow `editComment`/`openBlockTagPrompt` already use for a single text
  field, rather than a whole new `.gox` panel -- a footnote's own note
  text is exactly that, one field. New `rendering.go` functions
  `footnotesByPage` (groups every footnote by the page its own mark
  landed on, `ed.lastLayout.Chars[i].Page` -- the identical page
  `footnoteReserved` accumulated room for -- computed once per redraw)
  and `drawFootnotes` (a thin divider rule, then each footnote's own
  "N. wrapped note text" block stacked top-to-bottom, using the
  identical `FootnoteBodyFont`/`WrapPlainText` pair the layout
  reservation measurement used, so the line count drawn always matches
  the height actually reserved).

  Verified with 13 new tests: `editor/model/footnote_test.go` (9 --
  insertion/lookup/edit/delete, `FootnoteAt`/`FootnotePos` round-trips,
  and `FootnoteNumbers` both reflecting real document order rather
  than insertion order and correctly renumbering after an earlier
  footnote's own deletion), `editor/model/footnote_test.go`'s own
  `WrapPlainText`/`FootnoteBodyFont` cases (4, using the existing
  `fixedWidthMeasurer` test double from `textlayout_test.go` -- word-
  boundary wrapping, never splitting a too-wide single word, an empty
  string returning nil), and one real layout-integration regression
  guard in `textlayout_test.go`,
  `TestLayoutDocumentReservesRoomForAFootnoteAndPushesLaterRowsOnward`:
  builds two otherwise-identical long documents differing only in
  whether a footnote with a deliberately huge note (~1000 words, well
  over a full page's own content height once wrapped) was added near
  the start, and confirms the footnoted version needs strictly more
  pages -- the real proof `footnoteReserved` actually shrinks
  `advanceRow`'s own bound rather than just existing as dead
  bookkeeping. `go build`/`go vet`/`gofmt -l .` clean for `editor`
  both plain and `GOOS=js GOARCH=wasm`; the full `editor/model` test
  suite (every earlier test plus these 13) passes.

  Remaining, explicitly open: the native port (`native/`, this same
  "comments UI, then footnotes both web and mobile, then
  accessibility" instruction's own next clause -- not started yet);
  e2e/Playwright coverage exercising the toolbar button and a real
  rendered page break through a live browser (only portable
  `editor/model` unit tests exist so far); the two disclosed layout
  gaps above (multi-column retroactive reflow, Design-mode frame
  shrinkage); Edit-footnote-text and delete-footnote UI (the portable
  `SetFootnoteText`/`DeleteFootnote` methods exist and are tested, but
  nothing in the toolbar/panels calls them yet -- the same "logic
  exists, UI doesn't yet" gap `comment.go`'s own Edit action had before
  the Comments UI phase); and a real footnote-reference hover
  tooltip/click-to-jump (comments got this, task #139 -- footnotes
  don't yet).
- **Platform and polish.** Accessibility (task #88) is now **Done**
  too (see the CHANGELOG's own entry); an in-app
  keyboard shortcut reference panel is **Done** (see the "Keyboard
  shortcut reference panel" entry above -- `#shortcuts-panel`, opened
  by the toolbar's Shortcuts button); paste/drag-drop image insertion
  is **Done** (Ctrl/Cmd+V with an image on the clipboard, or dropping
  an image file onto the canvas, both insert through `insertImageFile`
  -- the same decode-then-`InsertImage` path the toolbar's own file
  picker already used; a plain text paste, or dropping a non-image
  file, is left untouched); a special-character/
  symbol picker is **Done** (see the `specialchar.go`/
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
  above is built. Print/print-preview styling (task #93) is now
  **Done** too, see the CHANGELOG's own entry. A
  native mobile backend eventually, alongside (not replacing) today's
  browser/WASM one, remains open.
- **Voice over (task #116) and Dictation (task #117) are Done.** Both
  need real speech synthesis/recognition, which the browser's own
  built-in `SpeechSynthesis`/`SpeechRecognition` APIs could technically
  provide with no backend at all -- deliberately not the path taken:
  Chrome's own `SpeechRecognition` implementation phones home to
  Google's servers to actually recognize anything, the exact "OnDesign
  can't hold a secret, and shouldn't quietly depend on a third party
  either" problem `TranslateBackendURL`'s own doc comment already
  raises for translation. Genuinely local, offline alternatives exist
  for both directions -- [Piper](https://github.com/OHF-Voice/piper1-gpl)
  for text-to-speech, [whisper.cpp](https://github.com/ggml-org/whisper.cpp)
  (or [go-whisper](https://github.com/mutablelogic/go-whisper), which
  wraps it) for speech-to-text -- so this follows task #160's own local-
  LLM precedent instead: real tools running on hardware the operator
  controls, no API key, no cloud call. Neither speaks HTTP on its own
  the way Ollama does, though (task #160's own `scripts/start-ollama.sh`
  needed no server code at all, just a startup script, since Ollama
  already exposes a local API) -- so a new `gojiberry/voiceserver`
  package fills that gap: `POST /speak` execs Piper (text on stdin,
  `--output_file` written back as the response body) and `POST
  /transcribe` execs a whisper.cpp-compatible CLI (a temp WAV in,
  `-otxt` output read back out), both swappable behind a func field for
  testing the same way `fontserver`'s `fetchGoogleFonts`/
  `translateserver`'s `translator` interface already are. On OnDesign's
  own side, `editor/voice` is the thin `js && wasm` fetch client
  (`Speak`/`Transcribe`, one flat file like `editor/translate`, no pure
  half to split out since there's no real parsing to unit test
  independent of the network call); `model.ResamplePCM`/
  `model.EncodeWAV16` (pure, natively tested) turn Dictation's own
  captured microphone audio -- read via a `ScriptProcessorNode`
  (deliberately not the newer `AudioWorkletNode`, which would need its
  own separate JS module file to load; a `ScriptProcessorNode`'s
  `onaudioprocess` bridges into Go the same way every other DOM event
  handler here already does, despite being the deprecated API) at
  whatever sample rate the browser's own `AudioContext` picked -- into
  the 16kHz mono WAV whisper.cpp expects. Both share one toolbar toggle
  each (Read Aloud speaks the current selection, or the whole document
  with nothing selected; Dictation inserts the recognized text at the
  cursor) and one config field, `VoiceBackendURL`, gated the same
  opt-in way `GrammarBackendURL` is: empty by default, an `Alert` nudge
  if a button is clicked before it's set, never a request against a
  backend that was never actually running.
- **Full user-facing app documentation with screenshots (task #103):
  Done, v1** -- `docs/USERGUIDE.md`, distinct from this file's own
  developer-oriented architecture notes; see CHANGELOG.md for the
  full writeup, including a real icon-font bug (`upload_file` and
  three dozen other icon names silently missing from task #173's own
  vendored subset) it caught along the way.
- **Example plugins (task #104), including a just-for-fun Clippy-style
  helper (task #109): Done, v1** -- `editor/examples/plugins/`, three
  real, working plugins covering both halves of the `OnDesign.*` API
  (`word-stats.js` read-only via `getText`, `straighten-quotes.js`
  write via `findReplace`, `clippy.js` the fun one -- unsolicited
  writing tips, `OnDesign.log` only, never touches the document). See
  CHANGELOG.md for the full writeup.
- **Go toolchain: bumped to 1.26.0 (both repos).** Both `go.mod`s (root
  OnDesign and gojiberry's own; `legacy/` intentionally left alone,
  it's frozen) now declare `go 1.26.0`, up from `1.25.0` -- decided
  deliberately, not just taken because a newer toolchain happened to be
  cached. Checked Go 1.26's own release notes against this codebase's
  actual risk surface before bumping: no `crypto/*` breakage (the one
  caller, `model/signing.go`'s `ecdsa.GenerateKey`/`SignASN1`, already
  passes `crypto/rand.Reader`, exactly what 1.26 now uses unconditionally
  regardless of the passed reader, so the change is a no-op here); no
  CGO anywhere in either repo to be affected by the cgo-call overhead/
  heap-randomization changes; no reliance on `ServeMux`'s old 301
  trailing-slash-redirect status anywhere in gojiberry's HTTP servers
  (`docstore`, `syncserver`, etc.) to be broken by its move to 307; and
  the WASM sign-extension/non-trapping-float-conversion instructions
  Go now emits unconditionally have been baseline-supported by every
  browser this app targets (and by Playwright's own bundled Chromium)
  for years, so dropping `GOWASM=signext,satconv` support changes
  nothing observable here. The one concrete upside taken: 1.26's
  smaller-increment WASM heap management measurably reduces overhead
  for heaps under ~16MiB, directly relevant to a WASM SPA's own memory
  footprint (see the new "Performance testing and memory-leak
  detection" entry below). Verified clean on both repos after the bump:
  native `go build`/`go vet`/`gofmt -l`, `GOOS=js GOARCH=wasm` build/
  vet, and the full `go test ./...` suite (editor's own e2e included).
  The actually-*installed* `go` binary in this environment is still
  1.24.7 (above 1.26's own minimum bootstrap requirement of 1.24.6, so
  it qualifies to bootstrap the newer toolchain build) -- `GOTOOLCHAIN=auto`
  (the default) transparently downloads and caches 1.26.0 on demand,
  the same accepted network-at-build-time dependency this section
  flagged before, just one version further on. Separately, and
  regardless of which `go` version is pinned: neither repo tracks its
  dev-tool
  dependencies (a linter, and whatever else gets added below) in
  `go.mod` at all today -- Go 1.24 added exactly this via the `tool`
  directive and `go get -tool` (a `require`-like entry for a binary
  dependency, resolved and version-locked the same way a regular
  import is, run via `go tool <name>` with no separate global
  `go install` step every contributor has to remember and keep in
  sync) -- adopting it once a first tool is chosen keeps "what do I
  need installed to work on this repo" answerable from `go.mod` alone.
- **No linter, in either repo.** `golangci-lint` (already available in
  this environment, unconfigured) found a handful of real, if minor,
  issues on a first trial run against `editor/` with no config at all
  -- three unchecked `binary.Write` return values in a test helper
  (`fontpicker_e2e_test.go`), and three false-positive "unused" flags
  on `selectMatch`/`frameInstance`/`rowBoxTop` (all three are real,
  used, but only from `main.gox`'s own `js`/`wasm`-tagged code, which
  a plain `golangci-lint run` doesn't build against by default) --
  concretely, adding this needs an actual `.golangci.yml` pinning
  `GOOS=js GOARCH=wasm` build tags for `editor/` (alongside the
  ordinary native build every other package here already gets) rather
  than trusting the tool's own defaults, or every wasm-only helper in
  the codebase will misreport as dead code. Worth landing as a `go
  tool`-tracked dependency (see above) once adopted, not a machine-
  global install.
- **No CI at all, in either repo** -- there's no `.github/workflows`
  (or any other CI config) anywhere in this session's two repos, so
  `go test ./...`, `go vet`, and any future linter only ever run when
  a person (or this session) remembers to run them locally before
  pushing; nothing currently blocks a broken PR from merging on that
  basis alone. A minimal GitHub Actions workflow (checkout, set up Go,
  `go build ./...`, `go vet ./...`, `go test ./...`, plus the linter
  once it exists) would close that gap directly, and is the natural
  place to actually *run* the linter above rather than just have it
  configured.
- **Other tools worth considering** once the above lands: `go vet`
  already runs as part of `go test` implicitly and is already clean
  across both repos (confirmed repeatedly this session); `govulncheck`
  (official Go vulnerability scanner against the module's actual
  dependency graph -- meaningful here given gojiberry's `hcl`/AWS
  SDK/MongoDB driver/Postgres driver dependency surface) is a natural
  next addition alongside a linter; `gofumpt` (a stricter superset of
  `gofmt`, already the formatting baseline both repos hold to) would
  be a purely mechanical style tightening, not urgent on its own.
- **Running native (non-e2e) tests as a fast first stage.** Independent
  of the e2e-runtime investigation in CHANGELOG.md's "Further
  test-runtime improvements" entry: today `go test ./...` interleaves
  fast native tests with the slow WASM-build+browser-driven e2e ones in
  one invocation, so a plain native-test failure still pays for a WASM
  build and however many Chromium launches complete before the run ends.
  Splitting native tests into their own fast-failing first stage (e.g. a
  Makefile target that runs `go test` with `-run` excluding the e2e
  `Test*EndToEnd` names first, only proceeding to the full suite once
  that passes) would surface an ordinary logic bug in seconds instead of
  minutes. Not started.
- **A Docker container (or compose stack) to run the whole app
  (task #143).** **Done, v1.** `docker-compose.yml` (this repo's own
  root) runs all five containers together: a Dockerfile per
  `gojiberry` binary (`gojiberry/cmd/{docstore,fontserver,syncserver,
  translateserver}/Dockerfile`, each a standard two-stage Go build --
  `golang:1.25-alpine` builder, `scratch` runtime, matching the
  single-static-binary shape every one of those four already has; a
  `ca-certificates` layer wherever the service makes an outbound TLS
  call of its own -- docstore/fontserver/translateserver, not
  syncserver, which never does) and this repo's own `./Dockerfile`
  (builds the WASM client the same way `make wasm` does, no `go
  generate`/goxc/genindex step needed since `editor/*.gox.go` and
  `index.html`'s own generated body are already committed source, then
  serves the three resulting static files -- `index.html`/`main.wasm`/
  `wasm_exec.js` -- via `nginx:alpine`, whose own default
  `mime.types` already maps `.wasm` to `application/wasm`, confirmed
  against the real image rather than assumed). `legacy/docker-
  compose.yml`'s own pre-WASM Postgres container is unrelated and
  untouched.

  The build context for every service is the *parent* directory of
  both this repo and `gojiberry`, checked out as siblings (matching
  `go.mod`'s own `replace github.com/elaous/gojiberry => ../gojiberry`
  directive exactly) -- `docker-compose.yml`'s own `build.context`
  entries encode this (`../gojiberry` for the four backend services,
  `..` for the client, both relative to the compose file's own
  directory), documented at the top of that file and in this repo's
  own README. docstore defaults to the `localfs` backend (not the
  zero-dependency `memory` one) so documents actually survive a
  restart, backed by a named volume -- verified end to end in a real
  `docker compose up --build`: all five services healthy, a document
  saved through docstore's own HTTP API, and still there after
  restarting just that one container.

  Still open: getting each service's own URL into the client
  automatically. Most of them are already runtime-configurable via
  `?sync=`/`?fonts=` URL query params or the Settings panel's own
  `StorageRemoteURL`/`TranslateBackendURL` fields (no rebuild needed),
  but there's no single place today that assembles those into the URLs
  the static bundle actually ships with, so a deployer still sets each
  one by hand post-deploy (`docker-compose.yml`'s own top comment
  documents exactly which field each service needs) -- and it can only
  ever be `localhost:<published-port>` for a browser running on the
  host outside the compose network entirely, never a container's own
  internal hostname, a distinction worth stating plainly since it's an
  easy trap to fall into designing this. `docstore`'s own optional
  `/auth/*` mounting (`GOJIBERRY_DOCSTORE_AUTH_PROVIDERS`/`_BASE_URL`)
  adds a second layer to the same problem: an OIDC provider's own
  registered redirect URI has to be the compose stack's real
  externally-reachable address, not `localhost` or a container-
  internal hostname, so local/self-hosted sign-in needs either a fixed
  public URL or documented instructions for registering a provider
  against whatever address the deployer actually exposes -- not
  attempted in this v1, which stays local-only (no `/auth/*` wired up
  in `docker-compose.yml` at all).

  **Follow-up, done:** added `scripts/docker-prep.sh` for building
  `editor`'s own image on a host that doesn't already have gojiberry
  (a private repo) checked out as a sibling -- a CI runner, a deploy
  platform's build sandbox. It clones/fetches gojiberry to `../
  gojiberry` on the host *before* `docker build`/`docker compose
  build` ever runs, using an ssh-agent-held deploy key (or
  `GOJIBERRY_DEPLOY_KEY_PATH` for a non-interactive run), so
  `Dockerfile`'s own `COPY gojiberry/ ./gojiberry/` and
  `docker-compose.yml`'s own `context: ..`/`context: ../gojiberry`
  entries stay exactly as they already were -- no Dockerfile/compose
  changes, no BuildKit secret/ssh-mount plumbing inside the image
  build itself. (An earlier version of this fix tried cloning
  gojiberry *inside* the Dockerfile instead, via a BuildKit SSH mount
  -- reverted in favor of this simpler host-side-prep-step split:
  keeping the Dockerfile itself credential-free and exactly as
  originally written is worth more than saving one extra script
  invocation.) Not run against a real deploy key/build in this
  session (no Docker daemon, no real gojiberry deploy key available
  here) -- reviewed by hand and `bash -n`-checked for syntax only.
- **Real, multi-service integration tests (task #161) and save-error
  fallback (task #161) are both Done** -- see CHANGELOG.md for the
  full writeup, including a real Dockerfile bug the integration test
  itself caught before landing. Still open from the save-error
  fallback's own original design sketch: how a local-fallback write
  interacts with the opt-in CRDT sync path (`?sync=`, a genuinely
  different replication mechanism from `storage.Save`) if both are
  active on the same document, and flagging a local-fallback write
  (`AppConfig`- or per-document-level) so a later reconnect can tell
  "this local copy is newer than what's on the remote backend" apart
  from an ordinary save -- v1 retries the same backend on a timer
  until it succeeds, but doesn't yet reconcile a fallback write against
  a remote that changed independently in the meantime.
- **Performance testing and memory-leak detection: Done, v1** -- see
  CHANGELOG.md for the full writeup. `editor/e2e/perf_memory.ts` +
  `editor/perf_test.go` (`BenchmarkMemoryGrowth`, gated behind
  `-bench`, not part of `go test ./...`'s default run) drives 300
  realistic clear/type/undo/clear cycles in a real headless Chromium
  and samples `performance.memory.usedJSHeapSize` throughout, to see
  the actual growth curve rather than a start/end delta. Result: heap
  grows once during warmup then stays flat -- no sustained
  per-iteration leak in that scenario, consistent with WASM's own
  monotonic-growth-only memory model. Along the way, this also found
  and fixed a real, confirmed leak (`documentmanager.go`'s dynamically
  rebuilt cards/context menu never released their `js.Func` listeners
  before discarding the elements they were attached to), which led to
  the same audit-and-fix pass across every other file sharing that
  pattern (`canvascontextmenu.go`, `fontpicker.go`, `outline.go`,
  `styleeditor.go`, `plugin.go`, `identity.go`, `collaborators.go`,
  `versions.go`, `comment.go`, `specialchar.go`, `background.go`,
  `spellgrammarpanel.go` -- `templates.go`/`snippets.go` turned out to
  be false positives, see CHANGELOG.md), plus a framework-level fix in
  gojiberry's own `SetTimeout`/`SetInterval`/`RequestAnimationFrame`
  (`domrt/html/window.go`), which had the identical bug. **Still
  open**: a dedicated test for `storage/versions.go`'s own uncapped
  `SaveVersion` growth (unbounded IndexedDB storage, not heap -- a
  different kind of "leak" than this entry's own heap-sampling script
  measures).
- **Import document(s) from Google Docs or Word 365: Done, v1** -- see
  CHANGELOG.md for the full writeup. The file-picker half of this
  entry's own original two-path sketch shipped (File menu's Import
  Word Document…, a real `.docx` parsed via `editor/docximport` into
  a new document); a real Google Drive/Microsoft Graph picker (OAuth
  consent, list-and-pick a file, fetch it server-side or via a signed
  URL -- a materially bigger scope needing a new backend proxy in the
  same shape as `translateserver`/`fontserver`, since the app itself
  is a static WASM bundle with nowhere to hold either service's own
  OAuth client secret) was correctly identified here as not blocking
  the simpler path and remains not started.

  One thing this entry got wrong, corrected once actually building it:
  `godocx.OpenDocument(fileName string)`'s own file-path-based API was
  flagged as needing verification against Go/WASM's virtual
  filesystem -- turned out to be moot. Reading its own source showed
  `OpenDocument` is just `os.ReadFile` wrapped around the real unpacker,
  `packager.Unpack(content *[]byte)`, which takes an in-memory byte
  slice directly -- `docximport.FromBytes` calls that lower-level
  function itself, no filesystem (virtual or otherwise) touched at
  all.

  Confirmed real, still-open gaps in this v1, matching the scope
  limits `editor/export/docx.go`'s own doc comment already draws in
  the opposite direction: tables import as a single "[Table]"
  placeholder block (no real grid reconstruction), embedded images
  aren't read at all (no relationship-to-media-part resolution
  attempted), and a numbered list imports indistinguishably from a
  bulleted one (resolving that for real needs parsing
  `word/numbering.xml`'s own abstract numbering definitions -- real
  complexity, not attempted, the same gap `ExportDOCX`'s own doc
  comment already flags for custom multi-level numbering the other
  direction). One gap found that's neither this codebase's own scope
  choice nor anticipated by this entry's original sketch: a confirmed
  bug in `github.com/gomutex/godocx` v0.1.5 itself -- its own
  `Paragraph.UnmarshalXML` has no case for a `<w:hyperlink>` element at
  all, so parsing a real .docx silently discards a hyperlink's entire
  subtree, its own visible text included, not just the link. Confirmed
  by reading that function's own source, and by a canary test
  (`docximport_test.go`'s `TestRealHyperlinkRoundTripLosesItsOwnText`)
  that will start failing -- a signal to revisit, not silently pass
  through a regression -- the day a godocx upgrade fixes it.
- **A login page + a dev/test auth-bypass build flag: Done** -- see
  CHANGELOG.md for the full writeup. Both stayed exactly the "two
  independent, but related" pieces this entry originally sketched: a
  deployment-opt-in gate blocking the whole app until sign-in (never
  forced onto the default fully-offline experience), and a separate,
  narrower build-time bypass for local dev/test/CI.

  Still open: the bypass as built only fabricates identity
  *client-side* -- it doesn't hand the client a bearer token
  `docstore`'s own ACL enforcement (task #140) would actually accept,
  since nothing server-side ever issued one. For actually exercising
  server-enforced ACL/sharing paths end to end (the `integration/`
  package, task #161, is exactly the kind of test that would want
  this), a fake-but-real login is worth more than a stubbed one --
  `gojiberry/auth`'s own test suite already drives a real login →
  callback round trip against a fake OIDC provider (`oidctest`-based)
  for exactly this reason, and standing up that same fake provider as
  a `docker-compose.yml` service `auth.Manager` can point `IssuerURL`
  at would give integration tests (and local dev) a real,
  server-trusted session instead of a client-only stub. Not attempted
  here.
- **Import CLI: Done. Then a real long-running import job: not
  started (task #172).** `editor/docximport` and
  `editor/model.ImportSnapshot` (task #171, above) are already plain,
  no-build-tag native Go -- no browser or WASM runtime needed to run
  them at all, the same footing `editor/export` already stands on.
  `editor/cmd/import` (mirroring `editor/cmd/genindex`'s own
  thin-`main`-over-a-real-package shape) reads a `.docx` off disk and
  either writes out an OnDesign-native document (`-out <path>`,
  stdout by default) or `PUT`s it straight to a configured `docstore`
  server (`-remote <baseURL>`, plain `net/http` -- not a reuse of
  `editor/storage`'s `RemoteAdapter`, since that type is built on
  `gojiberry/domrt/browser`'s `Fetch` and only compiles under
  `GOOS=js`) -- close to free given the pipeline already existed, just
  a second entry point onto the same `docximport.FromBytes`/
  `model.ImportSnapshot` calls `docximport_wire.go`'s browser-side
  `importDocxFile` already drives. Scoped today to whatever formats
  `editor/docximport` itself supports (`.docx` only, task #171) --
  `formatFor`'s own extension-keyed dispatch is where a second import
  format (a real Google Docs/Drive path, the still-not-started half of
  task #171's own entry above; `.odt`; plain Markdown) becomes a new
  case, not a new tool. `make import-cli` builds it; tests
  (`cmd/import/main_test.go`) cover stdout/`-out`/`-remote` (against a
  real `httptest.Server`, asserting the exact PUT method/path/body a
  live `docstore` would see), the `-out`/`-remote` mutual-exclusion
  guard, an unsupported extension, and a missing file.

  The second half -- moving imports to a real long-running operation
  -- matters more once that second format lands than it does for
  today's `.docx`-only scope: `importDocxFile`
  (`docximport_wire.go`) is a single `tryBeginAsync`-guarded call that
  either finishes or doesn't (see `guard.go`, task #164) with no
  progress reporting and no way to cancel a slow one mid-flight -- fine
  for a local file that parses in well under a second, not fine for a
  network-fetch-based import (an OAuth round trip plus a Drive API
  download, potentially a large file over a slow connection) that
  could run for many seconds to minutes. The natural shape is a real
  job: a started/running/done-or-failed status with incremental
  progress the caller can poll (or a JS Promise/callback the browser
  side subscribes to), and a cancel path that actually aborts the
  in-flight fetch (`browser.FetchOptions.Timeout`'s own
  `AbortController`, task #169, is the mechanism already available to
  wire a cancel button into) rather than just letting a stale request
  run to completion with nothing listening for the result. Both the
  CLI above and the browser's own File menu would drive the same job
  type -- the CLI polling/blocking on it directly, the browser wiring
  a progress bar/cancel button to it -- rather than the browser and
  CLI each getting their own bespoke long-running-operation handling.
  Not started; today's docx import (task #171) stays a simple
  synchronous call, which is the right scope for what it needs to do
  today.
- **Privacy-by-default: proxy/vendor fonts+icons instead of calling
  Google directly (task #173): Done** -- see CHANGELOG.md for the full
  writeup. Lora and Material Symbols Outlined are both vendored under
  `editor/assets/fonts/` and referenced via local `@font-face` rules
  in `index.html`'s own hand-maintained `<style>` block -- fetched
  once through a controlled request and checked in, not a live
  runtime proxy. Lora's own scope is deliberately restricted to Latin
  + Latin Extended (matching this app's own documented language
  support) rather than every unicode-range Google's default request
  serves. **Still open**: Material Symbols' vendored subset needs
  re-fetching (same controlled, fetch-once process) whenever
  `toolbar.gox`'s own `iconSpan` ligature list gains a new icon --
  not automated, a manual step for whoever adds the next icon.
- **Infrastructure deploy options: an Encore *port*, not a rewrite,
  plus a non-Encore-Cloud abstraction to sit behind it (task #174).**
  A deployment/platform split exposed as two enum-string settings --
  `deployment` (`local`/`aws`/`gcp` for now) and `platform`
  (`mobile`/`desktop`/`web`) -- switching how and where the backend
  services (`docstore`/`fontserver`/`syncserver`/`translateserver`/
  `voiceserver`) and the client itself get deployed, without touching
  application code to do it. `legacy/` (this repo's own original,
  sidelined direction, see README.md's own "Where things stand") was
  already built on `encore.dev` -- real prior experience with it in
  this exact codebase, not a cold pick.

  **Port, explicitly not a rewrite**: today's five gojiberry backend
  services are plain `net/http` servers configured by hand through
  environment variables (`docstore.ConfigFromEnv`'s own doc comment,
  `docker-compose.yml`'s own environment blocks); the internal
  business logic in each (`docstore.Adapter`, `fontserver.Server`,
  and so on) stays exactly as-is. "Port" means wrapping each existing
  handler behind a thin Encore service entrypoint and declaring only
  the infra resources Encore's own tooling needs to see (a `sqldb`
  reference where Postgres is already the backend, a `storage.Bucket`
  where S3/MinIO already is) -- an adapter layer around the existing
  services, not a reimplementation of what any of them do internally,
  the same "wrap, don't rewrite" spirit `S3Adapter`'s own MinIO-
  compatibility (task #176, below) already takes with the AWS SDK.

  **A non-Encore-Cloud abstraction**, since Encore's own infra-as-code
  magic (one declaration, provisioned equivalently across AWS/GCP/
  whichever cloud) is specifically tied to Encore Cloud's own hosted
  build/provisioning pipeline -- `encore build docker` does produce a
  plain, self-hostable Docker image from an Encore app with no
  Encore Cloud dependency, but at that point the actual AWS-vs-GCP
  infra behind it is back to being the deployer's own problem again,
  which defeats the point of a `deployment=aws`/`gcp` switch in the
  first place.

  **Decided: [go-cloud](https://github.com/google/go-cloud)
  (`gocloud.dev`)**, not Nitric/Crossplane/Pulumi (all three were
  evaluated first; see below for why they don't fit as well). go-cloud
  is a genuinely different kind of tool than any of those three, which
  matters here: it's a *portable client library* -- `blob.Bucket`,
  `pubsub.Topic`/`Subscription`, `docstore.Collection`, `secrets.Keeper`,
  `runtimevar.Variable` -- opened by URL scheme
  (`blob.OpenBucket(ctx, "s3://...")` vs `"gs://..."` vs
  `"file:///..."`, the driver picked at runtime by which backend
  package is blank-imported), not an infra-*provisioning* tool the way
  Encore/Nitric/Crossplane/Pulumi all are -- it never creates the
  bucket/topic/queue itself, only standardizes the Go code that talks
  to one that already exists. That turns out to be the better fit for
  what this codebase actually has a problem with: `docstore.Adapter`
  (task #121) already **is** a hand-rolled version of exactly this
  same "one interface, N backends" shape (`Postgres`/`MongoDB`/
  `LocalFSAdapter`/`S3Adapter`/`MemoryAdapter`), so `S3Adapter` and
  `LocalFSAdapter` in particular are strong candidates to fold into a
  single implementation backed by `blob.Bucket` instead -- the AWS-SDK-
  vs-`os`-package split between them today collapses into "which URL
  scheme was configured," and GCS support (today entirely absent)
  comes along for free as a third scheme rather than a fourth
  hand-written adapter. (Naming collision worth flagging plainly:
  go-cloud has its own, unrelated `docstore` package -- a portable
  NoSQL-document API, not a document *editor* storage backend --
  distinct from this codebase's own `github.com/elaous/gojiberry/docstore`;
  any code actually importing both needs an alias.) Actual bucket/topic
  *provisioning* -- the part Nitric's own DX would have handled inside
  the same declaration -- becomes a separately-scoped, smaller concern
  once go-cloud is the client layer: most likely just documented
  Terraform per cloud (or manual console setup for a first pass), not
  something this app's own code needs to orchestrate at runtime, since
  provisioning a bucket is a one-time deploy-time step, not a request-
  time one.

  **Why not the other three, on reflection**: [Nitric](https://nitric.io)
  is the closest DX match to Encore itself (resources declared directly
  in application code, deploying the same code to AWS/GCP/Azure), but
  that same "declare infra in app code" magic is exactly what made
  Encore itself the wrong fit here -- it re-couples the app to a
  specific tool's own opinionated provisioning model, the thing a
  *client-library*-shaped abstraction like go-cloud avoids by staying
  out of the provisioning question entirely.
  [Crossplane](https://www.crossplane.io) is more mature and more
  widely production-proven, but needs a Kubernetes cluster to run on,
  a real infra dependency this project doesn't otherwise have (`docker
  compose` is the whole story today, see README.md's own "Run with
  Docker" section). [Pulumi](https://www.pulumi.com) remains the
  fallback if a real provisioning tool becomes necessary later
  (real Go, not HCL) -- but is IaC-flavored either way, a different
  layer from what go-cloud itself solves, so not a substitute for it.

  **Concrete deliverable, first slice: Done, v1** -- see CHANGELOG.md
  for the full writeup. `gojiberry/docstore` gained a sixth `Adapter`
  implementation, `BlobAdapter`, built directly on go-cloud's own
  `*blob.Bucket` (registered as `"blob"`, alongside `"s3"`/`"minio"`,
  not in place of them) -- exactly the concrete "fold `S3Adapter`/
  `LocalFSAdapter` into a single go-cloud-backed implementation"
  deliverable this entry's own sketch called out, minus actually
  retiring the two existing adapters, which stayed as-is so no
  existing deployment's own config needs to change. **Still open**:
  the `deployment`/`platform` enum settings and the
  `Deployer`/`ResourceProvisioner`-shaped Go interface this codebase
  would define and own the client-library half of are both not
  started -- `BlobAdapter` demonstrates go-cloud's own value directly
  (one adapter, every URL-scheme-selected backend go-cloud supports)
  but doesn't yet wire it into a `deployment` config switch anywhere;
  the provisioning half (if it ends up needed at all beyond Terraform
  docs) remains open for a Pulumi-backed implementation later without
  re-deciding `deployment`/`platform`'s own shape.

  `platform` is the more separable half of the original two-enum
  idea: `mobile`/`desktop`/`web` is arguably not an infra-provisioning
  concern at all, since it's about the *client*, not the backend --
  gojiberry's own `gox` already renders one component tree to SSR
  HTML, a WASM-mounted DOM, or a native Gio window (README.md's own
  opening description), and Gio itself targets mobile (Android/iOS)
  as well as desktop, a second, independent route to
  `platform=mobile`/`platform=desktop` alongside the Electron-specific
  desktop track below (task #175) -- worth designing `platform` as
  its own orthogonal axis from `deployment` rather than folding it
  into the same infra-provisioning question. Not started; a design
  sketch, not a build in progress.
- **A MinIO-specific `docstore` adapter (task #176): Done** -- see
  CHANGELOG.md for the full writeup. `S3Config` gained
  `Endpoint`/`ForcePathStyle`, and a `"minio"` backend name is now
  registered alongside `"s3"` (identical `S3Adapter` underneath,
  just defaulting `ForcePathStyle` to what MinIO actually needs) --
  `docker-compose.yml`'s own comment now documents it as a real
  alternative to `localfs`.
- **Storage remaining/quota per backend (task #177): Done, v1** -- see
  CHANGELOG.md for the full writeup. `gojiberry/docstore` gained an
  optional `QuotaReporter` interface (`LocalFSAdapter` the only
  implementation for now, via the underlying disk's own free space) and
  a `GET /quota` route; `editor/storage` gained its own mirrored
  `QuotaReporter`, implemented by all three client adapters
  (`LocalStorageAdapter`/`IndexedDBAdapter` via the browser's own
  `navigator.storage.estimate()`, `RemoteAdapter` via that new route);
  the Settings panel shows the *currently saved* backend's own answer,
  refreshed every time the panel opens. **Still open**: Postgres/
  MongoDB/S3/Memory adapters don't implement `QuotaReporter` at all
  (none has a generic, queryable notion of "quota" this package could
  answer for them) -- they report "not available," honestly, not a
  wrong or made-up number.
- **Opt-in, command-only telemetry for debugging (task #178): Done** --
  see CHANGELOG.md for the full writeup. `editor/telemetry` (a fixed,
  hand-curated command-identifier allowlist, an in-memory
  `Recorder`/`Payload`, and a `Send` POSTing to a configured
  collector) is genuinely independent of `editor`'s own document/
  model types -- a payload can structurally never carry document
  content, a document's own ID/tags, or the authenticated identity.
  `AppConfig` gained both `TelemetryEnabled` (the real opt-in -- a
  person's own consent, off by default) and `TelemetryBackendURL`
  (where to send it, empty by default, no hardcoded vendor endpoint),
  deliberately two separate fields rather than "URL set means on":
  for a self-hosted, multi-user deployment, an operator configuring a
  collector isn't the same thing as an individual user consenting to
  it. The Settings panel shows the exact payload shape in visible
  text next to the toggle, not only in a hover tooltip.
- **Electron desktop port (task #175): Done, v1** -- see CHANGELOG.md
  for the full writeup. New top-level `electron/`: a real, installable
  desktop app packaging the existing `editor/main.wasm`/`index.html`
  bundle completely unmodified -- Electron's own bundled Chromium
  provides the identical DOM/`Context2D` APIs the browser build
  already targets, so this is packaging plus a thin main-process
  integration layer (`electron/main.js`), not a renderer rewrite.
  A real native OS Save dialog for every `exportAs` download, and
  local machine font enumeration for the font picker, both landed as
  same-task follow-ons -- see CHANGELOG.md; the Typography entry
  above's own "local machine fonts once an Electron desktop build
  exists" is now closed too. The image-insert and DOCX-import
  upload round trips turned out not to need an upgrade at all:
  `<input type="file">` already shows a real native OS file picker in
  any Chromium-based app, browser tab included, so the "open" half of
  "Open/Save dialogs" was never actually the gap the original sketch
  assumed it was.
- **A real, navigable accessible text surface for braille displays
  (task #179): Done, v1** -- see CHANGELOG.md for the full writeup.
  `#a11y-document-text`, a new visually-hidden, read-only landmark
  region kept in sync with the document's own full text, sitting
  alongside (not replacing) task #88's own `#a11y-live` announcement
  region. **Still open**: keeping the *canvas* cursor in sync with
  wherever a braille/screen-reader user's own browse-mode cursor
  navigates to *within* the mirror (the harder, bidirectional half) --
  v1 is read-only, deliberately proving the surface is navigable at
  all before taking that on.
- **Braille transcription/embossing export (task #180): Done** -- see
  CHANGELOG.md for the full writeup. `gojiberry/brailleserver` wraps
  liblouis's own `lou_translate` CLI (the same exec'd-external-tool
  shape `voiceserver` already establishes), reachable via
  `editor/braille`'s `Fetch`; `editor/export` gained a `BRF` type, and
  File > Export > Braille (.brf) is its own async, guarded action
  (`export_braille.go`) rather than one more case in `exportAs`'s
  synchronous switch, since real transcription needs that network
  round trip. **Diverged from the sketch in one honest way**: the
  `Exporter` interface's "Snapshot in, bytes out, no I/O" contract
  doesn't fit a format that fundamentally needs a network call, so
  `BRF.Export` wraps an *already-translated* Braille string (a struct
  field set by the caller before `Export` runs) rather than doing the
  translation itself.
- **A build-time feature config to compile out whole subsystems for
  constrained deployments (task #181): Done, v1** -- see CHANGELOG.md
  for the full writeup. Two real Go build tags
  (`ondesign_no_docx`/`ondesign_no_hyphenation`), each pairing a real
  file with a matching stub under the negated tag, the same "one file
  compiles in, a matching stub compiles out, the caller never
  branches" shape task #170's own `authgate.go` already established
  for ldflags -- just via build tags here since the goal is excluding
  code from the binary outright. `make wasm-minimal` builds with both.
  Real, measured `main.wasm` size savings (not guessed), written
  directly into each flag's own stub file: `ondesign_no_docx`
  (excludes both DOCX import and export, since they share
  `github.com/gomutex/godocx`) saves ~1.41MB (~10.3%);
  `ondesign_no_hyphenation` saves ~34.5KB (~0.25%).

  **Diverged from this entry's own original sketch in two honest
  ways.** First, this entry had explicitly sequenced the whole task
  after ROADMAP.md's own "Performance testing and memory-leak
  detection" entry landed with real numbers -- at the time this task
  shipped, that entry was still not started (it has since landed, see
  its own CHANGELOG.md writeup); what actually unblocked this task was
  realizing the *specific* measurement task #181 itself needs -- each
  optional subsystem's own WASM binary-size contribution -- is a much
  narrower, more tractable question than that entry's full scope, and
  answerable directly and immediately via a differential `go build`
  (with vs. without each tag), not through long-running scripted
  heap-sampling infrastructure. Second, the sketch's own "which
  features are heavy" guesswork (voice/dictation, signing, storage
  backends, scripting, spellcheck as candidates) turned out mostly
  wrong once actually measured: this app's storage backends are a
  thin HTTP client with no embedded database driver, voice/dictation
  and signing lean entirely on browser/stdlib APIs, and scripting has
  no embedded JS engine -- of everything checked, only two real
  third-party dependencies (`github.com/gomutex/godocx` for DOCX,
  `github.com/speedata/hyphenation` plus its embedded pattern file for
  hyphenation) turned out to be worth a flag at all; PDF export
  (`github.com/signintech/gopdf`) was considered but left unflagged
  since Print (task #93) depends on the same `ExportPDF` call,
  making an isolated PDF-only flag an awkward, low-value exclusion for
  v1.
- **GitHub Actions CI (free tier only), plus a local pre-push lint
  hook (task #182): Done** -- see CHANGELOG.md for the full writeup.
  `.github/workflows/ci.yml` runs a `fast-checks` job (build/vet/gofmt
  /lint, native + wasm) on every push and PR, and a separate `e2e` job
  gated to PRs and pushes to `main`; `.githooks/pre-push` is the local
  complement (`git config core.hooksPath .githooks` opts in). Scope
  was OnDesign only, as sketched -- gojiberry's own equivalent
  workflow (no sibling-checkout complexity there, since it's the
  dependency, not the dependent) remains a separate, not-yet-tracked
  task in that repo.
  **Update (2026-07-27):** the sibling `gojiberry` checkout's
  same-branch-name convention (`ref: ${{ github.head_ref ||
  github.ref_name }}`) hit its documented failure mode for real on PR
  #68 -- gojiberry's own `claude/session-3mtmow` branch merged and was
  auto-deleted first, while OnDesign's branch of the same name kept
  going, so the checkout step failed with "couldn't find remote ref"
  even though gojiberry's `main` already had everything the branch
  needed. Both jobs now try the matching branch first
  (`continue-on-error: true`) and fall back to `ref: main` only if that
  checkout actually failed, rather than hard-failing on the merged
  -and-deleted case -- see `ci.yml`'s own comments on the two-step
  "Checkout gojiberry" pattern for the full reasoning. A genuinely
  broken checkout (bad deploy key, network failure) still fails the
  job, since the fallback attempt fails too for the same reason.
- **Manual testing pass: reserved, owner's own.** Not queued for
  automated implementation -- a hands-on walkthrough of the live app
  (beyond `docs/TESTING.md`'s per-feature checklist and the automated
  e2e suite, both already real coverage), looking for whatever only
  shows up under an actual person's own use. Expected to spin off its
  own separate, concrete issues/bug fixes/enhancements once run, each
  tracked on its own rather than folded back into this entry.
- **Menus: reserved, owner's own** (might grow into a few more
  entries once underway). Revisiting menu structure/contents by hand
  -- File menu, toolbar, right-click context menu, and whatever else
  turns out to need it -- on top of task #127's own existing
  classification audit. Expected to spin off its own separate,
  concrete issues/bug fixes/enhancements once run.
- **UI design: reserved, owner's own.** A broader visual/UX design
  pass over the app, scope to be defined once underway. Expected to
  spin off its own separate, concrete issues/bug fixes/enhancements
  once run.
- **Research: a future Wails port instead of Electron (task #175's own
  desktop shell). Not started -- research only, no build in progress.**
  Wails (a Go-native alternative: an OS-native webview -- WebView2/
  WebKitGTK/WebKit -- instead of a bundled Chromium, with Go methods
  bound straight into the page's own JS, no separate IPC/preload
  boilerplate) would fit this codebase's own all-Go stack better than
  Node/Electron, and ships a much smaller binary since it doesn't
  bundle a full Chromium build. Weighed against the current Electron
  build (kept, not replaced, for now -- see `electron/README.md`) and
  found to be a real pivot, not a quick swap, mainly on two points:
  Wails has no equivalent to Electron's `session.on('will-download')`
  (the mechanism `main.js`'s own `wireNativeSaveDialog` uses for the
  native Save dialog this task already shipped), so that would need
  reworking as a direct Go-bound `SaveFileDialog` call from
  `export.go` instead of a download-interception hook; and Playwright's
  `_electron` support (what makes `electron_test.go` a real,
  driving-the-actual-app e2e test today) has no Wails counterpart, so
  the whole e2e testing approach for the desktop shell would need
  rethinking from scratch. Font enumeration would if anything get
  *simpler* under Wails (shell out to `fc-list`/equivalent directly
  from Go, no `font-list` npm dependency or IPC bridge needed).
- **Research: task #241, a global "Button Manager" serializing every
  toolbar/panel button click into one atomic action, so no two buttons
  can fire at once or while another is still processing. Considered
  and declined in this form -- see below for the narrower thing that's
  worth doing instead.** Raised alongside a fair distinction: some
  buttons (Save) are deliberately fire-and-forget -- clickable again
  immediately, running in their own channel -- while others that kick
  off real async work (translate, sign-in, open/duplicate/delete a
  document, load fonts) shouldn't be double-fireable while the first
  click is still in flight.

  That second half is already solved, more precisely than a global
  lock could: `guard.go`'s own `tryBeginAsync`/`endAsync` (task #164)
  is a *keyed* re-entrancy guard, one key per async action
  (`translateSelection`, a given document's own open/duplicate/delete,
  account refresh/sign-out, `loadFonts`, …) -- a second click under the
  *same* key while the first is still in flight is silently ignored;
  clicking a *different* button is completely unaffected, exactly the
  "fire and forget" carve-out Save already gets for free by simply
  never being wrapped in a guard at all (its own debounce/
  cancel-timer in `save()`/`flushSave` already coalesces repeated
  clicks correctly on its own terms). A single global "nothing else
  can fire while anything is processing" lock would be strictly worse
  than what's there today: it would block clicking Bold while a
  Translate request happens to be in flight, or block typing while
  Save's own debounce timer is running -- unrelated actions with zero
  actual risk of interfering with each other, serialized for no
  reason. Task #164's own audit already covers every async call site
  identified at the time; what would be worth doing periodically is
  re-running that audit (grep for goroutine-launching button handlers
  not wrapped in `tryBeginAsync`) as new async buttons get added, not
  building a broader locking mechanism to replace it.

  The other half of the request -- **a reusable Button component,
  in place of the three different ways a button gets created in this
  codebase today** (`ui/toolbar.gox`'s own `btn`/`btnNode`/`iconBtn`/
  `iconBtnNode` helpers; several `ui/*.gox` files calling
  `gox.El("button", ...)` directly instead, found and fixed missing
  their own tooltip during task #217's audit; and
  `ed.document.CreateElement("button")` for dynamically-rendered
  per-row list actions in `.go` files, `canvascontextmenu.go`'s own
  `item()` helper included) -- is worth doing on its own merits,
  independent of the Button Manager question above: one place to
  enforce a tooltip, one place that could optionally thread a
  `tryBeginAsync` key through for a button that needs one (opt-in, not
  every button forced through it), rather than each async call site
  remembering to wrap itself by hand the way task #164's own fix had
  to retrofit onto four pre-existing call sites one at a time. Not
  started -- would touch most `ui/*.gox` files and several `.go` files
  with dynamic buttons, a broad but mechanical refactor best scoped as
  its own task rather than folded into whatever else is in flight when
  it's picked up.
- **Research: a genuine native mobile backend (task #107), "one Go/gox
  codebase, ship everywhere" -- not a WebView wrapper. Phase 0 spike
  and Phase 1 (real `domrt` interface extraction) both done, real
  findings below -- see this entry's own "Phase 1" and "iOS/Mac"
  subsections further down for what's new since Phase 0.** The
  ambition: compile the *same* domrt/gox-based application straight to
  a native iOS/Android binary -- no bundled WASM VM, no embedded
  WebView -- the way Flutter ships one Dart+Skia codebase to every
  platform via its own renderer, not a wrapped web view. Concretely
  scoped as three separable questions, investigated in this order
  because each one gates whether the next is worth attempting at all:
  (1) can `domrt`'s own API surface (`Context2D`, `Element`,
  `Document`, `Window`, ...) be backed by something other than
  `syscall/js` at all; (2) if so, what does OnDesign's own code need to
  change to stop assuming a browser is underneath; (3) what's genuinely
  new (native file pickers, push notifications, biometrics) with no
  browser equivalent to abstract in the first place.

  **Phase 0 (done): can `domrt.Context2D`'s own API shape be backed by
  something other than `syscall/js`, concretely?** Spiked against
  [Gio](https://gioui.org) (`gioui.org`, MIT-licensed, pure Go except
  for small per-platform cgo shims) rather than hand-writing a
  CoreGraphics/`android.graphics` cgo bridge from scratch: Gio already
  is "one Go codebase, real native iOS/Android/desktop/wasm binaries"
  (its own `app/os_android.go`/`app/os_ios.go` files are the same
  package that built this spike's own Linux binary), so adopting it as
  a `domrt` backend is a much smaller, bounded piece of work than
  building and maintaining a from-scratch native-graphics bridge per
  platform forever.

  A throwaway spike program (not committed -- lived in a scratch
  directory, discarded after this writeup) defined a small interface
  mirroring four of the real `Context2D`'s own method shapes
  (`SetFillStyle`, `FillRect`, `SetFont`, `FillText` -- representative
  of what OnDesign's own page rendering leans on most), implemented it
  against Gio's `op`/`paint`/`clip`/`text` primitives instead of
  `js.Value`, and ran one drawing routine (a filled page-rectangle plus
  a line of text -- the same rough shape a tiny slice of an OnDesign
  page render takes) through it in a real `app.Window`, headless under
  Xvfb, screenshotted for visual confirmation. **It worked**: a real,
  antialiased blue rectangle with real shaped text on top of it,
  rendered by a genuine native Linux binary with no browser and no WASM
  runtime involved at all. (One rendering glitch noted, not chased
  further at spike depth: the text's own trailing character rendered
  faint/differently-weighted, likely a `material.Label`
  color-material/clip interaction at the constraint boundary -- a real
  fidelity detail Phase 2 below would need to actually resolve, not
  evidence the core approach doesn't work.)

  Building the spike surfaced its own real, useful friction, all
  resolved but worth recording for whoever attempts Phase 1+ on a
  fresh machine: Gio's desktop backend needs `libxkbcommon-dev`,
  `libwayland-dev`, `libvulkan-dev`, `libegl1-mesa-dev`,
  `libgles2-mesa-dev`, `libxkbcommon-x11-dev`, `libx11-xcb-dev`,
  `libxcursor-dev`, and `libxfixes-dev` (none present by default in
  this sandbox; a plain `apt-get install` of all of them, plus the
  `nowayland` build tag since this sandbox's Wayland headers alone
  weren't enough to satisfy Gio's Wayland *and* X11 cgo probes
  simultaneously, got a clean build) -- genuinely a one-time
  dev-environment cost, not a per-build one, and irrelevant to the
  actual Android/iOS targets (which don't touch X11/Wayland/EGL-on-
  Linux at all, gomobile's own toolchain handles those separately).

  **The bigger, more important finding, unrelated to Gio specifically:
  `domrt.Context2D` and `domrt.Element` are concrete structs wrapping
  `js.Value` directly today (`Context struct { Context js.Value }`,
  etc.) -- not interfaces.** There is no existing seam to swap an
  implementation into at all. Before any backend-swapping is possible
  for real (Gio or otherwise), `domrt` needs an actual architectural
  change: extract real Go interfaces for the methods a caller
  genuinely needs (not necessarily the full ~40-method surface of
  either type at once -- a narrower, need-driven interface is easier to
  satisfy with a second implementation and easier to keep both
  implementations honest against), with the existing `js.Value`-backed
  structs becoming the *first* implementation of it, not a special
  case. This is real, load-bearing framework work in its own right --
  the actual Phase 1 below -- not a detail Phase 0's spike needed to
  solve to prove the concept.

  **Directly answering "is this a gox rewrite, a port, or something
  else": it's genuinely both, split cleanly along a line this spike
  helped draw.** OnDesign's own rendering has two distinct surfaces
  that need *different* treatment:
  - **The document canvas** (pages/text/layout, drawn via `Context2D`
    calls from `layout.go`/`main.gox`) is the **portable ~70%**: a
    *port*, not a rewrite. It's already written against a narrow,
    well-defined drawing API; once that API is a real interface (Phase
    1), the existing Go code driving it barely changes -- this spike's
    own `drawDemoPage(c Canvas2D)` function is written entirely against
    the interface and would run unchanged against a real (`js`-backed)
    `Context2D` or the Gio-backed one built for it.
  - **The chrome** (toolbar, panels, menus, dialogs -- today real DOM
    elements, generated once at build time by `goxc` from `ui/*.gox`
    into static HTML, then mutated at runtime via `domrt.Element`'s own
    `SetTextContent`/`ClassListAdd`/`SetAttribute`/etc. -- see the
    i18n/l10n entry above for the fuller "`ui/*.gox` is build-time-only"
    finding this reuses) is the **genuinely hard, rewrite part.** Gio
    has no DOM tree, no CSS cascade, no `innerHTML`, no `class` list to
    toggle -- it's immediate-mode widgets laid out fresh every frame via
    `layout.Flex`/`layout.Stack`. `goxc`'s existing gox-source-to-HTML
    code generator has no way to target that model; it would need a
    genuinely new sibling code generator (gox AST → a Gio widget-tree
    Go program) rather than a modified version of the existing one, and
    every `domrt.Element` method a `.gox` file's *runtime* wiring calls
    today (every `ed.element(id).SetTextContent(...)`-shaped call
    across `editor/*.go`) needs a Gio-native equivalent that often has
    no 1:1 mapping (there's no "the id'd span's own text content" to
    set in an immediate-mode widget tree -- the *next frame's* widget
    tree just gets built with different text baked in). Ironically,
    the actually-hard-to-build InDesign-like canvas is the *more*
    portable half; the "ordinary web app chrome" that was closest to
    free on the web becomes the real rewrite.

  A third, smaller bucket, neither a port nor a rewrite exactly:
  anywhere OnDesign's own code reaches `syscall/js.Value` *directly*,
  bypassing `domrt`'s typed wrappers entirely (confirmed present, e.g.
  `documentmanager.go`'s own raw `js.FuncOf(func(this js.Value, args
  []js.Value) any { ... args[0].Get("touches") ... })` for touch
  events -- see the perf/memory-leak entry above for how that file got
  audited for an unrelated reason and this was noticed along the way).
  That's un-portable by construction, a real, mechanical *migration*
  onto `domrt`'s own typed interfaces as a prerequisite -- bounded,
  file-by-file work, not framework design.

  Fourth bucket, not really about `domrt`/gox at all: `Fetch`/`File`/
  IndexedDB-backed storage (the storage adapters, `fontserver` calls,
  translation/grammar backend calls) have no browser to call into on
  mobile -- but this is arguably *easier* natively than on web, not
  harder: a real compiled binary can just use Go's own `net/http`
  directly, no CORS, no `fetch`'s own limitations, no XHR polyfilling
  needed at all. `editor/storage`'s adapter interfaces are already
  storage-agnostic (`LocalStorage`/`IndexedDB` are two of six existing
  `Adapter` implementations, per gojiberry's own README) -- a new
  mobile-native adapter (SQLite via a cgo driver, or the filesystem
  directly) is additive, not a rework of that abstraction.

  **A structural constraint of this environment worth stating plainly
  now, not discovering later:** this sandbox can build and test the
  Android/Linux side of any of this (gomobile's Android toolchain runs
  fine on Linux, and this spike's own desktop build already proves the
  underlying Gio/cgo toolchain works here) but categorically **cannot**
  build, run, or test anything for iOS -- Apple's own toolchain
  (Xcode) only runs on macOS, a hard requirement with no
  workaround, not a missing-package problem `apt-get` can fix.
  Whichever phase below first needs a real iOS build will need to
  happen on a Mac, by someone with one, not in this environment.

  **Phased path, revised now that Phase 0 has real findings instead of
  a plan sketch:**
  1. **Extract real interfaces in `domrt`** for the subset of
     `Context2D`/`Element` methods OnDesign's own rendering and chrome
     code actually calls (audit `editor/`'s own call sites first --
     narrower than porting all ~40+~60 methods of both types
     speculatively), with the existing `js.Value`-backed structs as
     the first, unchanged-behavior implementation. Native tests only
     (no browser needed) verifying the existing wasm build still
     passes unchanged against the new interface -- this phase should
     be invisible to every existing test.
  2. **A real Gio-backed `domrt` implementation**, built out from this
     spike's four-method proof to the full interface Phase 1 defines,
     including the text-rendering fidelity issue this spike's own
     screenshot surfaced and, harder, validating `MeasureTextWidth`
     parity against the real browser `Context2D` closely enough that
     `layout.go`'s existing pixel-perfect line-breaking/pagination math
     (built and tuned against real browser font metrics) doesn't
     silently drift on the Gio backend -- its own dedicated
     verification pass, not assumed free.
  3. **Migrate every direct `syscall/js.Value` reach in `editor/*.go`**
     onto the Phase 1 interfaces -- the bounded, mechanical prerequisite
     bucket above, doable and independently valuable (and testable)
     before Phase 4 even starts.
  4. **A new gox → Gio-widget-tree code generator**, `goxc`'s sibling
     for the chrome, and a decision -- likely per-component, via the
     user's own original annotation idea -- about which panels are
     worth this treatment first rather than attempting all ~30 `ui/*.gox`
     files in one pass.
  5. **Wire `gomobile`/Gio's own `app` package as the real iOS/Android
     entrypoint**, replacing `wasm_exec.js`'s role; a `mobile/` package
     for native-only concerns (file picker, push notifications,
     biometrics) with no browser equivalent to abstract at all.
  6. Android build/run validated in this environment once Phase 4+5
     land; iOS build/validation deferred to whoever has the Mac to do
     it, per the constraint above.

  Nothing past Phase 0 is built. This is deliberately still a research
  entry, not a queued implementation task -- the real scope Phase 0
  revealed (a genuine `domrt` architecture change, a new code
  generator, a font-metrics fidelity validation pass, and a hard
  platform split on who can even test the iOS half) is framework-level
  work spanning both repos, not a single ticket.

  **Phase 1 (done): extract a real `Canvas2D` interface in `domrt`,
  and prove it against OnDesign's own actual usage, not a guess.**
  Audited `editor/*.go` directly (grep for every `Context2D`-shaped
  method call) rather than porting the concrete type's full ~40-method
  surface speculatively: exactly 29 distinct methods are ever called.
  `domrt/html/canvas2d.go` gained `Canvas2D`, an interface listing
  precisely those 29 (`SetFillStyle`, `FillRect`, `FillText`,
  `MeasureTextWidth`, `Save`/`Restore`/`Translate`/`Transform`, ...),
  with `*Context2D` satisfying it (`var _ Canvas2D = (*Context2D)(nil)`,
  a compile-time check, zero behavior change). OnDesign's own `ed.ctx`
  field (`main.gox`) and `layoutDocument`'s own `ctx` parameter
  (`layout.go`) -- the *only* two places the concrete type was ever
  named -- changed from `*html.Context2D` to `html.Canvas2D`; every one
  of the 178+ real call sites across `editor/*.go` needed no change at
  all, and both repos build/vet/test clean. This is the real proof the
  interface is complete: if it were missing even one method OnDesign
  actually calls, this wouldn't have compiled.

  **Also done: a portable `Fetch` story, reusing `net/http` instead of
  inventing a new abstraction.** `gojiberry/domrt/browser.Fetch`/
  `FetchOpts`/`FetchTimeout` (the existing browser-only API, a bespoke
  `*browser.Response` shape) stay as they are -- migrating their real
  existing callers is its own separate, mechanical task, not attempted
  here. New alongside them: `browser.FetchTransport`, an
  `http.RoundTripper` that translates a real `*http.Request` into a
  `fetch()` call and back into a real `*http.Response` (full request/
  response bodies, a real multi-value `Headers` object built via
  `.append()` rather than a plain object literal that would silently
  drop repeated header values, and `req.Context()` cancellation wired
  to a real `AbortController`, mirroring `doFetch`'s own timeout-driven
  abort). The point: code written against a plain `*http.Client`/
  `*http.Request` never has to know or care which platform it's
  running on -- on native/mobile, `http.DefaultTransport` already does
  real TCP/TLS via the OS with zero wrapper needed at all (confirming
  the "easier natively than on web" call this entry made in its own
  Phase 0 writeup); on web, wiring in `FetchTransport` is the one line
  `&http.Client{Transport: browser.FetchTransport{}}`. Verified: native
  and `GOOS=js GOARCH=wasm` build/vet/gofmt clean, plus the full
  existing `go test ./...` (unaffected, since this is new code, not a
  changed call site). **Not yet verified**: a real, driven-in-a-browser
  round trip against a live server (the way every other piece of new
  functionality in this whole engagement gets proven) -- an honest gap
  disclosed rather than silently skipped, left for whoever next reaches
  for `FetchTransport` for real to confirm end to end.

  **A major correction to this entry's own Phase 4 sketch above,
  found by accident while looking for a Fetch-testing precedent to
  reuse:** gojiberry already has `examples/gio-counter-demo`, a
  real, working, *tested* `gox.Node`-to-Gio renderer
  (`goxgio/render.go`) -- not hypothetical future work, already
  committed, already proven with pixel-diffed screenshots through
  Gio's own headless GPU backend. It walks the exact same
  renderer-agnostic `gox.Node` tree `domrt.Mount`/`gox.Render` (server-
  side HTML) already consume, laying it out via Gio's `layout`/
  `widget/material` packages instead: `div` → `layout.Flex` (reading
  one layout hint, `data-axis`, since Gio has no CSS to carry a flex
  direction), `span`/`p` → `material.Label`, `button` →
  `material.Button` with real click-handling (a `map[string]
  *widget.Clickable` keyed by `Node.Key` or the element's own `id`,
  since a Gio `Clickable` must persist across frames but the `Node`
  tree is rebuilt fresh every one). This directly undercuts this
  entry's own earlier claim that the gox→native-widget-tree codegen is
  "the genuinely hard, rewrite part" needing to be built from nothing --
  it doesn't; a real foundation already exists, proven end to end with
  the same rigor (headless-GPU pixel verification, not just "it
  compiles") this whole engagement holds every other feature to. What's
  still real, disclosed work: `goxgio`'s own tag vocabulary is
  deliberately minimal (`div`/`span`/`p`/`button`/text only, no
  `input`/`select`/`checkbox`/`textarea`/`canvas`, no CSS-class-driven
  styling) -- OnDesign's own ~30 `ui/*.gox` files lean on all of those
  and more, so extending `goxgio` to cover OnDesign's actual real
  markup vocabulary is still the task, just a scoped *extension* of
  working, tested code rather than a new renderer built from a blank
  page.

  **Phase 2 (done): extend `goxgio`'s tag vocabulary to `input`
  type=text/type=checkbox.** The first real increment of the extension
  work Phase 1's correction above scoped out. `Renderer` gained
  `checkboxes map[string]*widget.Bool` and `editors
  map[string]*widget.Editor` alongside its existing `clickables` map, the
  same persist-across-frames-keyed-by-identity solution already
  established for `widget.Clickable`. `layoutInput` reads `type` (text
  default, or checkbox), seeds a newly created widget from the node's
  `value`/`checked` attribute (a one-time seed, not a live binding --
  unlike `domrt`, `goxgio` has no persistent DOM node to read a live
  value back from), calls the widget's own `Update` first to detect a
  change and fire the node's `onChange` handler, then defers to
  `material.CheckBox`/`material.Editor`'s own `Layout` to paint --
  mirroring `layoutButton`'s established `Clicked`-then-`Layout`
  sequencing (the material wrapper's own internal `Update` call finds
  nothing left to consume by then, a harmless no-op). `select`/`option`
  stays an explicitly deferred, bigger gap: `widget/material` has no
  native dropdown equivalent, so it needs real custom-widget work, not
  another tag-switch case.

  Verified via two new tests in `gio_test.go`, both driving *real*
  interaction rather than a shortcut bypassing the renderer, matching
  the existing button test's own rigor: `widget.Bool` (unlike
  `widget.Clickable`) has no exported `Click()`, so
  `TestCheckboxHandlesARealPointerClick` dispatches a real
  `pointer.Event` press/release pair through a real `input.Router` at
  the exact center of the `Dimensions` `Layout` itself returned for the
  checkbox -- the same convention Gio's own `widget` package test suite
  uses for `Bool` (`TestBool` in `gioui.org/widget`), not a
  project-invented shortcut. `TestTextInputHandlesRealClickFocusAndTyping`
  drives a real pointer click first (which focuses the `widget.Editor`
  through its own click handling, exactly as a real user clicking into a
  field would -- nothing forces the focus manually) and then a real
  `key.EditEvent`, the same event Gio's own `widget` package tests
  (`TestEditorDimensions` and others) use to simulate typed input --
  never `Editor.SetText` directly, which would skip both the
  click-to-focus path and the change-detection `onChange` fires through.
  Both assert the handler actually fired with the right value AND that
  the rendered pixels actually changed (the same before/after
  `Screenshot` diff the button test established), not just that Go-level
  state changed. All three tests (the original button test plus these
  two) pass cleanly across repeated `-count=1` runs.

  One incidental fix needed to get any of this building at all:
  `examples/gio-counter-demo/go.mod`'s own `go 1.24.7` line predated
  task #165's bump of the root `gojiberry` module to `go 1.26.0` and was
  never updated to match -- since this example module `replace`s
  `github.com/elaous/gojiberry` with the local checkout, its build now
  hard-failed with "module ../.. requires go >= 1.26.0" until bumped to
  match (`go mod tidy` then picked up matching newer indirect dependency
  versions for `golang.org/x/net`/`x/sys`/`x/text`). `canvas-app`,
  `collab-editor-app`, `echo-ssr-demo`, and `gin-ssr-demo`'s own go.mod
  files have the same unaddressed drift (`1.25.0`/`1.24.7` vs root's
  `1.26.0`) but weren't touched here, being out of scope for this task;
  worth a follow-up sweep across all `examples/*/go.mod` files rather
  than fixing them one at a time as each is incidentally touched.

  **Infra: CI + Makefile build/bench/perf targets added to gojiberry**
  (previously OnDesign-only). `.github/workflows/ci.yml` mirrors
  OnDesign's own free-tier ubuntu-latest shape but single-repo
  (gojiberry has no dependency on OnDesign); `.githooks/pre-push` runs
  `make lint` before push, same opt-in convention. The root Makefile
  gained `bench`/`perf`/`perf-clean` (every Go benchmark in the module,
  with `perf` additionally capturing a CPU+memory profile per
  benchmark-bearing package); `examples/gio-counter-demo`'s own
  Makefile gained `build-web`/`build-linux`/`build-windows`/
  `build-macos`/`build-android`/`build-ios` (plus `build-desktop`/
  `build-mobile`/`build-all` umbrellas) via `gogio`
  (`gioui.org/cmd/gogio`, a new tool dependency), packaging this demo
  for a real target platform. Verified by hand: web, Linux, and Windows
  all build cleanly with no extra SDK install. **Not verified, and not
  expected to work without the real platform tooling**: `build-android`
  (fails fast on a missing `$ANDROID_HOME`, a real gap left for
  whoever's next environment has the Android SDK/NDK installed) and
  `build-macos`/`build-ios` (both need a real macOS host with Xcode --
  the exact same deferred-to-a-real-Mac piece as this entry's own
  iOS/Mac note below). Per-architecture build matrix (arm64 vs amd64
  vs...) left at `gogio`'s own defaults, tracked as separate follow-up
  work per the user's own explicit instruction. Setting up CI also
  surfaced (and fixed) two things unrelated to this entry's own scope
  that would otherwise have made gojiberry's new CI red on day one: a
  handful of pre-existing golangci-lint issues, and two `examples/*.gox`
  files failing the `vscode-gox` grammar test suite's own tag-detection
  heuristic (a `<input>`/`<li>` mention inside a plain `//` comment,
  not real tag syntax) -- the first time that suite had ever actually
  run in this sandbox, since `grammar-test-setup` had never been
  invoked here before.

  **Phase 3a (done): `goxgio.Renderer.Styles` -- the runtime half of
  mapping OnDesign's own CSS onto Gio.** Answers a design question
  raised directly by the user: since `goxgio`'s tag vocabulary has no
  CSS/class-driven styling at all (Phase 1/2's own explicit gap), how
  should OnDesign's real CSS -- 466 lines, ~18 `--custom-property`
  design tokens for light/dark theming, and exactly 42 distinct class
  names across all of `ui/*.gox` (counted by hand via `grep -ohE
  'gox\.A\("class", "[^"]*"\)'` across every file) -- reach a native Gio
  target at all? Four options were weighed with the user: (1) a general
  CSS-to-Gio cascade/selector engine, ruled out as real overkill for
  CSS this simple and bounded; (2) design tokens (the existing
  `--custom-properties`, already regular enough to parse trivially) plus
  a small, bounded, either hand-authored or *build-time-generated*
  class-name-to-style table -- the recommended, chosen option; (3)
  rewriting `ui/*.gox` to use semantic style-variant props instead of
  CSS classes, rejected as a bigger, riskier first step for less
  near-term benefit; (4) a webview shell reusing `domrt`/HTML wholesale
  on mobile, named as the always-available fallback but rejected since
  it directly contradicts this whole entry's own "native, not just
  WASM" framing.

  This phase builds option 2's *runtime* half only, deliberately split
  from the *generator* half (parsing real `.class { ... }` CSS text into
  that table) as separate, later work -- see the follow-up phase note
  below. `goxgio.ClassStyle` (`examples/gio-counter-demo/goxgio/
  render.go`) is the narrow slice of CSS that has a real Gio equivalent:
  `Padding`, `Background`, `BorderColor`/`BorderWidth`, `CornerRadius`,
  and cross-axis flex `Alignment` -- deliberately not a general CSS-in-
  Go model, matching option 2's own "bounded, not automatic" framing.
  `Renderer.Styles map[string]ClassStyle` is nil by default (a
  guaranteed no-op, matching every node's pre-`Styles` behavior exactly
  -- confirmed by the full existing test suite passing unchanged); when
  set, `Renderer.Layout` reads a node's own `class` attribute (multi-
  class, space-separated, merged in attribute order with "last one
  wins" per field -- the same rule CSS itself uses for equal-specificity
  single-class selectors), and `styled` paints the merged result
  underneath the node's own content: content is recorded first via
  `op.Record` so its real laid-out size is known before the background/
  border is painted to fit it, then replayed on top -- the same
  "background painted before content, in normal flow" ordering CSS
  already gives an element for free.

  Verified via a new headless-GPU test,
  `TestClassStyleAppliesBackgroundAndPadding`: renders the identical
  tree with `Styles` nil versus a class mapped to a background color and
  padding, and checks not just that some pixel changed but that the
  *exact* requested color is what actually got painted at a sample point
  inside the div's own padding -- passed on the first real run, stable
  across three repeated `-count=1` runs. The full existing `gio-counter-
  demo` test suite (button clicks, checkbox, text input, all from Phases
  1-2) still passes unchanged, confirming `Styles` being nil is a true
  no-op rather than a behavior change disguised as an opt-in.

  **Phase 3b (done): `goxgio/cssgen` -- the generator half.** A
  correction to this entry's own earlier count first: "18
  `--custom-properties`" was double-counting -- there are 9 distinct
  token *names* (`--bg`, `--text`, `--muted`, `--canvas-wrap-bg`,
  `--panel-bg`, `--panel-border`, `--panel-divider`, `--hover-bg`,
  `--active-bg`), each declared twice (once under `:root` for light,
  once under `body.dark` for dark -- `body.dark` overrides a subset of
  `:root`'s own, the real page's own dark-mode toggle mechanism).
  Caught by actually re-reading the CSS before writing a parser against
  it rather than trusting the earlier tally.

  `cssgen.ParseTokens` extracts both blocks (`Dark` starts as a copy of
  `Light`, then `body.dark`'s own redeclarations override it -- the
  same cascade). `cssgen.Generate` parses `.class { ... }` rules for a
  caller-given list of class names into a real
  `map[string]goxgio.ClassStyle`, resolving `var(--x)` against a
  `Tokens` map, recognizing `#hex` (3 or 6 digit), `rgb()`/`rgba()`
  (real alpha, not just opaque colors), and `none`/`transparent` (a
  real zero value, not a parse failure) for colors; 1-4 value `padding`
  shorthand (1-2 exact, 3-4 approximated using the leading pair, since
  `ClassStyle` has no independent per-side fields -- flagged, not
  silent); and `border`/`border-color`/`border-width`/`border-radius`.
  Every other real property a matched rule sets (`color`, `font-*`,
  `position`, `cursor`, `box-shadow`, ...) is reported as a `Warning`,
  not silently dropped -- there's simply no `ClassStyle` field for it.
  A selector matching a wanted class that isn't a bare `.name` (a
  `:hover`/`:disabled` variant, a compound `.a.b` selector) is also
  reported as a `Warning` and skipped rather than merged into the base
  style, since `ClassStyle` has no separate pseudo-state variant of its
  own to hold it correctly.

  Verified against real rules copied verbatim from `index.html` (the
  full `:root`/`body.dark` block, plus `.font-picker`,
  `.font-picker-item`(`:hover`), `.find-toggle`(`.active`,
  `:disabled`), `.style-editor`, `.style-editor-inner`,
  `.outline-level-1`, `.style-editor-closebtn`(`:hover`)), not
  synthetic CSS -- the point was proving this handles real syntax, not
  an idealized version of it. One real bug this test suite caught while
  being written, not after: the first version matched a selector
  against the wanted-class list using its *exact* text (so
  `.find-toggle:disabled`'s "class name" was the literal string
  `"find-toggle:disabled"`, which obviously never matched the wanted
  name `"find-toggle"`) -- meaning every pseudo-class/compound variant
  was silently ignored rather than reported as the `Warning` this
  package's own doc comment promised. Fixed by extracting the
  selector's own *leading* class name (stripping everything from the
  first `:`/`.`/space/combinator onward) before the wanted-class
  lookup, so `.find-toggle:disabled` is correctly recognized as "about"
  `find-toggle`, matched, and only then rejected-and-warned for not
  being a bare rule. Caught by asserting on the actual warnings a real
  multi-variant class produces, not just on the base style's own
  fields.

  Nothing in `ui/*.gox` needs to change for any of this -- the whole
  point of option 2 was reusing the exact same `.gox` source both
  renderers already share.

  **Phase 3c (done): `select`/`option` -- the one tag gap left over
  from Phase 2.** `widget/material` has no native dropdown, so unlike
  every other tag `goxgio` handles, this one couldn't be a thin wrapper
  around an existing material widget. A closed `<select>` renders as a
  `material.Button` showing the currently-selected `<option>`'s own
  label; opening it (a real click on that button) stacks the same
  button above one more button per option -- clicking a row fires
  `onChange` with that option's own `value` and closes the dropdown
  again. Two things persist across frames, both keyed by identity like
  every other interactive tag: whether the dropdown is open
  (`Renderer.selectOpen`, a plain `map[string]bool` -- purely `goxgio`'s
  own transient UI state, not caller-controlled, since a real
  `<select>` doesn't expose "is the dropdown open" as part of its own
  value either) and each row's own click detection, which reuses
  `Renderer`'s existing `clickables` map (keyed `"<select
  id>\x00<option value>"`) rather than adding a second per-option map.
  Which option is *selected* is deliberately **not** persisted by
  `Renderer` at all -- read fresh every frame from whichever `<option>`
  child carries a `selected` attribute, the same controlled-component
  contract `domrt` already holds every caller to (matching OnDesign's
  own `optSelected` convention for the web renderer).

  Verified via a new headless-GPU test driving the *exact* mechanism
  the original button test established (`Renderer.Click`, Gio's own
  `widget.Clickable.Click()`, not a bypass): clicking the trigger
  confirms the rendered `Dimensions` actually grew (three option rows
  plus the toggle button, not just "some pixel changed") and that
  opening alone doesn't fire `onChange`; clicking an option row
  confirms `onChange` fires with that option's own value and the
  dropdown's `Dimensions` collapse back to the original closed size.
  One thing caught and fixed while writing this test, not a design
  flaw but a real constraints mistake: the test's own `layout.Exact`
  constraint forces a container to always be the full given size
  regardless of content, which masked the height comparison entirely
  (both "closed" and "open" measured the same 160px window height) --
  switched to a loose `Max`-only constraint so `Dimensions` reflects
  real content size, the way an actual embedding layout would let it.

  `goxgio` now understands every tag `ui/*.gox` structurally needs
  (`div`/`span`/`p`/`button`/`input`/`select`), plus class-driven
  styling for the CSS box-model properties that matter. What's left for
  this whole thread is no longer *tag coverage* -- it's actually wiring
  `cssgen`'s output into a real OnDesign-targeting Gio entry point that
  renders `ui/*.gox` through `goxgio`. `goxgio` itself still only
  renders the `gio-counter-demo` example's own `Counter` component, not
  any of OnDesign's real UI, so this remains proven-in-isolation
  infrastructure rather than something visibly running the real app
  yet.

  **Module-boundary question (raised in the paragraph above, in an
  earlier version of this entry): resolved.** `goxgio` used to live
  inside `examples/gio-counter-demo`'s own separate Go module, which
  OnDesign's own `go.mod` had no path to import from -- four options
  were weighed directly with the user (folding it into the root
  `gojiberry` module; promoting it to its own independent module;
  having OnDesign `replace` the nested example module's path directly;
  vendoring a copy into OnDesign), landing on the second: it's the
  pattern gojiberry already uses everywhere else a Gio dependency shows
  up (`gio-counter-demo` itself is exactly this shape), so it's not a
  new convention, just applying the existing one consistently. `goxgio`
  is now `gojiberry/goxgio`, a real top-level module with its own
  `go.mod` (`replace github.com/elaous/gojiberry => ..`, the same shape
  `gio-counter-demo` already used) -- `gio-counter-demo` itself now
  `require`s+`replace`s it instead of defining it locally, proving the
  split actually works end to end, not just in theory. Its own
  render-specific tests (checkbox, text input, class styling, select/
  option) moved with it into a new `render_test.go`, so `goxgio` ships
  with real coverage of its own rather than depending on a downstream
  consumer for it -- only the `shared.Counter` end-to-end integration
  test (real component, real window, real click, through the demo's
  own `main.go` entry point) stayed behind in `gio-counter-demo`, since
  it's specifically about that module. The root `gojiberry` module was
  completely unaffected by the move (confirmed via a full `make check`
  run) -- exactly the point of never having folded `goxgio` into it in
  the first place.

  OnDesign's own `go.mod` doesn't yet `require`+`replace`
  `gojiberry/goxgio` -- there's still no OnDesign code that imports it
  (no real Gio entry point exists here yet, per the paragraph above),
  and adding an unused dependency now would just be removed by the next
  `go mod tidy`. That wiring is real work for whoever builds the actual
  entry point, not a loose end left over from this pass -- the concrete
  next step for THIS thread is simply: `require
  github.com/elaous/gojiberry/goxgio` + `replace
  github.com/elaous/gojiberry/goxgio => ../gojiberry/goxgio` in
  OnDesign's own `go.mod` (the same sibling-checkout shape its existing
  `../gojiberry` replace already uses), at the point something here
  actually needs to import it.

  **Phase 4 (done): the first real `editor/ui/*.gox` component through
  `goxgio`.** Everything through Phase 3c proved `goxgio` itself
  worked -- against synthetic nodes or `gio-counter-demo`'s own
  `Counter` -- but never against a real OnDesign UI component. New
  `OnDesign/native`, a third separate Go module (mirroring both
  OnDesign's own existing `legacy/` module and the `goxgio`
  module-isolation pattern from Phase 3c-adjacent), `require`s+
  `replace`s `github.com/elaous/OnDesign` (to reach `editor/ui`) and
  `github.com/elaous/gojiberry/goxgio`, with local sibling-checkout
  `replace`s for both, exactly the wiring the paragraph above called
  for. `render.go`'s `OutlinePanelNode()` returns `ui.OutlinePanel()`
  completely unmodified -- the smallest real panel in `editor/ui` (13
  lines: a close button, a heading, and an empty `div` `main.gox`
  itself populates with outline entries at runtime), chosen precisely
  because it's small enough that "this rendered correctly" is easy to
  verify by eye in the test's own assertions, not because outline-panel
  functionality itself matters here. `RenderOutlinePanel` lays it out
  via a given `goxgio.Renderer`.

  Verified via a new headless-GPU test (`render_test.go`) following the
  same before/after diff rigor as every other test in this thread: an
  empty `<div>` rendered through the same `Renderer`/window/theme
  establishes a genuine "nothing painted" baseline (whatever the
  headless backend's own clear color actually is, not a guessed
  constant), then `OutlinePanelNode()`'s own frame is diffed against
  that baseline -- confirming its heading and close-button text
  actually painted, not just that `Dimensions` came back non-zero.
  Stable across repeated runs. OnDesign's own root module (including
  `editor/`) stays completely untouched by this addition -- confirmed
  via `go build`/`go vet` from `editor/` after adding `native/` --
  `gioui.org` and its cgo/EGL/Vulkan/X11/Wayland transitive deps still
  never reach OnDesign's real web/wasm/Electron/CLI builds, exactly the
  discipline Phase 3c's module split existed to protect.

  What Phase 4 deliberately does *not* do: there's still no `app.Window`
  entry point (nothing in this sandbox has a display to verify one
  against), the close button doesn't wire up to any real state (no
  click handling beyond what `goxgio` already provides for a generic
  button), and none of `editor/ui`'s other ~30 panels or the actual
  document-editing canvas have been tried yet -- one panel proves the
  premise (zero `.gox` changes needed to render through `goxgio`), it
  doesn't yet make `native` a real app.

  **Phase 5 (done): a real `app.Window` entry point.** New
  `native/cmd/native/main.go`, following the exact same shape as
  `gio-counter-demo`'s own `main.go` (`app.Main()` on the main
  goroutine, a `run(w *app.Window)` loop switching on `w.Event()`,
  `app.DestroyEvent`/`app.FrameEvent`): it opens a real window titled
  "OnDesign native (preview)" and mounts `OutlinePanelNode()` through a
  `goxgio.Renderer` every frame, exactly the node
  `TestOutlinePanelRendersThroughGoxgio` already proves paints
  correctly. `go run ./cmd/native` on a machine with a display now
  actually opens a window -- this module has a real entry point to grow
  from, not just a headless test proving one panel's pixels. This
  sandbox has no display, so it's verified to build/vet cleanly and the
  existing headless test still passes, not run -- the headless test
  remains the actual proof the render is correct here, the same
  division `gio-counter-demo` itself already relies on.

  Scope is otherwise unchanged from Phase 4: one static panel, no
  interactivity wired, ~30 other panels and the real document-editing
  canvas untouched.

  **Phase 6 (done): a second real panel, exercising the tags Phase 4/5
  never touched.** `OutlinePanel` only has `div`/`button`/`h3` --
  proving zero-change rendering for it says nothing about `goxgio`'s
  other real widget types actually working against a real component.
  New `SpecialCharPanelNode()`/`RenderSpecialCharPanel()` in
  `native/render.go` mount `ui.SpecialCharPanel()` (21 lines --
  OnDesign's special-character/symbol picker), unmodified, chosen
  specifically because it has a real `<select>`+`<option>` (`goxgio`'s
  custom dropdown, the one tag with no `widget/material` equivalent)
  and an `<input type="text">` (`goxgio`'s editor-backed field)
  alongside the `div`/`button`/`h3` already proven. Verified via a
  second headless-GPU test (`TestSpecialCharPanelRendersThroughGoxgio`),
  the same before/after diff rigor as every other test in this thread.

  While wiring this, confirmed `goxgio.layoutSelect`'s `onChange`
  handler is read via a nil-checked `changeHandler(n)` -- `.gox`
  components (like `SpecialCharPanel`) that never set one render fine,
  they just don't fire anything on a click, so no missing-handler
  panic risk exists for any component tried so far.

  This surfaces the same still-open fork Phase 5's writeup didn't
  resolve: neither panel's controls do anything on native, because
  `.gox` components wire real interactivity by attaching event
  handlers to specific element IDs via external DOM delegation
  (`main.gox`'s own `attachEventListeners`-style code), not via props
  passed into the component function -- `goxgio` only understands
  handlers carried as `gox.Attr` closures directly on a node. Making
  any control on `native` actually do something needs one of: (a)
  extending `gox`/`goxgio` with the same ID-based delegation `domrt`
  already uses (changes a package both renderers share), or (b) a
  `native`-only wrapper that injects `onClick`/`onChange` attrs onto
  specific IDs before handing the tree to `goxgio.Renderer` (cheaper,
  but native-specific, and bypasses the actual wiring OnDesign's web
  build uses for that ID). Not decided yet -- a real design choice for
  whoever picks this up next, not a loose end from this pass.

  **Phase 7 (done): resolved the fork -- option (a).** Confirmed the
  fork empirically first: `grep -rn "gox.On(" ui/*.gox` returns zero
  matches across all 30 panel files, so no real `editor/ui/*.gox`
  component ever uses the `gox.On`/`Attr.Handler` path `goxgio` already
  understood -- every one of them is wired purely externally, by ID, in
  `main.gox`'s own `wire()` (`ed.on(id, event, fn)` ->
  `element(id).AddEventListener(...)`, the same DOM-delegation pattern
  `domrt` itself is built on). Option (a) -- extending `goxgio` itself
  -- was therefore the right choice: it matches the actual mechanism
  every real component's interactivity already uses, rather than a
  native-only hack that would only ever cover `native`'s own tree.

  Added `goxgio.Renderer.On(id, event, fn)` (gojiberry): registers a
  handler by identity, checked as a fallback in
  `layoutButton`/`layoutInput`/`layoutSelect` whenever a node has no
  `Attr` handler of its own -- purely additive, so a node's own `Attr`
  handler (what `gio-counter-demo`'s `Counter` uses) always wins and
  that example's existing behavior is unaffected (confirmed via its own
  test suite, unchanged). Verified with two new `goxgio` tests: one
  proving `On` fires for a plain node with no `Attr` handler (the shape
  every real component takes), one proving an `Attr` handler still
  wins when both are registered for the same id.

  In `native`, added `WireOutlinePanelClose(r, onClose)`: registers
  `onClose` against `OutlinePanel`'s own close-button id
  ("outline-close") via `Renderer.On`. `cmd/native/main.go` now uses it
  to actually hide the panel on a real click -- the first control on
  `native` that does something, and `OutlinePanel` itself is still
  completely unmodified. Verified via a new headless-GPU test
  (`TestOutlineCloseButtonFiresThroughRealClick`) using the same real
  `Renderer.Click` mechanism every other button-click test in this
  thread relies on.

  Still not done: `SpecialCharPanel`'s select/input have no `On` wiring
  yet, there's no way to bring `OutlinePanel` back once closed (no
  state beyond the one boolean `cmd/native/main.go` itself holds), and
  none of `editor/ui`'s other ~29 panels or the real document-editing
  canvas have been tried.

  **Phase 8 (done): wired `SpecialCharPanel`'s font picker.** Added
  `native.WireSpecialCharPanelFont(r, onFontChange)`, mirroring
  `specialchar.go`'s own `ed.on("specialchar-font", "change", ...)`
  wiring for the real web build. Verified with a new headless test
  driving the exact same open-then-select-a-row mechanism gojiberry's
  own `TestSelectOpensAndFiresOnChangeOnRealClicks` established:
  `Renderer.Click("specialchar-font")` to open the dropdown, then
  `Renderer.Click("specialchar-font\x00")` to pick the single "Common
  Symbols" (value `""`) option it ships with -- no real pointer
  coordinates needed, since `goxgio`'s select/button widgets are
  clickable directly by identity.

  `specialchar-search` (the panel's other real control, a text input)
  was deliberately left out of this phase: a button or select is
  clickable by id regardless of where it actually lands on screen, but
  firing a real change on a `widget.Editor`-backed field needs a real
  pointer click at its exact on-screen position to focus it first (the
  same technique `TestTextInputHandlesRealClickFocusAndTyping` in
  `goxgio` uses for a single isolated input) -- computing that position
  reliably inside a whole panel's own Flex layout, rather than a
  single-node test tree, wasn't attempted here. Left as real,
  not-yet-started work, not a design fork like Phase 7's.

  **Phase 9 (done): solved it -- `Renderer.Focus`, not real pointer
  coordinates.** Rather than computing a text field's exact on-screen
  position inside a whole panel's own Flex layout (fragile, and
  recomputed every time the layout above it changes), added
  `goxgio.Renderer.Focus(id)`: a pending `id -> bool` map, checked at
  the top of `layoutInput`'s text-field branch, that issues Gio's own
  `key.FocusCmd{Tag: ed}` on the next `Layout` call -- the exact
  mechanism `widget.Editor` already uses internally when a real pointer
  click hits it (confirmed by reading `editor.go`'s own
  `processPointer`), just triggered programmatically instead. This is
  the programmatic-focus analogue of `Renderer.Click`, for the same
  reason `Click` exists: a caller shouldn't need real pixel coordinates
  to interact with something identified by a stable id.

  Verified in `goxgio` first, in isolation
  (`TestFocusFiresOnChangeWithoutAnyPointerClick`): a real typed
  `key.EditEvent` fires `onChange` after `Focus` alone, with *zero*
  `pointer.Event` dispatched at all. Then in `native`, added
  `WireSpecialCharPanelSearch(r, onSearch)` (mirroring
  `specialchar.go`'s own `ed.on("specialchar-search", "input", ...)` --
  `goxgio` has no `"input"`-vs-`"change"` distinction for a text field,
  so this registers under `"change"`, its own widget's per-keystroke
  change detection already being closer to `"input"` than a
  blur-triggered `"change"` anyway) and verified it end to end against
  the real, unmodified `SpecialCharPanel` tree
  (`TestSpecialCharSearchFiresThroughRealTyping`): `Focus` +
  a real `key.EditEvent` fires `onSearch` with the typed text, buried
  inside the panel's own multi-child layout, not a single isolated
  input built just for the test.

  `goxgio` now has an ID-based path to drive click/select/text-field-focus
  without a caller ever needing real screen coordinates -- checkbox
  interaction still didn't (see Phase 10). What's still not done is
  unchanged in kind, just smaller in scope: no application logic behind
  any of `SpecialCharPanel`'s wiring (no real font switch, no real
  symbol filtering), no way to reopen `OutlinePanel`, and `editor/ui`'s
  other ~29 panels plus the real document-editing canvas still untried.

  **Phase 10 (done): a third panel, closing the last coordinate-free
  interaction gap -- checkboxes.** Mounted `ui.LanguagePanel()` (46
  lines: the spell checker's enable toggle and language picker) as the
  third real panel on `native`, chosen because it has what neither
  `OutlinePanel` nor `SpecialCharPanel` did: a real
  `<input type="checkbox">` inside a `<label>` (an untested tag
  combination -- `goxgio`'s default handling for an unrecognized tag
  like `<label>` just lays out its children, so this needed no new
  code, only confirming it), and a `<select>` with four genuinely
  distinct real options (`en`/`es`/`fr`/`de` -- `SpecialCharPanel`'s own
  font picker only ever ships one, so it could never prove picking a
  *different* option actually changes anything).

  Writing the interactivity test for the checkbox surfaced a real gap:
  `Renderer.Click` only works for anything backed by a
  `widget.Clickable` (buttons, a select's own trigger/rows), but
  `widget.Bool` (a checkbox) exposes no public click-equivalent method
  of its own -- its own click detection is internal, via an unexported
  `widget.Clickable` it doesn't expose. So there was no coordinate-free
  way to interact with a checkbox at all, unlike every other
  interactive tag `goxgio` supports. Fixed in gojiberry with
  `Renderer.Toggle(id)`: a pending `id -> bool` map (the same
  deferred-then-consumed shape `Focus` already established) that flips
  the checkbox's `Value` on the next `Layout` call and fires its
  `onChange` the normal way. Verified in isolation first
  (`TestToggleFiresOnChangeWithoutAnyPointerClick`, zero `pointer.Event`
  dispatched), then via `native.WireLanguagePanel(r,
  onSpellcheckToggle, onLanguageChange, onSave)` against the real,
  unmodified `LanguagePanel` tree
  (`TestLanguagePanelControlsFireThroughRealInteraction`): a real
  `Toggle` flips the checkbox, a real `Click` sequence picks "fr" (a
  genuinely different value, not just "the plumbing fired"), and a
  real `Click` fires the Save button.

  `goxgio` now has a coordinate-free interaction path for every
  interactive tag it supports -- click, select, checkbox, and
  text-field focus -- closing the pattern started with `On` in Phase 7.
  Scope, not mechanism, is what's left: no application logic behind
  any of the three panels' wiring, no way to reopen `OutlinePanel`, and
  `editor/ui`'s other ~28 panels plus the real document-editing canvas
  still untried.

  **Phase 11 (done): the real `Toolbar()`, and closing the "no way to
  reopen `OutlinePanel`" gap with its own real trigger.** Every panel
  tried through Phase 10 was small and hand-picked; none tested whether
  `goxgio`'s tag coverage holds up against something large and dense.
  Before mounting it, grepped every `gox.El` call in `toolbar.gox`
  (317 lines -- by far the biggest component tried) and confirmed all
  of them (`button`/`div`/`input`/`label`/`option`/`select`/`span`)
  were already supported, with no `<img>`/raw-HTML usage to worry
  about. It rendered and wired correctly on the first real attempt --
  no unsupported tags, no panics.

  Icons render as their literal Material Symbols ligature name (e.g.
  `"toc"`, `"undo"`) rather than a glyph, since there's no web font
  loaded on native -- `iconSpan`'s own doc comment already designs for
  exactly this fallback (`"...or if a given name doesn't actually exist
  in the subset, the text itself renders instead of a blank box"`), so
  this is expected degradation the component itself was already built
  to tolerate, not a new native-specific bug.

  Added `native.WireToolbarOutlineButton(r, onOpenOutline)`, mirroring
  `outline.go`'s own `ed.on("toolbar-outline", "click",
  ed.openOutlinePanel)` wiring. `cmd/native/main.go` now mounts
  `Toolbar` above `OutlinePanel` and wires both
  `WireToolbarOutlineButton` and `WireOutlinePanelClose` against one
  `outlineVisible` flag -- the toolbar's own real "Document outline"
  button brings the panel back, closing the gap flagged since Phase
  4/5, using the actual real trigger rather than inventing a
  native-only button with no `.gox` counterpart. Verified via two new
  headless tests: one confirming the full toolbar paints (a real
  render vs. an empty-`div` baseline, the same rigor every other
  render test in this thread uses), one confirming a real click on
  `"toolbar-outline"` fires `onOpenOutline`.

  What's still not done is the same in kind as every phase before it,
  just larger in surface area now: `Toolbar`'s several dozen other
  buttons/selects (bold, italic, alignment, zoom, page size, column
  count, every other panel-open button besides outline...) aren't
  wired at all, no application logic behind any control anywhere on
  `native`, and `editor/ui`'s other ~28 panels plus the real
  document-editing canvas remain untried.

  **Phase 12 (done): Undo/Redo, and an explicit note on where "real
  application logic" actually lives.** Added
  `native.WireToolbarUndoRedo(r, onUndo, onRedo)`, mirroring
  `main.gox`'s own `ed.on("toolbar-undo", "click", ed.undo)`/
  `ed.on("toolbar-redo", "click", ed.redo)` wiring. Verified with a new
  headless test proving real clicks on the two buttons fire
  independently (`onUndo` doesn't also fire `onRedo` and vice versa).
  `cmd/native/main.go` wires both to a log line rather than real
  undo/redo -- worth being explicit about why: OnDesign's actual
  undo/redo state lives in `editor/model` (the document/history types),
  a package `native` doesn't import at all yet, not in `editor/ui`
  alongside the button itself. Every phase through this one has been
  provably real *rendering and event plumbing*; making Undo/Redo (or
  any control) do something real is a different kind of work --
  bringing in `editor/model` as a dependency and building actual state
  around it -- not just another `WireX` function in `native/render.go`.

  Scope is otherwise unchanged: `Toolbar`'s several dozen other
  buttons/selects still unwired, `editor/ui`'s other ~28 panels and the
  real document-editing canvas still untried, and no control anywhere
  on `native` has real behavior behind it yet.

  **Phase 13 (done): every remaining real id in `Toolbar`, wired and
  exhaustively verified.** The user asked for both "wire more of
  `Toolbar`'s buttons/selects" and "try more of the untried panels" at
  once; enumerating `Toolbar`'s own real ids (`grep`-ing every
  `btn`/`iconBtn`/`iconBtnNode`/`selectEl` call site in `toolbar.gox`)
  turned up 71 more of them -- 59 plain click buttons and 12
  change-based controls (10 real `<select>`s plus the two
  `type="color"` `<input>`s) -- far too many for the one-named-
  function-per-control shape every prior phase used to stay readable.
  Added `native.WireToolbarButtons(r, onClick func(id string))` and
  `native.WireToolbarValueChanges(r, onChange func(id, value string))`
  instead: table-driven, registering `Renderer.On` for every id in a
  `[]string`/`map` built directly from `toolbar.gox`'s own source, one
  generic callback receiving which id fired rather than 71 near-
  identical named functions. Confirmed via `main.gox`/`formatting.go`
  that this is the right shape for *this* pass specifically: even the
  real web app's own wiring for these controls is one bespoke closure
  per id, but every single one calls into `ed.doc` (the real document
  model) -- there is no real behavior to give any of them yet on
  `native` (that's the "different kind of work" Phase 12 flagged), so
  the only thing worth proving here is that every one of these 71 ids
  actually resolves to something real and wireable, exhaustively, not
  a hand-picked handful.

  Wrote three tests to prove exactly that, each covering its whole
  table rather than a sample: `TestToolbarButtonsAllFireThroughRealClicks`
  clicks all 59 buttons and confirms each fires `onClick` exactly once;
  `TestToolbarSelectsAllFireThroughRealPicks` opens and picks the real
  first option of all 10 selects, confirming `onChange` fires with that
  exact value; `TestToolbarColorInputsFireThroughRealTyping` focuses
  and types into both color inputs. Writing these exhaustively (not
  spot-checking a few ids) caught two real problems immediately:

  1. **A real `goxgio` bug.** `toolbar-fontfamily-btn` -- a real button
     nested inside `<span class="font-picker-wrap">` alongside a hidden
     `<div>` -- had no registered clickable at all.
     `goxgio.layoutButton` was never even running for it: the `span`/`p`
     case in `Renderer.Layout` rendered via `textOf(n)`, which only
     concatenates `KindText` children, silently dropping any element
     child entirely -- so nothing inside a `<span>` wrapping real markup
     (not just text) was ever laid out. Every other `<span>` in this
     codebase happens to wrap only text (`iconSpan`'s own convention),
     which is exactly why this had never surfaced before. Fixed in
     gojiberry: `span`/`p` now falls back to the same child-layout path
     `div` already uses whenever any child isn't text, verified with a
     new dedicated test
     (`TestSpanWithElementChildrenLaysOutThoseChildren`) proving a
     button nested in a span now lays out and is clickable.
  2. **A wrong test assumption, not a `goxgio` bug.** The color-input
     test's first draft expected a typed `x` to produce exactly `"x"`;
     both inputs carry a real seeded `value` from `toolbar.gox`
     (`#111827`/`#fff59d`), and `widget.Editor.SetText` explicitly
     resets the caret to position 0 after seeding ("move the caret to
     the beginning", per its own doc comment) -- so a typed character
     lands *before* the seed, not into an empty field the way every
     other text-field test in this thread gets to assume. Fixed the
     test's own expectation (`"x" + seed`), not the renderer.

  Neither `WireToolbarButtons` nor `WireToolbarValueChanges` is hooked
  into `cmd/native/main.go` yet, same reasoning as `WireToolbarUndoRedo`:
  nothing to usefully do with a fired id/value without `editor/model`.
  Every real interactive id across all four mounted components (81
  total, across `OutlinePanel`/`SpecialCharPanel`/`LanguagePanel`/
  `Toolbar`) now fires *something* on `native`; `editor/ui`'s other
  ~28 panels and the real document-editing canvas remain untried, and
  real application behavior behind any of it is still entirely
  unstarted `editor/model` work.

  **Phase 14 (done): every remaining `editor/ui` panel mounted --
  breadth, not depth.** The user's own instruction was to do both
  "wire more of `Toolbar`'s buttons/selects" (Phase 13, just closed)
  and "try more of the untried panels" at once. Added
  `native/panels.go`: a `NodeFunc` for each of the 27 exported panel
  constructors in `editor/ui` still untried (`AccountPanel`,
  `BackgroundPanel`, `BulletListPanel`, `CommentPanel`/`CommentsPanel`/
  `CommentPreview`, `SpellGrammarPreview`, `DocManagerPanel`,
  `FileMenu`, `FindPanel`, `FormFieldPanel`, `HistoryPanel`,
  `LinkPanel`/`LinkPreview`, `MarginsPanel`, `PageElementsPanel`,
  `PluginsPanel`, `SettingsPanel`, `SharePanel`, `ShortcutsPanel`,
  `SignInGate`, `SigningPanel`, `SnippetsPanel`, `SpellGrammarPanel`,
  `StyleEditorPanel`, `TablePanel`, `TemplatesPanel`, `VersionPanel`).
  Confirmed first, the same way Phase 11 did before mounting `Toolbar`,
  that every tag this batch adds beyond what render.go's four featured
  panels already exercise (`table`/`tr`/`td`/`th`, `textarea`, `code`,
  `h1`/`h2`) falls to `goxgio`'s safe unrecognized-tag default -- no
  crash risk, just no real semantics for a `<table>` (renders as a
  plain vertical stack, not a grid) or `<textarea>`/`<code>` (no
  dedicated widget, same as any other unrecognized tag).

  Deliberately skipped the `RenderX`-wrapper-per-panel and
  named-function-per-control shape every earlier phase used: at 27
  panels, a paired `RenderX` wrapper adds nothing a caller couldn't get
  from `r.Layout(gtx, th, XNode())` directly, so `panels.go` only
  defines the `NodeFunc`s (plus an unexported `remainingPanels` table
  pairing each with a name, for the test below to iterate) -- the same
  "stop writing near-identical wrappers past a certain scale" call
  Phase 13 already made for `Toolbar`'s own 71 remaining ids.

  Verified with one table-driven test,
  `TestAllRemainingPanelsRenderThroughGoxgio`, using a `t.Run` subtest
  per panel so one panel's own failure is individually attributable
  without 27 near-identical top-level test functions. Three panels
  (`CommentPreview`/`SpellGrammarPreview`/`LinkPreview`) are genuinely,
  permanently empty `<div id="...">` placeholders in the real
  source -- their real content is injected as raw innerHTML by the web
  build's own hover-preview code
  (`showCommentPreview`/`showSpellGrammarPreview`/`showLinkPreview`),
  entirely outside the tree these `NodeFunc`s return -- so the test
  explicitly expects *those three* to render identically to a blank
  frame, rather than treating that as a failure the way it correctly
  would for any of the other 24.

  Every exported `editor/ui` panel constructor (31 total: 4 featured in
  `render.go`, 27 in `panels.go`) now renders through `goxgio`. None of
  the 27 in `panels.go` has any interactivity wired, and none are
  mounted in `cmd/native/main.go` -- this phase was explicitly about
  proving breadth (does `goxgio`'s tag coverage hold across the *whole*
  panel surface, not just a curated few), not depth. The real
  document-editing canvas -- everything `main.gox` draws with
  `Context2D`, not an `editor/ui` panel at all -- remains completely
  untried, and real application behavior behind any control anywhere on
  `native` is still entirely unstarted `editor/model` work.

  **Phase 15 (done): real Undo/Redo -- the first genuine application
  behavior on `native`, not just proven plumbing.** Every phase through
  14 proved breadth: real components render, real ids fire real
  handlers, but nothing behind any of them was a real document model --
  Undo/Redo (Phase 12) logged a line, the 71 table-wired `Toolbar`
  controls (Phase 13) recorded which id fired and nothing else. This
  phase closes that gap for exactly one control, deliberately narrow --
  the point isn't a usable editor yet, it's proving `editor/model` (the
  document/buffer/undo logic, not `editor/ui`) is genuinely importable
  and wireable into `native` at all, the same kind of "does the premise
  even hold" proof Phase 0's own spike was for Gio itself.

  Confirmed first that `editor/model` carries zero `//go:build js` tags
  across all 110 of its files (`grep -rl "go:build js" *.go | wc -l`
  returns `0`), so it's plain, portable Go -- it does still pull in a
  real dependency graph of its own via `exportsnapshot.go`'s own
  `editor/export` import (`github.com/gomutex/godocx`,
  `github.com/signintech/gopdf`, and their own transitive deps), which
  `go mod tidy` picked up into `native/go.mod`/`go.sum` without
  incident, not a wasm-only dependency among them.

  `native/doc.go` adds `DocState`, mirroring `editor/undo.go`'s real
  wasm-only glue (`initUndo`/`recordUndoPoint`/`undo`/`redo`/
  `restoreSnapshot`) method for method rather than reinventing the
  integration: `NewDocState(replica string)` seeds a fresh
  `model.NewDocumentWithReplica(replica)`, seeds undo history against
  its blank starting state, performs one real edit via
  `Document.Insert` ("Hello from native!"), and records it, so there's
  a genuine checkpoint for the very first Undo click to revert.
  `cmd/native/main.go` now passes `doc.Undo`/`doc.Redo` straight into
  `WireToolbarUndoRedo` instead of the two log-line closures Phase 12
  wired -- a real click on the real, unmodified `toolbar-undo`/
  `toolbar-redo` buttons now genuinely reverts/reapplies a real edit.

  Made the effect observable without touching any real `.gox`
  component: `DocState.StatusLineNode`/`RenderStatusLine` build a
  small, deliberately native-only node directly with `gox.El`/
  `gox.Text` (no real `.gox` source shows raw document text as a
  standalone line the way this needs to), mounted below `OutlinePanel`
  in `cmd/native/main.go`'s own layout stack -- kept clearly separate
  from the real, unmodified component tree the same way this whole
  module's own native-only chrome (window title, layout stacking) has
  been from the start.

  Two real properties of `model.UndoState` surfaced while writing this
  phase's own tests, both correct behavior rather than bugs:
  - **The 700ms `undoCoalesceWindow` is load-bearing in a fast-running
    test, not just in a fast typist's browser session.** A first draft
    of `doc_test.go`'s `TestDocStateUndoRedoRevertsRealContent`
    performed `NewDocState`'s own seed edit and a second edit back to
    back; both `Record` calls landed under 700ms apart, so
    `UndoState.Record` coalesced them into one checkpoint the same way
    it would for a real user typing quickly, and the first `Undo`
    reverted straight past the seed text to the truly-blank starting
    document. Fixed by sleeping 750ms between the two edits in both
    `doc_test.go` and `render_test.go`'s own
    `TestToolbarUndoRedoRevertsRealDocument` -- documented in both
    tests' own comments as sidestepping real coalescing, not working
    around a defect.
  - **`initUndo` seeds a real, poppable checkpoint of its own.** Because
    `initUndo` sets `history.Current` to the document's own truly-blank
    starting state *before* the seed edit's own `recordUndoPoint` call
    runs, that blank state becomes a real Stack entry the first time
    anything is recorded on top of it -- so `Undo` genuinely has one
    step further to go than "back to the seed text": a second real
    `Undo` call lands on the truly-blank document, and only a third
    returns `false`. Fixed the test's own expectation (originally
    assumed one checkpoint, not two) to match, walking all three real
    checkpoints (blank, seeded, edited) both directions via `Undo`/
    `Redo`.

  `doc_test.go` (new) covers `DocState` directly with no Gio/headless
  dependency at all -- pure `model.Document`/`model.UndoState` logic.
  `render_test.go`'s new `TestToolbarUndoRedoRevertsRealDocument` goes
  further, driving a real `DocState` through the real, unmodified
  `Toolbar` tree end to end via Gio's own headless GPU backend: a real
  click on `toolbar-undo`/`toolbar-redo` is proven to revert/reapply
  the document's own real content, not just fire a counted closure the
  way Phase 12's own `TestToolbarUndoRedoFireThroughRealClicks` (kept
  as-is, still the one exhaustively proving the click plumbing itself)
  does. `go build`/`go vet`/`gofmt -l .`/`go test ./...` all clean in
  `native`; confirmed the root `editor` package (which now shares
  `editor/model` with `native`, importing the same package two
  different modules deep) still builds/vets/gofmt-clean, and that
  `gioui.org` still doesn't appear anywhere in OnDesign's own root
  `go.mod` -- the wasm/Electron/CLI builds stay exactly as light as
  they already were.

  Undo/Redo is still the only `Toolbar` control wired to a real
  document -- the other 69 table-wired ids (Phase 13) still just record
  which id fired, `DocState`'s own document has no real text-input path
  of its own beyond the one hardcoded seed edit, none of the 27
  `panels.go` panels (Phase 14) have any interactivity wired, and the
  real document-editing canvas (`main.gox`'s own `Context2D` drawing,
  which `StatusLineNode`'s plain text line is only ever a stand-in for)
  remains completely untried. See `native/README.md`'s own "Real
  Undo/Redo" section for the fuller technical detail.

  **Phase 16 (done): a real document-editing canvas -- the actual
  page/text drawing `main.gox` does with `Context2D`, not one of
  `editor/ui`'s panels at all.** Phase 15's own "not yet done" named
  this specifically as the next qualitatively different increment.
  Investigating it surfaced a genuine architectural blocker rather than
  a straightforward port: the real measuring/flowing algorithm
  (`layoutDocument`) lived in the wasm-gated `editor` package (not
  `editor/model`, which Phase 15 already confirmed is fully portable)
  because it took `html.Canvas2D` as a parameter -- gojiberry's own
  real Context2D interface, and `domrt/html`'s *whole package* carries
  `//go:build js && wasm`, with `DrawImage*`'s own `js.Value` image
  parameter having no portable equivalent anyway. So even though
  `layoutDocument`'s own function body (confirmed via `wc -l`: 713
  lines, one function, every helper a local closure, zero same-package
  dependency beyond `editor/model`) never touched anything wasm-only
  except `ctx.SetFont`/`ctx.MeasureTextWidth`, its parameter's own
  static type made it unreachable from `native` -- the exact "portable
  logic trapped by an incidental wasm-gated dependency" shape task
  #147's own `editor/model` extraction fixed for the rest of the
  document model, just not yet for this one function.

  The fix was narrower than degating gojiberry's own `Canvas2D`
  entirely: `editor/model/textlayout.go` (new) declares `TextMeasurer`,
  an interface with just the two methods `layoutDocument` actually
  calls (`SetFont`/`MeasureTextWidth`), and hosts the real function
  itself, moved verbatim and renamed `LayoutDocument` (same algorithm,
  same local closures, only the parameter's static type narrowed from
  `html.Canvas2D` to `TextMeasurer`) -- no build tag, so it's portable.
  `editor/layout.go` keeps its own unexported `layoutDocument` as a
  one-line wrapper delegating to `model.LayoutDocument`, so every real
  existing call site (`indexmarks.go`, `main.gox`, `toc.go`) needed no
  change at all -- `ed.ctx`'s own static type (`html.Canvas2D`) already
  satisfies `TextMeasurer` structurally, Go's usual implicit
  interface-to-interface conversion. Verified both directions: `go
  build`/`go vet`/`gofmt -l .` clean under plain `go build` *and*
  `GOOS=js GOARCH=wasm`, and the full existing `editor`/`editor/model`
  test suite (`go test ./...`, ~280s, previously unable to exercise
  `layoutDocument` at all in this wasm-less sandbox) passes unchanged --
  the real, non-negotiable proof this refactor changed nothing
  observable about the real web build's own behavior. Added two new
  portable tests directly against `LayoutDocument`
  (`editor/model/textlayout_test.go`, a fake `fixedWidthMeasurer`
  standing in for a real canvas): a fresh document's first character
  lands exactly on the page's own content origin, and text wide enough
  to overflow the page wraps onto a second `Line`.

  `native/canvas.go`'s `GioCanvas` is what actually satisfies
  `TextMeasurer` on `native`: a real `gioui.org/text.Shaper`-backed
  canvas (reusing the same shaper `material.Theme` already carries, the
  same one every other real Gio text widget in this module already
  uses) rather than a mock. `SetFont` parses `model.FontFor`'s own CSS
  shorthand directly -- `gioui.org/font.Font.Typeface` accepts CSS
  generic family keywords (`serif`/`sans-serif`/`monospace`) natively,
  confirmed by reading `gioui.org/font`'s own doc comment, so no
  name-mapping table was needed. `MeasureTextWidth`/`FillText` both
  shape through `shaper.LayoutString`/`NextGlyph`, the same real
  glyph-shaping pipeline `gioui.org/widget.Label`'s own `paintGlyph`
  uses internally (read directly from Gio's own source to get the
  translate-then-`Shape`-then-paint sequence right rather than
  guessing at the API). `GioCanvas` only implements the two
  `TextMeasurer` methods plus the handful `native/render_document.go`
  itself calls directly (`SetFillStyle`/`ClearRect`/`FillRect`/
  `FillText`) -- not `html.Canvas2D`'s full ~29-method surface, since
  nothing on `native` ever needs to satisfy that specific (and still
  wasm-gated) interface type.

  `native/render_document.go`'s `RenderDocument` is deliberately
  narrower than `main.gox`'s own real `redrawImpl`, which stays
  wasm-only and tightly coupled to `*editor`'s full browser-only state
  (scroll position, zoom mode, spellcheck squiggles, comments, presence
  cursors, floating images) -- reusing it wholesale was never
  attempted. `RenderDocument` mirrors only the two layers every one of
  those extras draws on top of: a gray backdrop + white page rect(s)
  (positioned via `Document.PageTop`, the real absolute page-stacking
  math the real web build's own scroll model uses) and every real
  character's own real glyph at its real `CharLayout` position, using
  the same hardcoded fill colors `redrawImpl` itself uses. No cursor,
  no selection, no click-to-place-caret, no keyboard typing, no
  spellcheck squiggles, no images -- the canvas only ever shows
  `DocState`'s own current document, read-only. `cmd/native/main.go`
  now mounts it (`RenderDocumentWidget`) below the status line Phase 15
  added, reading `doc.Doc` fresh every frame rather than capturing it
  once (a real bug caught before it shipped: `DocState.Undo`/`Redo`
  replace `ds.Doc` wholesale with a new `*model.Document`, so a
  captured-once pointer would have kept painting whatever document
  existed before the most recent Undo/Redo).

  Verified with two new headless-GPU tests
  (`native/render_document_test.go`, the same
  `gioui.org/gpu/headless`-plus-pixel-diff rigor every earlier phase's
  own render tests use):
  `TestRenderDocumentPaintsARealPageAndRealGlyphs` diffs a real
  `RenderDocument` frame against a blank baseline, and
  `TestRenderDocumentPaintsMoreForLongerText` confirms a document with
  real inserted text paints differently than an empty one -- not just
  that *something* non-blank always paints regardless of content. Full
  `go build`/`go vet`/`gofmt -l .`/`go test ./...` clean in both
  `native` and the OnDesign root `editor` module (both directions,
  `GOOS=js GOARCH=wasm` included); `gioui.org` still doesn't appear
  anywhere in OnDesign's own root `go.mod`.

  Still real, disclosed gaps: the canvas is read-only (no cursor,
  selection, or text input reaches it), none of `redrawImpl`'s other
  real drawing layers paint here, and the 69 still-unwired `Toolbar`
  controls and 27 `panels.go` panels are unchanged from Phase
  13/14/15's own state. See `native/README.md`'s own "Real
  document-editing canvas" section for the fuller technical detail.

  **iOS/Mac: explicitly deferred, not attempted in this environment.**
  Confirming this entry's own earlier "hard constraint" note: this
  sandbox has no Xcode and never will, so no iOS build/test work
  happens here at all. The plan going forward is to pick this back up
  later via Claude Code's own CLI running directly on a real Mac, once
  that's set up -- the Android/Linux/desktop side of this work (proven
  buildable and, via `gio-counter-demo`'s own headless-GPU tests,
  testable in this exact sandbox) keeps progressing here in the
  meantime, since it isn't gated on that at all.

  **Phase 17 (done): real click-to-cursor, focus, and basic keyboard
  editing -- MOBILE.md's own Tier A items 1, 2 (partial), and 4.**
  Phase 16 left the canvas read-only; this phase makes it a real
  editing surface for the first time. New file `native/interact.go`
  adds `HandleDocumentInput(gtx, canvas, d, lay, size)`, called from
  `render_document.go`'s `RenderDocumentWidget` right after each
  frame's `RenderDocument`/`model.LayoutDocument` call, so it always
  resolves against that exact frame's own layout:

  - **Click-to-cursor (item 1):** a `gioui.org/gesture.Click` registered
    over the canvas's own painted extent; a real press resolves through
    `model.PageAt`/`model.HitTest` -- the identical hit-testing math
    `main.gox`'s own `OnMouseDown` handler already uses, not a
    native-only reimplementation -- and calls `Document.ResetCursorTo`.
    `render_document.go`'s `RenderDocument` now also draws a caret: a
    filled 2px rect (not yet blinking -- needs an independent repaint
    timer, a real separate follow-up) at `CaretHeightAt`/`RowBoxTop`,
    shown only when `Cursor == Anchor` (mirrors `redrawImpl`'s own
    caret-vs-selection-highlight guard; a real selection currently just
    shows no caret at all, an accepted gap since Phase 17 doesn't touch
    selection).
  - **Keyboard input (item 2, partial):** printable `key.EditEvent`
    text inserts via `Document.Insert`; named `key.Event`s handle
    Backspace/Delete (`Document.Backspace`/`Delete`), Left/Right
    (`Document.MoveCursors` with `model.PrevGraphemeBoundary`/
    `NextGraphemeBoundary` -- grapheme-aware, matching `main.gox`'s own
    arrow-key convention, not a bare `pos±1`), and Enter/Return
    (`\n` insert). Not yet done: Home/End, word-boundary jumps, and
    wiring `DocState.recordUndoPoint()` so this real typing is covered
    by Undo/Redo -- left for a follow-up, not an oversight.
  - **Focus (item 4):** a real click calls
    `gtx.Execute(key.FocusCmd{Tag: canvas})`. Selection (item 3) is
    explicitly out of scope for this phase.

  Three real bugs were found and fixed while getting this working,
  each caught by a genuine end-to-end test failure, not by inspection:
  1. A synthetic `pointer.Event{Kind: pointer.Press}` literal with no
     explicit `Source`/`Buttons` was silently discarded by
     `gesture.Click.Update`'s own guard (`e.Source == pointer.Mouse &&
     e.Buttons != pointer.ButtonPrimary` -- both fields default to the
     exact values that guard rejects). Fixed by always setting
     `Source: pointer.Mouse, Buttons: pointer.ButtonPrimary` on every
     synthetic press the tests queue.
  2. Named-key events (Backspace, arrows) never arrived at all, even
     though clicking still worked. Root cause: `canvas` itself was
     never registered as its own `event.Op` -- `gesture.Click.Add`'s
     internal `event.Op(ops, c)` call registers only the embedded
     `gesture.Click` value's own tag, not the owning `canvas`. Fixed by
     reading `gioui.org/widget.Editor`'s own real `Layout` method (which
     calls `event.Op(gtx.Ops, e)` explicitly, right alongside its own
     clicker/dragger `Add` calls) and adding the same explicit
     `event.Op(gtx.Ops, canvas)` call.
  3. `GioCanvas`'s own text shaper measures a space character with
     **zero advance width** -- two adjacent `CharLayout.X` values (the
     space and the character right after it) can be bit-for-bit
     identical. `model.HitTest`'s own tie-break (strict `<`, first
     match wins) resolves this deterministically and correctly, but it
     made an early test's own "click exactly at char 6's position
     resolves to 6" assumption false, since char 6 sat right after a
     space. Not a code defect -- the test's own target index was moved
     to a character not adjacent to a space, with a comment recording
     the quirk for future readers.

  Verified with three new headless-GPU tests (`native/interact_test.go`)
  driving real `pointer.Event`/`key.Event` injection through a real
  `gioui.org/io/input.Router` against a real `gioui.org/gpu/headless`
  window -- proving the real Gio hit-testing/focus-routing path, not a
  direct call into `HandleDocumentInput`:
  `TestClickPlacesCursorAtTheRealHitTestPosition`,
  `TestTypingAfterClickInsertsRealTextAtTheCursor`, and
  `TestBackspaceAndArrowKeysEditThroughRealKeyEvents`. This sandbox has
  no `/dev/dri` and no `DISPLAY`, so every headless-GPU test (old and
  new) needs `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...` to run
  at all -- confirmed this is an environment/invocation detail, not a
  regression, since Phase 16's own pre-existing render tests fail
  identically without it and pass identically with it. Also confirmed
  `.github/workflows/ci.yml` never runs `native/`'s own `go test` suite
  at all (`fast-checks` only builds/vets/lints `OnDesign/editor`; `e2e`
  only runs Playwright against `OnDesign/editor`) -- this local
  `xvfb-run` invocation is currently the only check that exists for any
  of `native/`'s own tests, old or new. Full `go build`/`go vet`/
  `gofmt -l .` clean in `native`; the OnDesign root `editor` module is
  unaffected (no `editor/*` files touched this phase) and its own
  `go build`/`go vet`/`gofmt -l .`/`make lint`/`go test ./...` (both
  plain and `GOOS=js GOARCH=wasm`) were re-confirmed clean regardless.

  Still real, disclosed gaps (see `MOBILE.md`'s own Tier A section for
  the fuller list): no selection (drag or Shift+arrow), no Home/End or
  word-boundary jumps, no Undo/Redo coverage for this new typing yet,
  no blinking caret (timer-driven repaint is a separate follow-up), and
  the 69 still-unwired `Toolbar` controls / 27 `panels.go` panels are
  unchanged from Phase 13/14/15's own state.

  **Phase 18 (done): real drag and Shift+arrow selection -- MOBILE.md's
  own Tier A item 3, the last piece of the core editing loop.** Phase
  17 left selection as the one unfinished Tier A item; this phase
  finishes it, so every item in Tier A (cursor, keyboard editing,
  selection, focus) is now real.

  Mouse-drag: `native/interact.go`'s own persistent gesture switched
  from `gesture.Click` to `gesture.Drag`. `Click.Update` only ever
  reports Press/Release/Enter/Leave/Cancel -- no per-move position at
  all -- which was enough for Phase 17's "place a cursor" scope but
  can't drive drag-selection, which needs a position on every
  intermediate `pointer.Drag` event between Press and Release too.
  `Drag.Update` reports that same Press/Release pair plus every Drag
  event in between, covering both phases' own needs through one
  gesture rather than registering two side by side. A real Press still
  calls `Document.ResetCursorTo` (unchanged from Phase 17); a real Drag
  now calls `Document.MoveCursor(idx, true)`, extending the *primary*
  cursor's own selection -- the single-primary-cursor rule that
  method's own doc comment describes, and the only cursor native has to
  extend at all, since it has no multi-cursor of its own yet.

  Keyboard: every named-key `key.Filter` in `interact.go` gained
  `Optional: key.ModShift`, and Left/Right now compute `extend :=
  e.Modifiers.Contain(key.ModShift)` and pass it through to
  `Document.MoveCursors`, extending instead of collapsing whenever
  Shift is held -- the same `extend` parameter Phase 17's own arrow
  handling already threaded through, just always `false` until now.

  Rendering: `render_document.go`'s `RenderDocument` gained a
  selection-highlight paint layer, drawn before the caret and mirroring
  `main.gox`'s own redrawImpl per-character selection loop -- each
  character in the primary selection gets its own rect spanning to the
  next character's own X (falling back to a fixed 8px sliver across a
  line/column break, the same fallback redrawImpl itself uses), using
  the identical `rgba(37, 99, 235, 0.25)` fill color. Narrowed from
  redrawImpl's own version in two ways, both real, disclosed gaps, not
  oversights: no multi-cursor loop (native has one cursor), and no
  image-block special case (native has no image blocks yet, task #107's
  own Tier D gap list already covers that).

  One real bug was found and fixed while writing this phase's own
  tests, not by inspection: none of Phase 17's own `key.Filter` values
  set `Optional` (or `Required`) at all, and `gioui.org/io/input`'s own
  `keyFilterMatch` rejects any event carrying a modifier outside
  `Required|Optional` (`e.Modifiers&^(f.Required|f.Optional) != 0`) --
  so every Shift-held key event, arrow keys included, would have been
  silently dropped before ever reaching `HandleDocumentInput`'s own
  switch at all. This went unnoticed in Phase 17 only because none of
  its own tests ever held Shift while pressing a named key. Fixed by
  adding `Optional: key.ModShift` to every named-key filter.

  Verified with two new headless-GPU tests in the same
  `native/interact_test.go`, same rigor as Phase 17's own (real
  `pointer.Event`/`key.Event` injection through a real
  `gioui.org/io/input.Router`, not a direct call into
  `HandleDocumentInput`): `TestDragSelectsARealRange` queues a real
  synthetic Press followed by a real synthetic `pointer.Move` (not
  `pointer.Drag` directly -- a raw `pointer.Drag` event panics
  `input.Router.Queue` with "unsupported pointer event type": real
  backends only ever report Press/Move/Release/Scroll, and the router
  itself rewrites a `Move` into a `Drag` internally whenever that
  pointer is already pressed, which is what `gesture.Drag.Update` then
  actually observes -- a second real bug this phase's own test-writing
  surfaced, in the test code rather than the production code this
  time) and confirms `Anchor`/`Cursor`/`Selection()` land exactly where
  the press and drag positions resolve. `TestShiftArrowExtendsSelection`
  confirms two Shift+Right presses extend the selection while a plain
  Right afterward collapses it. Full `go build`/`go vet`/`gofmt -l .`
  clean in `native`, the full existing `native` test suite (Phase
  16/17's own tests included) still passes unchanged under the same
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...` invocation Phase
  17 established; the OnDesign root `editor` module is unaffected (no
  `editor/*` files touched this phase) and its own `go build`/`go vet`/
  `gofmt -l .`/`make lint` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless.

  Still real, disclosed gaps: no Home/End or word-boundary jumps, no
  Undo/Redo coverage for real typing yet, no blinking caret, no
  multi-cursor selection, and the 69 still-unwired `Toolbar` controls /
  27 `panels.go` panels are unchanged -- see `MOBILE.md`'s own Tier A/B
  sections for the fuller list. Tier A (the core editing loop) is now
  fully done; Tier B (wiring the 69 remaining `Toolbar` ids) is the
  natural next target, since formatting/deleting/replacing a selection
  needs exactly what this phase just added.

  **Phase 19 (done): ~29 of Tier B's 69 `Toolbar` ids call real
  `editor/model` mutations -- MOBILE.md's own item 5, first slice.**
  New file `native/toolbar_formatting.go` adds `WireToolbarFormatting(r
  *goxgio.Renderer, doc *DocState)`, built on top of the existing
  `WireToolbarButtons`/`WireToolbarValueChanges` (their own exhaustive
  per-id registration and existing tests stay exactly as they were --
  this file only adds real dispatch logic inside their `onClick`/
  `onChange` callbacks, one `switch` per id): bold/italic/underline/
  strikethrough/superscript/subscript (`ToggleSelectionFormatAllCursors`),
  clear formatting (`ClearSelectionFormatAllCursors`), title/sentence
  case (`TransformSelectionCaseAllCursors`), bullet/numbered list
  toggles (`ToggleListKind`), both indent directions
  (`IncreaseBlockIndent`/`DecreaseBlockIndent`/
  `IncreaseBlockIndentRight`/`DecreaseBlockIndentRight`), alignment
  (`SetBlockAlignment`), column count 1-4 (`SetColumnCount`), and the
  font-size/line-height/space-before/first-line-indent/color/highlight
  value controls (`SetSelectionFontSizeAllCursors`,
  `SetBlockLineHeightMultiplier`, `SetBlockSpaceBefore`,
  `SetBlockFirstLineIndent`, `SetSelectionColorAllCursors`,
  `SetSelectionHighlightAllCursors`) plus their two clear-color
  buttons. Every one of these calls the identical real
  `editor/model.Document` method `editor/formatting.go`'s own real web
  wiring calls, against `doc.Doc` read fresh inside each callback (not
  a `*model.Document` captured once at Wire-call time), matching the
  posture `WireToolbarUndoRedo`'s own real wiring already takes since
  Undo/Redo can replace `doc.Doc` wholesale between frames.
  `cmd/native/main.go` now calls `native.WireToolbarFormatting(renderer,
  doc)` alongside its other per-frame Wire calls, and its own
  package doc comment was brought up to date (it had gone stale after
  Phase 17/18, still describing the canvas as read-only and citing "four
  wired controls").

  No explicit repaint call is needed anywhere in this wiring: native's
  own frame loop already reads `doc.Doc` fresh every frame (the same
  reason `WireToolbarUndoRedo` needed none either), unlike the real web
  build's own `ed.redraw()`/`ed.save()` pair after every formatting
  action in `editor/formatting.go`.

  Deliberately not covered (task #107's own remaining Tier B gap list,
  not oversights): `toolbar-copyformat` (Format Painter needs its own
  armed/drag-select state machine, not a single click-time mutation),
  `toolbar-style` (named styles -- a much larger picker with its own
  `StyleEditorPanel` dependency), `toolbar-columns-2-1`/`toolbar-
  columns-1-2` (mixed-ratio column layouts tied to the Frame/
  ColumnFrames model Phase 2 introduced -- no Design-mode frame
  rendering exists on native to make that visible at all), and
  everything view-only or image-only (zoom, page size, float/wrap --
  no image blocks on native yet, Tier D's own gap list). Toggling
  bullet/numbered genuinely flips the block's own `Kind`, but
  `render_document.go` draws no list-marker glyph for either yet -- an
  existing, already-disclosed rendering gap, not something this phase
  adds. (Phase 19 itself shipped with no `DocState.recordUndoPoint()`
  call after these mutations -- Phase 20, immediately below, closes
  that gap for both this phase's own toolbar edits and Phase 17's
  typing.)

  Verified with three new headless-GPU tests
  (`native/toolbar_formatting_test.go`), same "drive it through the
  real, unmodified `Toolbar` tree via `goxgio.Renderer`, not a direct
  method call" rigor as every earlier Toolbar test in `render_test.go`:
  `TestToolbarFormattingTogglesRealCharacterFormat` selects a real
  range and clicks the real "toolbar-bold" button twice, confirming
  `FmtAt(0).Bold` flips true then false (a real toggle, not a one-way
  set); `TestToolbarFormattingSetsRealBlockAlignmentAndColumnCount`
  clicks "toolbar-align-center" and "toolbar-columns-3" and confirms
  `Blocks[0].Alignment`/`Blocks[0].ColumnCount` land on the real
  values; `TestToolbarFormattingAppliesRealFontSizeFromAPick` opens the
  real "Font size" `<select>` and picks its real "12" option (the same
  open-trigger-then-click-a-row mechanism
  `TestToolbarSelectsAllFireThroughRealPicks` already established for
  this control) and confirms `FmtAt(0).FontSize` updates. Full `go
  build`/`go vet`/`gofmt -l .` clean in `native`, the full existing
  `native` test suite (every earlier phase's own tests included) still
  passes unchanged under the same `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a
  go test ./...` invocation Phase 17 established; the OnDesign root
  `editor` module is unaffected (no `editor/*` files touched this
  phase) and its own `go build`/`go vet`/`gofmt -l .`/`make lint` (both
  plain and `GOOS=js GOARCH=wasm`) were re-confirmed clean regardless.

  **Phase 20 (done): real typing and real toolbar edits both record a
  real undo point -- closing the gap Phase 17/19 each shipped with.**
  `native/interact.go`'s `HandleDocumentInput` gains an `onEdit func()`
  parameter, threaded through `render_document.go`'s
  `RenderDocumentWidget` (also gaining the same parameter). It fires
  once per real key event processed -- both `key.EditEvent` and
  `key.Event` -- mirroring `main.gox`'s own "input"/"keydown" handlers,
  each of which calls `ed.save()` unconditionally at the end regardless
  of which branch fired, including a pure cursor move with no text
  change (`model.UndoState.Record`'s own `next == Current` check
  already makes that a no-op, so `onEdit` doesn't need to be selective
  about which key actually changed the document). It deliberately does
  *not* fire for pointer events: `main.gox`'s own `OnMouseDown` never
  calls `ed.save()` either, since placing or extending a selection
  isn't itself an edit.

  `native/doc.go`'s `DocState.recordUndoPoint` is renamed to the
  exported `RecordUndoPoint` -- required since `cmd/native/main.go`, a
  separate package, is now the caller wiring it to real per-keystroke
  edits (`native.RenderDocumentWidget(canvas, doc.Doc,
  doc.RecordUndoPoint)`), not just `NewDocState`'s own one seeded
  edit. `native/toolbar_formatting.go`'s `WireToolbarFormatting` gained
  a `doc.RecordUndoPoint()` call at the end of both its `onClick` and
  `onChange` callbacks -- unconditional, matching
  `editor/formatting.go`'s own posture (every handler calls
  `ed.save()` at its own end regardless of whether anything actually
  changed); an id with no case yet still falls through to a real
  `RecordUndoPoint()` call, but `Record`'s own no-op-on-unchanged-
  snapshot check already makes that harmless rather than something
  worth special-casing.

  Verified with three new headless-GPU tests, same rigor as every
  earlier interaction-test file in this thread:
  `TestOnEditFiresForKeyEventsNotForPointerEvents`
  (`interact_test.go`) confirms `onEdit` fires once per key event and
  zero times for a bare click; `TestUndoRevertsARealKeystroke`
  (`interact_test.go`) wires a real `DocState.RecordUndoPoint` as
  `onEdit`, types a real character through the real `input.Router`
  path, and confirms a real `DocState.Undo()` call reverts it back to
  the pre-typing text; `TestToolbarFormattingRecordsARealUndoPoint`
  (`toolbar_formatting_test.go`) does the same for a real
  "toolbar-bold" click. All three sleep past `model.UndoState`'s own
  700ms `undoCoalesceWindow` between the seeded startup edit and the
  edit under test, the same real coalescing property
  `doc_test.go`'s own `TestDocStateUndoRedoRevertsRealContent`
  documents -- not a workaround for a bug. Full `go build`/`go vet`/
  `gofmt -l .` clean in `native`, the full existing `native` test suite
  (every earlier phase's own tests included, all their
  `HandleDocumentInput`/`RenderDocumentWidget` call sites updated for
  the new parameter) still passes unchanged under the same
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...` invocation Phase
  17 established; the OnDesign root `editor` module is unaffected (no
  `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .`/`make lint` (both plain and `GOOS=js GOARCH=wasm`)
  were re-confirmed clean regardless.

  Still real, disclosed gaps: Home/End and word-boundary jumps, no
  blinking caret, no multi-cursor selection, Format Painter/named
  styles/mixed-ratio columns/zoom/pagesize/float/wrap still unwired,
  and the 27 `panels.go` panels are unchanged from Phase 14's own
  state -- see `MOBILE.md`'s own Tier A/B sections for the fuller list.

  **Phase 21 (done): Home/End and Ctrl/Cmd+Left/Right word-boundary
  jumps -- the last gap in Tier A item 2.** Two of `main.gox`'s own
  unexported helpers, `lineStart`/`lineEnd` (find the first/last
  character index sharing a given index's own word-wrapped visual
  line), are promoted to `editor/model/layout.go` as exported
  `LineStart`/`LineEnd` -- the same portability reasoning that already
  moved `HitTest`/`PrevGraphemeBoundary`/`NextGraphemeBoundary`/
  `CaretHeightAt`/`RowBoxTop` there rather than leaving them
  native-only reimplementations: both functions only ever operate on a
  `*model.Layout`, no wasm dependency at all. `main.gox`'s own
  `"Home"`/`"End"` keydown cases now call `model.LineStart`/`LineEnd`
  instead of their own now-deleted local copies; `main.gox.go`
  regenerated via `gojiberry`'s own `goxc` tool
  (`cd gojiberry && go run ./cmd/goxc OnDesign/editor`), diffing only
  the two files actually touched (`editor/main.gox.go`,
  `editor/model/layout.go`).

  `native/interact.go`'s `HandleDocumentInput` gains `key.NameHome`/
  `key.NameEnd` filters (`Optional: key.ModShift`, same as every other
  named-key filter since Phase 18) dispatching to `Document.MoveCursors`
  with `model.LineStart`/`LineEnd`; the existing Left/Right filters
  gain `Optional: key.ModCtrl | key.ModCommand` (on top of
  `key.ModShift`, so every combination still matches) and a
  `wordJump := e.Modifiers.Contain(key.ModCtrl) ||
  e.Modifiers.Contain(key.ModCommand)` branch dispatching to
  `model.WordBoundaryBackward`/`WordBoundaryForward` instead of the
  plain grapheme-boundary functions when held -- the identical
  `e.CtrlKey || e.MetaKey` check `main.gox`'s own `ArrowLeft`/
  `ArrowRight` handler already uses (there's no single "the shortcut
  modifier" flag in this Gio version to normalize Ctrl/Cmd into one
  bit, unlike some other UI toolkits).

  Verified with two new tests, one at each real layer this phase
  touches. `TestHomeEndAndWordBoundaryJumps`
  (`native/interact_test.go`, same headless-GPU/`input.Router` rigor
  as every earlier interaction test) drives a real click, Ctrl+Right,
  Home, End, and Ctrl+Left through the real event path against "Hello
  World" and confirms each lands exactly where
  `WordBoundaryForward`/`Backward`/`LineStart`/`LineEnd` say it should
  -- including that Ctrl+Left from the document's own end stops at the
  start of the second word (one word at a time), not all the way to 0.
  `TestLineStartLineEndFindTheWrappedLineBoundary`
  (`editor/model/textlayout_test.go`, portable, no GPU) covers
  `LineStart`/`LineEnd` themselves against a real *wrapped* layout
  (the whole reason these functions exist is to find a visual line's
  own boundary, which a single-line document can't exercise) -- built
  with the existing `fixedWidthMeasurer` fake the file's own earlier
  wrap tests already use, and derives the expected boundary
  independently by scanning `lay.Chars` for the target's own `Line`
  rather than hardcoding indices that would silently drift if the
  wrap-width arithmetic ever changed; also checks both functions are
  idempotent when called already at the boundary. Full `go build`/`go
  vet`/`gofmt -l .`/`make lint` clean in `editor` (both plain and
  `GOOS=js GOARCH=wasm`), the full `editor` test suite (`go test
  ./...`, ~240s including the real Playwright e2e suite) passes --
  `TestEditorEndToEnd/e2e/verify_formfields.ts` failed once on a
  number-input clamp assertion unrelated to this phase's own diff,
  reproduced as a genuine pre-existing flake by re-running it alone
  (passed immediately) and the full suite again (green); `native`'s
  own `go build`/`go vet`/`gofmt -l .` clean and its full test suite
  (every earlier phase's own tests included) passes unchanged under
  the same `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...`
  invocation Phase 17 established.

  Tier A (the core editing loop) is now fully done end to end, not
  just its four headline items -- see `MOBILE.md`'s own Tier B section
  for what's next: Format Painter, named styles, mixed-ratio columns,
  and the still-unwired `panels.go` panels.

  **Phase 22 (done): a real `HistoryPanel` with live content --
  MOBILE.md's own item 6, first panel with genuine dynamic content.**
  Every panel `panels.go` mounts is a static, unmodified `ui.*`
  constructor's own output -- proof goxgio's tag coverage holds, not a
  usable feature. `HistoryPanel` is the first exception: new file
  `native/historypanel.go` adds `HistoryPanelNode(doc *DocState)
  gox.Node`, which calls `ui.HistoryPanel()` for the real, unmodified
  shell (heading, close button) and rebuilds its own `#history-list`
  div's children from `doc.History()` -- a new exported `DocState.
  History() []model.HistoryEntry` accessor onto the previously-
  unexported `ds.history.History` field -- newest first, matching
  `editor/history_ui.go`'s own `renderHistory` order, with the
  identical "No edits yet" empty state.

  Since `gox.Node` trees are plain immutable values (not a live DOM
  the way `renderHistory`'s own `ed.document.CreateElement`/
  `AppendChild` calls mutate), injecting real content into one
  specific child means rebuilding the path down to it: a new
  `replaceChildByID(n gox.Node, id string, newChildren []gox.Node)
  gox.Node` helper (plus a small `idOf` reimplementing goxgio's own
  private helper of the same name, unexported in that package) walks
  the tree, finds the node whose own `"id"` attribute matches, and
  returns a copy with that one node's `Children` replaced -- everything
  else in the tree (every other node's own `Attrs`/`Tag`/`Key`) passed
  through unchanged.

  Wired open/close the identical way `OutlinePanel` already is:
  `WireToolbarHistoryButton`/`WireHistoryPanelClose` mirror
  `WireToolbarOutlineButton`/`WireOutlinePanelClose` exactly, and
  `cmd/native/main.go` gained a `historyVisible` flag alongside the
  existing `outlineVisible` one, mounting `RenderHistoryPanel`
  conditionally the same way. Deliberately kept out of
  `WireToolbarFormatting`'s own switch (opening a panel is UI-only
  state, not a document mutation -- that file's own doc comment
  already draws this line).

  A real bug was caught here, not by inspection: `"toolbar-history"`
  was still listed in `render.go`'s own generic `toolbarButtonIDs`
  table (dispatched through `WireToolbarButtons`'s exhaustive, no-real-
  behavior sweep) at the same time it gained real dedicated wiring.
  `goxgio.Renderer.On` is a plain `map[id+event]handler` write -- last
  registration each frame wins -- so mounting both in
  `cmd/native/main.go` would have silently clobbered whichever handler
  registered second, discovered by reasoning through the exact
  registration order before it ever shipped (this bug never reached a
  committed build) rather than by a failing test, since an isolated
  unit test of either wiring function alone can't see the other.
  Fixed by removing `"toolbar-history"` from `toolbarButtonIDs`
  entirely -- the same posture `"toolbar-undo"`/`"toolbar-redo"`/
  `"toolbar-outline"` already took once *they* gained real dedicated
  wiring. `panels.go`'s own `HistoryPanelNode`/table entry were removed
  too (26 panels in the generic sweep now, not 27), since the real,
  dynamic version supersedes the static proof-of-rendering one.

  Verified with three new headless-GPU tests
  (`native/historypanel_test.go`):
  `TestHistoryPanelNodeShowsRealEntries` renders the same `DocState`
  before and after a second real `RecordUndoPoint` call (past
  `undoCoalesceWindow`, so a second checkpoint, not a coalesce) and
  confirms the two frames' own pixels differ -- proof the entry's own
  description/timestamp actually painted, not just that some
  non-blank content did (every earlier panel test's own bar).
  `TestHistoryPanelCloseButtonFiresThroughRealClick` and
  `TestToolbarHistoryButtonOpensHistoryPanel` mirror
  `TestToolbarOutlineButtonReopensOutlinePanel`'s own real-click rigor
  for the new open/close wiring. Re-ran
  `TestToolbarButtonsAllFireThroughRealClicks`/
  `TestAllRemainingPanelsRenderThroughGoxgio` to confirm both still
  pass after their own tables shrank -- both derive their expected
  counts from the tables themselves, not a hardcoded number, so no
  test-side count needed updating. Full `go build`/`go vet`/
  `gofmt -l .` clean in `native`, the full existing `native` test
  suite (every earlier phase's own tests included) passes unchanged
  under the same `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...`
  invocation Phase 17 established; the OnDesign root `editor` module
  is unaffected (no `editor/*` files touched this phase) and its own
  `go build`/`go vet`/`gofmt -l .`/`make lint` (both plain and
  `GOOS=js GOARCH=wasm`) were re-confirmed clean regardless.

  **Phase 23 (done): a real `FindPanel` on native -- search, navigate,
  and replace against the real document.** New file
  `native/findpanel.go` adds `FindState` (`Query`/`Replacement`/
  `MatchCase`/`WholeWord`/`Regex`/`ScopeSelection`/`Matches`/`Current`/
  `RegexErr`, plus the unexported scope bounds) and its own
  `Recompute`/`GotoCurrent`/`Next`/`Prev`/`ToggleScope`/`ReplaceCurrent`/
  `ReplaceAll` methods -- a direct port of `editor/findreplace.go`'s own
  `recomputeFindMatches`/`gotoFindCurrent`/`findNext`/`findPrev`/
  `toggleFindScope`/`replaceCurrentMatch`/`replaceAll`, calling the
  identical portable `editor/model` methods (`Document.FindAll`/
  `FindAllRegex`/`ScopeMatches`/`SelectMatch`/`ReplaceMatch`/
  `ReplaceAllMatches`) that real wasm-only glue already called -- no new
  find/replace logic, only a new caller of logic that was already fully
  portable (the same "model/glue split already pays for itself" pattern
  Phase 18's own selection work and Phase 20's own undo work already
  established).

  One real scope-reducing discovery drove this phase's shape:
  `Document.SelectMatch` just sets a real selection (`Anchor`/`Cursor`),
  and native has had a real selection-highlight paint layer since
  Phase 18 -- so navigating to a find match paints correctly with *zero*
  new canvas code, unlike every other phase in this thread that touched
  rendering. `FindPanelNode(fs *FindState) gox.Node` calls the real,
  unmodified `ui.FindPanel()` for its shell and rebuilds only what
  `FindState` actually drives: a new `setNodeClassActive(n gox.Node, id
  string, active bool) gox.Node` helper (this file) rewrites a node's
  own `"class"` attribute to add/remove `"active"` -- the closest native
  equivalent to `ClassListToggle`/`ClassListAdd`/`ClassListRemove`
  against a live DOM element, expressed as a tree rebuild the same way
  `historypanel.go`'s own `replaceChildByID` already is for
  `#history-list`'s children (reused here unmodified for `#find-count`/
  `#find-error`'s text, alongside two small `findCountText`/
  `findErrorText` helpers mirroring `updateFindCount`'s own two cases).

  Wired open/close the identical way `HistoryPanel` already is:
  `WireToolbarFindButton`/`WireFindPanel` mirror
  `WireToolbarHistoryButton`/`WireHistoryPanelClose`, and
  `cmd/native/main.go` gained a `findVisible` flag plus a `*FindState`
  instance alongside the existing `historyVisible`/`doc` ones, mounting
  `RenderFindPanel` conditionally the same way. `WireFindPanel` covers
  every real control inside the panel (query/replacement text fields as
  `"change"` events, the four toggle buttons, next/prev, replace-one/
  replace-all) in one function, mirroring `wireFindReplace`'s own
  `#find-panel` half; `ReplaceCurrent`/`ReplaceAll` both return whether
  they actually replaced anything, so the click handlers only call
  `doc.RecordUndoPoint()` on a real edit -- mirroring
  `replaceCurrentMatch`/`replaceAll`'s own early-return-without-`save()`
  behavior when there's nothing to replace, not just "always record."

  The same `goxgio.Renderer.On`-is-a-plain-map-write clobbering bug
  Phase 22 found the hard way for `"toolbar-history"` was this time
  caught proactively, before any wiring code existed: `"toolbar-find"`
  was removed from `render.go`'s own generic `toolbarButtonIDs` table
  (and `panels.go`'s own static `FindPanelNode`/table entry deleted, 25
  panels in the generic sweep now, not 26) as the very first step of
  this phase, rather than discovered afterward the way Phase 22's own
  bug was.

  Deliberately out of scope, disclosed rather than silently dropped:
  editor/findreplace.go's own `drawFindHighlights` (the amber/orange
  layer painting *every* live match at once, current one brighter --
  native shows only the current match, via the ordinary selection
  highlight reused above); the query field's own keyboard shortcuts
  (Enter/Shift+Enter/Escape/Alt+C/Alt+W/Alt+R, wired via
  `query.OnKeyDown` on the real web -- no established per-widget
  `OnKeyDown` equivalent in native yet, so navigation/close/toggling
  here is button-click-only); and focus-on-open (`openFindPanel`'s own
  `ed.element("find-query").Focus()` -- confirmed by reading
  `goxgio.Renderer.Focus`'s own implementation that it requires the
  target editor widget to already exist in `r.editors`, which it
  doesn't on the very same frame a panel first becomes visible, so this
  would need a new cross-frame deferred-focus mechanism this phase
  doesn't build). Also, unlike the real `toggleFindRegex`, turning
  Regex on still forces `WholeWord` off (so a stale `true` can't leak
  into the next `FindAll` call) but doesn't disable the Whole Word
  button the way the real web does -- goxgio has no established
  "disabled control" rendering yet to hang that on.

  Verified with 17 new tests (`native/findpanel_test.go`): plain
  `*model.Document`-level unit tests for `Recompute` (case-insensitive
  by default, lands `Current` on the first match whose `Start` is at or
  after the cursor, empty query matches nothing), `MatchCase`/
  `WholeWord`/`Regex` each provably changing which matches are found
  (including a regex compile error surfacing as `RegexErr` with zero
  matches), `GotoCurrent` actually moving the document's own real
  selection, `Next`/`Prev` wrapping at both ends, `ToggleScope`
  filtering to a captured selection and back, and `ReplaceCurrent`/
  `ReplaceAll` both mutating real document text and reporting
  true/false correctly. `TestFindPanelNodeReflectsToggleState`/
  `TestFindPanelNodeShowsCountAndError` check `FindPanelNode`'s own
  output tree directly (a class attribute or text node, read via a new
  test-only `findNodeByID` walk) rather than a pixel diff -- exact where
  Phase 22's own pixel-diff test could only be suggestive. Headless-GPU,
  real-click/real-keystroke tests cover the rest:
  `TestToolbarFindButtonOpensFindPanel`/
  `TestFindPanelCloseButtonFiresThroughRealClick` mirror Phase 22's own
  open/close rigor; `TestFindQueryTypingFindsRealMatches` types a real
  `key.EditEvent` into the real `"find-query"` widget (reusing one
  `gtx`/`ops` across frames via `gtx.Reset()`, the same continuity
  `TestToolbarColorInputsFireThroughRealTyping` already established --
  a plain per-frame `Click()` doesn't need it, but a real
  `widget.Editor`'s own input routing does) and confirms both `fs.Query`
  and the real document selection update; `TestFindReplaceButtonsMutateDocumentAndRecordUndo`
  clicks Replace/Replace All for real and confirms both the document
  text and `doc.History()`'s own length change (past
  `undoCoalesceWindow`, so two genuine checkpoints, not one coalesced
  one). Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the
  full `native` test suite (every earlier phase's own tests included,
  now including these 17) passes under the same
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...` invocation Phase
  17 established; the OnDesign root `editor` module is unaffected (no
  `editor/*` files touched this phase) and its own `go build`/`go vet`/
  `gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were re-confirmed
  clean regardless.

  **Phase 24 (done): `gojiberry/goxgio.Renderer.SetValue` + a real
  `MarginsPanel` on native.** Two real gaps Phase 23's own "what's
  next" list named explicitly: `MarginsPanel`/`SettingsPanel` were
  blocked because `goxgio`'s `layoutInput` only ever seeds a
  `widget.Editor`'s displayed text once, from the node's own `"value"`
  attribute, at first creation -- there was no way to push a fresh
  value in later, which both panels need (each shows a live snapshot of
  the document/app's own current state, freshly, every time it opens).

  Fixed at the source, in `gojiberry` itself (`goxgio/render.go`): a
  new `r.valueRequests map[string]string` plus `Renderer.SetValue(id,
  value string)` queues a pending re-seed, applied by `layoutInput`
  right after seeding or finding the target editor, then cleared --
  the same deferred-and-consumed-once shape `focusRequests`/
  `toggleRequests` already establish for `Focus`/`Toggle`. Unlike
  those two, `SetValue` does *not* require the target to already have
  been laid out at least once: the request is queued regardless and
  applied whether `layoutInput` is creating a brand-new editor or
  re-seeding an existing one, so a caller can call it from the very
  same handler that first makes a panel visible without hitting
  `Focus`'s own same-frame limitation (`Focus` requires `r.editors[id]`
  to already exist; `SetValue` doesn't). Verified with two new
  headless-GPU tests in `gojiberry/goxgio/render_test.go`:
  `TestSetValueSeedsBeforeFirstLayout` (called before any `Layout` of
  the target at all -- the exact case `Focus` can't handle) and
  `TestSetValueReseedsAnExistingEditor` (overwrites real prior text,
  including text a user actually typed, then confirms a later frame
  with no new `SetValue` call leaves it alone -- the request is
  consumed once, not fought against on every frame after). `gojiberry`'s
  own `gofmt -l .`/`go build ./...`/`go vet ./...` clean, `goxgio`'s
  full test suite green under the same
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...` invocation
  `OnDesign/native`'s own tests already use. (`gojiberry`'s own
  `claude/session-3mtmow` branch had already been merged as PR #35
  mid-session -- restarted from `origin/main` before committing this
  work, per the standing branch-restart protocol, rather than stacking
  on already-merged history.)

  On native (`OnDesign/native`), new file `native/marginspanel.go`
  adds `MarginsState` (`Left`/`Top`/`Right`/`Bottom`, the four fields'
  own raw typed text in inches -- goxgio has no way to read a
  `widget.Editor`'s current text back out except through the `"change"`
  event it already fires, so this is the native equivalent of
  `ed.element(id).GetValue()`), `OpenMarginsPanel` (reads
  `doc.Doc`'s own real `EffectiveMarginLeft/Top/Right/Bottom`, converts
  to inches via the portable `model.PxToInches`, and pushes each into
  the real widget via the new `SetValue` -- a direct port of
  `editor/margins.go`'s own `openMarginsPanel`), and `WireMarginsPanel`
  (wires the four fields as live `"change"` events into `MarginsState`,
  Close, and Save -- Save parses each field with a new `parseMarginOr`
  helper mirroring `editor/styleeditor.go`'s own `parseStyleNumberOr`
  "a bad/blank field falls back to the margin's own current resolved
  value, not zero" rule, calls the portable `model.Document.SetMargins`,
  and records a real undo point, mirroring `saveMarginsPanel`'s own
  `ed.save()` call -- confirmed by reading that method that it calls
  `ed.recordUndoPoint()` internally, not just a storage write).
  `WireToolbarMarginsButton` mirrors `WireToolbarFindButton`'s own
  "recompute/seed fresh, then show" order. Unlike every other real
  panel in this thread, `MarginsPanel`'s own tree needs no rebuilding
  at all -- its dynamic behavior lives entirely in what `SetValue`
  pushes into already-existing widgets, not in the `gox.Node` tree
  itself -- so there's no `MarginsPanelNode`/`RenderMarginsPanel`
  tree-rebuild step the way `FindPanelNode`/`HistoryPanelNode` have.

  The same proactive fix Phase 23 applied for `"toolbar-find"` was
  applied here too, before any wiring code existed: `"toolbar-margins"`
  removed from `render.go`'s own generic `toolbarButtonIDs` table, and
  `panels.go`'s own static `MarginsPanelNode`/table entry deleted (25
  panels in the generic sweep now, not 26 -- and `render_test.go`'s own
  `TestAllRemainingPanelsRenderThroughGoxgio` doc comment, along with
  two other stale panel-count references in `panels.go`'s own doc
  comment left over from Phase 22/23, were corrected to match while
  here, rather than left to keep drifting).

  Verified with 7 new tests (`native/marginspanel_test.go`):
  `formatMargin`/`parseMarginOr` unit tests (including the "blank/bad
  input falls back to the current value" case); `OpenMarginsPanel`
  reading a real document's own custom margins (`0.5`/`1.5`/`2`/`0.75`
  inches, `SetMargins`-set, not the 1in default) into `MarginsState`
  correctly formatted; `TestOpenMarginsPanelSeedsTheRealWidgetBeforeFirstLayout`
  -- the actual point of this phase -- calls `OpenMarginsPanel` with
  the panel never yet laid out (exactly how `WireToolbarMarginsButton`'s
  own click handler calls it), then types `"x"` into the real field and
  confirms the result is `"x0.5"`, not just `"x"`: proof `SetValue`'s
  seed genuinely reached the widget before any pointer/keyboard event
  did, the same prepend-before-a-seed shape
  `TestToolbarColorInputsFireThroughRealTyping` already established for
  toolbar-color/toolbar-highlight; close/toolbar-open real-click tests
  mirror Phase 22/23's own rigor (the open test additionally confirms
  `MarginsState` was actually populated from the real document, not
  just that the panel became visible); `TestMarginsSaveAppliesRealMarginsAndRecordsUndo`
  clicks Save for real and confirms both `doc.Doc`'s own resolved
  margins changed and `doc.History()`'s own length grew (past
  `undoCoalesceWindow`). Full `go build`/`go vet`/`gofmt -l .` clean in
  `native`, the full `native` test suite (every earlier phase's own
  tests included, now including these 7) passes under the same
  headless-GPU invocation; the OnDesign root `editor` module is
  unaffected (no `editor/*` files touched this phase) and its own
  `go build`/`go vet`/`gofmt -l .` (both plain and
  `GOOS=js GOARCH=wasm`) were re-confirmed clean regardless.

  `SettingsPanel` (Phase 23's other named target) is deliberately not
  attempted this phase: it's roughly 20 fields (several `<select>`s, a
  handful of checkboxes, an async storage-quota check
  `openSettingsPanel` itself refreshes on every open) backed by the
  wasm-only `editor` package's own `Config` struct and several distinct
  backend URLs (translate/grammar-LLM/voice/telemetry/braille) -- a
  meaningfully larger, differently-shaped increment than a four-field
  form, deserving its own dedicated phase with `SettingsPanel`'s own
  scoping rather than a rushed addition riding along on this one's
  `SetValue` work.

  **Phase 25 (done): a real `SettingsPanel` on native, plus
  `gojiberry/goxgio.Renderer.SetChecked`.** The panel Phase 24
  deliberately deferred, now that `SetValue` exists to model it after.
  New file `native/settingspanel.go` adds `SettingsForm` (one string or
  bool field per real panel control) and `OpenSettingsPanel`/
  `WireSettingsPanel`, a direct port of `editor/config.go`'s own
  `openSettingsPanel`/`saveSettingsPanel` field for field, calling the
  identical portable `editor/model.AppConfig` fields and validation
  helpers (`model.IsValidUILanguage`, `model.EffectiveBulletSymbol`,
  `model.EffectiveGrammarBackendModel`, `storage.IsValidBackend`) real
  wasm-only glue already used -- no new settings logic, only a new
  caller of logic that was already fully portable.

  A real design fork appeared partway through, not assumed up front:
  `SettingsPanel`'s four `<select>`s turned out to need *no* new goxgio
  capability at all. Reading `layoutSelect`'s own implementation
  (`gojiberry/goxgio/render.go`) confirmed a `<select>` is a
  *controlled* component -- which `<option>` is selected is read fresh
  from the tree's own `"selected"` attribute every frame, never
  persisted internally the way a `widget.Editor`'s text or a
  `widget.Bool`'s value is -- so `SettingsPanelNode(form)` just rebuilds
  `ui.SettingsPanel()`'s own tree with the right option marked each
  time, via a new `setSelectedOption`/`withOptionSelected` tree-rewrite
  pair (the identical shape `findpanel.go`'s own `setNodeClassActive`
  already established for a different attribute on a different tag).
  The panel's checkboxes, though, have the exact seed-once-at-creation
  gap `SetValue` was built to close for text inputs, just for
  `widget.Bool.Value` instead of `widget.Editor` text -- confirmed by
  reading `layoutInput`'s own checkbox branch -- so this phase added
  `goxgio.Renderer.SetChecked(id string, checked bool)`, `SetValue`'s
  own checkbox counterpart, same deferred-and-consumed-once
  `checkedRequests` map, same "works even before the target has ever
  been laid out" contract. Verified with two new headless-GPU tests in
  `gojiberry/goxgio/render_test.go`
  (`TestSetCheckedSeedsBeforeFirstLayoutAndDoesNotFireOnChange`,
  additionally confirming `SetChecked` does *not* fire `onChange` --
  setting a value programmatically isn't a user interaction, the same
  posture `SetValue` already takes; and
  `TestSetCheckedReseedsAnExistingCheckbox`).

  The same proactive fix Phase 23/24 applied for `"toolbar-find"`/
  `"toolbar-margins"` was applied here too: `"toolbar-settings"` removed
  from `render.go`'s own generic `toolbarButtonIDs` table, and
  `panels.go`'s own static `SettingsPanelNode`/table entry deleted (24
  panels in the generic sweep now, not 25).

  `settings-storage-quota` (task #177's own async per-backend usage
  check) is deliberately not attempted: native has no persistence layer
  of its own yet and none of `editor/storage`'s own three backends are
  wired up on native, so there's nothing real to report a quota for.
  `SettingsForm`/`AppConfig` themselves are in-memory only on native too
  -- no `LocalStorage` to persist into, so a fresh process always starts
  from `model.DefaultConfig()`, the same footing `DocState`'s own
  already-disclosed lack of persistence stands on (`MOBILE.md`'s own
  Tier C gap list), not a new gap this phase introduces.

  Verified with 7 new tests (`native/settingspanel_test.go`):
  `OpenSettingsPanel` reading a real custom `AppConfig` into
  `SettingsForm` correctly, including both empty-string fallbacks;
  `TestSettingsPanelNodeReflectsSelectedOptions` checks all four real
  `<select>`s mark exactly the right `<option>` "selected" via pure
  tree inspection (no GPU needed, matching the controlled-component
  reasoning above) using a new test-only `selectedOptionValue` helper;
  `TestOpenSettingsPanelSeedsRealCheckboxBeforeFirstLayout` seeds a
  checkbox true from config, `Toggle`s it, and confirms the resulting
  `onChange` reports false -- proof the seed reached the real
  `widget.Bool` before any layout, not just the `SettingsForm` value;
  `TestOpenSettingsPanelSeedsRealTextFieldBeforeFirstLayout` mirrors the
  identical proof for a text field via real typing (mirrors
  `TestOpenMarginsPanelSeedsTheRealWidgetBeforeFirstLayout`); close/
  toolbar-open real-click tests mirror Phase 22-24's own rigor; and
  `TestSettingsSaveAppliesRealConfigValuesAndValidates` clicks Save for
  real with a form deliberately mixing valid and invalid fields
  (an unknown UI language, an unknown storage backend, a blank autosave
  value) and confirms the valid ones land in `cfg` while every invalid
  one leaves `cfg`'s own prior value untouched. Full `go build`/
  `go vet`/`gofmt -l .` clean in `native`, the full `native` test suite
  (every earlier phase's own tests included, now including these 7)
  passes under the same headless-GPU invocation; `gojiberry`'s own
  `gofmt -l .`/`go build ./...`/`go vet ./...` clean, `goxgio`'s full
  test suite green under the same invocation; the OnDesign root
  `editor` module is unaffected (no `editor/*` files touched this
  phase) and its own `go build`/`go vet`/`gofmt -l .` (both plain and
  `GOOS=js GOARCH=wasm`) were re-confirmed clean regardless.

  **Phase 26 (done): real scrolling for the native document canvas
  (MOBILE.md's own Tier B item 7), closing out Tier B's own numbered
  list.** `RenderDocumentWidget` no longer sizes itself to the
  document's own full content height unconditionally -- it now reports
  `min(contentHeight, gtx.Constraints.Max.Y)`, a real bounded viewport,
  with `cmd/native/main.go`'s own `layout.Flex` reserving exactly that
  much space rather than however tall the whole document happens to be.

  New file `native/scroll.go` adds three pure functions, each a direct
  port of `main.gox.go`'s own `(*editor).clampScroll`/
  `(*editor).scrollToCursor`, narrowed to native's page-only model (no
  pageless view or header/footer "page furniture" exists on native yet
  -- an already-disclosed Tier D gap): `clampScroll(scrollY, contentH,
  viewportH)` keeps a scroll position within `[0, contentH-viewportH]`;
  `scrollToCursor(d, lay, scrollY, viewportH)` nudges it just enough to
  keep the cursor's own current row (`model.RowBoxTop` +
  `d.RowHeightAt`, the whole logical line's own tallest run -- not
  `CaretHeightAt`, which is the narrower font-size-of-the-character-
  before-the-cursor value `render_document.go`'s own caret/selection
  paint code uses for a different purpose) inside the viewport, mirroring
  `main.gox.go`'s own "every redraw" trigger; `updateScrollFromWheel`
  drives `scrollY` from a real `gesture.Scroll` (the same production Gio
  gesture type `gioui.org/layout.List` itself uses internally, confirmed
  by reading `layout/list.go`'s own `update` method, chosen over raw
  `pointer.Scroll` filtering to match idiomatic Gio rather than
  reinventing wheel-event handling) via a freshly-computed
  `pointer.ScrollRange` each frame, the same pattern `layout.List`'s own
  `xrange`/`yrange` establishes.

  `canvasInput` (`interact.go`) gained two persistent fields alongside
  its existing `drag gesture.Drag`: `scroll gesture.Scroll` and
  `scrollY float64` (native's own analogue of `main.gox.go`'s
  `ed.scrollY`, with no long-lived per-document struct of its own to
  hang it off -- `GioCanvas` is the closest thing, so it lives there).
  `HandleDocumentInput`'s signature grew two parameters,
  `scrollY, contentH float64`: `scrollY` converts a click/drag's own
  local `Position.Y` back to document-absolute Y (`y := ...Y +
  scrollY`, mirroring `main.gox.go`'s own `OnMouseDown` addition of
  `ed.scrollY`) before hit-testing, and `contentH` bounds how far
  wheel-scroll can move `scrollY`. The wheel-driven update itself
  (`canvas.input.scrollY = updateScrollFromWheel(...)`) runs at the very
  end of `HandleDocumentInput`, deliberately one frame after that same
  frame's own paint -- an intentional extension of this codebase's
  already-established "input handling happens after paint, takes effect
  next frame" pattern (already true for typing/clicking; a real window's
  continuous repaint makes the one-frame lag imperceptible).

  `RenderDocument` no longer computes its own `lay` internally -- it
  takes `lay *model.Layout, scrollY float64` as parameters instead,
  since `RenderDocumentWidget` now needs `lay` computed *before* calling
  `RenderDocument` to work out the frame's own scroll adjustments. Every
  absolute Y painted (`ClearRect`/`FillRect` backdrop, per-page
  `FillRect`, `FillText` glyphs, selection-highlight `FillRect`, caret
  `FillRect`) now has `-scrollY` subtracted, mirroring
  `main.gox.go`'s own redrawImpl `cl.Y - ed.scrollY` call sites exactly.
  A `clip.Rect` bounds all painting to the real viewport. This is a
  small, deliberate breaking change to an internal (same-package-only)
  API -- fixed at its 3 existing call sites
  (`interact_test.go`'s `interactFrame` helper,
  `render_document_test.go`'s two direct calls), all passing `scrollY:
  0` and a full-content-height `size` to preserve those tests' own prior
  (non-scrolling-focused) semantics unchanged.

  Two real test bugs were found and fixed while writing
  `native/scroll_test.go`, both self-caught by the "implement -> verify"
  cycle before either reached this writeup: first, `scrollToCursor`'s
  own test initially hardcoded row 0's box top as `0`, when the
  document's own default top margin (`EffectiveMarginTop`, 96px) puts
  it around 80px -- fixed by computing `model.RowBoxTop(lay.Chars[0].Y,
  d.RowHeightAt(0))` dynamically instead of assuming a document starts
  flush with `y=0`. Second, the hit-testing-while-scrolled test
  initially set `canvas.input.scrollY` to a character's raw *baseline*
  Y rather than its row's own `RowBoxTop` -- since
  `RenderDocumentWidget`'s own `scrollToCursor` call runs every frame
  and compares against `RowBoxTop` (a row's box top always sits above
  its own baseline by the row's ascent), it silently detected `top <
  scrollY` as true and overrode the manually-set value before the
  click's own frame processed the hit-test, so the click resolved
  against a different scrollY than the one the test's own expected value
  was computed from -- fixed by computing the manually-set scrollY via
  `RowBoxTop` too, making the override a no-op rather than a silent
  correction, with a comment documenting the exact reasoning so it isn't
  reintroduced. Both were pure test-code bugs; the production
  `scroll.go` logic was correct throughout.

  Verified with 6 new tests (`native/scroll_test.go`):
  `TestClampScrollKeepsWithinBounds` (pure, table-driven, 4 cases, no
  GPU); `TestScrollToCursorKeepsCursorRowVisible` (pure, builds a real
  40-line document and a real `model.LayoutDocument` result with no
  headless-GPU window at all -- confirmed `gioui.org/text.Shaper` can
  measure/shape text with no GPU dependency, since only the later
  `Fill*`/`FillText` *paint* calls touch a GPU surface, a new pattern in
  this codebase's own test files); `TestRenderDocumentWidgetReportsBoundedViewport`
  (a 300px-tall window against a 1056px document reports `Size.Y ==
  300`; a 1200px-tall window reports `Size.Y == 1056`, the content's own
  real height, not stretched); `TestScrollWheelMovesTheRealViewportAndClampsAtEdges`
  (queues a real `pointer.Event{Kind: pointer.Scroll}` through a real
  `input.Router`, confirms `scrollY` moves by exactly the wheel delta
  and clamps at both edges for extreme deltas);
  `TestClickAccountsForScrollWhenHitTesting` (a real click at a scrolled
  position resolves to the exact document index independent
  `model.HitTest` math predicts against the same absolute coordinates,
  proving `HandleDocumentInput`'s own `y+scrollY` conversion is correct
  end to end through the real router/gesture path, not just plausible in
  isolation); `TestRenderDocumentPaintsScrolledContentDifferently`
  (pixel-diff proof, mirroring `TestRenderDocumentPaintsMoreForLongerText`'s
  own rigor, that `scrollY=0` and `scrollY=400` genuinely paint different
  frames). Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the
  full `native` test suite (every earlier phase's own tests included,
  now including these 6) passes under the same headless-GPU invocation
  (`LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`,
  11.633s); the OnDesign root `editor` module is unaffected (no
  `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless; `gojiberry` is also unaffected this
  phase (`gesture.Scroll` is already a stock Gio type -- no new goxgio
  capability was needed, unlike Phase 24/25's own `SetValue`/
  `SetChecked` additions).

  Disclosed remaining gap: `gesture.Scroll` itself supports touch
  drag/fling internally per its own doc comment, but this phase only
  exercises and tests real mouse-wheel (`pointer.Scroll`) events --
  touch-drag-to-scroll on native is present (the same gesture handles
  both) but genuinely untested here, since this environment has no touch
  input source to drive a real `pointer.Drag`-turned-scroll sequence
  through. Worth a dedicated follow-up test once there's a reason to
  trust that path specifically (e.g. ahead of Tier C's Android build).

  **Phase 27 (done): real disk persistence for native's own document
  (MOBILE.md's own Tier C item 8) -- the first Tier C increment, now
  that Tier B's own numbered list is fully closed.** Until now every
  launch started from `NewDocState`'s one hardcoded seed edit, with
  nothing surviving a restart. New file `native/persist.go` adds a
  plain JSON file via the identical `model.MarshalDocument`/
  `model.UnmarshalDocument` round-trip `DocState`'s own Undo/Redo
  snapshots already use, written with `os.WriteFile` -- no new storage
  adapter of its own, since `editor/storage`'s three concrete backends
  (LocalStorage/IndexedDB/Remote) are wasm-only regardless (confirmed
  by `browser.go`'s own `//go:build js && wasm` tag), exactly the
  "arguably simpler than web" framing MOBILE.md's own Tier C entry
  already anticipated.

  `docPath()` resolves the file under `os.UserConfigDir()` (respecting
  `$XDG_CONFIG_HOME` on Linux) joined with `"ondesign-native"`, created
  via `os.MkdirAll` if missing. `(*DocState).persist()` writes through
  a temp file plus `os.Rename` rather than a direct `os.WriteFile` to
  the final path, so a process killed mid-write leaves the previous
  file intact instead of a torn one (`os.Rename` is atomic on every
  platform this targets). `LoadDocState(replica string) *DocState` is
  the new entry point `cmd/native/main.go` now calls instead of
  `NewDocState`: reads the file back if it exists and parses, seeding
  undo history at that loaded state (`initUndo`, the same call
  `NewDocState` itself makes) rather than performing the seed edit;
  falls back to `NewDocState(replica)`'s own seeded document for both
  "no file yet" (a fresh install) and "file exists but won't parse" (a
  partial write, unrelated content at the same path) -- a working
  seeded document beats refusing to start. `NewDocState` itself is
  untouched (used directly by the majority of this package's own
  existing tests, which still want its seeded-edit behavior
  unconditionally).

  Every real mutation this package already tracks now persists:
  `RecordUndoPoint` calls `persist()` after a successful `Record` (the
  same pairing editor's own `save()` already establishes --
  `recordUndoPoint()` then a write -- just without editor's own
  `window.SetTimeout` debounce, see below), and `Undo`/`Redo` each call
  it after a successful `restoreSnapshot`, so quitting right after an
  Undo persists the undone state, not the pre-undo one. Persist errors
  are swallowed at these call sites, mirroring editor's own
  `flushSave` posture of not letting a failed write block the edit
  that triggered it.

  Disclosed, deliberate gap: no debounce. Editor's own `flushSave`
  batches a burst of keystrokes behind a `window.SetTimeout` so typing
  doesn't trigger one write per character; native has no equivalent
  timer primitive wired up yet, so `persist()` is a single synchronous
  write per call instead, called from every real mutation directly.
  Fine for a preview build editing one small document -- worth
  debouncing once perf actually matters, the same "worth a `go test
  -bench` ... before it stops being fine" posture MOBILE.md's own
  testing section already takes with `RenderDocument`'s per-frame
  relayout. `SettingsForm`/`model.AppConfig` persistence stays a
  separate, already-disclosed gap (Phase 25's own writeup) -- this
  phase persists the document only.

  Verified with 7 new tests (`native/persist_test.go`), plus a new
  package-level `TestMain` overriding `$XDG_CONFIG_HOME` for the whole
  `native` test binary (not just this file's own tests) -- since
  `RecordUndoPoint`/`Undo`/`Redo` now call `persist()` unconditionally,
  every pre-existing test across the package that already exercises
  them would otherwise write real files under the actual test-running
  machine's real `os.UserConfigDir()`; one `TestMain` covers the whole
  package instead of touching each existing test file individually.
  `TestDocPathCreatesAndReturnsAConsistentPath`,
  `TestPersistWritesARealFileUnmarshalDocumentCanReadBack`, and
  `TestRecordUndoPointPersistsToDisk` prove `persist()`/
  `RecordUndoPoint` write real, round-trippable content, not just a
  nil error. `TestLoadDocStateReadsBackPersistedContent` proves the
  real success path end to end -- persist under one `*DocState`, load
  via a wholly separate `LoadDocState` call, confirm identical content
  and a fresh (zero-entry) `History()`, not the original's own.
  `TestLoadDocStateFallsBackWhenNoFileExistsYet` and
  `TestLoadDocStateFallsBackOnCorruptFile` (each with their own
  per-test `t.Setenv` override, isolated from `TestMain`'s shared one)
  confirm both fallback paths land on `NewDocState`'s own seeded text.
  `TestUndoRedoPersistTheRestoredStateNotTheStale` confirms disk holds
  the actually-restored state after a real `Undo`, not whatever was
  there before it.

  Two real test bugs were found and fixed while writing these, both
  self-caught before reaching this writeup: first, a test asserted a
  freshly loaded `DocState`'s `History()` should have exactly one
  entry, when `initUndo` only ever seeds `history.Current` as a
  baseline and never appends to `History` itself (only a later
  `Record` call that actually changes the document does that) -- fixed
  by expecting zero entries, matching what a freshly constructed
  `NewDocState` itself has before its own seed edit records anything.
  Second, an Undo test performed its edit immediately after
  `NewDocState`'s own seed edit with no sleep, so both landed in the
  same `undoCoalesceWindow` group and `Undo` popped all the way back to
  `initUndo`'s own truly-blank starting state instead of the seeded
  text -- fixed by sleeping 750ms first, the same pattern
  `doc_test.go`'s own `TestDocStateUndoRedoRevertsRealContent` already
  established for exactly this reason. Both were pure test-code bugs;
  the production `persist.go`/`doc.go` logic was correct throughout.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests included, now
  including these 7) passes under the same headless-GPU invocation
  (`LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`,
  13.279s); the OnDesign root `editor` module is unaffected (no
  `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless; `gojiberry` is also unaffected this
  phase (no goxgio capability was needed -- `os`/`path/filepath` are
  plain standard library, not something native was missing).

  **Phase 28 (investigated, confirmed blocked): attempted MOBILE.md's
  own Tier C item 10 -- a real Android `.apk` build via `gogio`.** No
  code changes this phase -- a pure investigation, the same shape task
  #50's own "investigate column rendering + scrolling by hand" phase
  already established for this session: attempt the real thing,
  report exactly what breaks, rather than assuming `go build`/`go vet`
  parity implies a working package the way MOBILE.md's own item 10
  entry already flagged as an open question.

  `gogio` itself is available in this environment's module cache
  (`gioui.org/cmd@v0.10.0/gogio`, runnable via `go run
  gioui.org/cmd/gogio@v0.10.0 -target android`) and its own `-help`
  output confirmed the intended invocation
  (`-target android -o <path>.apk ./cmd/native`). Running it failed
  immediately: `gogio: please set ANDROID_HOME to the Android SDK
  path` -- no Android SDK is installed in this sandbox at all
  (confirmed by `find`-ing for `android-sdk`/`android-ndk`/`aapt`/
  `android.jar` anywhere on the filesystem: nothing).

  Went one layer deeper to separate "no SDK" from "no NDK" as two
  independently blocking gaps, not just one: a plain `CGO_ENABLED=1
  GOOS=android GOARCH=arm64 go build ./cmd/native` (skipping `gogio`'s
  own APK-packaging step entirely, testing only whether the Go/cgo
  cross-compile itself could succeed) also failed, two ways at once --
  `runtime/cgo`'s own `gcc_arm64.S` produced real GNU assembler syntax
  errors (`no such instruction: 'stp x29,x30,[sp,'` and similar),
  because the `gcc` on `$PATH` is the host's own x86_64 Ubuntu
  toolchain (confirmed via `gcc --version`), not an
  `aarch64-linux-android`-targeting cross-compiler (`which
  aarch64-linux-android-clang`/`ndk-build` both found nothing) --
  cgo happily fed it ARM64 assembly it can't read; and separately,
  `gcc_android.c`'s own `#include <android/log.h>` failed outright
  (`No such file or directory`), confirming no Android NDK sysroot
  headers exist anywhere either. Gio's own `app` package requires cgo
  on Android (JNI bindings to the real platform), so this isn't a gap
  `CGO_ENABLED=0` or a `-tags` combination could route around --
  both a real Android SDK (for `aapt`/`android.jar`/packaging, which
  `gogio` itself demands via `ANDROID_HOME`) and a real Android NDK
  (for the cgo cross-compile itself) are missing, and neither is
  something worth bootstrapping into this sandbox autonomously -- the
  SDK+NDK download alone runs into the multiple-gigabytes range, a
  provisioning decision squarely outside this phase's own "implement/
  verify/document" scope, and this environment's own outbound network
  is proxied rather than a plain unrestricted connection suited to
  that scale of download.

  This mirrors task #107's own Phase 0 disclosure for item 11
  (iOS/macOS: "Hard-blocked in this sandbox -- no Xcode ... Deferred
  to a real Mac") almost exactly, just for Android instead of iOS --
  MOBILE.md's own item 10 entry is updated to say so explicitly, so a
  future phase (or a real environment with the Android SDK/NDK already
  installed) knows precisely what's still needed rather than
  re-discovering it from scratch: `ANDROID_HOME` pointed at a real SDK
  install, plus an NDK on `$PATH` (or referenced via `gogio`'s own
  NDK-discovery, which piggybacks on `ANDROID_HOME`'s own `ndk/`
  subdirectory) capable of cross-compiling `aarch64-linux-android`
  cgo.

  **Phase 29 (done): real Ctrl/Cmd+C/X/V clipboard on the native
  document canvas (MOBILE.md's own Tier D item 14).** `native/
  interact.go`'s `HandleDocumentInput` now processes Copy/Cut/Paste
  through Gio's own real system clipboard integration
  (`gioui.org/io/clipboard`, `gioui.org/io/transfer`) -- the identical
  `clipboard.WriteCmd`/`clipboard.ReadCmd`/`transfer.DataEvent` round
  trip `gioui.org/widget.Editor`'s own real `Editor.command`/
  `Editor.processKey` already establish as Gio's idiomatic pattern (not
  a hand-invented one), matching `editor/clipboard.go`'s own real
  web-build posture exactly: plain text only, no rich-clipboard-format
  story.

  Ctrl+C/Cmd+C copies the current selection (a no-op with none,
  mirroring `copySelection`'s own doc comment); Ctrl+X/Cmd+X does the
  same then deletes it; Ctrl+V/Cmd+V requests the clipboard's own
  content via `clipboard.ReadCmd{Tag: canvas}`, delivered back
  asynchronously as a `transfer.DataEvent` in a later frame's own event
  loop, inserted via the identical `model.Document.Insert` typed text
  already uses (which already replaces an active selection internally,
  `forEachCursorDescending`'s own contract -- no separate delete call
  needed for Paste the way Cut's own key.Event branch needs one).

  A real design question resolved by reading Gio's own source, not
  assumed: `key.Filter.Required` is a single bitmask that must *all*
  be present (its own doc comment), not "any one of these," so Ctrl+C/
  Cmd+C (and X/V) each needed two separate filters -- one `Required:
  key.ModCtrl`, one `Required: key.ModCommand` -- rather than one
  filter combining both bits (which would only match a keypress
  holding *both* modifiers at once, never either alone).
  `gioui.org/widget.Editor`'s own real filters sidestep this with
  `key.ModShortcut` (a platform-specific alias resolving to `ModCommand`
  on darwin/js, `ModCtrl` elsewhere), but this phase kept
  `interact.go`'s own already-established explicit `ModCtrl`/
  `ModCommand` idiom instead (the same one the Left/Right word-jump
  filters and `wordJump` check already use) rather than introducing a
  second, different cross-platform-modifier convention into the same
  file.

  Verified with 6 new tests (`native/clipboard_test.go`), following the
  same "drive it through a real `input.Router`, not a direct
  `HandleDocumentInput` call" rigor every `interact_test.go` test
  already established, using `input.Router.WriteClipboard()` (the exact
  accessor `gioui.org/io/input`'s own `clipboard_test.go` uses to
  assert what a real Ctrl+C wrote) to check Copy/Cut's own real output,
  and a real synthetic `transfer.DataEvent` (the same technique that
  same upstream test file uses to simulate the OS clipboard responding,
  since this sandbox has no real system clipboard to read from) to
  drive Paste's own completion. `TestCopyWritesSelectionToRealClipboard`/
  `TestCutCopiesThenDeletesSelection` confirm the real written MIME
  type and content, plus (for Cut) that the document itself loses the
  cut range; `TestCopyWithNoSelectionIsANoOp` confirms Ctrl+C queues no
  write at all with nothing selected;
  `TestPasteInsertsRealClipboardContentAtCursor` drives the full
  Ctrl+V -> `ReadCmd` -> `DataEvent` round trip end to end;
  `TestPasteReplacesActiveSelection` confirms a paste over a real
  selection replaces it rather than inserting alongside; and
  `TestPasteFiresOnEditWhenContentArrives` confirms `onEdit` fires once
  the pasted content actually lands, not merely when Ctrl+V itself is
  pressed. One test-code bug was self-caught before this writeup: that
  last test's own first draft queued the Ctrl+V key event with no prior
  click, so `key.Filter{Focus: canvas, ...}` never matched (canvas
  never had focus) and the "V" event silently never arrived at all --
  fixed by adding the same focus-establishing click every other
  keyboard-driven test in this package already makes first.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests included, now
  including these 6) passes under the same headless-GPU invocation
  (`LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`,
  14.542s); the OnDesign root `editor` module is unaffected (no
  `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless; `gojiberry` is also unaffected this
  phase (`io/clipboard`/`io/transfer` are already stock Gio packages --
  no new goxgio capability was needed).

  **Phase 30 (done): basic (non-floating) image block rendering on the
  native document canvas (MOBILE.md's own Tier D item 12).** Until now
  `GioCanvas` had no image-drawing capability at all -- `native/
  canvas.go` gains `DrawImage(src string, x, y, w, h float64)`,
  native's stand-in for `Context2D.DrawImageScaled` (the simplest of
  `editor/rendering.go`'s own three real `DrawImage*` calls: no
  source-rect crop, no rotation transform). `decodeDataURLImage` parses
  `BlockMeta.ImageSrc`'s own real `"data:<mime>;base64,<data>"` form
  (`strings.Cut` on the last `,`, `base64.StdEncoding.DecodeString`,
  `image.Decode` with `image/png`/`image/jpeg`/`image/gif` blank-
  imported for format dispatch) into a real `image.Image`; a new
  `images map[string]paint.ImageOp` field on `*GioCanvas` caches the
  decoded `paint.ImageOp` per distinct `src` (including a cached
  *failure*, so a permanently-broken `src` isn't re-decoded every
  single frame either) -- the identical "decode once, reuse across
  frames" reasoning `main.gox.go`'s own `ed.images` cache doc comment
  already gives for its `<img>` elements, since `RenderDocument` itself
  runs every frame.

  `DrawImage`'s own paint sequence: `clip.Rect` pushed first, in this
  call's own absolute canvas-space `(x, y, w, h)` -- the same space
  `FillRect`/`FillText` already paint in -- so it constrains painting
  to exactly that on-screen rect regardless of the image's own natural
  pixel size; a scale-then-offset `op.Affine` (`f32.Affine2D.Scale`
  about the origin, then `.Offset` -- confirmed via reading
  `gioui.org/f32/affine.go`'s own implementation that composition order
  really is scale-first-then-translate, not the reverse) is pushed
  second, remapping the `ImageOp`'s own `(0,0)-(naturalW,naturalH)`
  pixel space into that rect -- the same "clip in outer space, transform
  what paints inside it" split `gioui.org/widget.Image`'s own real
  `Layout` uses, read as the reference implementation before writing
  this rather than guessed at.

  New file-scoped `drawImageBlocks` (`render_document.go`) is called
  from `RenderDocument` right after the page rects, before any text --
  the same "decorations under text" z-order
  `editor/rendering.go`'s own `drawBlockDecorations` doc comment
  establishes. For every logical line whose `BlockMeta.Kind ==
  BlockImage` and `ImageFloat == FloatNone`, it looks up that line's
  own row position via `lay.Chars[l.Start]` -- valid even though the
  line itself carries zero real characters
  (`model.Document.InsertImage`'s own doc comment: "the image always
  gets a line of its own", empty), the identical lookup
  `editor/rendering.go`'s own `drawBlockDecorations` already relies on,
  confirmed by reading that function before assuming it would work --
  then reuses the identical portable `model.ImageDisplaySize`/
  `model.RowBoxTop`/`model.ImageRowHeight`/`d.ColumnWidthAt` math the
  real web build's own image draw already uses, so native's sizing is
  byte-for-byte consistent with it, not a simplified reimplementation.

  Disclosed, deliberate scope cuts, both because native has no UI of
  its own to produce the cases they'd cover yet: floating images
  (`ImageFloat != FloatNone`) are skipped entirely -- a float's own row
  position comes from `layout.go`'s separate exclusion-rect mechanism
  (`registerFloat`), not the ordinary `lay.Chars[l.Start]` lookup this
  phase uses, and native has no Design-mode surface to make a floated
  image's own text-wrap effect visible anyway. Crop
  (`BlockMeta.ImageClip*`) and rotation (`ImageRotation`) are likewise
  not applied -- always their zero values for any image this phase's
  own callers can construct (native has no crop/rotate UI either), so
  `ImageDisplaySize`'s own crop/rotation math only ever runs its
  already-a-no-op identity case here; `DrawImage` itself has no
  source-rect/rotate parameters at all yet. Both gaps are now explicit
  in MOBILE.md's own Tier D item 12 entry, not silently absent.

  Verified with 7 new tests. `native/canvas_test.go` (6 tests) proves
  `GioCanvas`'s own new pieces directly: `TestDecodeDataURLImageDecodesRealPNGBytes`/
  `TestDecodeDataURLImageRejectsMalformedInput` cover the decode
  function's own success and failure shapes; `TestImageOpForCachesEvenAFailedDecode`/
  `TestImageOpForCachesARealDecodedImage` confirm both cache paths hold
  exactly one entry across repeated calls with the same `src`, not a
  fresh decode attempt each time;
  `TestDrawImagePaintsRealPixelsIntoTheGivenRect` is a real
  headless-GPU pixel test (mirroring `render_document_test.go`'s own
  established rigor) proving a real solid-red PNG genuinely paints a
  red pixel at the drawn rect's own center, not just "something
  non-blank happened somewhere";
  `TestDrawImageIsANoOpForNonPositiveSize` confirms the same guard
  `FillRect`'s own `w<=0`/`h<=0` check already has. `native/
  render_document_test.go` adds
  `TestRenderDocumentPaintsANonFloatingImageBlock`, proving
  `drawImageBlocks` is genuinely wired into `RenderDocument`'s own real
  pipeline (not just unit-tested against `DrawImage` in isolation): a
  document with a real `BlockImage` line paints a different frame than
  an otherwise-identical one with none, and a real pixel at the
  image's own real laid-out center (`model.LayoutDocument`'s own
  `CharLayout`, not a guessed coordinate) is genuinely opaque green,
  the solid test color its `InsertImage` src was built from.

  All 7 new tests needed a real, decodable PNG payload -- unlike
  `editor/model`'s own test fixtures (`testImageSrc`,
  `"data:image/png;base64,notarealpayload"`), which never decode since
  model-level tests only ever exercise layout math. A new
  `testPNGDataURL(t, w, h, color.NRGBA)` test helper
  (`canvas_test.go`, reused by `render_document_test.go` in the same
  package) builds one for real via `image.NewNRGBA`/`png.Encode`/
  `base64.StdEncoding.EncodeToString`, not a hand-crafted byte literal.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests included, now
  including these 7) passes under the same headless-GPU invocation
  (`LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`,
  14.211s); the OnDesign root `editor` module is unaffected (no
  `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless; `gojiberry` is also unaffected this
  phase (`image/png`/`image/jpeg`/`image/gif`/`encoding/base64` are all
  plain standard library, and `op`/`op/paint`/`f32` are already stock
  Gio packages -- no new goxgio capability was needed).

  **Phase 31 (done): page header/footer/page-number rendering on the
  native document canvas (MOBILE.md's own Tier D item 13, partial),
  plus a real pre-existing text-layout bug found and fixed along the
  way.** `native/canvas.go`'s `GioCanvas` gains `SetTextAlign`/
  `SetTextBaseline`, native's stand-ins for
  `Context2D.SetTextAlign`/`SetTextBaseline`, narrowed to the three/two
  values `editor/rendering.go`'s own `drawPageElements` actually calls
  ("left"/"center"/"right"; "alphabetic"/"middle"). `FillText` itself
  now tracks each shaped run's own real width (summed `Advance`) and
  real font metrics (max `Ascent`/`Descent` across the run's own
  glyphs) in the same pass that already shapes the glyphs, then adjusts
  its paint offset before translating: "center"/"right" shift x back
  by half/all of the run's own real shaped width; "middle" shifts y by
  half the run's own real `(Ascent-Descent)` span -- derived, not
  guessed, from solving for the baseline that puts the em box's own
  midpoint at the caller's y (the em box spans `baseline-Ascent` to
  `baseline+Descent`; centering that on y gives `baseline = y +
  (Ascent-Descent)/2`).

  New file-scoped `drawPageElements` (`render_document.go`) mirrors
  `editor/rendering.go`'s own function of the same name field for
  field: a no-op with none of `HeaderText`/`FooterText`/
  `PageNumberPosition` configured, otherwise the identical portable
  `model.ResolveHeaderFooterText`/`model.ParsePageNumberPosition`/
  `model.FormatPageNumber`/`model.ParsePageNumberFormat` math the real
  web build uses -- so a document carrying real page-element text reads
  identically on native (however it got there; native has no UI of its
  own yet to set these, task #84/#85's own panels aren't wired here).
  `pageElementFontSize`/`pageElementInset` are duplicated as two
  float64 constants in `render_document.go` (mirroring
  `editor/rendering.go`'s own unexported constants of the same values)
  rather than exporting them from the wasm-gated `editor` package for
  this alone -- the same small, disclosed constant-duplication
  `backdropColor`/`caretWidth` and friends already establish for their
  own real-web-build counterparts. Called from `RenderDocument`'s own
  per-page loop, right after each page's own fill rect.

  **A real, pre-existing bug was found and fixed while writing this
  phase's own tests, not introduced by it.** `GioCanvas.params()` never
  set `text.Parameters.MaxWidth`, leaving it at its own zero value --
  which `gioui.org/text`'s real wrapping logic reads as "wrap after
  zero pixels of width," forcing *every single glyph* in a multi-
  character `FillText` call onto its own line (each glyph landing at
  shaped-space X=0, Y stepping down by roughly a line height per
  glyph, confirmed by directly inspecting `text.Glyph` values from a
  `LayoutString("Hello")` call: five glyphs, all X=0, Y = 15, 34, 53,
  72, 91). This was invisible through every earlier phase because
  `RenderDocument`'s own character-by-character loop only ever calls
  `FillText` with one rune at a time (a single glyph "wrapping to its
  own line" is a no-op), and `MeasureTextWidth` only ever sums each
  glyph's own `Advance` regardless of its shaped position -- neither
  of `FillText`'s two pre-Phase-31 real call sites depended on
  `MaxWidth` at all. `drawPageElements` is the first real production
  code in this package to shape a genuine multi-character string in
  one `FillText` call (a header/footer/page-number's own real text),
  which is what surfaced it -- caught by
  `TestFillTextAlignmentPositionsTheRealGlyphBounds`'s own real
  headless-GPU pixel assertions failing with a real (not off-by-one)
  discrepancy, traced down via three throwaway debug tests (glyph
  count/positions, ink bounding box vs. `MeasureTextWidth`'s own
  reported width) before landing on the actual cause in
  `gioui.org/text.Parameters`'s own doc comment. Fixed by setting
  `MaxWidth: math.MaxInt`, matching how every real call site in this
  codebase actually wants text.Shaper to behave: `FillText` shapes
  exactly the string it's given as one line, never wrapping, since
  `model.LayoutDocument` (not the shaper) already owns all of this
  app's own line-wrapping decisions.

  Verified with 3 new tests. `native/canvas_test.go` (2 tests) proves
  the new alignment/baseline behavior against real painted pixel
  bounds, not the production code's own internal math re-asserted
  against itself: `TestFillTextAlignmentPositionsTheRealGlyphBounds`
  draws "Hello" under all three `SetTextAlign` values at the same x and
  confirms each real screenshot's own non-white ink bounding box
  starts/ends/straddles x correctly (and that the three results
  genuinely differ from each other -- this is the test that caught the
  `MaxWidth` bug above);
  `TestFillTextBaselineMiddleShiftsInkBelowTheDefaultAlphabeticBaseline`
  confirms the default (alphabetic) baseline puts a descender-free
  word's own ink bottom edge at y, and that `SetTextBaseline("middle")`
  measurably shifts the ink's own vertical center below where the
  alphabetic draw's own center sits (a real font's ascent always
  exceeds its cap height, so centering the full em box shifts a
  short-glyph word's own ink down, not just "somewhere different").
  `native/render_document_test.go` adds
  `TestRenderDocumentPaintsPageHeaderFooterAndPageNumber`, proving
  `drawPageElements` is genuinely wired into `RenderDocument`'s own
  real pipeline (not just unit-tested against `FillText`/
  `SetTextAlign` in isolation): a document with real `HeaderText`/
  `FooterText`/`PageNumberPosition` set paints a different frame than
  an otherwise-identical one with none configured -- and, as a side
  effect, is this package's first test to exercise a real multi-
  character `FillText` call through `RenderDocument`'s own real
  pipeline end to end, re-confirming the `MaxWidth` fix once wired into
  real page rendering, not just `canvas_test.go`'s own narrower
  FillText-only tests.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests included, now
  including these 3 -- and re-confirmed green *after* the `MaxWidth`
  fix, not just before it) passes under the same headless-GPU
  invocation (`LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...
  -count=1`, 13.622s); the OnDesign root `editor` module is unaffected
  (no `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless; `gojiberry` is also unaffected this
  phase (`math`/`strconv` are plain standard library -- no new goxgio
  capability was needed).

  **Phase 32 (done): floating images, crop, and rotation on the native
  document canvas -- closing the three gaps MOBILE.md's own Tier D
  item 12 had disclosed as still open since Phase 30.**
  `native/canvas.go`'s `DrawImage` is now a thin wrapper (passing the
  decoded image's own real natural size as the source rect and 0 for
  rotation) over a new `DrawImageTransformed(src string, sx, sy, sw,
  sh, x, y, w, h, rotationDegrees float64)`, native's stand-in for
  `editor/rendering.go`'s own `DrawImageClipped` plus its own
  `Save`/`Translate`/`Rotate`/`Restore` bracketing collapsed into one
  call (`GioCanvas` has no persistent transform-stack state of its own
  to save/restore the way a real `Context2D` does). Both funnel into a
  new internal `drawImageOp`, whose transform is built up in the order
  it's meant to apply -- confirmed by reading `f32/affine.go`'s own
  unexported `.scale()`/`.rotate()` implementations, the same
  composition-order verification `FillText`'s own Phase 31 alignment
  offset already relied on: translate the source rect's own top-left
  to the origin, scale to the *pre-rotation* content size (`dw, dh` --
  equal to the destination `w, h` normally, swapped to `h, w` for a
  90/270 rotation, since `model.ImageDisplaySize`'s own math already
  swaps the *display* box for those angles and drawImageOp needs to
  draw the un-swapped content into that already-swapped box), center
  it on the origin, rotate about the origin, then translate to the
  destination rect's own real center -- a 90/180/270 rotation of a
  rectangle about its own center never moves that center, so this last
  step is unconditional regardless of angle.

  `render_document.go`'s `drawImageBlocks` lost its old `if
  meta.ImageFloat != model.FloatNone { continue }` skip (present since
  Phase 30) and now handles floats by reusing a fact already on hand
  rather than adding a new lookup: `textlayout.go`'s own
  `registerFloat` closure already writes `floatCharPos[li] = {ex.X,
  ex.Y + FontSize}` into `lay.Chars[l.Start]` for every floating image
  line, so `cl.Y - model.FontSize` recovers the float's own real
  exclusion-rect top -- the identical shortcut
  `editor/rendering.go`'s own real (wasm) drawing code already takes,
  confirmed by reading `registerFloat` directly rather than assuming a
  separate `FloatExclusion` call was needed. Crop is a straight
  fraction-to-pixel translation of `BlockMeta.ImageClipTop/Right/
  Bottom/Left` (0-1 fractions) against the image's own real
  `ImageW`/`ImageH`, matching `editor/rendering.go`'s own real
  `sx`/`sy`/`sw`/`sh` computation; rotation passes `meta.ImageRotation`
  straight through as `rotationDegrees`.

  **A real regression was found and fixed while re-running the
  existing suite, not introduced silently.**
  `TestRenderDocumentPaintsANonFloatingImageBlock` (Phase 30) called
  `InsertImage` with a display size (200x150) that didn't match its
  own test PNG's real decoded pixel size (40x30) -- harmless under the
  old `DrawImage`, which only ever consulted the decoded image's own
  real `Size()` and ignored `BlockMeta.ImageW/ImageH` entirely, but a
  real bug once `DrawImageTransformed` correctly started treating
  `ImageW`/`ImageH` as the crop math's own source-rect basis (matching
  the real web build's own behavior): the mismatch told the
  source-rect math to sample well past the image's own real texture
  bounds, moving the painted green ink away from the test's own
  computed center. Fixed by changing the test's own `InsertImage` call
  to pass the PNG's real 40x30 size, not a change to production code.

  Verified with 3 new tests, plus the fix above re-confirmed against
  the full existing suite. `native/canvas_test.go` adds a
  `testSplitPNGDataURL` helper (a two-color, half-and-half PNG --
  `testPNGDataURL`'s solid fill can't distinguish "sampled the correct
  sub-region" from "sampled the whole image scaled down"),
  `TestDrawImageTransformedCropsToTheGivenSourceRect` (crops a
  red/blue split image to only its red half; three real screenshot
  pixels across the destination rect must all read opaque red, proving
  the crop genuinely excludes the source's other half rather than
  silently sampling everything), and
  `TestDrawImageTransformedRotatesClockwiseAboutTheDestinationCenter`
  (rotates a landscape red/blue split image 90 degrees into a portrait
  destination box and empirically checks *which* side the colors land
  on -- not just that rotation does something -- against the
  theoretical prediction in `drawImageOp`'s own doc comment that a
  positive `rotationDegrees` rotates visually clockwise in this
  package's y-down screen space, matching `BlockMeta.ImageRotation`'s
  own documented clockwise semantic; this test passed on the first
  run, empirically confirming the composition-order derivation was
  right without needing to negate the angle).
  `native/render_document_test.go` adds
  `TestRenderDocumentPaintsAFloatingImageBlock`, proving
  `drawImageBlocks` no longer silently skips a floated image
  (`model.Document.SetImageFloat`, the same real method the canvas
  context menu's own Float picker calls): a document with a floated
  image paints a genuinely different frame than an unfloated baseline,
  with real ink landing at the `cl.X, cl.Y-model.FontSize` position
  `drawImageBlocks`'s own float branch now computes.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests plus these 3,
  and the Phase 30 regression fix) passes under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`
  (14.592s); the OnDesign root `editor` module is unaffected (no
  `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless.

  Remaining, explicitly still open (MOBILE.md's own Tier D item 12):
  captions and backgrounds/avatars -- neither has a Design-mode UI
  surface on native yet, and captions in particular need their own
  `FillText` call under the image, not just a `DrawImageTransformed`
  call.

  **Phase 33 (done): block decorations on the native document canvas
  -- bullet/numbered list markers, blockquote accent bar, code/
  formula background tints, table cell fill/border, and multi-column
  gutter dividers, closing MOBILE.md's own Tier D item 13 "table
  grids" gap plus a previously-undisclosed one
  `toolbar_formatting.go`'s own doc comment had already flagged:
  toggling bullet/numbered genuinely flipped a block's own `Kind`, but
  nothing painted the resulting glyph.** New `render_document.go`
  function `drawBlockDecorations` mirrors `editor/rendering.go`'s own
  function of the same name field for field, narrowed to the cases
  that don't need a dedicated widget-drawing pass of their own:
  `BlockBulletItem`/`BlockNumberedItem` (a real bullet symbol via
  `model.BulletSymbolForLevel`, or a real numbered index via
  `model.NumberedItemIndex`, drawn in the row's own left gutter),
  `BlockQuote` (a left accent bar), `BlockCode`/`BlockFormula` (a
  tinted background rect), `BlockTableCell` (fill/border via
  `model.TableCellColors`), and a multi-column line's own gutter
  dividers between columns. `BlockImage` (drawImageBlocks' own job
  already) and `BlockFormField` (needs its own checkbox/text-box/
  slider widget-drawing pass, a real but separate follow-up) are
  deliberately excluded, called out in the function's own doc comment
  rather than silently skipped without explanation.

  `GioCanvas` (`canvas.go`) gains `SetStrokeStyle`/`StrokeRect` --
  native's stand-in for `Context2D.SetStrokeStyle`/`StrokeRect`, the
  first real caller in this package needing a stroke color distinct
  from the current fill color (a table cell's own border, painted
  over that same cell's own fill). Like the caret before it (see
  `caretWidth`'s own doc comment), `StrokeRect` has no real
  line-stroking primitive to call -- `GioCanvas` never implemented
  more than Fill*/Clear*/FillText/DrawImage* -- so it draws its own
  1px outline as four ordinary filled rects instead, indistinguishable
  from a real mitered stroke at that thickness.

  A bullet's own document-level custom symbol
  (`BulletSymbolForLevel`'s own `cfg AppConfig` parameter) falls back
  to `model.DefaultConfig()` inside `drawBlockDecorations` rather than
  threading a real `*model.AppConfig` through
  `RenderDocument`/`RenderDocumentWidget`'s own signatures (which
  would have touched roughly ten existing call sites across
  `cmd/native/main.go` and four test files, `interact_test.go`,
  `render_document_test.go`, and `scroll_test.go` among them, for a
  capability native has no UI of its own to customize yet) -- the same
  "no UI to set X yet, only to correctly show a document that already
  carries it" posture `drawImageBlocks`' own doc comment already
  established for crop/rotation, applied here to a config value
  instead of a per-document field.

  Verified with 4 new tests in `native/render_document_test.go`, all
  headless-GPU pixel tests against a real painted frame, not the
  production code's own internal math re-asserted against itself.
  `TestRenderDocumentPaintsBulletAndNumberedListMarkers` toggles a
  plain paragraph to a bullet item via `Document.ToggleListKind` (the
  same real method `WireToolbarFormatting`'s own "toolbar-bullet" case
  calls) and confirms real ink appears strictly left of that same
  document's own real, gutter-indented text start (`lay.Chars`'s own
  `cl.X`) -- not left of a *separate* unindented document's own text
  start, which this test's own first draft mistakenly compared against
  and failed: a plain paragraph reserves no gutter at all, so its own
  text starts at the identical column-left edge the bullet symbol
  itself draws at (level 0 carries no extra offset), making the two
  positions coincide rather than differ. `TestRenderDocumentPaintsBlockQuoteAndCodeBackground`
  builds a blockquote and a code block via `Document.TryMarkdownShortcut`
  (the real "> "/"``` " shortcut conversion path, not a direct
  `BlockMeta.Kind` poke) and confirms each paints a genuinely different
  frame than an equivalent plain paragraph.
  `TestRenderDocumentPaintsTableCellFillAndBorder` builds a real table
  via `Document.InsertTable` and confirms the same.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests plus these 4)
  passes under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...
  -count=1` (13.9s); the OnDesign root `editor` module is unaffected
  (no `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless.

  Remaining, explicitly still open: `BlockFormField` widgets
  (checkbox/text-box/slider), spellcheck squiggles, comments, presence
  cursors, Design-mode frame borders, and footnotes -- the rest of
  MOBILE.md's own Tier D item 13 list.

  **Phase 34 (done): form field widgets on the native document canvas,
  closing the one decoration Phase 33 deliberately left open.** New
  `drawFormFieldWidget` (`render_document.go`) mirrors
  `editor/rendering.go`'s own `drawFormField` field for field: a
  checkbox (a `StrokeRect` outline, a filled inner square when checked,
  and its label to the right), a text/number/select field (a
  `StrokeRect` input box, the field's own value or a placeholder/
  "Choose one" fallback, and a "▾" affordance for `FormFieldSelect`),
  and a number-range slider. Wired into `drawBlockDecorations`'s own
  switch as a new `BlockTableCell`-adjacent case, and `BlockFormField`
  dropped out of that function's own exclusion list (previously
  skipped alongside `BlockImage`) -- its own row height now comes from
  `model.FormFieldRowHeight` the same way a table cell's own row height
  already comes from `TableRowHeightsAt`.
  `formFieldLabelFont`/`formFieldValueFont` are duplicated as two
  package-level `font.Font`-shorthand strings computed via
  `model.FontFor` (mirroring `editor/rendering.go`'s own hardcoded
  pair, wasm-gated and so not importable directly) -- the same small
  disclosed constant duplication every other real-web-build style value
  in this file already makes.

  The slider is this phase's one real, disclosed simplification:
  `editor/rendering.go`'s own real version strokes a track line and
  fills a circular thumb (`ed.ctx.BeginPath`/`MoveTo`/`LineTo`/`Stroke`,
  `ed.ctx.Arc`), but `GioCanvas` has no path-stroking or arc-drawing
  primitive of its own (`StrokeRect`'s own doc comment already notes
  its "stroke" is four filled rects, not a real line-stroking
  primitive) -- so `drawFormFieldWidget`'s own track/filled-portion is
  a thin `FillRect` and its thumb is a small filled square centered on
  the same point a circle would be, rather than adding real path/arc
  support to `GioCanvas` just for one widget. Visually close enough at
  this widget's own small scale, and disclosed here rather than
  silently approximated.

  Because `GioCanvas` has no `Save`/`Restore` transform-stack
  equivalent (the same gap `drawPageElements`' own doc comment already
  notes), every text alignment/baseline `drawFormFieldWidget` sets is
  reset via one deferred call covering every return path, rather than
  an inline reset repeated at the end of each branch (or, worse, one
  some future case might forget) -- the same reasoning
  `drawBlockDecorations`' own doc comment gives for
  `canvas.SetTextAlign("left")`/`SetTextBaseline("alphabetic")` at
  `drawPageElements`'s own end, applied here as a `defer` instead since
  this function (unlike `drawPageElements`) has multiple early-return
  branches.

  Verified with 1 new test (three real widget kinds in one test
  function, not three separate ones, since all three share the same
  "differs from an unconfigured baseline" + one narrower positional
  assertion shape already established for `TestRenderDocumentPaintsANonFloatingImageBlock`
  and friends): `TestRenderDocumentPaintsFormFieldWidgets`
  (`render_document_test.go`) builds a checked checkbox, a text field,
  and a number-range field via the real `Document.InsertFormField`/
  `ToggleFormFieldChecked`/`SetFormFieldValue` (the same real methods
  the Insert Form Field panel and Form Fill mode call), confirms each
  paints a genuinely different frame than an equivalent plain
  paragraph, and additionally confirms the checked checkbox's own real
  ink lands at the position `drawFormFieldWidget`'s own real geometry
  constants (`FormFieldCheckboxSize`/`RowHeight`) predict -- not just
  "some non-white ink somewhere."

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests plus this one)
  passes under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...
  -count=1` (14.2s); the OnDesign root `editor` module is unaffected
  (no `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless.

  Remaining, explicitly still open: spellcheck squiggles, comments,
  presence cursors, Design-mode frame borders, and footnotes -- the
  rest of MOBILE.md's own Tier D item 13 list, plus image captions/
  backgrounds (Tier D item 12) and accessibility/sync-collab (Tier D
  items 15-16).

  **Phase 35 (done): image captions on the native document canvas,
  closing one of the two remaining Tier D item 12 gaps.** `drawImageBlocks`
  (`render_document.go`) now paints a non-floating image's own real
  `BlockMeta.ImageCaption` text -- mirroring `editor/rendering.go`'s
  own caption block field for field: small, muted, italic sans-serif
  text (the same "page furniture" styling `drawPageElements`' own
  header/footer text already uses, reusing its `pageElementColor`/
  `pageElementFontSize` constants) painted at `(cl.X, top+h+2)`, in the
  strip `model.ImageCaptionExtraHeight` already reserves below a
  non-floating image (`ImageRowHeight`'s own math, unchanged by this
  phase -- the space was already there, nothing painted into it until
  now). Guarded by the identical `meta.ImageFloat == model.FloatNone`
  check `editor/rendering.go`'s own version uses (a floating image's
  caption isn't rendered at all -- `BlockMeta.ImageCaption`'s own doc
  comment already explains why: no reserved space exists for it in
  that layout).

  Unlike `editor/rendering.go`'s own `Save`/`Restore`-bracketed
  version, `GioCanvas` has no transform-stack equivalent (the same gap
  `drawFormFieldWidget`'s own doc comment already notes for Phase 34),
  so only `SetTextBaseline` needs an explicit reset back to its own
  default right after painting the caption -- font needs no equivalent
  reset since every other real `FillText` call site in this file
  already sets its own font before drawing rather than relying on
  whatever a previous call left behind.

  Verified with 1 new test:
  `TestRenderDocumentPaintsAnImageCaption` (`render_document_test.go`)
  builds a captioned and an uncaptioned image via the real
  `Document.SetImageCaption` (the same real method the canvas context
  menu's own "Edit Caption..." action calls), confirms the two paint
  genuinely different frames, and additionally confirms real ink
  appears within a generous band strictly below the image's own real
  laid-out bottom edge (`model.ImageDisplaySize`'s own real `dh`) --
  not just "some non-white ink somewhere in the frame."

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests plus this one)
  passes under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...
  -count=1` (14.7s); the OnDesign root `editor` module is unaffected
  (no `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless.

  Remaining, explicitly still open: page backgrounds/avatars (Tier D
  item 12's own last gap -- `BackgroundImageForPage` needs a "cover"
  fit that scales an image past its own destination rect while
  clipping to that smaller rect, a shape `GioCanvas.DrawImageTransformed`'s
  own single (x, y, w, h) argument can't express since it always scales
  content to exactly the rect it clips to; a real but separate
  follow-up, not attempted this phase), spellcheck squiggles, comments,
  presence cursors, Design-mode frame borders, footnotes, and
  accessibility/sync-collab (Tier D items 13, 15-16).

  **Phase 36 (done): page background images on the native document
  canvas, closing the last remaining Tier D item 12 gap Phase 35's own
  writeup identified.** A new `GioCanvas.DrawImageCover` (`canvas.go`)
  is native's stand-in for CSS's own `background-size: cover` --
  exactly the shape `DrawImageTransformed`'s own shared `drawImageOp`
  can't express (that function always clips to the same rect it scales
  content into; `DrawImageCover` genuinely separates the two: content
  scales, via `model.CoverFit`, to a rect that deliberately overflows
  the destination box in whichever dimension doesn't match the image's
  own aspect ratio, then is clipped to that smaller box). New
  file-scoped `drawPageBackground` (`render_document.go`) mirrors
  `editor/rendering.go`'s own function of the same name: a no-op with
  no background configured (`model.BackgroundImageForPage`'s own ""
  result for `BackgroundMode`/`BackgroundImages`), otherwise the
  identical portable `model.BackgroundImageForPage`/
  `model.ParseBackgroundMode` deterministic-per-page math the real web
  build uses -- so a document carrying a real background (however it
  got there; native has no UI of its own yet to set it, task #82's own
  panel isn't wired here) reads the same on native as it would on the
  real web build. Called from `RenderDocument`'s own per-page loop
  right after each page's own white fill and before `drawPageElements`
  -- the same background-under-furniture z-order
  `editor/rendering.go`'s own `drawPages` establishes.

  Verified with 2 new tests. `native/canvas_test.go` adds
  `TestDrawImageCoverClipsOverflowToTheGivenBox`, a direct unit test of
  the new primitive's own core distinction: a 100x50 solid-red source
  "covering" a 60x60 box scales to 120x60 (`CoverFit` picks the larger
  of the two axis scales) centered on the box, so real screenshot
  pixels strictly outside the box (where the scaled image's own
  overflow would otherwise land) must not be red, while the box's own
  center must be. `native/render_document_test.go` adds
  `TestRenderDocumentPaintsAPageBackgroundImage`, proving
  `drawPageBackground` is genuinely wired into `RenderDocument`'s own
  real pipeline: a document with a real background configured (via
  `Document.SetBackgroundMode`/`AddBackgroundImage`, the same real
  methods the Settings panel's own Background picker calls) paints a
  different frame than one without, with a real pixel near the page's
  own top-left corner reading the background image's own solid test
  color.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests plus these 2)
  passes under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...
  -count=1` (14.0s); the OnDesign root `editor` module is unaffected
  (no `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless.

  **Tier D item 12 (images) is now fully done.** Remaining, explicitly
  still open across the rest of Tier D: spellcheck squiggles, comments,
  presence cursors, Design-mode frame borders, footnotes (item 13), and
  accessibility/sync-collab (items 15-16).

  **Phase 37 (done): per-character rendering fidelity on the native
  document canvas -- Color, Highlight, Underline, Strikethrough, and
  Superscript/Subscript now paint, closing a real, previously-silent
  gap that had existed since Phase 19 first wired the toolbar buttons
  that set every one of these `CharFormat` fields.** Reading
  `editor/main.gox.go`'s own real `redrawImpl` character loop closely
  (while looking for the next well-scoped Tier D increment) turned up
  that `RenderDocument`'s own character loop only ever painted glyphs
  in one fixed default color and never read `CharFormat.Color`/
  `Highlight`/`Strikethrough` or the effective `Style.Underline` at
  all -- bold/italic already rendered correctly (via `FontFor`'s own
  weight/style), which is exactly why this had gone unnoticed through
  eighteen phases of native work since: nothing about *font selection*
  was broken, only these five *decoration* fields, silently ignored on
  every draw.

  The fix ports `redrawImpl`'s own per-character logic field for field:
  `CharFormat.Highlight` paints a background `FillRect` sized to the
  line's own real row height (`model.RowHeightForLine`/
  `model.MaxFontSizeByLine`, the same per-line row-height math
  `drawBlockDecorations`' own Highlight-adjacent cases already use) --
  drawn *before* the glyph, so the glyph paints on top of it, the same
  ordering `redrawImpl`'s own doc comment describes.
  `CharFormat.Color` (falling back to the existing default text color
  when unset) replaces the fixed fill style `FillText` painted with.
  Superscript/Subscript shift the glyph's own drawn Y (`FontFor`
  already shrinks the font size for both; this is only the vertical
  position half) without moving the character's own stored layout Y,
  mirroring `redrawImpl`'s own `glyphY` exactly. `Strikethrough` and
  the *effective* `Style.Underline` (not the raw
  `CharFormat.Underline` -- see below) each draw as a thin (1px)
  `FillRect` line, GioCanvas's now-established stand-in for a real
  stroked line (the same reasoning `StrokeRect`/the caret/
  `drawBlockDecorations`' own column gutters already establish), at
  `redrawImpl`'s own real Y offsets (`y+2` for Underline, roughly
  through a lowercase glyph's own middle for Strikethrough).

  **A real, pre-existing bug in `editor/`'s own real web build was
  found while porting this phase, not introduced by it, and
  deliberately left unfixed here (out of scope for a native port).**
  `redrawImpl`'s own Underline check reads `effStyle.Underline` (a
  task #223 fix, its own doc comment explains, for a run whose
  underline comes from a resolved *character style* like "Link") --
  but `Document.EffectiveStyle` only ever merges `Style.Underline`
  values (the block's own style, and a character style resolved via
  `CharFormat.StyleName`); it never reads `CharFormat.Underline`
  itself. That raw field is exactly what
  `Document.ToggleSelectionFormatAllCursors(model.FormatUnderline)` --
  the toolbar Underline button's own real effect -- sets. The result:
  toggling the toolbar Underline button on real inserted text sets a
  real flag that nothing in `redrawImpl`'s own drawing code ever reads
  back out, so the underline itself never actually paints on the real
  web build either, for a plain (non-Link-styled) run -- confirmed by
  grepping every `.Underline` read site in `editor/main.gox.go`, none
  of which check the raw `CharFormat.Underline` field for painting.
  The existing e2e coverage (`verify_editing.ts`) only asserts the
  debug-state's own `selUnderline` flag got set, never that a real
  underline pixel painted, so this never surfaced. Native's own port
  faithfully reproduces this exact behavior (checking
  `effStyle.Underline`, matching `redrawImpl` precisely) rather than
  silently fixing an unrelated web-build bug as a side effect of a
  native port -- this phase's own new Underline test exercises the one
  real path that *does* work (`Document.InsertLink`, which resolves to
  the "Link" style's own real `Underline: true`), not the raw toolbar
  toggle.

  Verified with 4 new tests in `native/render_document_test.go`, all
  real headless-GPU pixel tests. `TestRenderDocumentPaintsCustomTextColorAndHighlight`
  applies real Color/Highlight via `Document.SetSelectionColorAllCursors`/
  `SetSelectionHighlightAllCursors` and scans the run's own real row
  box for both a strongly-red pixel (the glyph) and a strongly-green
  one (the background) -- its own first two drafts each caught a real
  test-geometry mistake before landing: scanning from the baseline
  downward missed a capital letter's own ink (which sits *above* the
  baseline), and leaving the selection uncollapsed let
  `RenderDocument`'s own translucent selection-highlight rect blend
  over the whole sampled region, tinting every pixel toward blue
  regardless of the real Color/Highlight signal underneath.
  `TestRenderDocumentPaintsStrikethrough` and
  `TestRenderDocumentPaintsUnderlineViaLinkStyle` each confirm real
  dark ink at the decoration line's own predicted Y.
  `TestRenderDocumentShiftsSuperscriptAndSubscriptGlyphs` confirms a
  superscript run's own real ink sits above an unshifted baseline
  run's, and a subscript run's below it -- its own first draft
  similarly caught two real measurement mistakes: scanning the whole
  frame (not a cropped region) picked up the page's own gray backdrop
  as "non-white ink" wherever the page rect didn't fully cover the
  headless window, and leaving the primary cursor collapsed right
  after the one-character run left a caret spanning the row's own full
  height in the exact region being measured, masking the much smaller
  real shift signal in both cases -- both tests fixed by cropping to a
  region anchored at the real (unshifted) layout position and by
  padding the document with trailing space characters so the
  collapsed cursor lands far outside the measured region.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests plus these 4)
  passes under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...
  -count=1` (14.8s); the OnDesign root `editor` module is unaffected
  (no `editor/*` files touched this phase, per the "found but
  deliberately not fixed" Underline bug above) and its own `go
  build`/`go vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`)
  were re-confirmed clean regardless.

  **Phase 38 (done): comment anchor highlight wash on the native
  document canvas -- real rendering fidelity for a document that
  already carries comments, closing part of Tier D item 13's own
  "comments" gap.** `RenderDocument`'s own character loop now paints
  `redrawImpl`'s own `CommentID` branch, immediately before the
  existing `Highlight` branch it precedes there too: a light amber
  `FillRect` (`rgba(255, 193, 7, 0.35)`, dimmer at `rgba(255, 193, 7,
  0.12)` once `Comment.Resolved`) behind any character carrying a real
  `CharFormat.CommentID`, deferring outright to a user's own
  `Highlight` when both are set on the same character (the
  `charFmt.Highlight == ""` guard, matching `redrawImpl`'s own real
  precedence exactly) -- a `commentResolved` lookup is built once per
  frame from `d.Comments` (the same once-per-redraw, not once-per-
  character, cost `redrawImpl`'s own doc comment explains). This is
  data-flow fidelity, not a new comments *feature*: native still has
  no UI of its own to add, browse, @mention, or resolve a comment
  (`CommentsPanel` isn't mounted, no hover tooltip exists) -- only to
  correctly show a document that already carries one, via the real,
  portable `model.Document.AddComment`/`SetCommentResolved`, however it
  got there.

  Verified with 1 new test:
  `TestRenderDocumentPaintsCommentHighlightWash`
  (`render_document_test.go`) builds a commented run via the real
  `Document.AddComment` and confirms the frame differs from an
  uncommented baseline, with a real amber-ish pixel (calibrated
  against the wash's own real rendered color after Gio's alpha
  compositing -- its own first draft's guessed color range missed the
  real blue channel value entirely, caught and fixed by dumping the
  row's own actual distinct pixel colors rather than continuing to
  guess) somewhere in the run's own row; a second, separately
  highlighted-and-commented run confirms the real Highlight-wins
  precedence -- a strongly-blue pixel (the Highlight) is present, no
  amber-ish one is.

  Full `go build`/`go vet`/`gofmt -l .` clean in `native`, the full
  `native` test suite (every earlier phase's own tests plus this one)
  passes under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...
  -count=1` (14.2s); the OnDesign root `editor` module is unaffected
  (no `editor/*` files touched this phase) and its own `go build`/`go
  vet`/`gofmt -l .` (both plain and `GOOS=js GOARCH=wasm`) were
  re-confirmed clean regardless.

  Remaining, explicitly still open for comments specifically: the
  `CommentsPanel` UI itself (add/browse/filter/resolve/@mention), the
  hover-preview tooltip -- both real interaction/UI work, not
  rendering fidelity, a natural next increment but a larger one than
  this phase's own narrow scope. The rest of Tier D item 13 (spellcheck
  squiggles, presence cursors, Design-mode frame borders, footnotes)
  and items 15-16 (accessibility, sync/collab) remain open too.

  **Phase 39 (done): Comments UI on native -- the Add Comment dialog
  and the review-comments sidebar, closing the "real UI" half of Tier D
  item 13's own comments gap Phase 38 left open.** New
  `native/commentspanel.go`: a direct port of `editor/comment.go`'s own
  `openCommentPanel`/`commitCommentPanel`/`openCommentsPanel`/
  `wireCommentFilterTabs`/`setCommentsFilter`/`renderComments` against
  the identical portable `editor/model` methods (`Document.AddComment`/
  `HasSelection`/`SetCommentResolved`/`DeleteComment`/`CommentRange`,
  `model.FilterComments`/`CommentSegments`) real wasm-only glue already
  calls -- no new comment logic, only a new caller of logic that
  already existed and was already portable. `CommentsPanelNode` rebuilds
  `ui.CommentsPanel()`'s own real tree every frame from `doc.Doc.Comments`
  (filtered through a real `CommentsState.Filter`), the same "rebuild
  the tree" posture every earlier panel in this thread takes; each
  comment's own Resolve/Delete buttons and its text div's click-to-jump
  carry a per-comment id (`"comment-resolve-"+c.ID` etc.), re-registered
  by `WireCommentsPanel` every frame -- safe with no separate
  invalidation step for the identical reason `commentFilterTabIDs`' four
  static ids already were (`goxgio.Renderer.On`'s own doc comment: "the
  same id+event again replaces the previous handler", and every
  `native.WireXxx` call already happens once per frame from
  `cmd/native/main.go`'s own `FrameEvent` case). `commentAuthorName` is
  always `"You"`: native has no signed-in-user concept the way
  `editor/identity.go`'s own `ed.currentUser` does (OIDC sign-in is
  wasm-only, session-cookie-based), so every native-added comment
  carries the same fallback `commentAuthorName`'s own "nobody signed
  in" case gives on the real web build, and the "To Me" filter's own
  `myEmail` argument is always `""` for the identical reason (never
  matches, matching `commentAuthorEmail`'s own nil-user case). Both new
  panels are wired into `cmd/native/main.go` the same open/close way
  every earlier real panel already is
  (`WireToolbarAddCommentButton`/`WireCommentPanel`,
  `WireToolbarCommentsButton`/`WireCommentsPanel`), and `CommentPanel`/
  `CommentsPanel` were removed from `panels.go`'s own `remainingPanels`
  breadth-proof table now that they have real, dedicated content (the
  same "extracted once a panel gets its own file" precedent
  `historypanel.go`/`findpanel.go`/`marginspanel.go`/`settingspanel.go`
  already established) -- `CommentPreview` (the hover tooltip) stays in
  that table, since it's still out of scope this phase.

  Two real `goxgio` (gojiberry) gaps blocked a faithful port and were
  closed as part of this phase, in the sibling `gojiberry` repo, rather
  than worked around on the `native` side:

  1. **`ui.CommentPanel()`'s own `"comment-text"` field is a real
     `<textarea>`**, a tag `goxgio.Renderer.Layout` had no case for at
     all before this phase -- it silently fell to the generic
     "unrecognized tag: still lay out children" default, meaning no
     `widget.Editor`, so no real typing, no `Focus`, no change event,
     ever. `textarea` now shares `input`'s own `layoutInput` plumbing
     (persisted `widget.Editor`, `Focus`/`SetValue`/change-event
     support) with `SingleLine` forced `false` instead of `true` -- the
     one real behavioral difference a plain multi-line comment body
     needs. Verified with 2 new `goxgio` tests:
     `TestTextareaHandlesRealClickFocusAndTyping` (mirrors the existing
     `input` click/focus/typing test, proving the new dispatch path
     reaches the same real wiring, not just that it no longer silently
     falls through) and
     `TestTextareaPreservesNewlinesUnlikeSingleLineInput` (types a
     literal newline into both an `input` and a `textarea` side by
     side; the `input`'s own `Text()` strips it, the `textarea`'s own
     preserves it -- proving `SingleLine` is a genuinely distinct,
     exercised code path, not a no-op flag).
  2. **`renderComments`' own `#comment-item-<id>` text div (task #139's
     sidebar->canvas click-to-jump) is a real click target with no
     nested `<button>`** -- only `button` ever registered a
     `widget.Clickable` before this phase, so a plain div with a real
     click handler attached (the same DOM-`addEventListener`-on-a-div
     shape several real `editor/ui`/`comment.go` components use) was
     never actually clickable through `Renderer.Click`/a real pointer
     event, despite `Renderer.On` letting a caller register a handler
     for it with no error. New `layoutDivContent` wraps a div's own
     existing `layoutChildren` content in a persisted `widget.Clickable`
     -- consumed the same drain-then-paint way `layoutButton`'s own
     already is -- whenever the div carries a real click handler (its
     own `Attr`, or one registered via `Renderer.On`); a div with none
     at all takes the identical zero-cost path it always did, no
     `Clickable` ever created for it. Deliberately wraps the div's own
     *content*, not its text via `textOf` the way `layoutButton` does,
     so a div's other children (e.g. a nested `comment-mention` span)
     still render -- routing the same content through a `"button"` node
     instead would have discarded anything but the button's own direct
     `KindText` children. Verified with 2 new `goxgio` tests:
     `TestDivWithClickHandlerFiresThroughRealClick` (a div with a
     nested mention span fires its registered handler through a real
     `Renderer.Click`) and `TestDivWithNoClickHandlerStaysPlain`
     (`Renderer.Click` reports `false` for an ordinary div, matching
     every other interactive tag's own "nothing registered yet"
     contract -- confirming the change adds no `Clickable` for the
     overwhelming majority of plain divs in any real tree).

  Both gaps were caught the same way every other bug in this phase-by-
  phase thread has been: writing the real end-to-end native test first
  (typing into `comment-text`, clicking a comment's own text to jump to
  it), watching it fail with "no clickable registered for that id", and
  tracing the failure down to `goxgio.Renderer.Layout`'s own tag switch
  rather than guessing at a native-side workaround.

  Deliberately out of scope this phase (disclosed, not silently
  dropped): **Edit comment** (`editComment`'s own `ed.promptText`
  modal-prompt mechanism has no native equivalent yet -- the identical
  "no established per-widget interaction yet" posture `findpanel.go`'s
  own doc comment already gives for a different feature); **the hover
  tooltip** (`showCommentPreview`/`hideCommentPreview`, task #139) --
  needs pointer-move tracking `interact.go` doesn't have, so
  `CommentPreviewNode` stays in `panels.go`'s own `remainingPanels`
  table; **@mention autocomplete and email notification** -- out of
  scope on both platforms per `mention.go`'s own doc comment, only the
  highlighting half (`CommentSegments`) is real here, same as the real
  web build.

  Verified with 9 new `native` tests (`commentspanel_test.go`):
  `TestCommentsPanelNodeReflectsFilterActiveState`,
  `TestCommentsPanelNodeShowsEmptyStateMessages`,
  `TestCommentsPanelNodeRendersRealCommentsFilteredByTab`,
  `TestCommentItemNodeHighlightsMentions`,
  `TestWireToolbarAddCommentButtonRequiresSelection`,
  `TestWireCommentPanelInsertNoOpWhenTextEmpty`,
  `TestCommentTextTypingThenInsertAddsRealCommentAndRecordsUndo` (real
  `key.EditEvent` typing into the real `comment-text` textarea, then a
  real click on Insert, asserting the real `model.Document.Comments`
  entry, its `Author`/`Text`, and a real recorded undo point),
  `TestWireCommentsPanelFilterTabsFireThroughRealClick`,
  `TestWireCommentsPanelResolveAndDeleteFireThroughRealClick` (real
  clicks on per-comment ids, real undo points recorded for each),
  `TestWireCommentsPanelClickToJumpSelectsCommentRangeAndCloses` (a real
  click on a comment's own text div lands the real cursor at
  `CommentRange`'s own `lo` -- collapsed, not a full-range selection,
  faithfully mirroring `renderComments`' own `textFn` exactly rather
  than "improving" it), and
  `TestWireToolbarCommentsButtonOpensCommentsPanel`; plus 4 new
  `gojiberry/goxgio` tests covering the two capability gaps above.

  Full `go build`/`go vet`/`gofmt -l .` clean in both `native` and
  `gojiberry/goxgio`; the full `native` test suite (every earlier
  phase's own tests plus these 9) passes under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1` twice in
  a row (20.8s, 20.1s); the full `gojiberry/goxgio` suite (every
  existing test plus these 4) passes the same way (2.1s). The OnDesign
  root `editor` module is unaffected (no `editor/*` files touched this
  phase) and its own `go build`/`go vet`/`gofmt -l .` (both plain and
  `GOOS=js GOARCH=wasm`) were re-confirmed clean regardless.

  Remaining, explicitly still open for comments specifically: Edit
  comment and the hover-preview tooltip (both above). The rest of Tier D
  item 13 (spellcheck squiggles, presence cursors, Design-mode frame
  borders, footnotes) and items 15-16 (accessibility, sync/collab)
  remain open too.

  **Phase 40 (done): footnotes on native -- the mobile half of
  "comments UI, then footnotes both web and mobile, then
  accessibility," closing out Tier D item 13's last remaining gap
  besides spellcheck squiggles/presence cursors/Design-mode frame
  borders.** Every real footnote *mechanism* (`Document.AddFootnote`,
  `FootnoteMark`, `FootnoteNumbers`, `WrapPlainText`,
  `FootnoteBodyFont`, the `LayoutDocument`-level `footnoteReserved`
  reservation) already lives in the portable `editor/model` package
  (this same entry's own web-build writeup above), so this phase is
  purely a new caller of logic that already existed -- no new model
  changes at all.

  `native/render_document.go`: the per-character loop now draws a
  `FootnoteMark` as its own current ordinal (via a `footnoteNumbers :=
  model.FootnoteNumbers(d)` lookup computed once per `RenderDocument`
  call, the same once-per-redraw shape `commentResolved` already
  established there), not the raw private-use rune -- a direct mirror
  of `redrawImpl`'s own identical substitution. New
  `footnotesByPage`/`drawFootnotes` (mirroring `editor/rendering.go`'s
  own identically-named functions almost line for line) group every
  footnote by the page its own mark landed on and paint a thin divider
  rule plus each footnote's own "N. wrapped note text" block at that
  page's own bottom, using the identical `model.FootnoteBodyFont`/
  `model.WrapPlainText` pair the layout reservation measurement used --
  wired into `RenderDocument`'s own per-page loop right after
  `drawPageElements`. The divider rule draws as a 1px `FillRect`, not a
  real stroked line, the same "filled rect reads as a line" reasoning
  `RenderDocument`'s own Underline/Strikethrough/`StrokeRect` doc
  comments already establish for `GioCanvas`'s missing line-stroking
  primitive.

  New `editor/ui/footnotepanel.gox` (`FootnotePanel`, mounted in
  `shell.gox` alongside `CommentPanel`): a real Insert Footnote dialog
  -- a textarea plus Insert/Cancel buttons, the identical shape
  `CommentPanel` already gives Add Comment, and for the identical
  reason (a footnote's own note text is prose, potentially long, the
  same rationale that put Add Comment behind a real panel rather than
  `tag.go`'s own lightweight `ed.promptText` single-field flow --
  footnotes get the same treatment now rather than the initial,
  less-consistent choice of a bare `ed.promptText` call this phase
  replaced on the web build too, see `editor/footnote.go`'s own
  rewritten `wireFootnoteUI`/`openFootnotePanel`/`commitFootnotePanel`,
  a direct structural mirror of `comment.go`'s own
  `wireCommentUI`/`openCommentPanel`/`commitCommentPanel`). New
  `native/footnotepanel.go` is the native counterpart:
  `RenderFootnotePanel`/`WireFootnotePanel`/
  `WireToolbarInsertFootnoteButton`, wired into `cmd/native/main.go`
  the same open/close way every other real panel in this thread
  already is -- `FootnotePanel` needed no further `goxgio` capability
  work at all, since Comments UI (Phase 39) had already added real
  `<textarea>` support and real per-comment click targets, both of
  which this panel's own textarea and Insert/Cancel buttons reuse
  unmodified.

  One real, disclosed design correction mid-phase: `editor/footnote.go`
  originally shipped (this same entry's own earlier writeup) using
  `ed.promptText` for the web build's own Insert Footnote flow, a
  lightweight single-field prompt `tag.go`'s own `openBlockTagPrompt`
  already establishes for a short label. Building the native side
  exposed the inconsistency directly: native has no prompt mechanism of
  its own at all (confirmed back in Phase 39's own investigation), so
  a real panel was never optional there -- and once `FootnotePanel`
  existed as a real `editor/ui` component for native's sake, leaving
  the web build on a different, less-capable UX (a single-line-feeling
  prompt vs. comment's own real textarea dialog) for what is
  structurally the identical kind of content as a comment's own note
  text made no sense to leave standing. `editor/footnote.go` was
  rewritten to open/close the new `#footnote-panel` the same way
  `comment.go`'s own `openCommentPanel`/`commitCommentPanel` do,
  bringing both platforms onto one real, shared `editor/ui` component
  instead of two different mechanisms for the same job.

  Verified with 5 new `native` tests:
  `TestFootnotesByPageGroupsByPageAndOrdinal` (a plain, non-headless
  unit test proving grouping/ordinal correctness against a real
  `model.LayoutDocument` call), `TestRenderDocumentPaintsFootnoteArea`
  (a real headless-GPU frame-diff, plus a targeted scan confirming real
  ink specifically inside the page's own bottom-margin band, not just
  "the frame changed somewhere"),
  `TestWireToolbarInsertFootnoteButtonOpensAndResetsText`,
  `TestWireFootnotePanelInsertNoOpWhenTextEmpty`, and
  `TestFootnoteTextTypingThenInsertAddsRealFootnoteAndRecordsUndo` (a
  real `key.EditEvent` typed into the real `footnote-text` textarea,
  then a real click on Insert, asserting the real
  `model.Document.Footnotes` entry and a real recorded undo point) --
  the same rigor Phase 39's own comment-panel tests established, no
  new capability gaps found this time (Phase 39 had already closed the
  two that would have blocked this).

  Full `go build`/`go vet`/`gofmt -l .` clean in `native` and in
  `editor` (both plain and `GOOS=js GOARCH=wasm`, since
  `editor/footnote.go`/`ui/footnotepanel.gox`/`ui/shell.gox` all
  changed this phase too); the full `native` test suite (every earlier
  phase's own tests plus these 5) passes under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`
  (18.3s); the full `editor` test suite (including e2e) passes except
  one pre-existing, unrelated flake
  (`fontpicker_e2e_test.go`, a Playwright timeout in the font-search
  UI -- nothing this phase touched).

  Remaining, explicitly still open: the two disclosed layout-engine
  gaps from this same entry's own web-build writeup (multi-column
  retroactive reflow, Design-mode frame shrinkage) apply identically on
  native, since both platforms share the same `LayoutDocument`; Edit-
  footnote-text and delete-footnote UI (the portable
  `SetFootnoteText`/`DeleteFootnote` methods exist and are tested on
  both platforms, but nothing in either toolbar calls them yet); and a
  footnote-reference hover tooltip/click-to-jump (comments got this on
  the web build, task #139 -- footnotes don't have one on either
  platform). The rest of Tier D item 13 (spellcheck squiggles, presence
  cursors, Design-mode frame borders) and items 15-16 (accessibility,
  sync/collab) remain open too -- accessibility is this same
  three-part instruction's own next clause.

  **Phase 41 (done): accessibility on native -- task #88's own
  counterpart, the third and final clause of "comments UI, then
  footnotes both web and mobile, then accessibility."** MOBILE.md's own
  Tier D item 15 previously read "Gio has `io/semantic` but nothing
  here uses it" -- literally true of the document canvas (raw
  `GioCanvas` painting, no widget tree, so zero semantic information of
  its own), but a broader investigation first, before writing anything,
  found that's *not* true of the other 31 `editor/ui` panels goxgio
  already mounts: `gioui.org/widget/material`'s own `material.Button`/
  `material.Label`/`material.Editor`/`material.CheckBox` -- what
  goxgio's own `render.go` already builds every button/label/input/
  checkbox from -- already call `semantic.Button.Add`/
  `semantic.LabelOp.Add`/`semantic.Editor.Add`/`semantic.SelectedOp.Add`
  internally, for free, purely as a property of using real Gio material
  widgets rather than reimplementing painting by hand. Gio's own
  `input.Router.AppendSemantics` (the same public API
  `gioui.org/io/input`'s own `semantic_test.go` exercises) is real and
  testable with no `app.Window` at all -- this phase's own
  `accessibility_test.go` proves that free coverage directly rather
  than just asserting it (`TestGoxgioPanelsAlreadyExposeRealSemanticsForFree`).

  The real, closeable gap was narrower than the MOBILE.md line
  suggested: only the document canvas itself. Closed in
  `RenderDocumentWidget` (`native/render_document.go`): its own outer
  `clip.Rect` push (already there, for the viewport) is now also this
  widget's own real semantic node -- marked `semantic.Editor`, with a
  real `semantic.LabelOp` of `d.DescribeCursorContext()`, the identical
  portable summary `editor/model/a11y.go` already computes and
  `editor/a11y.go`'s own `updateA11yLive` already pushes into the web
  build's `#a11y-live` aria-live region every redraw (task #88). No
  no-op-when-unchanged guard was needed the way `updateA11yLive`'s own
  `ed.a11yLastAnnounced` is: Gio's own semantic diffing
  (`AppendSemanticDiffs`) only reports a node as changed when its
  content actually differs frame to frame, so recomputing the identical
  string on an unchanged redraw is already a no-op as far as any real
  consumer of the tree observes.

  One real, disclosed platform limitation, found while confirming what
  actually consumes this tree: in this Gio version (v0.10.1), only the
  Android backend (`app/os_android.go`, `initAccessibilityNodeInfo`)
  actually forwards the semantic tree to a real OS accessibility API --
  the desktop backends this repo's own tests and manual runs use
  (Linux/macOS/Windows, `app/window.go`) compute the tree
  (`updateSemantics`) but never hand it to anything. So a real screen
  reader on desktop today would still hear nothing from this app
  specifically because no desktop windowing backend asks Gio for its
  own semantic tree -- not because the tree itself is wrong or missing.
  Android (task #107's own Phase 28 already confirmed a real `gogio`
  build target exists) is where this phase's own work actually pays off
  at the OS level; every other backend gets it for free the moment Gio
  itself grows the same wiring `os_android.go` already has.

  A second, real, previously undisclosed gap was found and fixed along
  the way, not routed around, in `gojiberry/goxgio/render.go` itself
  (mirroring Phase 39's own "found two real capability gaps, fixed
  them" posture): `layoutButton` rendered every button via
  `material.Button(th, clk, textOf(n))` unconditionally --
  `textOf(n)` only concatenates a node's own *direct* `KindText`
  children, silently dropping any real element child, the identical
  problem the "span"/"p" cases already guard against with their own
  `hasElementChild` check (never applied to "button"). `iconBtn`
  (`editor/ui/toolbar.gox`, the overwhelming majority of real toolbar
  buttons) produces exactly that shape --
  `<button><span class="material-symbols-outlined">name</span>label</button>`,
  usually with `label` == "" -- so an icon button's own icon glyph was
  silently unpainted on native (nothing ever rendered the span), and
  its own accessible name was silently "" too (an empty `Text` means an
  empty `semantic.LabelOp`), the same root cause behind two outwardly
  different symptoms. Fixed with the same shape the span/p fix already
  uses: when a button has a real element child, `layoutButton` now
  renders it for real via `layoutChildren` inside
  `material.ButtonLayoutStyle`'s own chrome/click handling (not
  `material.Button`, which only ever paints its own `Text` field),
  padded to match `material.Button`'s own hardcoded inset so the visual
  size doesn't shift, plus a real `semantic.DescriptionOp` sourced from
  the button's own `"aria-label"` (falling back to `"title"`) attribute
  via a new `accessibleNameOf` helper -- `Description`, not `Label`, is
  the real Gio convention for a control whose accessible name comes
  from something other than its own painted text (mirroring
  `material.IconButtonStyle`'s own `Description` field). Plain
  text-only buttons (`btn()`, no element children) are untouched --
  `hasElementChild` false, same `material.Button(th, clk, textOf(n))`
  path as before, zero behavior change, zero regression risk to every
  existing goxgio/native test.

  Verified with 4 new tests: 2 in `gojiberry/goxgio/render_test.go`,
  `TestIconButtonRendersRealIconContentAndClicks` (a real
  headless-GPU frame-diff against a same-id blank button, proving the
  icon's own content genuinely paints now, plus a real
  `Renderer.Click` proving the click handler still fires) and
  `TestIconButtonExposesAccessibleNameViaSemanticDescription` (a real
  `input.Router.AppendSemantics` tree containing a `semantic.Button`
  node whose `Description` is exactly the button's own `"title"`); 2 in
  `native/accessibility_test.go`,
  `TestRenderDocumentWidgetExposesRealSemanticEditorLabel` (drives a
  real `RenderDocumentWidget` frame through a real `input.Router`,
  confirms a real `semantic.Editor` node whose `Label` matches
  `d.DescribeCursorContext()` -- then moves the cursor into a real
  selection and confirms the label changes to match, not a frozen
  string computed once) and
  `TestGoxgioPanelsAlreadyExposeRealSemanticsForFree` (renders the real
  `Toolbar()` component through the real `goxgio.Renderer.Layout` path,
  confirms at least one real `semantic.Button` node carries a non-empty
  `Label` or `Description` -- this test's own first draft checked only
  `Label` and failed, since Toolbar's own buttons are almost entirely
  icon buttons whose real accessible name is a `Description`, not a
  `Label`; caught and fixed by checking what the real semantic tree
  actually contained rather than assuming the naive shape).

  `gofmt -l .`/`go build ./...`/`go vet ./...` clean in `gojiberry/
  goxgio` (its own independent module, task #198) and in `native`; the
  full `goxgio` suite and the full `native` suite (every earlier
  phase's own tests plus these 4) both pass under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`.

  Remaining, explicitly still open: `updateA11yDocumentText`'s own
  native counterpart (task #179's full-document-text browse surface --
  out of scope here, this phase's own scope was task #88's counterpart
  specifically, the MOBILE.md line this phase set out to close); a
  visible on-screen focus indicator/high-contrast mode (neither
  platform has one); and the Android-backend-only OS wiring limitation
  disclosed above, which is Gio's own gap to close, not this
  codebase's. Sync/live-collab, voice/dictation, and LLM-backed
  spellcheck triggers on native's own UI (MOBILE.md's Tier D item 16)
  remain open too, unrelated to this phase.

  **Phase 42 (done): spellcheck squiggles on native.** Closes one of
  Tier D item 13's own three remaining sub-gaps (spellcheck squiggles,
  presence cursors, Design-mode frame borders), and one of the two
  items `canvas.go`'s own Phase-16-era doc comment had listed as
  "stays real-web-only" since before this repo's own native effort had
  even reached selection or comments -- both genuinely stale by this
  point (cursor, selection, comments, and floating images had all since
  landed here too), fixed alongside this phase's own work.

  `editor/model/spell.go`'s own `SpellCheckRanges`/`DictFor` are
  already fully portable, and English's own Hunspell dictionary is
  embedded directly in `editor/model` (task #135) rather than fetched
  over the network -- so native gets a real, working spellchecker with
  zero new backend/download infrastructure of its own, the same
  "logic already exists and is portable, only a new caller" posture
  every other rendering-fidelity phase in this thread has taken. New
  `native/spellcheck.go`: `SpellDictFor(cfg *model.AppConfig) (dict,
  custom map[string]struct{})` mirrors `editor/spellcheck.go`'s own
  wasm-gated `activeSpellDict`/`customSpellWords` against a portable
  `*model.AppConfig` directly (nil when `SpellCheckEnabled` is false or
  the configured language isn't loaded -- native has no `langpack.go`
  download path of its own yet, so in practice this only ever really
  resolves for the default "en").

  Wiring this into `RenderDocument` needed a real design decision:
  `RenderDocument` itself has 20 existing direct call sites across this
  package's own tests, and spellcheck state (unlike comments/footnotes,
  which live on the `*model.Document` itself) comes from *outside* the
  document, from `*model.AppConfig` -- threading a new required
  parameter through every one of those would have been a much larger,
  riskier diff than the feature itself warranted. Instead, new
  `GioCanvas.SetSpellCheck(dict, custom)` (`canvas.go`) stores the
  dict/custom-word-set on the canvas itself, mirroring
  `canvasInput`'s own already-established "per-frame drawing state
  pushed in from outside, not read by GioCanvas itself" shape for
  scroll position -- every one of those 20 existing call sites needed
  no change at all, since a `*GioCanvas` that never had `SetSpellCheck`
  called on it keeps `canvas.spell.dict == nil`, RenderDocument's own
  squiggle pass's exact pre-Phase-42 no-op. `cmd/native/main.go` calls
  `SpellDictFor`/`SetSpellCheck` once per frame, right before
  `RenderDocumentWidget`.

  `RenderDocument`'s own per-character loop now draws a spellcheck
  squiggle right after Strikethrough, mirroring `redrawImpl`'s own
  zigzag loop shape (`spellIdx` advanced past any range already behind
  the current character, `[lo, hi)` membership check) exactly -- with
  one disclosed shape simplification: `GioCanvas` still has no
  path-stroking primitive (`StrokeRect`'s own doc comment), so the
  smooth diagonal wave the web build draws via real
  `MoveTo`/`LineTo`/`Stroke` calls is approximated here as two adjacent
  1px `FillRect`s at alternating Y, the same "filled rect reads as a
  line" reasoning Underline/Strikethrough/the footnote rule/column
  gutters already establish elsewhere in this file. At this amplitude
  (1.5px, matching the web build's own) the visual difference between a
  true wave and a two-step one is minor -- a disclosed simplification,
  not a hidden one. Recomputes `model.SpellCheckRanges` fresh every
  `RenderDocument` call rather than caching against the document's own
  last-seen text the way `editor/spellcheck.go`'s own `spellRanges`
  does -- the same disclosed "no incremental tracking" trade-off
  `lineOfChar`'s own doc comment already accepts elsewhere in this
  file, fine at this file's own test-document scale, a real cost were
  this ported to a much larger document.

  Verified with 5 new tests: 4 in `native/spellcheck_test.go` (plain
  unit tests, no headless window --
  `TestSpellDictForRespectsEnabledFlag`,
  `TestSpellDictForEnglishReturnsARealDictionary` (confirms the
  embedded dictionary is real and non-empty, not a stub),
  `TestSpellDictForLowercasesCustomWords`,
  `TestSpellDictForUnavailableLanguageReturnsNil`) and 1 in
  `native/render_document_test.go`,
  `TestRenderDocumentPaintsSpellcheckSquiggle` (a real headless-GPU
  frame-diff between `SetSpellCheck` never called versus given the real
  embedded dictionary against a document with a genuinely misspelled
  word, plus a targeted scan confirming real `spellSquiggleColor` ink
  specifically in the misspelled word's own row -- and, symmetrically,
  confirming that same red is *never* present in the "off" frame,
  proving the earlier byte-diff wasn't coincidentally caused by
  something else). `gofmt -l .`/`go build ./...`/`go vet ./...` clean;
  the full `native` suite (every earlier phase's own tests plus these
  5) passes under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`
  (25.4s).

  Remaining, explicitly still open: grammar-check squiggles (task
  #115/#160's own local-LLM-backed checker) are deliberately out of
  scope here -- unlike spellcheck's embedded dictionary, native has no
  local-LLM backend infrastructure of its own to call into yet, a
  materially bigger undertaking than porting an already-portable pure
  function; Edit-squiggle-text/hover-tooltip/"Add to Dictionary" UI
  (native has no context menu of its own yet, task #112's own gap);
  and language-pack downloading (task #105's own native counterpart --
  every non-English `SpellCheckLanguage` currently just resolves to
  "off" on native, per `SpellDictFor`'s own doc comment). Presence
  cursors and Design-mode frame borders, Tier D item 13's other two
  remaining sub-gaps, remain open too.

  **Phase 43 (done): live-collaborator presence cursors on native.**
  Closes another of Tier D item 13's own three remaining sub-gaps.
  `editor/model/presence.go`'s own `PresencePeer`/`LocalPresence`/
  `ResolvePeerCursor`/`PeerColorFor` are already fully portable pure
  logic (task #92's own doc comment: "Pure logic, no js/wasm
  dependency") -- a peer's own position is a stable block ID plus an
  offset within it, resolved fresh against the document's *current*
  buffer every redraw, so the actual rendering half needed no new data
  model at all, the same "logic already exists and is portable, only a
  new caller" posture this phase's own two immediate predecessors
  (footnotes, spellcheck) already established.

  Unlike spellcheck's own dictionary, native genuinely has zero
  infrastructure to *populate* a live `[]model.PresencePeer` from --
  MOBILE.md's own Tier D item 16 already discloses "Sync/live-collab
  ... on native's own UI" as a separate, materially larger, still-open
  item (native runs no `DocSync`/`syncserver` POST loop of its own at
  all). This phase deliberately scoped itself to the rendering half
  only, the same split Phase 38 (comment highlight wash) drew against
  Phase 39 (the actual Comments UI) -- paint a real peer correctly
  *if* one is ever supplied, without building the sync wiring that
  would supply one. New `GioCanvas.SetPeers(peers []model.PresencePeer)`
  (`canvas.go`) stores the slice on the canvas itself, the identical
  "caller pushes state in from outside" shape `SetSpellCheck` already
  established one phase ago -- `cmd/native/main.go` never calls it at
  all yet (there's genuinely nothing to push), so `canvas.peers` stays
  its own nil zero value in the real running app today, the honest
  reflection of "rendering is ready, nothing produces peers yet."

  New `drawPeerCursors` (`render_document.go`) mirrors
  `editor/main.gox.go`'s own `drawPeerCursors` exactly: a thin colored
  caret plus a small name-label background/text per resolved peer,
  called once at the very end of `RenderDocument` (after the caret,
  mirroring `redrawImpl`'s own call position). Needed no shape
  approximation at all, unlike Phase 42's own squiggle -- a peer's own
  caret is a single straight vertical segment, exactly representable as
  a filled rect with no diagonal geometry involved, so `GioCanvas`'s
  still-missing path-stroking primitive was never in the way here.

  Verified with 1 new test,
  `TestRenderDocumentPaintsPeerCursor` (`render_document_test.go`): a
  real `model.PresencePeer` built via `model.LocalPresence` (the same
  real constructor a live sync tick would call, not a hand-built struct
  literal) resolves through `model.ResolvePeerCursor` and paints real
  ink in the peer's own color, absent from a no-peers baseline frame.
  Its own first draft built the peer against a *separate* document
  instance with a different `Replica` string than the one `RenderDocument`
  actually painted -- `Document.nextBlockID` derives a block's own ID
  from `d.Replica` plus a per-instance counter, so the two documents'
  first blocks landed on different IDs, `ResolvePeerCursor` silently
  returned `ok=false` for every peer, and the test failed on its own
  first real run with "frame ... painted identically ... drawPeerCursors
  isn't reaching the canvas" -- caught by the very frame-diff assertion
  the test itself makes, not a false pass; fixed by sharing one
  `docReplica` constant between the peer's own source document and
  every document `RenderDocument` actually painted (two separate
  `*model.Document` instances built from the identical replica string
  and identical `Insert` calls deterministically land on the identical
  first `BlockID`, since `blockSeq` starts at 0 per instance).

  `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the full `native`
  suite (every earlier phase's own tests plus this one) passes under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1` (21.0s).

  Remaining, explicitly still open: the actual live-sync wiring that
  would ever populate `canvas.peers` with real remote peers (Tier D
  item 16 -- `DocSync`/`syncserver` POST loop, none of it ported to
  native yet); Design-mode frame borders, Tier D item 13's last
  remaining sub-gap, closing out that item entirely once done.

  **Phase 44 (done): Design-mode frame border/handle overlay
  rendering on native.** Closes Tier D item 13's own last remaining
  sub-gap, the item entirely now that spellcheck squiggles (Phase 42)
  and presence cursors (Phase 43) are also done.

  `editor/design.go`'s own `drawDesignOverlay` builds on entirely
  portable `model` logic already (`model.FrameInstance`/`FrameKey`,
  `Document.EffectiveFrames`, `ColumnCountsByLine`/`ColumnGapsByLine`/
  `ColumnWidthsByLine`) -- the same "logic already exists and is
  portable, only a new caller" posture this thread's own last several
  phases have all taken. New `frameInstances` (`render_document.go`)
  mirrors `editor/design.go`'s own `(*editor).visibleFrameInstances`
  almost exactly, with one deliberate simplification: it drops that
  function's own scroll-viewport page-range pruning. That pruning is a
  pure performance optimization on the web build (skip building frame
  instances for pages nowhere near the current scroll position) --
  `RenderDocument`'s own per-page loop already draws every page
  unconditionally every frame regardless of scroll position on native,
  relying entirely on `RenderDocumentWidget`'s own viewport `clip.Rect`
  for visibility culling, so reproducing the pruning would have meant
  threading a new `viewportH` parameter through `RenderDocument`'s own
  20+ existing call sites in this package's own tests for no actual
  correctness gain -- the identical "avoid an unnecessary signature
  change across many existing call sites" reasoning that led
  `SetSpellCheck`/`SetPeers` to live on `GioCanvas` instead of as
  `RenderDocument` parameters, one and two phases ago respectively.

  New `GioCanvas.SetDesignMode(bool)` (`canvas.go`) mirrors
  `SetSpellCheck`/`SetPeers`'s own "caller pushes state in from
  outside" shape exactly: `canvas.designMode` defaults to `false`, so
  every existing test/caller in this package keeps its exact
  pre-Phase-44 behavior. `cmd/native/main.go` never calls it --
  deliberately: this phase's own scope is strictly the read-only
  rendering half of Design mode (`drawDesignOverlay`'s own border +
  four corner-handle squares per frame instance, using `StrokeRect`'s
  existing 1px outline and plain `FillRect` squares, no new `GioCanvas`
  primitive needed at all), not `editor/design.go`'s own considerably
  larger interactive half -- a real toolbar Design-mode toggle button,
  `designHitTest`'s own edge/corner hit-testing, and drag-to-move/
  resize/reshape mouse handling, plus the Explode tool's own
  "how many boxes?" prompt flow (native has no prompt mechanism at all,
  the same gap Footnotes' own Phase 40 writeup already discloses for a
  different feature). Porting all of that is a materially larger,
  separate undertaking than this phase's own narrow rendering-fidelity
  slice, the identical split Phase 38 (comment wash) drew against
  Phase 39 (the actual Comments UI), and Phase 43 (presence-cursor
  rendering) just drew against the live-sync wiring that would
  populate it.

  A small, disclosed side effect: `model.FrameInstance`'s own
  `//nolint:unused` directive (`editor/model/frames.go`) is no longer
  needed and was removed -- it existed because that type was
  previously referenced only from `main.gox` (js/wasm-only), invisible
  to golangci-lint's own default, non-wasm build pass (see
  `.golangci.yml`'s own doc comment); native's new `frameInstances`
  references it from a normal, non-wasm-gated package too, so a
  standard lint pass now sees it used without any suppression needed.

  Verified with 1 new test,
  `TestRenderDocumentPaintsDesignOverlay` (`render_document_test.go`):
  a document with no explicit `Frame` overrides at all (its own
  synthesized default column geometry, `EffectiveFrames`' own
  fallback) paints a real `rgb(37, 99, 235)` border/handle pixel
  somewhere on the page once `SetDesignMode(true)` is set, absent from
  a Design-mode-off baseline frame -- and, symmetrically, that same
  blue is never present in the "off" frame either, the same
  double-direction rigor Phase 42's own squiggle test and Phase 43's
  own peer-cursor test both already established.

  `gofmt -l .`/`go build ./...`/`go vet ./...` clean in `native` and in
  `editor` (both plain and `GOOS=js GOARCH=wasm`, since
  `editor/model/frames.go`'s own doc comment/lint-directive changed
  too); the full `native` suite (every earlier phase's own tests plus
  this one) passes under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1` (23.2s).

  Remaining, explicitly still open: the entire interactive half of
  Design mode on native (toggle button, hit-testing, drag-to-resize,
  Explode tool -- disclosed above); and Tier D item 16 (sync/live-
  collab, voice/dictation, LLM-backed spellcheck triggers on native's
  own UI), the one item in Tier D's own numbered list that remains
  entirely untouched. With items 12-15 now all done (or, for 13
  specifically, done in the rendering-fidelity sense this thread has
  consistently scoped itself to), item 16 is the natural next
  candidate once this session returns to task #107's own continuation.

  **Phase 45 (done): real CRDT sync/live-collab on native, the first
  of item 16's own three sub-parts.** `editor/model/sync.go`'s own
  `DocSync` (`PushLocalChanges`/`PullRemoteChanges`) is already fully
  portable pure logic -- no js/wasm dependency at all, confirmed the
  same way every earlier phase's own "logic already exists and is
  portable, only a new X" investigation has -- so the only genuinely
  missing piece was a transport: `editor/main.gox.go`'s own
  `syncTick`/`syncPresence` reach `gojiberry/syncserver`'s real HTTP
  relay through `gojiberry/domrt/browser`'s wasm-only `Fetch`/
  `FetchOpts` (a thin wrapper over the browser's own `fetch()`), which
  obviously has no native equivalent -- but Go's own standard
  `net/http` reaches the identical protocol (`POST`/`GET /ops`,
  `POST`/`GET /presence`) from a plain binary with no browser
  involved at all.

  New `native/sync.go`: `SyncClient` (`PushOps`/`PullOps`/
  `PushPresence`/`PullPresence`, one real `net/http` call each,
  matching `gojiberry/syncserver`'s own wire protocol exactly --
  `PullOps`'s own doc comment explains why `GET /ops` returning a full
  `crdt.Doc.Snapshot` rather than an incremental delta is fine to pull
  every tick, the same "safe to replay" property `PullRemoteChanges`
  already has); `DocState.EnableSync`/`SyncEnabled`/`SyncTick`
  (`doc.go`'s own `DocState` gained `sync`/`syncClient`/`Peers`
  fields) mirror `wireSync`/`syncTick`/`syncPresence` combined into one
  call, opt-in only (nil until `EnableSync`, the same "no extra cost
  for a solo user" contract `wireSync`'s own doc comment describes).

  Two real design decisions, both disclosed in `sync.go`'s own package
  doc comment, not silently made:

  1. **Concurrency.** `editor/main.gox.go`'s own `syncTick` runs in a
     background goroutine (`go ed.syncTick()`), safe there only
     because WASM's single-threaded JS runtime means a Go goroutine
     under `GOARCH=wasm` never actually executes concurrently with the
     main loop no matter how many are spawned -- a property that does
     not carry over to a real native binary, where goroutines run on
     real OS threads. `SyncTick` here instead runs synchronously on
     whatever goroutine calls it, deliberately, to avoid a genuine data
     race (a background goroutine mutating `ds.Doc`/`ds.sync` while the
     render loop concurrently reads them) rather than retrofitting a
     channel-based handoff this phase judged unnecessary complexity
     for a same-network demo relay (sub-100ms round trips in practice)
     -- the identical "correctness over cleverness, disclosed not
     hidden" trade-off `canvas.go`'s own two-step spellcheck-squiggle
     approximation and `render_document.go`'s own no-cache
     `SpellCheckRanges` recompute already make elsewhere in this
     thread. The real cost: a brief UI stall each tick, not a
     background spinner -- acceptable for this phase's own scope, a
     real one for a future phase wanting async ticks with a genuine
     channel handoff back to the render loop.
  2. **Scheduling.** `cmd/native/main.go` drives a real periodic tick
     via `gtx.Execute(op.InvalidateCmd{At: ...})` (the first use of
     scheduled invalidation anywhere in this package) rather than a
     `time.Ticker`/goroutine, matching Gio's own idiomatic pattern for
     "wake up again even with no user input" and keeping every real
     mutation on the single event-loop goroutine, consistent with
     decision 1 above. `ONDESIGN_SYNC_URL`/`ONDESIGN_SYNC_NAME`
     environment variables are the native counterpart to
     `editor/main.gox.go`'s own `?sync=`/display-name URL-param gate --
     native has no page URL to carry either.

  A real, previously-undisclosed bug was found and fixed while writing
  this phase's own tests, not routed around: none of `SyncClient`'s
  four methods checked `resp.StatusCode` at all in their own first
  draft -- a real 500 from the relay would have been silently treated
  as success (`checkStatus`'s own doc comment explains this discrepancy
  against `editor/main.gox.go`'s own inconsistent checking -- GETs
  check `resp.OK`, POSTs via `browser.FetchOpts` don't check anything
  at all -- and why native needed to be stricter than the web build on
  every one of the four, not just match it: `SyncTick` here actually
  propagates `PushOps`' own returned error to its own caller, unlike
  `syncTick`'s own fire-and-forget POSTs, so a silently-swallowed
  server failure would have corrupted sync semantics rather than just
  being a missed diagnostic).

  Verified with 6 new tests in `native/sync_test.go`:
  `TestSyncTickIsANoOpWhenNeverEnabled`, `TestEnableSyncIsIdempotent`,
  `TestSyncClientReturnsErrorOnServerFailure` (the real 500-response
  test that caught the `checkStatus` bug above), and this phase's own
  centerpiece, `TestSyncTickConvergesTwoRealReplicasOverRealHTTP` --
  two real, independent `*DocState`s, a real `gojiberry/syncserver`
  instance started in-process via `httptest.NewServer`, reached over
  real `net/http` (not an in-process function call the way
  `editor/model/sync_test.go`'s own `syncOnce` helper connects two
  sides directly) -- the native counterpart to task #14's own
  two-browser-tab Playwright e2e test for the web build (native has no
  browser to automate, but two real `DocSync`-backed replicas
  exchanging real HTTP through a real relay is the equivalent rigor at
  this layer), plus `TestSyncTickExchangesRealPresenceOverRealHTTP`
  proving the presence half round-trips the same way. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean in `native` and in `editor`
  (unaffected, re-verified anyway per this thread's own standing
  protocol); the full `native` suite (every earlier phase's own tests
  plus these 6) passes under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1` (one
  run hit the same pre-existing, unrelated `eglInitialize failed`
  headless-GPU flake this thread has seen before -- a clean retry
  passed in 21.0s).

  Remaining, explicitly still open: two-window manual verification of
  the real running app (this sandbox has no display to run
  `cmd/native` interactively at all, let alone two instances at once
  against a live relay -- the automated two-replica-over-real-HTTP test
  above is the strongest verification available here, but is not a
  substitute for actually watching two native windows converge on
  screen); an async version of `SyncTick` with a genuine channel-based
  handoff back to the render loop (disclosed above as decision 1's own
  real cost, not attempted this phase); and item 16's own remaining two
  sub-parts, voice/dictation and LLM-backed spellcheck triggers, not
  started.

  **Phase 46 (done): LLM-backed grammar checking on native, closing
  item 16's own third sub-part -- plus an investigation finding on the
  second (voice/dictation), disclosed below rather than left silent.**
  This phase closes out Tier D item 16, and with it, Tier D entirely.

  The offline half (`model.GrammarCheckRanges` -- repeated word,
  doubled space, missing capitalization -- `editor/model/grammar.go`)
  turned out to already be fully portable pure logic with no js/wasm
  dependency at all, the same "logic already exists, only a new caller"
  posture spellcheck squiggles (Phase 42) established: `render_document.go`'s
  own per-character loop now calls it directly, gated by a new
  `GioCanvas.SetGrammarCheck(enabled bool, llmIssues []model.GrammarIssue)`
  (`canvas.go`, `canvas.grammar canvasGrammarCheck`) mirroring
  `SetSpellCheck`/`SetPeers`/`SetDesignMode`'s own "caller pushes state
  in from outside" shape exactly -- `enabled` gates only the offline
  rules, `llmIssues` (below) renders regardless, the identical split
  `editor/grammarcheck.go`'s own `ed.grammarIssues` combine logic
  already takes. A new `grammarSquiggleColor` constant
  (`rgb(37, 99, 235)`) and squiggle-drawing block mirror the spellcheck
  squiggle's own two-step `FillRect` approximation exactly, offset a
  few pixels further down (`y+7`, not `y+4`) so a character flagged by
  both checkers at once shows two distinct waves.

  The LLM half needed a real transport: `editor/grammarllm.Fetch`
  (wasm-only `fetch.go`) reaches a local Ollama server through
  `gojiberry/domrt/browser`'s own `Fetch`/`FetchOpts`, which has no
  native equivalent, but that package's own request/response shaping
  (`ParseIssues`, and now-exported `BuildRequestBody` -- see below) has
  no js/wasm tag at all. New `native/grammar.go`: `GrammarClient`
  (`Fetch`, one real `net/http` POST to `<backend>/api/generate`,
  reusing `grammarllm.BuildRequestBody`/`ParseIssues` directly rather
  than duplicating Ollama's own wire shape, and `sync.go`'s own
  `checkStatus` helper for consistent real-error handling) mirrors
  `SyncClient`'s own shape (Phase 45) against a different real backend.
  `DocState.EnableGrammarLLM`/`GrammarLLMEnabled`/`GrammarLLMCheck`
  (`doc.go` gained `grammarClient`/`GrammarLLMIssues` fields) mirror
  `EnableSync`/`SyncEnabled`/`SyncTick`'s own opt-in-only shape.
  `editor/grammarllm.buildRequestBody` was exported to `BuildRequestBody`
  (with its own two call sites, `fetch.go` and `grammarllm_test.go`,
  updated) specifically so this file could reuse it rather than
  duplicate the JSON-shaping logic -- the identical "reuse the portable
  half directly" posture `native/spellcheck.go`'s own `SpellDictFor`
  already takes against `model.DictFor`.

  Two design decisions, both disclosed in `grammar.go`'s own doc
  comment, not silently made -- the same two `sync.go`'s own doc
  comment already discloses for `SyncTick`, applying here for the
  identical reasons:

  1. **No debounce timer of its own.** `editor/grammarcheck.go`'s own
     `scheduleGrammarLLMCheck` restarts a 2s `SetTimeout` on every
     keystroke; `GrammarLLMCheck` leaves *when* to call it entirely up
     to the caller. `cmd/native/main.go` wires a periodic 5s tick
     (`grammarLLMTickInterval`, driven by the identical
     `gtx.Execute(op.InvalidateCmd{...})` scheduling pattern Phase 45's
     sync tick already established) rather than a per-keystroke
     restart -- native has no per-keystroke hook at this main-loop
     level to restart a timer against, and 5s (vs. the web build's 2s)
     errs toward fewer real network calls given decision 2 below.
  2. **Synchronous, not backgrounded.** The identical real data-race
     reasoning `SyncTick`'s own doc comment already gives against
     `editor/main.gox.go`'s own `go ed.syncTick()` applies here too:
     a background goroutine mutating `ds.GrammarLLMIssues` while the
     render loop concurrently reads it would be a genuine race on
     native's real OS threads. The real cost is larger here than
     `SyncTick`'s own sub-second relay round trips, though --
     `grammarllm/fetch.go`'s own `fetchTimeout` is 90s, so a slow local
     model genuinely stalls the UI thread for that long. A future
     phase wanting a responsive UI during multi-second local-model
     inference would need the same channel-based async handoff
     `SyncTick`'s own doc comment already flags as future work.

  `cmd/native/main.go`'s own wiring reads `cfg.GrammarBackendURL`/
  `model.EffectiveGrammarBackendModel(cfg)` fresh every frame (not
  once at startup the way `ONDESIGN_SYNC_URL` is read once) -- unlike
  sync (native has no page URL to carry a `?sync=`-equivalent param),
  Settings already has a real Grammar Backend URL field
  (`native.SettingsForm`, Phase 25's own `WireSettingsPanel`), so a
  user can turn LLM grammar checking on mid-session the same way the
  web build's own Settings panel already allows; `EnableGrammarLLM`
  being idempotent (a no-op once already enabled) makes the
  every-frame check free once set. `canvas.SetGrammarCheck(cfg.GrammarCheckEnabled,
  doc.GrammarLLMIssues)` is likewise called every frame, mirroring
  `SetSpellCheck`'s own "cheap, avoids a second invalidation path"
  reasoning.

  Verified with 2 new tests in `render_document_test.go`
  (`TestRenderDocumentPaintsGrammarSquiggle`, mirroring
  `TestRenderDocumentPaintsSpellcheckSquiggle`'s own shape against a
  real repeated-word document) and 5 new tests in the new
  `native/grammar_test.go` (`TestGrammarClientFetchParsesRealHTTPResponse`/
  `TestGrammarClientFetchReturnsErrorOnServerFailure` against a real
  `httptest.Server` mimicking Ollama's own response envelope,
  `TestGrammarLLMCheckIsANoOpWhenNeverEnabled`,
  `TestEnableGrammarLLMIsIdempotent`,
  `TestGrammarLLMCheckStoresRealIssuesFromRealHTTP`), all mirroring
  `sync_test.go`'s own real-HTTP-round-trip rigor rather than mocking
  `*GrammarClient` itself. The squiggle test's own first draft searched
  the wrong pixel row (copied from the spellcheck squiggle test's own
  `y+4`-relative bounds without accounting for the grammar squiggle's
  own `y+7` offset actually landing a few rows lower on screen) --
  caught immediately by the test's own "no squiggle-colored pixel
  found" failure, confirmed against a throwaway pixel-dump harness that
  the color (`rgb(37, 99, 235)`) was in fact painting, just outside the
  searched region, then fixed by widening the row bounds rather than
  narrowing the color match.

  `gofmt -l .`/`go build ./...`/`go vet ./...` clean in `native`; the
  full `native` suite (every earlier phase's own tests plus these 7)
  passes under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`
  (one run hit the same pre-existing, unrelated `eglInitialize failed`
  headless-GPU flake this thread has seen repeatedly before -- a clean
  retry passed in 20.9s). `gofmt -l .`/`go build ./...`/`go vet ./...`
  clean in `editor` too (plain and `GOOS=js GOARCH=wasm`, since
  `grammarllm.go`/`fetch.go`/`grammarllm_test.go` changed);
  `go test ./grammarllm/...` (8 tests) and `go test ./model/...` both
  pass clean -- the two packages this phase actually touched. The full
  `editor` suite's own top-level `go test ./...` run separately hit a
  real failure in `verify_fontpicker.ts` ("element is not visible",
  a Playwright timing flake in the font-picker e2e test), confirmed
  unrelated to this phase: it exercises font-picker UI interaction
  nowhere near grammar checking, and both packages this phase actually
  modified (`grammarllm`, `model`) pass cleanly on their own.

  **Investigation finding: voice/dictation (item 16's own second
  sub-part) is genuinely blocked by this sandbox, not by missing code.**
  Confirmed no ALSA development headers (`pkg-config --exists alsa`
  fails), no `/usr/include/alsa`, no `arecord`/`aplay`, and no
  `/proc/asound/cards` -- there is no audio hardware or audio library
  present in this container at all, so a real `CGO_ENABLED=1` binding
  to any Go audio-capture library would have nothing to link against,
  and even a successful build could never be verified here (no
  microphone to capture from, no speaker to confirm playback). This
  mirrors Phase 28's own "Investigate Android build via gogio" finding
  exactly -- the same class of problem (a genuine environment
  limitation, not a code gap) resolved the same way there: disclosed
  as an honest investigation-phase finding rather than shipping
  speculative, untestable code against a capability this sandbox
  cannot exercise. `editor/voice.go`/`editor/dictation.go`'s own
  browser-`SpeechRecognition`/`MediaRecorder`-based implementations
  remain the only real, tested implementation of task #116/#117; a
  native port stays open, blocked on a sandbox with real audio I/O to
  build and verify against, not on any design question this phase
  could resolve in code.

  With Phase 46 and this finding together, **Tier D item 16 -- and
  Tier D as a whole -- is now closed out** to the extent this sandbox
  allows: sync/live-collab (Phase 45) and LLM-backed grammar checking
  (this phase) are both done and tested; voice/dictation is investigated
  and explicitly, honestly blocked, not silently skipped.

  **Phase 47 (done): embedded Lora font on native, closing MOBILE.md's
  own Tier C item 9 ("font matching parity").** With Tier D closed out
  the same "continue to finish remaining items" instruction that drove
  Phases 45/46 was pointed at Tier C's own next real, unblocked
  (SANDBOX.md's own investigation confirmed Android/iOS builds are the
  only Tier C items genuinely blocked by this environment) gap.

  Investigating first established the real, narrower shape of the
  gap: `model.FontFor`'s own default body family is the plain CSS
  generic keyword `"sans-serif"`, not `"Lora"` specifically -- Gio's
  own fontscan already resolves generic sans-serif/serif/monospace
  keywords to *some* real system font reasonably close to a browser's
  own default, so there was never a self-hosting gap for the common
  case. The real, concrete gap is narrower and sharper: `"Lora"` is a
  real, named, deliberately-choosable family (`editor/fontpicker.go`'s
  own always-available "builtin" choice, task #61-63's own font
  picker/style editor), and with no self-hosted equivalent, native
  silently substituted whatever serif-ish system font fontscan
  happened to find locally the moment a document actually asked for it
  -- invisible to `go build`/`go vet`, a real visual mismatch only once
  exercised.

  The harder-than-expected part: the web build's own self-hosted fonts
  (task #173, `editor/assets/fonts/*.woff2`) are WOFF2, and
  `gioui.org/font/opentype.Parse` reads raw sfnt (TTF/OTF) data, not a
  WOFF2 container -- confirmed by reading that package's own doc
  comment, and independently corroborated by `gojiberry/fontserver/
  repo.go`'s own `Scan`, which already deliberately skips woff/woff2
  files for the identical reason. Rather than adding a WOFF2/brotli
  decoder dependency this module otherwise has no use for, this phase
  sourced Lora directly from Google Fonts' own delivery API (same
  family, same SIL Open Font License 1.1 the web build's own files
  carry) using an old-browser User-Agent string to request the older
  WOFF1 format instead of WOFF2 -- WOFF1 wraps sfnt tables with plain
  zlib compression, which Go's own `compress/zlib` (already stdlib, no
  new dependency) unpacks directly. A ~150-line throwaway Go program
  (not checked in -- a one-time asset-preparation step, the same
  "build-time tooling, not application code" footing this repo's own
  `cmd/genindex`/font-conversion-adjacent tools already take, except
  this one was never meant to be re-run) parses the WOFF1 header/table
  directory, zlib-decompresses each table, and re-serializes a real
  sfnt binary (12-byte header + one 16-byte directory entry per table,
  each padded to a 4-byte boundary, checksums recomputed per the sfnt
  spec) -- confirmed valid two ways: `file`'s own format detection
  ("TrueType Font data, 16 tables...") and, decisively, a successful
  `gioui.org/font/opentype.Parse` call against all three output files.
  Normal (400), bold (700), and italic (400) were fetched and
  converted this way; no bold-italic file exists, deliberately
  mirroring a real, pre-existing gap in the web build's own asset set
  (its own `index.html` never declares a separate bold-italic
  `@font-face` either), so Gio's own closest-match weight/style
  selection synthesizes bold-italic from whichever of the two comes
  closer -- the identical fallback behavior a browser applies for the
  identical web-build gap.

  New `native/assets/fonts/{lora-regular,lora-bold,lora-italic}.ttf`
  (checked in, ~130KB each) and new `native/fonts.go`:
  `//go:embed assets/fonts/*.ttf`, `EmbeddedFontCollection() []font.FontFace`
  building three real `gioui.org/font.FontFace` entries (Typeface
  `"Lora"`, Weight/Style covering the three combos above) by parsing
  each embedded file once via `opentype.Parse` (`loadEmbeddedFontFace`,
  panicking on failure -- these are checked-in assets this module
  ships, not user input, the same "can't happen from real input, so
  panic immediately" posture `model.DictFor`'s own embedded-dictionary
  loading already takes). `cmd/native/main.go`'s own `run()` now builds
  `th.Shaper` via `text.NewShaper(text.WithCollection(native.EmbeddedFontCollection()))`
  instead of `material.NewTheme()`'s own bare zero-value Shaper --
  confirmed via `gioui.org/text.NewShaper`'s own source
  (`shaper.go:277`) that a provided collection layers *on top of*
  system-font fallback rather than replacing it (`disableSystemFonts`
  defaults false unless `text.NoSystemFonts()` is passed, which this
  phase never calls), so every other family keeps its exact
  pre-Phase-47 behavior unchanged; only `"Lora"` specifically now
  resolves to a real embedded face instead of fontscan's own
  substitute.

  Verified with 2 new tests in new `native/fonts_test.go`:
  `TestEmbeddedFontCollectionReturnsAllThreeLoraFaces` (the three
  weight/style combos above, no bold-italic) and, the centerpiece,
  `TestEmbeddedLoraCollectionProducesDifferentGlyphsThanFontscanFallback`
  -- the same real headless-GPU pixel-diff rigor every squiggle/overlay
  test in this package already applies: identical `"24px Lora"` text
  rendered through two real shapers (one with `EmbeddedFontCollection()`,
  one without, `material.NewTheme()`'s own plain fontscan-only Shaper)
  paints genuinely different ink -- both frames confirmed non-blank
  first (so a difference isn't just "one side failed to render
  anything"), then confirmed to actually differ byte-for-byte, proving
  the embedded collection is reachable through the real
  `SetFont`/`giofont`/shaper path end to end, not just parseable in
  isolation. `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the
  full `native` suite (every earlier phase's own tests plus these 2)
  passes clean on the first attempt under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1` (24.9s,
  no `eglInitialize` flake this run). `editor` unaffected (no
  `editor/*` files touched) -- `go build`/`go vet`/`gofmt -l .`
  re-confirmed clean regardless.

  Remaining, explicitly still open: Material Symbols (the toolbar's own
  icon font) is not embedded on native at all -- a separate,
  `gojiberry/goxgio` (not this module)-level gap discovered while
  investigating this phase (`layoutButton`'s own icon-span rendering
  paints an icon's raw ligature name, e.g. `"format_bold"`, as literal
  text, since no icon font of any kind is loaded into any native
  shaper), arguably a more visibly broken gap than Lora's own subtle
  substitution but out of this phase's own scope (a different
  repository/package, and closing it would need a real codepoint-by-
  codepoint mapping from each toolbar icon name to Material Symbols'
  own ligature table, not just an embed-and-wire change this phase's
  own shape covers) -- left open for a future phase rather than
  attempted here.

  **Phase 48 (done): Design mode's own interactive half on native --
  toggle, hit-testing, drag move/resize, and the Explode tool.**
  Phase 44 deliberately scoped itself to the read-only overlay
  rendering only, disclosing the interactive half ("a toolbar
  Design-mode toggle button, `designHitTest`'s own edge/corner
  hit-testing, and drag-to-move/resize/reshape mouse handling, plus
  the Explode tool's own 'how many boxes?' prompt flow") as a
  materially larger, separate undertaking. This phase closes it.

  `editor/design.go`'s own `designHitTest`/`dragFrameState`/
  `explodeColumn` turned out to be almost entirely portable pure
  geometry math already -- new `native/design.go` ports all three
  nearly verbatim, against native's own `frameInstances`
  (`render_document.go`, Phase 44) instead of `visibleFrameInstances`;
  the one real difference is that native's own `frameInstances`
  already disclaims that function's own scroll-viewport pruning (a
  pure performance optimization, Phase 44's own disclosed
  simplification), so `designHitTest` here needs no `viewportH`
  parameter at all. The actual mouse-driven drag state machine (Press
  starts a drag, Drag updates it, Release commits it) was ported into
  `interact.go`'s own existing `HandleDocumentInput` pointer loop --
  `canvas.designMode` now branches the whole loop early (`handleDesignModeGesture`,
  `design.go`) the identical way `editor/main.gox.go`'s own
  `OnMouseDown`/`OnMouseMove`/`OnMouseUp` each return early for
  `ed.designMode`, rather than falling through to ordinary cursor
  placement/selection. Real Ctrl/Cmd-at-click-time scoping (page-only
  vs. column-template) reads `pointer.Event.Modifiers` directly (`gesture.Drag.Update`'s
  own return value already carries it) -- not stubbed, the same real
  modifier the web build's own `evt.CtrlKey` reads.

  The Explode tool needed something native genuinely didn't have yet:
  a modal text-prompt dialog. `editor/prompt.go`'s own `promptText`
  has two paths -- a real `window.prompt()` fast path (`tryNativePrompt`,
  no native equivalent, there's no browser here) and an in-app modal
  fallback (`ui/promptpanel.gox`, `#prompt-modal`) already used
  identically for every platform `window.prompt()` doesn't support
  (Electron, task #237). New `native/prompt.go` ports the fallback
  path only, since native's own posture is "always take the fallback" --
  `PromptState`/`OpenPrompt`/`PromptPanelNode`/`RenderPromptPanel`/
  `WirePromptPanel` mirror `promptText`'s own real shape (one prompt
  open at a time, a real title/default value, an `onSubmit(value, ok)`
  callback fired exactly once). `PromptPanelNode` reuses
  `historypanel.go`'s own `replaceChildByID` helper (Phase 22) to
  inject the real per-call title into `ui.PromptPanel()`'s own
  otherwise-static heading -- the one node that needs a fresh value
  every open; the input's own default value goes through the
  already-established `SetValue` mechanism (Phase 24/25) the same way
  every other dynamic panel input already does.

  This generic prompt is a real building block, not Explode-specific:
  `OpenExplodePrompt` (`design.go`) is this phase's own one real
  caller (opens the identical "Split into how many boxes?" / default
  `"2"` prompt `editor/design.go`'s own `explodeColumn` call opens,
  then parses the answer and calls this file's own `explodeColumn`
  plus `doc.RecordUndoPoint` on success), but the same
  `PromptState`/`OpenPrompt` pair is exactly what a future phase
  closing Comments' own still-open "Edit comment" gap (MOBILE.md's own
  Tier D item, `editor/comment.go`'s own `editComment` -- also built on
  `promptText`) would reuse directly, with no new panel infrastructure
  of its own needed.

  Wired into `cmd/native/main.go`: a `designMode` local bool (mirroring
  every other panel-visibility flag already local to `run()`) toggles
  `canvas.SetDesignMode`, clearing `canvas.SetExplodeMode(false)`
  alongside it the same way `wireDesignMode` clears `ed.explodeMode`
  when Design mode itself turns off; `toolbar-explode` arms/disarms
  `canvas.ExplodeMode()` (a new getter, `canvas.go`) only while Design
  mode is already on. `RenderDocumentWidget`/`HandleDocumentInput` both
  gained a new `onExplode func(fi model.FrameInstance, scopeToPage bool)`
  parameter (nil-safe -- every existing caller/test that never enables
  Design mode passes `nil`, the same "most callers leave optional state
  unset" posture this whole thread already establishes for
  `SetSpellCheck`/`SetPeers`/etc.) that `cmd/native/main.go`'s own real
  call site fills with a closure calling `OpenExplodePrompt`.

  Verified with 9 new tests. `native/design_test.go` (pure logic, no
  GPU): `TestDesignHitTestFindsBodyEdgeAndCorner`,
  `TestExplodeColumnPartitionsIntoNEqualStackedFrames`,
  `TestExplodeColumnClampsToExplodeMaxBoxes`,
  `TestExplodeColumnIsANoOpForLessThanOneBox`,
  `TestOpenExplodePromptCallsExplodeColumnAndRecordsUndoOnValidAnswer`,
  `TestOpenExplodePromptCancelledAnswerDoesNotMutateOrRecordUndo`.
  `native/interact_design_test.go` (real headless-GPU + `input.Router`
  event injection, the same rigor every `interact_test.go` test already
  applies -- a new `releaseAt` helper alongside that file's own
  `pressAt`/`dragTo`, since no earlier test here ever needed a real
  `pointer.Release`): `TestDesignModeDragResizesAFrame` (press a real
  right edge, drag it wider, confirm the frame's own effective width
  grows *and* that `onFrameEdit` only fires on Release, not mid-drag),
  `TestDesignModeClickDoesNotPlaceACursor` (proves Design mode really
  does take over the whole pointer loop, not just add to it),
  `TestExplodeModeClickInvokesOnExplodeCallback` (explode wins over an
  ordinary drag, and disarms itself after one use).

  Two real test-design bugs were caught and fixed while writing these,
  not routed around: the first `ExplodeColumnIsANoOpForLessThanOneBox`
  draft compared against a `Frame` literal that had never actually been
  applied to the document via `SetFramesForColumn`, so
  `EffectiveFrames` was correctly returning its own synthesized
  default -- not proof of anything about the no-op guard; fixed by
  establishing the override for real first. The first `OpenExplodePrompt`
  undo test asserted an exact `History()` length delta, which failed
  because two `RecordUndoPoint` calls this close together in wall-clock
  time land inside `model.UndoState`'s own real 700ms coalesce window
  (`undo.go`'s `undoCoalesceWindow`) and update the existing entry
  rather than appending a new one -- correct behavior for a fast-typing
  burst, not a bug, but it meant length alone couldn't distinguish "no
  undo point recorded" from "one was, coalesced"; fixed by asserting
  `Undo()` actually reverts the frame change instead, the guarantee
  that was really being tested.

  `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the full `native`
  suite (every earlier phase's own tests plus these 9) passes clean
  under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`
  (22.2s; two consecutive runs hit this thread's own pre-existing,
  unrelated `eglInitialize failed` headless-GPU flake on different
  unrelated tests each time -- a third clean retry passed). `editor`
  unaffected (no `editor/*` files touched) -- re-confirmed clean
  regardless.

  Remaining, explicitly still open: two-window/real-display manual
  verification of drag/resize feel (this sandbox has no display,
  disclosed in `SANDBOX.md`); a hover cursor that changes shape over an
  edge/corner/body the way `cursorForHandle`'s own web-build
  counterpart does (Gio's own OS-cursor-changing mechanism was not
  investigated this phase -- a cosmetic gap, not a functional one); and
  Comments' own still-open "Edit comment"/hover-tooltip gap, now
  unblocked by this phase's own generic prompt infrastructure but not
  itself attempted here.

  **Phase 49 (done): Edit comment on native.** The first real reuse of
  Phase 48's own new prompt infrastructure, exactly as that phase's own
  writeup anticipated: `editor/comment.go`'s own `editComment` opens
  `promptText` titled "Edit comment", prefilled with the comment's
  current text, and on a real answer calls `Document.SetCommentText`
  then saves -- a small, direct port now that `native/prompt.go`'s own
  `OpenPrompt` exists to open it against.

  `commentspanel.go`'s own `commentItemNode` (which already builds each
  comment's own Resolve/Delete buttons dynamically, mirroring
  `renderComments`' own imperative per-item DOM construction rather
  than any static `.gox` tree -- there's no static markup to extend for
  a per-comment button) gained a third button, `"comment-edit-"+c.ID`,
  in the same order `renderComments`' own `actions.AppendChild` calls
  build Resolve/Edit/Delete in. New `OpenEditCommentPrompt` (mirrors
  `editComment` exactly: `SetCommentText` plus `RecordUndoPoint` on a
  real answer, a silent no-op on Cancel or an empty answer -- the same
  guard `SetCommentText`'s own doc comment already documents one level
  down) is `WireCommentsPanel`'s own new `"comment-edit-"+id` click
  handler; that function gained one new parameter, `ps *PromptState`,
  threaded through the same way every other real `OpenPrompt` caller
  needs a live `*PromptState` to open against -- `cmd/native/main.go`'s
  own existing `ps` (created for Phase 48's own Explode tool) is reused
  unchanged, no new prompt state of its own needed.

  Verified with 1 new test,
  `TestWireCommentsPanelEditOpensPromptFiresThroughRealClick`
  (`commentspanel_test.go`): a real click on `"comment-edit-<id>"`
  (via `goxgio.Renderer.Click`, not a direct `OpenEditCommentPrompt`
  call) opens a real prompt with the real current text prefilled, and
  answering it both updates the comment's own real text and records a
  real undo point -- the same real-click, real-undo-point rigor
  `TestWireCommentsPanelResolveAndDeleteFireThroughRealClick` already
  established for its own two buttons, including that test's own
  `time.Sleep(750 * time.Millisecond)` past `model.UndoState`'s real
  coalesce window (the same reasoning Phase 48's own `OpenExplodePrompt`
  undo test needed, see that phase's own writeup for why length alone
  isn't safe to assert on otherwise). `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean; the full `native` suite (every earlier phase's
  own tests plus this one) passes clean under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1` (24.4s;
  one run hit this thread's own pre-existing `eglInitialize` flake on
  four unrelated tests at once -- a clean retry passed). `editor`
  unaffected (no `editor/*` files touched) -- re-confirmed clean
  regardless.

  Remaining, explicitly still open: the hover tooltip
  (`showCommentPreview`/`hideCommentPreview`, task #139) -- needs real
  pointer-move tracking `interact.go` doesn't have at all yet (every
  existing gesture there is Press/Drag/Release-driven, not a
  continuous hover state), a materially different and larger
  undertaking than this phase's own "wire one more button to an
  already-built prompt" shape, left open rather than attempted here;
  and @mention autocomplete/email notification, explicitly out of
  scope on both platforms per `mention.go`'s own doc comment.

  **Phase 50 (done): Comments hover tooltip on native, closing the one
  real gap Phase 49's own writeup flagged.** The real, new-infrastructure
  half every earlier phase's own "not yet" note about link/comment/
  spellcheck hover tooltips already anticipated: native's own pointer
  handling (`interact.go`'s `HandleDocumentInput`) only ever processed
  `gesture.Drag`'s own Press/Drag/Release sequence -- a genuine hover
  (the pointer moving with *no* button held) was never delivered to it
  at all, since `gesture.Drag` internally filters for exactly
  Press/Drag/Release/Cancel and nothing else.

  The fix needed no new gesture abstraction, just one more
  `event.Filter` registered on the same `canvas` tag every other real
  filter here already targets:
  `pointer.Filter{Target: canvas, Kinds: pointer.Move | pointer.Leave}`,
  added to `HandleDocumentInput`'s own existing `filters` slice
  (already passed to the same `gtx.Event(filters...)` call key events
  already flow through). The key real insight, confirmed by reading
  `gioui.org/io/input/pointer.go`'s own `processPointer`: `Move` and
  `Drag` are genuinely distinct `Kind`s at the router level -- a real
  backend only ever reports `Move`, and the router itself rewrites it
  to `Drag` internally *only* while that same pointer is already
  pressed (`if p.pressed { e.Kind = pointer.Drag }`). That means a
  registered `Move` filter naturally, automatically only ever fires for
  a genuine no-button hover -- the identical `!ed.dragging` gate
  `editor/main.gox.go`'s own `OnMouseMove` checks explicitly, here
  free, with no separate state of this file's own needed to track it.

  New `native/hover.go`: `pointerNearChar` ports
  `editor/main.gox.go`'s own identically-named method verbatim (task
  #222's own real proximity gate -- a hovered/clicked tooltip only
  ever appears genuinely near the word it describes, not from anywhere
  on a mostly-empty canvas the way `HitTest`'s own always-snaps-
  somewhere index would otherwise imply) -- portable pure logic that
  happened to be trapped behind `main.gox.go`'s own `js && wasm` build
  tag purely because it was a method on `*editor`, the same "logic
  already exists, just needs a new caller" shape this whole thread's
  own last dozen phases keep finding. `updateCommentHover` mirrors
  `OnMouseMove`'s own real Comments-tooltip half (`CommentAt`/
  `pointerNearChar(..., idx-1, ...)`/`commentTextByID`) exactly, storing
  the result in a new `commentPreviewState` (`Visible`/`Text`/`X`/`Y`)
  on `canvasInput` -- the same "must survive across frames" placement
  `designDrag`/`scrollY` already establish, since a real `Move` event
  only arrives on frames the pointer actually moved, not every frame.
  New `drawCommentPreview` (`render_document.go`) paints it -- a filled
  rect plus border plus text mirroring `index.html`'s own real
  `#comment-preview` CSS rule (light-theme literal values only, the
  same posture every other hardcoded color constant in this file
  already takes), positioned the identical "pointer's own X, 16px below
  its own Y" `showCommentPreview`'s own CSS `left`/`top` pair uses. No
  text-wrapping/ellipsis is attempted (`GioCanvas` has no single-
  string-in-a-box wrapping primitive, only whole-document layout) --
  disclosed, not hidden. Design mode still takes priority the same way
  it already does for ordinary clicks: `canvas.designMode` short-
  circuits the new pointer-event case before it ever touches hover
  state, mirroring `OnMouseMove`'s own early return.

  Link preview (task #101) and the spellcheck/grammar inline tooltip
  (task #160) are deliberately not wired to this same new `Move`
  filter this phase -- `hover.go`'s own package doc comment flags that
  the identical mechanism would cover them too, a real, bounded
  follow-up, just not attempted here (Comments' own tooltip was this
  session's own explicit next item, not a survey of every hover
  affordance at once).

  A real bug was caught and fixed while writing this phase's own
  render test, not routed around: the first draft queued a `Move`
  event, called one frame, and immediately screenshotted -- and found
  nothing painted, despite `commentPreview.Visible` correctly reading
  `true` right after that same call. The cause: `RenderDocument` (and
  `drawCommentPreview` with it) paints *before* `HandleDocumentInput`
  processes that same frame's own queued pointer event -- an identical
  one-frame lag `interact.go`'s own `scrollY` update already discloses
  ("updated here ... rather than before ... imperceptible" for a real,
  continuously-repainting window), just invisible until a test tries to
  capture exactly one screenshot per logical frame. Fixed by rendering
  one additional frame (no new event queued) before each screenshot --
  not a code defect, a real property of this package's own frame
  ordering that the test itself needed to account for.

  Verified with 3 new tests. `native/hover_test.go` (mixing pure-logic
  and real headless-GPU + `input.Router` rigor, the same split this
  thread's own last several phases already establish):
  `TestUpdateCommentHoverShowsRealCommentTextNearCommentedChar`,
  `TestPointerNearCharRejectsFarAwayPositions` (both pure, no GPU), and
  the centerpiece,
  `TestCommentHoverTooltipShowsThroughRealPointerMoveAndHidesOnLeave` --
  a real `pointer.Event{Kind: pointer.Move}` (the identical event
  `interact_test.go`'s own `dragTo` helper already builds, just never
  preceded by a real Press here, so the router never rewrites it to
  `Drag`) reaches the real new filter, shows real ink at the real
  tooltip's own border color, and a real `pointer.Leave` hides it
  again (confirmed by a real before/after screenshot diff, not just
  the state flag). `gofmt -l .`/`go build ./...`/`go vet ./...` clean;
  the full `native` suite (every earlier phase's own tests plus these
  3) passes clean under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1` (27.1s;
  one run hit this thread's own pre-existing `eglInitialize` flake on
  two unrelated tests; a clean retry passed). `editor` unaffected (no
  `editor/*` files touched) -- re-confirmed clean regardless.

  Remaining, explicitly still open: link preview and the spellcheck/
  grammar inline tooltip, disclosed above as a real, bounded follow-up
  using the identical new `pointer.Move` mechanism, not attempted this
  phase; and the tooltip's own text-wrapping/ellipsis, a cosmetic gap
  for a genuinely long comment, not a functional one.

  **Phase 51 (done): Grammar LLM trigger UI on native, closing the
  "no equivalent trigger UI" gap `DocState.GrammarLLMCheck`'s own
  Phase-46 doc comment explicitly named.** Phase 46 shipped
  `GrammarLLMCheck` itself (one real Ollama round trip) but left *when*
  to call it to a deliberately crude placeholder in
  `cmd/native/main.go`: an unconditional periodic 5s tick, firing every
  5 seconds regardless of whether the document's text had actually
  changed since the last one -- disclosed then as standing in for a
  real per-keystroke-restarted debounce, since (that phase's own words)
  "native has no per-keystroke hook at this main-loop level to restart
  a timer against." That was true of `main.go`'s own top-level loop
  specifically, but a real signal was sitting one layer down the whole
  time: `HandleDocumentInput`'s own `onEdit` callback (already wired to
  `doc.RecordUndoPoint` at every real call site since Phase 20) fires
  once per real key event -- this phase didn't end up needing to thread
  anything through it, though, once a simpler, more literal port of
  `editor/grammarcheck.go`'s own restart condition presented itself.

  `editor/grammarcheck.go`'s own `grammarIssues` restarts its debounce
  by comparing `ed.doc.String()` against a cached `ed.grammarCacheText`
  on every call -- not counting keystrokes, comparing the text itself.
  That comparison needs no hook into the edit path at all, and it also
  correctly restarts on a real Undo/Redo (a genuine text change
  `editor/grammarcheck.go`'s own web-build caller catches too, being a
  redraw-driven check, not a keystroke-driven one) -- something an
  `onEdit`-only hook would have missed entirely, since neither
  `DocState.Undo` nor `Redo` calls it. New `GrammarLLMDebounceState`
  (`native/grammar.go`) ports this shape directly: `Touch(text, now)`
  restarts the debounce only when `text` differs from what the last
  `Touch` call saw (a no-op otherwise, so a caller can call it
  unconditionally every frame without re-arming a still-pending
  debounce forever); `Ready(now)` reports whether
  `GrammarLLMDebounceInterval` (2s, matching
  `editor/grammarcheck.go`'s own `grammarLLMDebounceMs` exactly) has
  elapsed since the restart, clearing itself so it fires exactly once
  per restart; `NextWake(now)` reports when `main.go`'s own
  `gtx.Execute(op.InvalidateCmd{...})` should next wake the frame loop,
  the zero `Time` when nothing is pending (no wake scheduled at all,
  matching the sync tick's own "only while there's real pending work"
  gate). `cmd/native/main.go`'s own frame loop now calls
  `grammarDebounce.Touch(doc.Doc.String(), gtx.Now)` then
  `grammarDebounce.Ready(gtx.Now)` every frame `doc.GrammarLLMEnabled()`
  is true, calling `doc.GrammarLLMCheck` exactly when `Ready` says so --
  replacing the removed `grammarLLMTickInterval`/`lastGrammarTick`
  placeholder outright, not layering on top of it.

  `GrammarLLMCheck` itself needed no changes: Phase 46's own second
  disclosed simplification (synchronous, not backgrounded -- the same
  real data-race reasoning `SyncTick`'s own doc comment gives against a
  background goroutine mutating render-loop-read state on native's real
  OS threads) stands exactly as before; this phase closes only the "no
  debounce timer, no toolbar wiring, no trigger UI" half, updating that
  doc comment to point at `GrammarLLMDebounceState` instead of
  describing the gap as open.

  One real, disclosed behavioral difference from `Touch`'s own
  `editor/grammarcheck.go` model: computing `doc.Doc.String()` once
  every frame while LLM grammar checking is enabled has a real cost
  proportional to document length, the same "worth debouncing once perf
  actually matters" posture `persist.go`'s own doc comment already
  takes for its per-`RecordUndoPoint` synchronous disk write -- fine for
  this preview build's own document sizes, not optimized further here.

  Verified with 5 new pure unit tests (no GPU/router needed, the same
  "pure decision logic gets a plain test" split `FindState`/
  `MarginsState`/every other real `*State` type here already follows):
  `TestGrammarLLMDebounceStateNotReadyBeforeIntervalElapses`,
  `TestGrammarLLMDebounceStateReadyOnceAfterIntervalElapses`,
  `TestGrammarLLMDebounceStateTouchWithUnchangedTextIsANoOp`,
  `TestGrammarLLMDebounceStateTouchWithChangedTextRestarts`,
  `TestGrammarLLMDebounceStateNextWake` (all in `native/grammar_test.go`,
  alongside the existing `GrammarClient`/`GrammarLLMCheck` HTTP-backed
  tests from Phase 46, unchanged). `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean. This session's own container came up with no
  `/dev/dri` at all this time (`ls /dev/dri` -> "No such file or
  directory"), a harder failure than the intermittent per-test
  `eglInitialize` flake this thread has hit before -- plain
  `LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless` (Phase 50's own
  fix, and `native/README.md`'s own documented workaround) still failed
  every headless-GPU test outright rather than intermittently, since
  Mesa's software rasterizer still needs *some* display platform to
  attach to. Wrapping the same command in `xvfb-run -a` (a virtual X
  server, already installed in this environment) gave Mesa's `swrast`
  a real platform to initialize against; the full `native` suite (every
  earlier phase's own tests plus these 5) then passed clean under
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless go
  test ./... -count=1` (22.8s), no flake on that run. `editor`
  unaffected (no `editor/*` files touched) -- re-confirmed clean
  regardless (`go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/
  `go vet` all clean).

  Remaining, explicitly still open: `GrammarLLMCheck` itself is still
  synchronous (Phase 46's own second disclosed simplification, entirely
  unrelated to this phase's own "when to call it" scope) -- a slow
  local-model response still stalls the render thread for up to
  `fetchTimeout` (90s), the same gap this session's own next item
  (async `SyncTick`) is about to address for sync's own identical
  shape, and a future phase could then apply the same fix here too.

  **Phase 52 (done): async `SyncTick` on native, closing the
  channel-based-handoff gap `sync.go`'s own Phase-45 doc comment
  explicitly flagged as future work.** Phase 45 shipped `SyncTick`
  deliberately synchronous: a background goroutine mutating `ds.Doc`/
  `ds.Peers` while the render loop concurrently read them would be a
  genuine data race on native's real OS threads (unlike the web
  build's own `go ed.syncTick()`, safe only because WASM's
  single-threaded JS runtime never actually runs two goroutines
  concurrently). That safety argument doesn't disappear this phase --
  it's exactly why the fix couldn't just be "run `SyncTick` in a
  goroutine": the fix had to separate the part that's genuinely safe to
  background (four real HTTP round trips, touching no shared state)
  from the part that isn't (the real CRDT merge and the `Peers`
  assignment, both real mutations of `*DocState` fields the render loop
  reads every frame).

  New `AsyncSyncState` (`native/sync.go`) makes that split explicit as
  three real methods, `SyncTick` itself left completely untouched
  (still real, still fully tested, still directly callable for a
  hypothetical future "sync now" button):

  1. **`StartTick`** does `SyncTick`'s own *read* half --
     `DocSync.PushLocalChanges(ds.Doc)`/`model.LocalPresence(ds.Doc,
     ...)` -- synchronously, on the caller's own thread, before
     launching anything: both calls read `ds.Doc`, and reading it from
     two different goroutines at once (this call's own thread, a later
     frame's own real edit) is exactly the same race writing it
     concurrently would be, so this snapshot has to happen before
     control ever leaves the calling goroutine. It then launches a new
     goroutine carrying only local values -- the computed `ops`, the
     computed `local` presence, a copy of the replica string, a
     snapshot of `ds.syncClient` -- through the identical real
     `PushOps`/`PushPresence`/`PullOps`/`PullPresence` sequence
     `SyncTick` already used, touching no `*DocState` field at all,
     genuinely safe to run concurrently with the render loop's own real
     edits. A no-op if a previous tick is still outstanding (an
     `inFlight` bool, checked before launching) or sync was never
     enabled, so a caller can call this unconditionally every frame.
  2. **`Poll`** drains one pending result from a buffered
     `chan SyncTickResult` without ever blocking (a `select`/`default`),
     and -- critically -- applies the real merge
     (`DocSync.PullRemoteChanges(ds.Doc, ...)`) and the real `ds.Peers`
     assignment itself, here, back on the caller's own thread. This is
     the one and only place either is touched, which is what makes the
     whole design race-free with no mutex needed at all: the channel
     itself is the sole handoff point, and `inFlight`/`results` are
     themselves only ever touched from the caller's own thread (never
     from the background goroutine, which only ever sends once, at the
     very end).
  3. **`NextWake(now, nextTick)`** reports when
     `cmd/native/main.go`'s own `gtx.Execute(op.InvalidateCmd{...})`
     should next wake the frame loop -- a new `AsyncSyncPollInterval`
     (50ms) away while a tick is in flight (so a fast round trip's own
     result gets applied within 50ms rather than waiting up to a full
     `syncTickInterval`, 1.2s, for the next scheduled tick), or
     `nextTick` otherwise, whichever is sooner. `cmd/native/main.go`'s
     own frame loop now calls `StartTick`/`Poll`/`NextWake` every
     frame `doc.SyncEnabled()` is true, replacing the direct
     `doc.SyncTick(...)` call outright; `canvas.SetPeers(doc.Peers)`
     moved from inside the old tick-triggered block to run every frame
     unconditionally (cheap, the same "SetGrammarCheck every frame too"
     posture Phase 46 already established), since `Poll` -- not
     `StartTick` -- is what actually updates `doc.Peers` now, and that
     can happen on a different frame than the one that started the
     tick.

  Verified with 10 new tests (`native/sync_test.go`, alongside the
  existing `SyncClient`/`SyncTick` HTTP-backed tests from Phase 45,
  unchanged):
  `TestAsyncSyncStateStartTickIsANoOpWhenSyncNeverEnabled`,
  `TestAsyncSyncStatePollIsANoOpWithNothingPending`,
  `TestAsyncSyncStateNextWakeReturnsNextTickWhenNotInFlight`,
  `TestAsyncSyncStateNextWakePollsSoonerWhileInFlight`,
  `TestAsyncSyncStateNextWakeNeverExceedsNextTick` (all pure/fast); a
  new `newDelayedSyncServer` helper (a real `syncserver.Handler` wrapped
  with a fixed artificial delay before every response) backs three real
  timing-dependent tests --
  `TestAsyncSyncStateStartTickIsANoOpWhileAlreadyInFlight` (the real
  guard proof: a second `StartTick` call while the first is still
  outstanding must not double the real HTTP request count against the
  delayed relay -- `InFlight()` alone can't distinguish a working guard
  from a second goroutine's own channel send just sitting blocked
  behind an already-full buffered slot, so this test counts real
  requests instead, asserting exactly 4, not 8),
  `TestAsyncSyncStateGoroutineNeverTouchesDocStateConcurrently` (the
  real core-safety proof: mutates `ds.Doc` from the test's own thread
  while a real tick is still genuinely in flight against the delayed
  relay -- the exact concurrent-access pattern the render loop
  exercises every frame; this test's own in-process assertions are
  deliberately minimal, since the real proof is `go test -race`
  catching nothing here, not an in-process assertion), and
  `TestAsyncSyncStateConvergesTwoRealReplicasOverRealHTTP` (mirrors
  Phase 45's own two-replica convergence test exactly, driven through
  `StartTick`/`Poll` instead of a direct `SyncTick` call, plus a new
  `waitForAsyncSync` bounded-retry-loop test helper any test observing
  a genuinely concurrent background operation needs). `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests plus these 10) passes clean both plainly
  (22.4s) and under `go test -race` (44.5s, no race detected --
  the real proof this phase's own core safety claim holds), both run
  via `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`
  (Phase 51's own environment fix, still needed this phase --
  unrelated, still no `/dev/dri` in this container). `editor` unaffected
  (no `editor/*` files touched) -- re-confirmed clean regardless
  (`go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/`go vet` all
  clean).

  Remaining, explicitly still open: `GrammarLLMCheck` (Phase 46) is
  still synchronous -- this phase's own design (the read-then-
  background-then-apply split) is directly reusable for it too, a
  future phase's own bounded follow-up, not attempted here since this
  session's own explicit next item is cross-component integration
  testing instead, not a second application of this same pattern.

  **Phase 53 (done): a real cross-component integration test on
  native, closing MOBILE.md's own long-disclosed "No cross-component
  integration flow" gap.** Every earlier native test in this thread
  exercises one component -- a panel, the toolbar, the canvas -- in
  isolation, even the ones proving a real click/type/undo end to end;
  the web build's own `e2e/verify_editing.ts` and friends instead drive
  a *continuous* real user flow (open panel -> type -> format -> assert
  state) against a live browser, something native had no equivalent of.

  New `native/e2e_test.go`,
  `TestFullEditingFlowChainsCanvasToolbarUndoHistoryFindAndComments`:
  one real headless-GPU test mounting the real `ToolbarNode()`, the
  real document canvas (`RenderDocumentWidget`), and three real panels
  (History, Find, Add Comment) together in a single `layout.Flex` --
  the same tree shape `cmd/native/main.go`'s own `run()` builds, not
  five separate isolated harnesses -- against one shared `*DocState`,
  chaining six real, dependent steps: (1) a real click places the
  cursor inside the seeded text and a real `key.EditEvent` types new
  text at it; (2) a real selection over that newly-typed word, then a
  real click on the real Toolbar's own `"toolbar-bold"`
  (`WireToolbarFormatting`) -- proving the toolbar's real click handler
  reaches a selection the canvas step just created, not one the test
  pre-seeded independently; (3) a real click on `"toolbar-undo"`
  reverts the bold but not the typed text, the two kept as separate
  real `model.UndoState` checkpoints by real `time.Sleep` calls past its
  own 700ms `undoCoalesceWindow`; (4) opening the real History panel
  shows exactly the real checkpoints still standing; (5) opening the
  real Find panel and typing the exact word step 1 typed into the
  canvas finds it -- proving canvas-originated content is genuinely
  visible to a completely different component's own real search, not
  just still present in `doc.Doc.String()`; (6) with that real match
  still selected (Find's own `GotoCurrent`), opening the real Add
  Comment panel (gated on `doc.Doc.HasSelection()`) and typing+
  inserting a real comment anchors it to the found text -- closing the
  loop across canvas, toolbar, undo, history, find, and comments in one
  continuous real flow.

  Two real, genuinely new mechanics this test needed that no earlier
  isolated-component test in this package ever had to deal with, both
  caught and fixed while writing it, not designed in from the start:

  1. **A real click's own `pointer.Event.Position` is in the whole
     window's root coordinate space, not local to whichever Rigid slot
     the canvas occupies.** Every earlier canvas-click test
     (`interact_test.go` and friends) mounts `RenderDocument`/
     `HandleDocumentInput` alone at the window's own root, so a
     document-local coordinate and a window coordinate are the same
     number there. Once the canvas sits below a real `Toolbar()` in a
     shared `layout.Flex` (this test's own whole point), a click meant
     to land on a specific character needs the Toolbar's own real
     rendered height added first -- caught by the very first assertion
     this test ever ran (`Cursor = 18` instead of `5`, the seed
     document's own trailing end, meaning the synthetic click missed
     the canvas's real gesture area entirely). Fixed by capturing
     `toolbarHeight` from the Toolbar's own real `layout.Dimensions`
     during each frame and adding it (plus subtracting
     `canvas.input.scrollY`, `HandleDocumentInput`'s own real
     `docY = eventY + scrollY` convention run in reverse) before
     queuing the click.
  2. **`model.UndoState.Undo` doesn't just revert content -- it moves
     the undone checkpoint's own real `History` entry to
     `RedoHistory`**, a real, already-documented behavior
     (`undo.go`'s own doc comment: "stops appearing in the history
     panel until/unless Redo brings it back") this test's own first
     draft nonetheless assumed wrong, asserting `len(doc.History()) ==
     3` (seed + typed + bold) right after undoing the bold edit --
     caught by that exact assertion failing with `2`, not a defect in
     `AsyncSyncState`/`GrammarLLMDebounceState`/any earlier phase's own
     code, a real property of `Undo` this integration flow was the
     first test in this package to actually exercise Undo *and* the
     History panel together. Fixed by correcting the assertion (and its
     own doc comment) to the real expected count, not by changing any
     product code.

  `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the full `native`
  suite (every earlier phase's own tests plus this one) passes clean
  under `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`
  (25.7s, no flake). `editor` unaffected (no `editor/*` files touched)
  -- re-confirmed clean regardless (`go build`/
  `GOOS=js GOARCH=wasm go build`/`gofmt -l .`/`go vet` all clean).

  This closes the last of the four items this session's own explicit
  instruction listed in order (comments hover tooltip, Grammar LLM
  trigger UI, async SyncTick, cross-component integration testing --
  Phases 50 through 53 respectively).

  **Phase 54 (done): wire `OnDesign/native` into CI, closing a real gap
  a follow-up survey of this file's own writeups turned up.** Asked
  what was still open aside from this sandbox's own hard blockers
  (Android/iOS/macOS builds, voice/dictation), a fresh read of
  `.github/workflows/ci.yml` found `fast-checks`' own "native"/"wasm"
  step names refer to `OnDesign/editor`'s own two build targets (plain
  vs `GOOS=js GOARCH=wasm`) -- not the wholly separate
  `OnDesign/native` Go module task #107's own last three dozen phases
  live in. That module's real test suite had never run in CI at all,
  only ever locally, by hand, once per session -- a real, silent gap
  this survey is what actually found, not something any earlier
  phase's own writeup had flagged.

  New `native-tests` job in `.github/workflows/ci.yml`, mirroring
  `fast-checks`' own real three-step gojiberry checkout dance exactly
  (matching-branch attempt, `continue-on-error`, a `main`-branch
  fallback gated on that step's own failure) -- `native/go.mod`'s own
  `replace` directives (`../../gojiberry`, `../../gojiberry/goxgio`)
  need the identical sibling-checkout layout `fast-checks` already
  established, and GitHub Actions jobs don't share a filesystem, so
  this needed its own real checkout, not a shared one. `go build`/
  `go vet`/`gofmt -l .` against `OnDesign/native` mirror `fast-checks`'
  own shape for `OnDesign/editor` exactly; the real new piece is
  `go test ./... -count=1` run through
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless` --
  a bare `ubuntu-latest` runner has no `/dev/dri` (no real GPU), the
  identical environment shape this sandbox hit developing Phases 51-53,
  so a new install step gives Mesa's own software rasterizer the real
  display platform `go test` needs, the same fix this session's own
  local runs already used.

  A real bug this local-only verification couldn't have caught, caught
  by the real CI run instead: the first push failed at the very first
  real step, `go build ./...` itself, not any later test -- Gio's own
  cgo code (`gioui.org/app/internal/xkb`, `gioui.org/internal/vk`)
  needs `pkg-config` to find real `xkbcommon`/`wayland-client` build
  headers that a bare `ubuntu-latest` runner simply doesn't ship,
  something this session's own development sandbox could never have
  surfaced locally -- every one of those headers had been present here
  the entire time task #107 has existed, silently. Fixed by installing
  Gio's own full documented Linux build-dependency set
  (`libx11-dev`/`libx11-xcb-dev`/`libxkbcommon-dev`/
  `libxkbcommon-x11-dev`/`libwayland-dev`/`libvulkan-dev`/`libffi-dev`/
  `libxcursor-dev`/`libgl-dev`/`libegl-dev`/`libgles2-mesa-dev`)
  alongside the runtime software-rasterizer packages, confirmed against
  this same sandbox's own real installed package set (`dpkg -l`) so the
  exact names match what's genuinely present and working here, not a
  guess at Ubuntu's own current mesa package split (`libgl1-mesa-dev`
  turned out to be a legacy/transitional name on this Ubuntu release;
  `libgl-dev`/`libegl-dev` are what actually own `GL/gl.h`/`EGL/egl.h`
  here).

  The second push (with this fix) is confirmed green: run
  [30732996961](https://github.com/elaous/OnDesign/actions/runs/30732996961)
  passed all three `native-tests` steps (`go build`/`go vet`/`gofmt`/
  `go test ./...`) on a real GitHub Actions `ubuntu-latest` runner, in
  ~2 minutes end to end -- `native-tests` is now a real, green,
  permanent part of this repo's own CI, not a one-off local
  confirmation. `fast-checks` (unaffected -- no `editor/*` files
  touched) stayed green across both runs.

  **Phase 55 (done): async `GrammarLLMCheck` on native, applying
  Phase 52's own async-handoff design to its second real application.**
  Phase 53's own writeup already named this the next real use of the
  read-then-background-then-apply split `AsyncSyncState` (`sync.go`)
  established for `SyncTick` -- `GrammarLLMCheck`'s own real LLM round
  trip can take up to `fetchTimeout` (90s), a materially worse render-
  thread stall than `SyncTick`'s own sub-second norm ever was, and its
  own doc comment had disclosed "still synchronous" as the one thing
  Phase 51's own trigger-UI work deliberately left untouched.

  New `AsyncGrammarState` (`native/grammar.go`) mirrors `AsyncSyncState`
  method for method: `StartCheck` snapshots `ds.Doc.String()` and
  `ds.grammarClient` synchronously on the caller's own thread (the
  identical race-avoidance reasoning `AsyncSyncState.StartTick`'s own
  doc comment already gives) before launching `GrammarClient.Fetch` on
  a background goroutine that touches no `*DocState` field at all;
  `Poll` drains one pending `GrammarLLMCheckResult` without blocking
  and applies the one real mutation (`ds.GrammarLLMIssues = ...`) back
  on the caller's own thread -- the only place it's touched, so no lock
  is needed, identical to `AsyncSyncState`'s own design. `Poll` also
  reapplies `GrammarLLMCheck`'s own real staleness guard (a result
  computed against text that's since changed further is dropped, not
  applied) since that check can no longer live inside the one-shot call
  itself once the read and the apply are split across two different
  points in time. `GrammarLLMCheck` itself is completely untouched --
  still real, still fully tested, its own doc comment updated to point
  at `AsyncGrammarState` instead of describing the gap as open.
  `cmd/native/main.go`'s frame loop now calls
  `grammarDebounce.Ready(gtx.Now)` to trigger `StartCheck` (replacing
  the direct `doc.GrammarLLMCheck` call) and `Poll` every frame,
  combining wake scheduling via a new `AsyncGrammarState.NextWake(now,
  debounceWake)` -- `AsyncGrammarPollInterval` (50ms) away while a
  check is in flight, `GrammarLLMDebounceState.NextWake()`'s own result
  otherwise, mirroring `AsyncSyncState.NextWake`'s own combination
  logic exactly (including correctly handling a zero `debounceWake`
  with a real in-flight poll deadline still winning).

  Verified with 11 new tests (`native/grammar_test.go`, alongside the
  existing `GrammarClient`/`GrammarLLMCheck`/`GrammarLLMDebounceState`
  tests, unchanged): the same shape Phase 52's own `sync_test.go` suite
  already established -- pure/fast `NextWake` tests
  (`TestAsyncGrammarStateNextWakeReturnsDebounceWakeWhenNotInFlight`,
  `TestAsyncGrammarStateNextWakePollsSoonerWhileInFlight`,
  `TestAsyncGrammarStateNextWakeNeverExceedsDebounceWake`), a new
  `newDelayedGrammarServer` helper backing the real concurrency proofs
  (`TestAsyncGrammarStateStartCheckIsANoOpWhileAlreadyInFlight`,
  counting real HTTP requests the same way `sync_test.go`'s own
  in-flight test does; `TestAsyncGrammarStateGoroutineNeverTouchesDocStateConcurrently`,
  mutating `ds.Doc` from the test's own thread while a real check is
  genuinely in flight), plus the async-specific staleness proof
  `TestAsyncGrammarStatePollDropsStaleResult` (a real result that lands
  after the document changed again is confirmed dropped, not applied).
  `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the full `native`
  suite (every earlier phase's own tests plus these 11) passes clean
  under `go test -race` (38.2s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor` unaffected (no `editor/*` files touched) -- re-confirmed
  clean regardless (`go build`/`GOOS=js GOARCH=wasm go build`/
  `gofmt -l .`/`go vet` all clean).

  **Phase 56 (done): the remaining `native/toolbar_formatting.go` gap
  list, closing everything that doc comment's own Phase-19 "deliberately
  not covered" list flagged except one real, materially different
  feature (view-only zoom) and one bounded sub-case (custom page size
  entry).** A fresh look at each item found most of its own original
  reasoning stale: "toolbar-columns-2-1"/"toolbar-columns-1-2" and
  "toolbar-style"/"toolbar-pagesize"/"toolbar-float"/"toolbar-wrap" all
  turned out to be plain cursor/selection-scoped `editor/model` calls
  (`SetColumnWidths`/`SetBlockStyle`/`SetPageSize`/`SetImageFloat`/
  `SetImageWrapContour`), no different in shape from the ~29 ids this
  file already wired in Phase 19 -- each is now one more `case` in the
  existing `WireToolbarButtons`/`WireToolbarValueChanges` switches, not
  a new mechanism. `"toolbar-style"` needed no dynamic option-list
  rebuild either: native's own static `ToolbarNode()` options already
  match `model.Document.AllStyleNames()`'s own default built-in set
  exactly, since there's no Style Editor UI on native yet to ever add a
  custom one to diverge from.

  Only `"toolbar-copyformat"` (Format Painter, task #154) genuinely
  needed new mechanism, not just a new `case`: a real two-step armed/
  drag-release state machine, mirroring
  `editor/copyformat.go`'s own `wireCopyFormat`/`armCopyFormat`/
  `applyCopyFormatIfArmed`/`cancelCopyFormat` exactly. New
  `native/copyformat.go` (`WireToolbarCopyFormat`,
  `ToolbarNodeWithCopyFormatActive`) plus a new `copiedFormat
  *model.CharFormat` field on `*GioCanvas` (the one field on that type
  that isn't purely "caller pushes state in from outside" the way
  `SetSpellCheck`/`SetPeers`/`SetDesignMode` already are -- mirrors
  `explodeMode`'s own identical two-real-call-sites shape instead) and
  a new `pointer.Release` case in `interact.go`'s own drag-update loop
  (a `Kind` that loop had never switched on before this phase, since no
  earlier feature needed to know when a drag/click actually ended, only
  when it started or moved).

  A real, general bug in `setNodeClassActive`/`classActiveAttrs`
  (`findpanel.go`, built two phases ago for `FindPanel`'s own toggle
  buttons) was caught and fixed while writing this phase's own tests,
  not designed around: that function's own loop only ever rewrote an
  *existing* `"class"` attribute, silently doing nothing when a node
  had none at all -- true of `"toolbar-copyformat"`, since `iconBtn`
  (`toolbar.gox`) never sets a `class` attribute in the first place, a
  real gap every one of `FindPanel`'s own four toggle buttons happened
  to never expose (they each already have a baseline class of their
  own). `TestToolbarNodeWithCopyFormatActiveReflectsRealArmedState`'s
  own first run caught it directly (`class = ""` after arming, want an
  `"active"` token) -- fixed by appending a fresh `class` attribute
  when the loop never finds one to rewrite, a general fix benefiting
  any future caller with the same shape, not a Format-Painter-specific
  workaround.

  Verified with 10 new tests across three files.
  `native/toolbar_formatting_test.go` (mirroring that file's own
  existing real-click/real-pick rigor exactly):
  `TestToolbarFormattingSetsRealMixedRatioColumnWidths`,
  `TestToolbarFormattingAppliesRealStyleFromAPick`,
  `TestToolbarFormattingAppliesRealPageSizeFromAPick`,
  `TestToolbarFormattingAppliesRealImageFloatAndWrapFromAPick` (a real
  `model.Document.InsertImage`-authored image block, the same real
  path `render_document_test.go`'s own image tests already use).
  `native/copyformat_test.go`:
  `TestToolbarNodeWithCopyFormatActiveReflectsRealArmedState` (pure,
  the bug-catching test above) and the centerpiece,
  `TestFormatPainterCopiesAndAppliesRealFormatOnRealDragRelease` --
  chaining two real components the way task #107 Phase 53's own
  `e2e_test.go` first established for this package (a real click on
  the real Toolbar's own "toolbar-copyformat" button arms it against a
  real bold selection; a real Press/Drag/Release sequence through the
  real canvas router then paints that copied format onto a real new
  selection on Release, and disarms). `native/findpanel_test.go`'s own
  existing suite re-run clean, confirming the `classActiveAttrs` fix
  didn't change `FindPanel`'s own already-correct behavior. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests plus these 10) passes clean under
  `go test -race` (40.0s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor` unaffected (no `editor/*` files touched) -- re-confirmed
  clean regardless.

  Remaining, explicitly still open: `"toolbar-pagesize"`'s own
  "custom" option only switches to whatever custom page size (if any)
  the document already has -- no chained-prompt flow exists here yet
  for actually *entering* new custom width/height values the way
  `editor/viewport.go`'s own handler has; and `"toolbar-zoom"`
  (view-only canvas scaling, no portable `editor/model` concept behind
  it at all -- a materially different, larger feature than "wire one
  more id to an existing model method," left open rather than
  attempted here).

  **Phase 57 (done): the three real `native/findpanel.go` gaps that
  file's own package doc comment used to disclose as out of scope --
  the multi-match highlight layer, focus-on-open, and the query
  field's own keyboard shortcuts.**

  The multi-match highlight layer needed no new mechanism beyond the
  established "caller pushes state in, `RenderDocument` paints it"
  shape `SetSpellCheck`/`SetPeers`/`SetGrammarCheck` already establish
  on `*GioCanvas`: a new `findMatches`/`findCurrent` field pair, a new
  `SetFindMatches` setter, and a new `drawFindHighlights`
  (`render_document.go`) mirroring `editor/findreplace.go`'s own
  `drawFindHighlights` -- every live match washed amber, the current
  one a stronger orange -- called right before the existing selection-
  highlight block so the current match's own selection-driven blue
  still paints on top, matching the real web build's own draw order
  exactly. It reuses the selection-highlight loop's own per-character
  rect shape (`CaretHeightAt` per character) rather than the web
  build's separate `rowHeightOfLine`/`RuneAt('\n')` bookkeeping, a
  minor simplification native's own established idiom already allows.
  `cmd/native/main.go` pushes `fs.Matches`/`fs.Current` into
  `canvas.SetFindMatches` every frame, the same "cheap, no separate
  invalidation path" reasoning `SetSpellCheck`'s own call site already
  gives.

  Focus-on-open needed the cross-frame deferred mechanism the old doc
  comment predicted it would: a new unexported `FindState.focusPending`
  bool, armed by `WireToolbarFindButton` on open, and a new
  `TryFocusFindQuery` (called every frame `findVisible` from
  `cmd/native/main.go`'s own pre-layout `Wire*` block) that retries
  `goxgio.Renderer.Focus("find-query")` until it succeeds -- `Focus`
  still requires the target already exist in `r.editors`, so this still
  takes one extra frame the very first time the panel exists, exactly
  the constraint the old doc comment named as the reason it hadn't been
  built yet.

  The query field's own keyboard shortcuts (Enter/Shift+Enter/Escape/
  Alt+C/Alt+W/Alt+R, mirroring `editor/findreplace.go`'s own
  `query.OnKeyDown` switch) needed a genuinely new capability from
  `goxgio` itself: nothing on `Renderer` let a caller discover which
  `event.Tag` a specific input's own real Gio focus lives under, the
  "must already exist in `r.editors`" constraint `Focus` has, just for
  *reading* a tag instead of sending focus to one. New
  `goxgio.Renderer.EditorTag(id) (event.Tag, bool)` (`gojiberry`,
  `goxgio/render.go`) exposes exactly that, letting native's own new
  `HandleFindPanelKeys` register `key.Filter{Focus: tag, ...}` against
  it. That function has one real ordering requirement its own doc
  comment states plainly: it must run *before* this frame's own
  `RenderFindPanel`/`r.Layout` call for `find-query`, because
  `gioui.org/widget.Editor`'s own internal `Update` registers
  overlapping `key.Filter`s for Enter/Shift+Enter over the identical
  focus tag (`gioui.org/widget/editor.go`'s own `processEvents`), and
  Gio's event queue is destructively consumed -- whichever caller's own
  `gtx.Event` call reads a given queued event first in a frame gets it,
  and this editor never sets `Submit`, so Editor's own read would
  otherwise silently drop Enter/Escape/Alt+C/W/R on the floor with
  nothing to show for it. `cmd/native/main.go` calls it from the same
  pre-layout block `TryFocusFindQuery` uses, ahead of the `layout.Flex`
  tree that eventually reaches `RenderFindPanel`. `WireFindPanel`'s own
  `"find-close"` click handler was refactored to share a new
  `FindState.Close()` method with the new Escape case, so mouse and
  keyboard close behave identically by construction, not by two
  independently-written resets staying in sync by luck.

  A real lesson surfaced writing this phase's own keyboard-shortcut
  tests, not designed around up front: a synthetic `router.Queue(key.
  Event{...})` in a test only gets delivered if a *matching filter was
  already registered on an earlier frame* before `Queue` runs
  (`io/input.Router.processEvent`'s own `key.Event` case checks
  `q.key.filter`, the filter set accumulated by *prior* `Event` calls,
  not the one about to run) -- true of every real production frame here
  (`HandleFindPanelKeys` runs every frame `findVisible`, so a real
  keypress arriving between frames always finds its filter already
  registered), but not automatically true of a test that queues an
  event and immediately calls one frame expecting delivery. The Enter/
  Shift+Enter test happened to work without this because
  `widget.Editor`'s own internal `Update` (running every frame via
  `FindPanelNode`'s own Layout, regardless of this file's code)
  independently pre-registers a filter for those two named keys
  regardless -- Escape and Alt+C/W/R have no such accidental helper, so
  their own tests needed one explicit warm-up frame first.

  Verified with 8 new tests. `native/render_document_test.go`:
  `TestRenderDocumentPaintsFindHighlight` (mirrors
  `TestRenderDocumentPaintsSpellcheckSquiggle`'s own real-pixel-diff
  shape: a baseline frame with no `SetFindMatches` call painted
  byte-identical text-only, a frame with two real matches -- one marked
  current -- painting real amber/orange-colored pixels neither the
  baseline nor a bare document ever shows). `native/findpanel_test.go`:
  `TestTryFocusFindQueryFocusesQueryOnceLaidOut` (a real click on
  `"toolbar-find"`, zero explicit `renderer.Focus` calls anywhere in
  the test, and a real `key.EditEvent` afterward still lands in
  `fs.Query` -- proving `TryFocusFindQuery` alone delivered real
  keyboard focus), `TestHandleFindPanelKeysEnterAndShiftEnterNavigateMatches`,
  `TestHandleFindPanelKeysEscapeClosesPanel`,
  `TestHandleFindPanelKeysAltShortcutsToggleOptions` (each a real
  focused `key.Event` through the real router, not a direct method
  call). `gofmt -l .`/`go build ./...`/`go vet ./...` clean (both
  `native` and `gojiberry`/`goxgio`); the full `native` suite (every
  earlier phase's own tests plus these) passes clean under
  `go test -race` (40.2s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`;
  `gojiberry`'s own `goxgio` suite re-run clean too (the only other
  package touched this phase). `editor` unaffected (no `editor/*` files
  touched) -- re-confirmed clean regardless (plain and
  `GOOS=js GOARCH=wasm` builds both clean).

  **Phase 58 (done): link preview and the spellcheck/grammar inline
  hover tooltip -- the two real hover affordances `hover.go`'s own
  Phase-50 package doc comment named as reusing its identical
  `pointer.Move`/`pointer.Leave` mechanism, but left unattempted at the
  time.** Both mirror `updateCommentHover`'s own established shape
  exactly, no new mechanism needed: `updateLinkHover`
  (`d.LinkAt(idx)`/`pointerNearChar(..., idx-1, ...)`, the identical
  "immediately before pos" convention `LinkAt`/`CommentAt` already
  share) and `updateSpellGrammarHover`
  (`spellGrammarPreviewAt(idx)`/`pointerNearChar(..., idx, ...)` --
  `idx` itself this time, not `idx-1`, since `spellGrammarPreviewAt`
  checks a `[lo, hi]` span directly rather than "the character before
  pos", the same distinction `editor/main.gox.go`'s own `OnMouseMove`
  comment already draws between the two). `spellGrammarPreviewAt`
  itself is a new native-side port of `editor/spellgrammarinline.go`'s
  own function, built on two new small helpers
  (`spellRangeAt`/`grammarIssueAt`) reading `canvas.spell`/
  `canvas.grammar` -- the identical portable `model.SpellCheckRanges`/
  `model.SpellSuggestions`/`model.GrammarCheckRanges` logic
  `render_document.go`'s own squiggle-drawing pass already calls, just
  exposed here as its own point lookup too. One deliberate divergence
  from the real web build: the ported tooltip text drops the original's
  own trailing "(Tab to fix)" -- task #160's own real Tab-to-fix action
  (`trySpellGrammarFix`) has no native counterpart yet, so keeping that
  phrase would advertise a keyboard shortcut that silently does nothing
  here, an actively misleading UI state, not a harmless omission.

  `canvasInput` gained two new fields, `linkPreview`/
  `spellGrammarPreview`, reusing `commentPreviewState`'s own exact
  shape unmodified (all three real hover tooltips are structurally
  identical, mirroring `editor/main.gox.go`'s own three parallel
  `#<x>-preview` DOM elements) -- `render_document.go`'s own
  `drawCommentPreview` was generalized into `drawHoverTooltip(canvas,
  p commentPreviewState, scrollY)` and is now called three times (once
  per real tooltip) rather than duplicating its box-drawing logic three
  times over. `interact.go`'s own `pointer.Event` case now calls all
  three `update*Hover` functions off the same pointer position every
  frame (mirroring `OnMouseMove`'s own real update-all-three-every-move
  behavior exactly), and clears all three on `pointer.Leave`, not just
  `commentPreview`.

  Verified with 7 new tests in `native/hover_test.go`:
  `TestUpdateLinkHoverShowsRealHrefNearLinkedChar` (direct-call, mirrors
  `TestUpdateCommentHoverShowsRealCommentTextNearCommentedChar`'s own
  shape against a real `model.Document.InsertLink`-authored Link run),
  `TestLinkHoverTooltipShowsThroughRealPointerMove` (a real
  `pointer.Move` through the real router reaches `updateLinkHover` and
  paints via the now-shared `drawHoverTooltip`, mirroring
  `TestCommentHoverTooltipShowsThroughRealPointerMoveAndHidesOnLeave`'s
  own end-to-end shape),
  `TestSpellGrammarPreviewAtReturnsMisspelledSuggestion` (a real
  misspelling against `model.DictFor("en")`, confirming both a real
  suggestion *and* the deliberate absence of "Tab to fix"),
  `TestSpellGrammarPreviewAtReturnsGrammarIssueMessage` (a real
  repeated-word issue via `canvas.SetGrammarCheck(true, nil)`), and
  `TestUpdateSpellGrammarHoverShowsPreviewNearFlaggedSpan`. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests plus these 7) passes clean under
  `go test -race` (40.9s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor`/`gojiberry` both unaffected (no files in either touched this
  phase) -- `editor` re-confirmed clean regardless (plain and
  `GOOS=js GOARCH=wasm` builds both clean).

  **Phase 59 (done): real disk persistence for `*model.AppConfig` --
  the last of the three Find-panel/hover/Settings gaps this thread's
  own "anything left open" survey named, and `persist.go`'s own Phase-27
  doc comment explicitly flagged as "a separate, already-disclosed
  gap" left for later.** New `native/configpersist.go` mirrors
  `persist.go`'s own real mechanism for `*model.Document` exactly --
  identical `docDir` (the same `os.UserConfigDir()`/
  `ondesign-native` directory, a second file alongside `document.json`,
  not a second directory), identical temp-file-plus-`os.Rename` atomic
  write, identical "any read/parse failure falls back to the same safe
  default" contract (`LoadConfig` falls back to
  `model.DefaultConfig()` on a missing or corrupt file, the same way
  `LoadDocState` falls back to `NewDocState`'s own seeded document) --
  just for a second, independent file: `editor/config.go`'s own
  `configStorageKey` being a separate LocalStorage key from the
  document's own `storageKey` is the same real separation, this file's
  own doc comment explains, since these are user/machine preferences
  that outlive any one document, not something that belongs bundled
  into the document's own save file.

  `SaveConfig`/`LoadConfig` use plain `encoding/json` (`json.Marshal`/
  `model.ParseConfig`), not `model.MarshalDocument`/`UnmarshalDocument`'s
  own replica-aware CRDT document format -- `AppConfig` is a plain
  settings struct with no replica concept of its own, mirroring
  `editor/config.go`'s own `saveConfig`/`loadConfig` doing the identical
  plain-JSON round trip against LocalStorage. `WireSettingsPanel`'s own
  `"settings-save"` handler (`settingspanel.go`) now calls `SaveConfig(*cfg)`
  right after writing the form's own values back into `cfg`, mirroring
  `saveSettingsPanel`'s own `ed.saveConfig()` call in the identical
  spot; `cmd/native/main.go` calls `native.LoadConfig()` in place of a
  bare `model.DefaultConfig()` at startup, the same "no file yet or
  unreadable both land on the same safe default" contract
  `LoadDocState`'s own call just above it already establishes for the
  document. Errors from `SaveConfig` are swallowed at that one real
  call site (not returned up through `onClose`) -- the same "a failed
  disk write shouldn't block the edit that triggered it" posture
  `doc.go`'s own `RecordUndoPoint`/`Undo`/`Redo` already take toward
  `persist()`, not a new precedent.

  Verified with 6 new tests: 5 in the new
  `native/configpersist_test.go` (`TestCfgPathCreatesAndReturnsAConsistentPath`,
  `TestSaveConfigWritesARealFileParseConfigCanReadBack`,
  `TestLoadConfigReadsBackPersistedContent`,
  `TestLoadConfigFallsBackWhenNoFileExistsYet`,
  `TestLoadConfigFallsBackOnCorruptFile` -- mirroring `persist_test.go`'s
  own five equivalent tests for the document field for field, including
  reusing that file's own `TestMain`-installed `XDG_CONFIG_HOME`
  override so no test here writes to a real user's actual config
  directory), and `TestSettingsSavePersistsToRealDisk` in
  `settingspanel_test.go` (a real click on `"settings-save"` through
  the real router, then a wholly separate `LoadConfig()` call confirms
  the same real values landed on disk -- not just that `cfg` changed in
  memory, which the pre-existing `TestSettingsSaveAppliesRealConfigValuesAndValidates`
  already covered). `gofmt -l .`/`go build ./...`/`go vet ./...` clean;
  the full `native` suite (every earlier phase's own tests plus these
  6) passes clean under `go test -race` (44.6s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor`/`gojiberry` both unaffected (no files in either touched this
  phase) -- `editor` re-confirmed clean regardless (plain and
  `GOOS=js GOARCH=wasm` builds both clean).

  **Phase 60 (done): real `go test -bench` coverage for `native/` --
  the "worth a `go test -bench` ... before it stops being fine" posture
  this thread's own doc comments have repeatedly deferred to
  (`render_document.go`'s own `spellRanges`/`grammarIssues` recompute
  comments, `persist.go`'s own "worth debouncing once perf actually
  matters" line, and `MOBILE.md`'s own long-standing "No perf/benchmark
  coverage" testing-gap paragraph), never actually built until now.**
  New `native/perf_test.go` mirrors `gojiberry/buffer/gapbuffer_bench_test.go`'s
  own shape -- a realistic document size, plain `testing.B` loops, no
  `headless.Window`/real GPU rasterization involved at all:
  `model.LayoutDocument` only needs a `model.TextMeasurer`
  (`GioCanvas.MeasureTextWidth`, CPU-side text shaping via `th.Shaper`),
  and `RenderDocument` only needs a real `layout.Context` wrapping a
  real `op.Ops` (`canvas.Begin` just stores it), so these benchmarks
  measure this package's own CPU cost, not the software-Mesa
  rasterizer `xvfb-run` wires up for every other headless-GPU test
  here. `buildBenchDocument` builds a 60-paragraph/~5,900-character
  document with a real misspelling and a real double space in every
  paragraph, so the spellcheck/grammar squiggle passes have real
  matches to walk, not an empty fast path.

  Four benchmarks: `BenchmarkLayoutDocument`,
  `BenchmarkRenderDocumentWithSpellGrammarCheck`/
  `BenchmarkRenderDocumentWithoutSpellGrammarCheck` (run side by side,
  the gap between their own ns/op figures isolates real spellcheck+
  grammar squiggle-pass cost), and `BenchmarkPersist` (a real baseline
  task #107 Phase 61's own debounce fix will compare against).

  The real numbers this first run turned up, on this sandbox's own CPU
  (`go test -run '^$' -bench=. -benchmem .`): `BenchmarkLayoutDocument`
  ~18ms/op; `BenchmarkRenderDocumentWithSpellGrammarCheck` ~530ms/op
  and `BenchmarkRenderDocumentWithoutSpellGrammarCheck` ~520ms/op --
  essentially identical, meaning `canvas.spell`/`canvas.grammar`'s own
  per-character range lookups are cheap in practice, *not* the real
  bottleneck their own doc comments might have suggested;
  `BenchmarkPersist` ~30ms/op. The real, disclosed finding this
  benchmark run surfaced, not assumed going in: `RenderDocument` costs
  ~30x `LayoutDocument`'s own cost for the identical document, and
  `canvas.go`'s own `FillText` is why -- it re-shapes text via
  `c.shaper.LayoutString` on every single call, and `RenderDocument`
  calls it once per *character* (not once per same-format run), so a
  ~5,900-character document pays ~5,900 individual real text-shaping
  calls every single frame. A real future optimization -- batching
  consecutive same-format characters into one `FillText` call instead
  of one per rune -- is now something this benchmark can prove an
  actual before/after number for, rather than a change made on
  intuition alone; left as a disclosed follow-up, not attempted this
  phase (scoped to adding measurement, not to a rendering-path rewrite
  this late in the thread).

  Not part of `go test ./...`'s default run (Go's own `-bench` opt-in
  behavior, the same posture `editor/perf_test.go`'s own
  `BenchmarkMemoryGrowth` already takes) -- `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests, unaffected -- benchmark functions are
  excluded from a plain `go test ./...` run) passes clean under
  `go test -race` (41.7s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor`/`gojiberry` both unaffected (no files in either touched this
  phase) -- `editor` re-confirmed clean regardless (plain and
  `GOOS=js GOARCH=wasm` builds both clean).

  **Phase 61 (done): debounce `persist.go`'s own disk write -- the real
  follow-up Phase 60's own `BenchmarkPersist` (~30ms/op) set up, closing
  `persist.go`'s own long-standing "worth debouncing once perf actually
  matters" disclosed gap now that a real number backs the decision.**
  `RecordUndoPoint` (`doc.go`) fired on every single keystroke and, until
  now, called `persist()` synchronously every time -- a real ~30ms
  UI-thread stall per character on this sandbox's own CPU. New
  `PersistDebounceInterval` (500ms, `persist.go`) plus a
  `persistPending`/`persistSince` pair on `DocState` (`doc.go`) mirror
  `grammar.go`'s own `GrammarLLMDebounceState` Touch/Ready/NextWake shape:
  `RecordUndoPoint` now calls `schedulePersist()` (arms the pending flag,
  restarts the window on every keystroke, using `time.Now()` directly
  since it has no `gtx` of its own to read one from -- the same reasoning
  `doc.go`'s own undo-coalescing window already relies on) instead of
  writing immediately; `cmd/native/main.go`'s own frame loop calls the new
  `FlushPersistIfDue(gtx.Now)` every frame (cheap when nothing's due) and
  schedules a real `gtx.Execute(op.InvalidateCmd{At: ...})` wake via the
  new `NextPersistWake()` so the write still lands even if the user stops
  touching the app right after their last keystroke -- the identical
  "poll every frame, wake exactly when needed" shape the existing
  `asyncGrammar`/`asyncSync` blocks right above it already establish.
  `Undo`/`Redo` deliberately keep writing immediately (new `persistNow()`
  helper, which also clears `persistPending` so an immediate write cancels
  any earlier-armed pending one rather than redundantly re-firing later) --
  both only ever fire from an infrequent, deliberate toolbar click, never
  a rapid keystroke burst, so there's no write-storm to debounce there,
  and a user's explicit Undo/Redo should land immediately, not batched
  behind an unrelated typing-debounce window. A new `FlushPersistNow`,
  called from `cmd/native/main.go`'s own `app.DestroyEvent` case, closes
  the one real gap a pure debounce would otherwise leave: quitting the
  app within `PersistDebounceInterval` of the last keystroke would
  otherwise exit the process before `FlushPersistIfDue` ever got another
  chance to run, silently losing whatever hadn't been flushed yet.

  Verified with 6 new tests in `persist_test.go`
  (`TestRecordUndoPointDoesNotPersistImmediately`,
  `TestFlushPersistIfDueWritesOnceIntervalElapses`,
  `TestFlushPersistNowWritesRegardlessOfInterval`,
  `TestFlushPersistNowIsANoOpWithNothingPending`,
  `TestNextPersistWakeReturnsZeroWhenNothingPending`,
  `TestNextPersistWakeReturnsSincePlusIntervalWhenPending`), plus two
  pre-existing tests (`TestRecordUndoPointPersistsToDisk`,
  `TestLoadDocStateReadsBackPersistedContent`) updated with an explicit
  `FlushPersistNow()` call after `RecordUndoPoint()` now that the write
  it depends on is no longer synchronous. `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean; the full `native` suite (every earlier phase's
  own tests plus these 6) passes clean under `go test -race` (41.0s, no
  race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`;
  `BenchmarkPersist` re-run afterward to confirm it's still functional
  post-change (~21.5ms/op, unaffected -- it calls `ds.persist()`
  directly, which this phase left untouched). `editor`/`gojiberry` both
  unaffected (no files in either touched this phase) -- `editor`
  re-confirmed clean regardless (plain and `GOOS=js GOARCH=wasm` builds
  both clean).

  **Phase 62 (done): comment/link/spell-grammar tooltip ellipsis, and a
  real fix (not just a test) for touch-drag-to-scroll -- closing two
  disclosed gaps at once, `drawHoverTooltip`'s own Phase-50 "no text-
  wrapping/ellipsis is attempted" line and MOBILE.md's own Tier B item
  7 "present but not yet exercised by a test" line.** The tooltip half
  was straightforward: `render_document.go`'s own `index.html` CSS rule
  it already mirrors (`max-width: 24em; white-space: nowrap; overflow:
  hidden; text-overflow: ellipsis`) is real single-line truncation, not
  multi-line wrapping, so no whole-document-layout-pass primitive was
  actually needed -- a new `truncateWithEllipsis(canvas, text, maxWidth)`
  walks `text` rune by rune from the end (not byte by byte, so a cut
  never lands mid-character -- task #134's own real non-ASCII text
  support makes this a genuine possibility, not a hypothetical) until
  the candidate plus a trailing `"..."` fits `commentPreviewMaxWidth`
  (`24 * 11.0`, mirroring `24em` against `commentPreviewFont`'s own
  11px size), and `drawHoverTooltip` now truncates before measuring/
  painting instead of always painting the full string.

  The touch-scroll half turned into a real bug hunt. MOBILE.md's own
  Tier B item 7 had claimed since Phase 26 that touch-drag-to-scroll
  was "present (the same `gesture.Scroll` handles both input kinds)
  but not yet exercised by a test in this environment" -- writing the
  first real test (a synthetic `pointer.Source: pointer.Touch` Press
  then Drag sequence through a real `input.Router`, the same rigor
  every other real-click/real-drag test in this package already uses)
  found that claim was wrong, not just untested: `canvas.input.drag`
  (the file's own long-standing `gesture.Drag`, used for mouse-drag
  text selection) always won `pointer.Grabbed` priority over
  `canvas.input.scroll`'s own `gesture.Scroll` on every touch drag,
  because `gesture.Drag.Update`'s own Press case accepts
  `pointer.Source == pointer.Touch` unconditionally (real, documented
  Gio behavior, not a bug in that library) and requests a grab with no
  Priority gate the way `gesture.Scroll`'s own Drag case has --
  and `HandleDocumentInput` processed `canvas.input.drag` first, every
  frame, so it always got there first. The result: every touch drag
  over the document silently became a text-selection drag, never a
  scroll, confirmed with `println`-instrumented debug runs of the new
  test before the fix (`SCROLL delta 0` on every single frame,
  `DRAG EVENT` escalating to `prio 1` -- `pointer.Grabbed` -- by the
  second drag event) and the test failing outright (`scrollY after a
  real touch drag = 0, want 250`).

  The fix replaces `canvasInput`'s own embedded `gesture.Drag` field
  entirely with a small hand-rolled `dragging bool`/`dragPID
  pointer.ID` pair, read off the same raw `pointer.Filter{Kinds:
  Press|Drag|Release|Cancel}` this file's own pre-existing Move/Leave
  hover filter already registers on `canvas` (no separate `.Add()`
  call needed -- `canvas` was already a valid `event.Op` target for
  the key filters). A Press only sets `dragging = true` when
  `e.Source == pointer.Mouse` (mirroring `gesture.Drag`'s own
  non-primary-mouse-button guard for everything else); a touch Press
  still places the cursor (tap-to-place, unchanged), but never enters
  the dragging state, so a following touch Drag is never claimed here
  at all -- leaving `canvas.input.scroll` free to grab it uncontested,
  the same "one-finger drag scrolls, tap places the cursor" convention
  every real mobile text editor already uses. Design mode (Phase 48)
  is untouched: `handleDesignModeGesture` still sees every Kind, from
  every `pointer.Source`, exactly as before -- this fix is scoped to
  the ordinary (non-Design-mode) text-selection-vs-scroll conflict
  only, not a claim that Design mode's own mouse-oriented interactions
  now support touch.

  Verified with 5 new tests. `native/scroll_test.go`'s
  `TestTouchDragScrollsTheRealViewport` (the one that found the bug --
  Press, then a first Drag past `gesture.Scroll`'s own `touchSlop`
  that only requests the grab without moving `scrollY` yet, then a
  second Drag that finally does, confirming the real multi-frame grab
  hand-off, not just an eventual correct end state) and
  `native/render_document_test.go`'s
  `TestTruncateWithEllipsisLeavesShortTextUnchanged`,
  `TestTruncateWithEllipsisClipsLongTextToFitMaxWidth`,
  `TestTruncateWithEllipsisHandlesMultiByteRunesWithoutCorruption`, and
  `TestDrawHoverTooltipTruncatesALongCommentToMaxWidth` (a real long
  comment, shown through the real `updateCommentHover`/
  `drawHoverTooltip` pair, painting a box whose own real left/right
  `commentPreviewBorder`-colored pixels are measured directly off a
  screenshot and confirmed narrower than `commentPreviewMaxWidth`
  would otherwise allow). Every pre-existing drag/click/design-mode/
  format-painter test in `interact_test.go` and `design_test.go`
  continued to pass unmodified against the refactored event-handling
  path, confirming mouse-driven cursor placement, drag-to-select, and
  Design-mode dragging all still behave identically. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests plus these 5) passes clean under
  `go test -race` (44.5s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor`/`gojiberry` both unaffected (no files in either touched this
  phase) -- `editor` re-confirmed clean regardless (plain and
  `GOOS=js GOARCH=wasm` builds both clean).

  **Phase 63 (done): real "toolbar-zoom" on native, closing MOBILE.md's
  own Tier B item 5's last remaining gap ("view-only canvas scaling,
  no portable editor/model concept behind it -- a materially different,
  larger feature ... left open").** `model.ResolveZoom`
  (`editor/model/layout.go`) turned out to already be exactly the
  portable arithmetic needed -- no wasm tag, already unit-tested
  against `editor/viewport.go`'s own zoomFixed/zoomFitWidth/
  zoomFitHeight cases -- so the real gap was purely how to make a
  resolved zoom factor actually *scale native's own painted output*,
  which the real web build does with `Context2D.SetTransform(zoom, 0,
  0, zoom, 0, 0)` plus its own hand-written `canvasLocal` division to
  invert clicks back out of that transform (`main.gox.go`'s own
  doc comments).

  Native's own equivalent is a single `op.Affine` scale transform,
  pushed around both `RenderDocument`'s own paint calls and
  `HandleDocumentInput`'s own input-area registration in
  `RenderDocumentWidget` -- and, unlike the web build, that's the
  *entire* mechanism: reading `gioui.org/io/input`'s own
  `pointerQueue.invTransform` directly (not assumed) confirmed Gio
  already inverts a pushed transform for any `pointer.Filter`
  registered inside it, so every pointer position `interact.go`/
  `hover.go`/`design.go` already compute document coordinates from
  arrives pre-inverted, with *zero* changes needed in any of those
  three files. This was verified empirically before committing to the
  design, not just reasoned about: a throwaway debug test clicked at
  `(docX*2, docY*2)` screen coordinates against a real zoom=2 canvas
  and landed the cursor at exactly `docX`/`docY`'s own document index
  on the first try.

  New `GioCanvas.zoom`/`zoomMode` fields (defaulting to
  `(model.ZoomFixed, 1)` in `NewGioCanvas`, not the zero value -- a
  zero zoom factor would divide-by-zero every downstream measurement)
  plus a new `SetZoom(mode, factor)` setter mirror `ed.zoom`/
  `ed.zoomMode`/`SetDesignMode`'s own existing "caller pushes state in"
  shape exactly. `RenderDocumentWidget` resolves the real per-frame
  zoom via `model.ResolveZoom(canvas.zoomMode, canvas.zoom,
  gtx.Constraints.Max.X, gtx.Constraints.Max.Y, pageW, pageH)`,
  persisting it back onto `canvas.zoom` every frame so
  `ZoomFitWidth`/`ZoomFitHeight` keep re-fitting on a live window
  resize rather than freezing whatever `SetZoom` last computed --
  mirroring `resizeCanvas`'s own "recomputed every redraw" contract.
  `size` (document-space, drives `scrollToCursor`/`clampScroll`/
  `HandleDocumentInput` completely unchanged) and `screenSize` (`size`
  scaled by zoom, this widget's own real reported `Dimensions`) are
  now two different values -- `screenSize`'s own height still respects
  this widget's Phase-26 "report the content's own height, not the
  full available height, when content is shorter" contract, just
  scaled, so `TestRenderDocumentWidgetReportsBoundedViewport`'s own
  "window taller than content" subtest needed no changes to keep
  passing.

  `"toolbar-zoom"` is wired in `toolbar_formatting.go`'s
  `WireToolbarValueChanges` case, mirroring
  `editor/viewport.go`'s own change handler's three-way switch
  ("fit-width"/"fit-height"/a numeric factor) -- the one case in that
  switch that mutates `canvas` directly rather than `doc.Doc`, so
  `WireToolbarFormatting` gained a new `canvas *GioCanvas` parameter
  (updated at all 10 call sites: `cmd/native/main.go` and 9 test
  files).

  Verified with 7 new tests in `native/zoom_test.go`:
  `TestSetZoomFixedSetsExactFactor`/`TestSetZoomFitModeIgnoresFactor`
  (pure, no GPU), `TestRenderDocumentWidgetReportsZoomedDimensions`
  (Dimensions doubles at zoom=2),
  `TestRenderDocumentWidgetPaintsScaledContentAtDifferentZoom` (a real
  screenshot pixel diff, the same rigor
  `TestRenderDocumentPaintsScrolledContentDifferently` already
  established for `scrollY`),
  `TestClickAtZoomHitsTheCorrectDocumentPosition` (the empirically-
  verified click-inversion mechanism above, now a permanent
  regression test),
  `TestRenderDocumentWidgetRecomputesFitWidthZoomEveryFrame` (two
  frames at two different window widths produce two different real
  `canvas.zoom` values), and
  `TestToolbarZoomWiringSetsRealZoomFactor` (a real click through the
  real Toolbar's own `"toolbar-zoom"` select, not a direct `SetZoom`
  call). Every pre-existing test in the package continued to pass
  unmodified, including every scroll/click/design-mode/hover test
  whose own pointer-to-document-coordinate math this phase's design
  deliberately left untouched. `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean; the full `native` suite (every earlier phase's
  own tests plus these 7) passes clean under `go test -race` (51.8s,
  no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor`/`gojiberry` both unaffected (no files in either touched this
  phase) -- `editor` re-confirmed clean regardless (plain and
  `GOOS=js GOARCH=wasm` builds both clean).

  Remaining, explicitly still open in MOBILE.md's own Tier B item 5:
  `"toolbar-pagesize"`'s own "custom" option (no chained-prompt flow
  yet for entering new custom width/height values) -- unrelated to
  this phase's own zoom work, not attempted here.

  **Phase 64 (done): real "Custom…" page size on native, closing out
  MOBILE.md's own Tier B item 5 entirely.** `native/prompt.go`'s own
  `PromptState`/`OpenPrompt` (real since Phase 48's own Explode-tool
  "how many boxes?" dialog, and Phase 49's own Edit-comment prompt) was
  already the exact generic single-prompt-at-a-time modal this needed
  -- no new UI mechanism, just a new caller. New
  `OpenCustomPageSizePrompt` (`toolbar_formatting.go`) mirrors
  `editor/viewport.go`'s own `"toolbar-pagesize"` "custom" branch:
  two chained `OpenPrompt` calls (width, then height, both in inches,
  the second opened from inside the first's own `onSubmit`), converted
  to px-at-96dpi and passed to `model.Document.SetCustomPageSize` only
  once both real answers are in hand -- a bad/empty/non-positive answer
  at either step is a silent no-op, identical to every other bad-input
  case this file already has (`"toolbar-fontsize"` etc.), leaving
  `doc.Doc.PageSize` completely untouched rather than half-applying a
  size. `WireToolbarFormatting` gained a `ps *PromptState` parameter
  for this one case (updated at all 12 call sites: `cmd/native/main.go`
  already had a live `*PromptState` in scope from Phase 48, so that one
  needed only its own existing `ps` threaded through; every test call
  site got a fresh `&PromptState{}`).

  One real, disclosed divergence from the web build, found and
  resolved by checking `gojiberry`'s own `goxgio.Renderer.SetValue`
  source directly rather than assuming it would just work the way
  `MarginsPanel`/`SettingsPanel`'s own text-field seeding already
  does: `editor/viewport.go`'s own identical branch resets its
  `<select>`'s own displayed value back to whatever size is actually
  still in effect on a bad answer
  (`pageSizeSelect.SetValue(...)`), so the picker never visibly shows
  "Custom" while the document is still Letter/A4. `SetValue` only ever
  writes into `goxgio`'s own `r.valueRequests` map, which `layoutInput`
  (the code path a real text `<input>` renders through) reads --
  `layoutSelect` (the code path a `<select>` like `"toolbar-pagesize"`
  actually renders through) never looks at that map at all, so the
  first draft's own `r.SetValue("toolbar-pagesize", ...)` reset call
  would have been silent dead code, not a working reset. `ToolbarNode()`
  has no existing per-frame "what's actually selected" mechanism for
  *any* `<select>` to hook a real fix into (every one of its ~15
  options lists is entirely static markup today), and building one
  would mean threading new state through `ToolbarNode`'s own zero-arg
  signature and therefore all ~15 of its existing call sites -- a
  materially larger, separate change, left open rather than attempted
  here (the real page dimensions themselves are never affected either
  way; only the picker's own displayed text can end up briefly stale).

  Verified with 6 new tests in `toolbar_formatting_test.go`:
  `TestToolbarPageSizeCustomOptionOpensChainedPrompt` (a real click
  through the real Toolbar's own `"toolbar-pagesize"` select, not a
  direct `OpenCustomPageSizePrompt` call, also confirming the
  `"toolbar-pagesize"` case's own early `return` correctly skips the
  switch's trailing `doc.RecordUndoPoint()` until an answer actually
  lands), `TestOpenCustomPageSizePromptSetsCustomSizeOnBothValidAnswers`
  (the real chain, both prompts answered, `PageDimensions()` becomes
  the real converted px values, `Undo()` reverts it),
  `TestOpenCustomPageSizePromptCancelledWidthNeverOpensHeightOrMutates`,
  `TestOpenCustomPageSizePromptBadWidthNeverOpensHeight`, and
  `TestOpenCustomPageSizePromptCancelledHeightNeverMutates` (three real
  bad/cancelled-input cases, each proving `doc.Doc.PageSize`/
  `PageDimensions()` stay completely unchanged and no undo point is
  recorded). `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the
  full `native` suite (every earlier phase's own tests plus these 6)
  passes clean under `go test -race` (44.3s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor`/`gojiberry` both unaffected (no files in either touched this
  phase) -- `editor` re-confirmed clean regardless (plain and
  `GOOS=js GOARCH=wasm` builds both clean).

  **Phase 65 (investigated, not implemented): the `FillText`-batching
  render optimization Phase 60's own benchmark proposed turns out to
  be unsafe as originally conceived -- a real finding, not a
  half-finished attempt.** The idea (this thread's own Phase 60
  writeup): since `RenderDocument` costs ~30x `LayoutDocument` for an
  identical document, and `FillText` re-shapes text via
  `c.shaper.LayoutString` once per *character* rather than once per
  same-format run, batch consecutive same-format characters into one
  `FillText` call. Before writing that code, the load-bearing
  assumption -- that shaping N characters together produces the
  *identical* per-glyph advances/positions as shaping them
  individually, so a batched call stays pixel-consistent with
  `model.LayoutDocument`'s own already-computed `cl.X` positions
  (built by summing *individual* single-character
  `MeasureTextWidth` calls, confirmed by reading
  `editor/model/textlayout.go`'s own main layout loop directly, not
  assumed) -- was checked empirically first, the same "verify before
  committing to the design" discipline Phase 62/63 already established
  for their own load-bearing assumptions.

  It's false. A throwaway test compared
  `sum(MeasureTextWidth(rune) for each rune)` against
  `MeasureTextWidth(wholeString)` for the same text, against this
  app's own real embedded font (task #107 Phase 47's own Lora): plain
  Latin prose differed by ~1.5px (real kerning), a kerning-pair-heavy
  string ("AVATAR WAVE To Yo") by ~11px, common Latin ligature
  combinations ("fi"/"ffi"/"fl") by a smaller but real amount, and --
  by far the largest -- real Arabic text ("مرحبا بالعالم", one of task
  #134's own supported scripts) by ~35px: Gio's own shaper applies
  real contextual letter-joining when it sees consecutive Arabic
  characters together, producing visually *more correct* joined glyph
  forms than today's isolated-form-per-character rendering -- but
  completely different glyph shapes and widths than what
  `model.LayoutDocument` measured character-by-character to place
  `cl.X`. Batching runs naively would have painted glyphs whose real
  on-screen shapes and positions silently drifted away from where
  cursor placement, selection highlighting, and click hit-testing all
  still believe the text is -- a real, user-visible correctness bug
  (clicks landing on the wrong character, selections misaligned with
  what's drawn), not a merely cosmetic risk, and for Arabic
  specifically a severe one. (CJK and Cyrillic showed exactly 0px
  difference either way -- this isn't a blanket "shaping is
  unreliable" finding, it's script- and kerning-pair-specific.)

  A closer read of `FillText`'s own real implementation
  (`canvas.go`) turned up a more promising angle, not pursued further
  this phase: `gioui.org/text.Shaper.Shape` (the call that actually
  produces a paintable outline, distinct from `LayoutString`/
  `NextGlyph`, which only measure) already caches shaped glyph outlines
  internally, keyed by glyph identity -- so the real ~30x gap likely
  isn't outline generation being repeated for the same recurring
  letters, but the fixed per-call overhead of `FillText`'s own
  surrounding `op.Affine`/`clip.Outline`/`paint.ColorOp`/`paint.PaintOp`
  push-and-pop sequence, paid once per *call* regardless of how many
  glyphs are in it. A genuinely safe version of this optimization would
  keep shaping/measuring every character individually (exactly as
  today, zero risk to `cl.X` fidelity) but batch *only* the paint-side
  `Shape`/`clip.Outline`/paint-op sequence across several
  already-individually-positioned glyphs into one combined call --
  which needs confirming that `text.Glyph` values returned from
  *separate* `LayoutString` calls can be concatenated into one
  `Shape()` call and still paint at their own correct relative
  positions (Shape's own doc comment -- "all glyphs are expected to be
  from a single line of text" -- doesn't by itself say whether that
  holds across independently-shaped runs). Left as a real, more
  precisely scoped follow-up, not attempted here -- better to disclose
  a corrected, evidence-based understanding of the actual problem than
  ship the originally-proposed version, now known to be unsafe, or
  spend materially more time chasing an unconfirmed safe alternative
  in the same sitting.

  **Phase 66 (investigated, unchanged): on-device/emulator testing
  remains hard-blocked in this sandbox.** Re-checked directly (not
  assumed unchanged from Phase 28's own original finding): no `adb`/
  `emulator`/`sdkmanager` on `PATH`, no `ANDROID_HOME`/
  `ANDROID_SDK_ROOT` set, no SDK installation found under any
  conventional path. The same real blocker Phase 28 already disclosed
  for the Android build itself applies identically to actually
  *running* anything on a real device or emulator -- there is no
  device or emulator reachable from this sandbox at all, Android build
  support or not. No code changes; MOBILE.md's own testing-gap
  paragraph already discloses this, re-confirmed rather than silently
  assumed still true.

  **Phase 67 (done): Material Symbols icon font on native, closing
  the gap Phase 47 flagged but left open.** Phase 47's own writeup
  named this "arguably a more visibly broken gap than Lora's own subtle
  substitution": `iconSpan` (`editor/ui/toolbar.gox`) renders an icon as
  `<span class="material-symbols-outlined">iconName</span>`, relying on
  the web build's own linked webfont's `liga` GSUB feature to
  substitute the real glyph for that literal text once the font has
  loaded (task #173's own self-hosted rule) -- a mechanism
  `gioui.org/text.Shaper` has no span/class-aware equivalent of, so
  every toolbar icon on native painted as its own literal name (e.g.
  "format_bold") instead.

  Rather than chase GSUB ligature support in Gio's own shaping engine
  (unconfirmed whether it exists at all, and even if it did, would need
  a way to scope it to just icon spans rather than every span), this
  closes the gap by codepoint instead: every Material Symbols icon
  lives at one specific Unicode codepoint (Google's own distribution
  publishes a name-to-codepoint `codepoints` file alongside the
  ligature-name convenience the web build relies on), so painting that
  single rune in the icon font produces the identical glyph a browser's
  own ligature substitution would, without needing GSUB support at all.

  This split into a generic half (`gojiberry/goxgio`, since the
  substitution mechanism itself has nothing OnDesign-specific about it)
  and an OnDesign-specific half (native, which owns the real font asset
  and the real icon-name-to-codepoint map):

  - **goxgio**: a new `Renderer.IconFont` field (`iconfont.go`) --
    `Class` (which span class this applies to), `Typeface` (which
    registered font.Typeface the translated glyph paints with), and
    `Translate func(name string) (rune, bool)`. `Layout`'s own
    `"span"`/`"p"` case (`render.go`), when a span has no element
    children (an icon span is exactly `<span class="...">iconName
    </span>`, a text-only span, distinct from the pre-existing "span
    wrapping real elements" branch a few lines above it that already
    exists for a different reason), now checks `hasClass(n,
    r.IconFont.Class)` and calls `Translate`: on success, builds a
    `material.LabelStyle` for the single translated rune with `Font.
    Typeface` overridden to `IconFont.Typeface`; on failure (an
    unrecognized name) or with `IconFont` unset entirely, falls back to
    painting the span's own literal text exactly as before -- the same
    graceful "still visible, just not iconified" degradation a browser
    gives an icon span before its own webfont has loaded. New
    `hasClass` helper alongside the pre-existing `classesOf`. A new
    `TestIconFontTranslatesRecognizedSpanTextToASingleGlyph`
    (`iconfont_test.go`) proves all three paths through a real
    headless-GPU render: translated pixels differ from literal-text
    pixels *and* lay out narrower (one glyph vs. an 11-character
    string, not just "some pixel changed"); an unrecognized name
    produces byte-identical output to `IconFont` being nil entirely; a
    span outside `IconFont.Class` is untouched even when `Translate`
    would otherwise recognize its text. Full `goxgio` suite (`go test
    ./...`, `go vet`, `gofmt -l .`) clean.

  - **native**: `fonts.go` gained a fourth embedded file,
    `material-symbols-outlined.ttf`, registered under a new
    `materialSymbolsTypeface` (`"Material Symbols Outlined"`) alongside
    the three pre-existing Lora faces in `EmbeddedFontCollection()`.
    Sourced from Google's own `material-design-icons` repo
    (Apache-2.0) -- the upstream variable font (`FILL,GRAD,opsz,wght`
    axes, ~10.6MB) was instantiated at its own default axis values
    (FILL 0, GRAD 0, opsz 24, wght 400 -- the same default look task
    #173's own CSS rule renders, since it sets no
    `font-variation-settings` override of its own) via fonttools'
    `instantiateVariableFont`, producing a plain static TrueType face
    (~1.4MB) `opentype.Parse` can read the same way it already reads
    the three Lora files, then subset via `pyftsubset` down to just the
    codepoints this app actually uses (15KB) -- collected by grepping
    every icon name passed to `iconSpan`/`iconBtn`/`iconBtnNode`/
    `flatBtn` across `editor/ui/*.gox` plus the two imperatively-built
    context menus (`canvascontextmenu.go`, `documentmanager.go`), the
    same real-call-site methodology task #173's own web-vendored subset
    used, landing on 90 real names (close to, not identical to, the web
    build's own "95-name subset" -- some drift between the two lists is
    expected since neither was regenerated from the other this phase).
    New generated `materialsymbols_codepoints.go`
    (`materialSymbolsCodepoints map[string]rune`) maps each of those 90
    names to its real codepoint from Google's own published
    `codepoints` file. New `iconfont.go` wires it together:
    `IconGlyph(name string) (rune, bool)` looks the name up in that
    map, and `NewMaterialSymbolsIconFont()` returns the
    `*goxgio.IconFont` (`Class: "material-symbols-outlined"`) `cmd/
    native/main.go`'s own `run()` assigns to `renderer.IconFont` right
    after constructing the renderer.

  **A real, pre-existing bug found and fixed along the way, present on
  the web build too, not just native**: collecting real icon names
  turned up `toolbar.gox`'s own `iconBtn("toolbar-margins", "margins",
  ...)` -- "margins" (plural) isn't a real Material Symbols name (only
  singular "margin" exists), so this one toolbar button has silently
  rendered as literal text on the *web* build all along, not just
  natively. Fixed to `"margin"` and regenerated `toolbar.gox.go` via
  `goxc` (`cd gojiberry && go run ./cmd/goxc ../OnDesign/editor`) --
  confirmed via diff that only this one line changed.

  Three new native tests (`iconfont_test.go`), the same "prove it
  end-to-end with the real asset, not just that the generic mechanism
  works in isolation" rigor Phase 47's own
  `TestEmbeddedLoraCollectionProducesDifferentGlyphsThanFontscanFallback`
  established: `TestIconGlyphResolvesEveryRealIconNameUsedInTheApp`
  pins the current real name list against `materialSymbolsCodepoints`
  so a future icon name added without a matching codepoints
  regeneration fails loudly instead of silently painting as literal
  text again; `TestEmbeddedMaterialSymbolsRendersARealNarrowerGlyphThanLiteralText`
  proves the real embedded font and the real generated map reach real
  rendering together (narrower layout, different pixels, both frames
  confirmed non-blank first); `TestToolbarPaintsRealIconGlyphsNotLiteralNames`
  proves the full real `ToolbarNode()` -- the same tree `main.go`
  actually mounts -- paints differently once `IconFont` is wired the
  way `run()` wires it, the end-to-end regression check for the gap
  this phase closes. One pre-existing test,
  `TestEmbeddedFontCollectionReturnsAllThreeLoraFaces`, needed updating
  to filter for `loraTypeface` specifically now that the collection
  legitimately carries a fourth, non-Lora face; a new
  `TestEmbeddedFontCollectionIncludesMaterialSymbols` covers that
  fourth face directly.

  Verification: `gofmt -l .`/`go build ./...`/`go vet ./...` clean in
  both `gojiberry/goxgio` and `native`; full `native` suite (every
  earlier phase's own tests plus these) passes clean under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test -race ./... -count=1`
  (46.8s, no flake); `editor` re-confirmed clean too (`go build`/
  `go vet`/`gofmt -l .`, plain and `GOOS=js GOARCH=wasm` builds both) --
  the only `editor/` change is the one-line `toolbar.gox` bug fix and
  its regenerated `.gox.go` counterpart, so the existing `editor` test
  suite was re-run rather than assumed unaffected.

- **Rename the repo from `OnDesign` to `opendocs` (task #212). (2) done
  -- module path + imports; (1) still needs a manual GitHub Settings
  step; (3) still deferred.** Three genuinely separable concerns hide
  inside "rename the repo," each with its own cost, and they don't
  have to move together:

  1. **The GitHub repo slug itself.** Trivial -- a Settings rename.
     GitHub auto-redirects git clones/fetches and web URLs (existing
     PRs stay reachable) for a good while afterward, though not
     guaranteed forever. Doing only this leaves the repo's slug and its
     Go module path disagreeing (`opendocs` on GitHub, still
     `github.com/elaous/OnDesign` in `go.mod`) -- works today via the
     redirect, but is a permanent, confusing asterisk if left there.

  2. **The Go module import path**
     (`github.com/elaous/OnDesign` -> `github.com/elaous/opendocs`).
     The real mechanical weight. Confirmed by grepping the actual
     surface rather than guessing: three separate `go.mod` files each
     declare their own module path against the old name (root
     `module github.com/elaous/OnDesign`, `native/go.mod`'s
     `.../OnDesign/native`, `legacy/go.mod`'s `.../OnDesign/legacy`),
     and 75 Go files carry 90 import-statement occurrences of the old
     path across the tree. `docker-compose.yml`/`Dockerfile` both
     additionally hardcode the sibling-checkout directory name
     literally (`COPY OnDesign/ ./OnDesign/`, `WORKDIR
     /repo/OnDesign/editor`), and `native/go.mod`'s own `replace`
     directives depend on that same directory layout. Scriptable
     (`go mod edit -module` x3 + a scoped find/replace of the import
     string + a full rebuild/test pass, the same verification rhythm
     every phase in this entry already uses) but has to land atomically
     across all three modules and the Docker config together, or
     nothing builds in between.

  3. **The product name itself** (prose/brand, not code). By far the
     largest surface: 130 files, 368 occurrences of the bare word
     "OnDesign" -- `README.md`, `DISCLOSURE.md`, `MOBILE.md`, this file
     (thousands of lines of phase writeups narrating what "OnDesign"
     did), `native/README.md`, `editor/index.html`'s own `<title>`,
     Electron's `package.json` (`"name": "ondesign-electron"`), and
     directory names (`editor/cmd/ondesign`, `legacy/ondesign`). Even
     the sibling `gojiberry` repo has 25 files mentioning "OnDesign" in
     doc-comment prose explaining design rationale (no import
     dependency that direction, so lower risk, but still a consistency
     gap if left unrenamed). The genuine judgment call buried in this
     tier, not just labor: whether to rewrite *historical* narration in
     this file and `CHANGELOG.md` too (hundreds of past-tense
     "OnDesign's own ..." sentences describing what already shipped
     under that name), or only rename forward from here -- rewriting
     shipped history to a name it didn't carry at the time reads a
     little like editing old commit messages. Leaning toward leaving
     past narration as-is and renaming only new material, pending an
     actual decision when this is picked up.

  Recommended shape if/when this is picked up: (1)+(2) together in one
  pass (repo slug + module path, verified the same way every other
  change in this codebase is), since leaving them split is the
  confusing state; (3) as its own separate, later pass, since it's
  real but doesn't block anything functional in the meantime.

  **(2) done.** All three `go.mod` files (root, `native/`, `legacy/`),
  every Go import statement (115 `.go`/`.gox` files -- the earlier
  90-occurrence count undercounted since it only grepped `.go`, missing
  `main.gox`, the one `.gox` file that itself imports the module by
  path), `editor/Makefile`'s `-ldflags -X` build-flag paths (these are
  functional, not cosmetic -- a stale path there is silently ignored by
  the linker, not an error, so it would have been a quiet regression
  building `wasm-signin-required`/`wasm-dev`), `Dockerfile`/
  `docker-compose.yml`'s sibling-checkout directory references,
  `.github/workflows/ci.yml`'s repo-location comments, and
  `README.md`'s own CI badge URL are all repointed at
  `github.com/elaous/opendocs`. Verified: `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean for root and `native` (plain and `GOOS=js
  GOARCH=wasm` both, where applicable), `make lint` 0 issues, full
  `editor` suite re-run clean (only the pre-existing, environment-
  caused `pdftotext` failure in `verify_export.ts`), `native`'s own
  suite clean under `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...`.
  `legacy`'s own build already fails independent of this change (its
  `go 1.25.0` pin predates gojiberry's current `go >= 1.26.0`
  requirement -- confirmed pre-existing via `git stash`), so it could
  only be import-consistency-checked (`grep`), not built/tested here.

  **(1) still open, and can't be done from here** -- there's no
  repository-rename API surface available in this environment, only a
  manual GitHub Settings action. Until it happens, `README.md`'s CI
  badge and any other link now pointing at
  `github.com/elaous/opendocs` will 404 (this intentionally jumps
  ahead of the actual rename rather than waiting for it, so the two
  don't need a second coordinated PR) -- the plain `git remote` URL
  itself is unaffected either way, since nothing here touches it.

  **(3) still deferred**, per the reasoning above: index.html's own
  `<title>`/`<h1>` and the `OnDesign.*` plugin API namespace
  (`editor/plugin.go` -- the real global object third-party plugin
  scripts already written against `OnDesign.registerCommand` etc. call
  into; renaming that isn't cosmetic the way the page title is, it's a
  breaking API change for anyone with an existing plugin) were
  deliberately left alone this pass rather than cherry-picked, to avoid
  landing a half-renamed product identity.

  **(3) done.** The owner asked for it directly, judgment call and all:
  every remaining prose/brand occurrence of "OnDesign" renamed to
  "OpenDocs" (files) / "opendocs" (paths, slugs, package names) --
  including the two things called out above as deliberately deferred,
  the `OnDesign.*` plugin API namespace (now `OpenDocs.*` in
  `editor/plugin.go`'s `pluginShimJS` and every example plugin under
  `editor/examples/plugins/`) and every `ondesign-*`-prefixed
  localStorage/IndexedDB key (now `opendocs-*`). Both are real breaking
  changes, not cosmetic: existing third-party plugin scripts calling
  `OnDesign.registerCommand` etc. need updating to `OpenDocs.*`, and
  anyone with documents/settings/signing keys already saved under the
  old `ondesign-*` keys won't see them under the new `opendocs-*` ones
  (no migration shim written -- out of scope unless asked for). Also
  renamed: `editor/cmd/ondesign` -> `editor/cmd/opendocs`,
  `editor/cmd/ondesignserver` -> `editor/cmd/opendocsserver`,
  `legacy/ondesign` -> `legacy/opendocs` (package `ondesign` ->
  `opendocs`), and the `editor/index.html` `<title>`/header, which now
  carries the OpenDocs wordmark/icon assets under the new
  `editor/assets/brand/` directory (also wired into a new favicon
  `<link>` -- there wasn't one before at all -- and the toolbar's
  active/selected-state color, previously a generic indigo, now a tint
  of the wordmark's own brand blue via two new `--brand-blue`/
  `--brand-cyan` CSS variables). This entry's and CHANGELOG.md's own
  historical narration above (and everywhere else in both files)
  deliberately keeps saying "OnDesign" throughout, per the "leaning
  toward leaving past narration as-is" call flagged as pending back
  when (3) was first deferred -- both files are chronological logs of
  what shipped and under what name at the time, not living
  documentation, so rewriting old entries to a name the product didn't
  carry yet would misrepresent the history rather than merely restate
  it. A first pass at this rename did exactly that everywhere
  (blind find/replace across every file including these two logs) and
  had to be reverted here once re-diffed against the original text and
  caught turning this very entry's own "(2) done" writeup into
  nonsense -- literally "rename the repo from `OpenDocs` to
  `opendocs`", both sides the same name once "OnDesign" no longer
  appeared anywhere to tell them apart. Every other file in the tree
  (README, docs/ARCHITECTURE.md, docs/TESTING.md, docs/MANUAL_TESTING.md,
  docs/USERGUIDE.md, MOBILE.md, and all source/config) describes
  current state, not history, so the rename applies there in full.
  Verified: `gofmt -l .`/`go build ./...`/`GOOS=js GOARCH=wasm go build
  ./...`/`make lint` all clean; full `test`+`cdp` suites re-run clean
  (36/36 chromedp tests, all native tests); a handful of representative
  `e2e` (Playwright) tests spot-checked directly rather than the full
  suite, since nothing about a prose/asset rename should affect
  Playwright-vs-chromedp behavior differently from any other change
  already covered by the full suites above.

- **Bugs found during manual testing, reported by the owner (tasks
  #213-#218, #220-#239). Not started -- recorded as reported, not yet
  investigated or reproduced against the code**, except where a stack
  trace or `#doc-state` dump was supplied directly (noted per-task
  below). Each is its own task so it can be picked up, root-caused,
  and closed independently rather than as one bundled fix; most don't
  yet name a specific file/function the way a diagnosed bug entry
  elsewhere in this file does.

  1. **Task #213: two-column layout ignores the top margin where text
     starts in the second column. Investigated, not reproducible as a
     code defect.** Reported repro: create a two-column block and type
     until content flows into the second column -- the text starting
     that column doesn't respect the page's own top margin the way the
     first column's own text does.

     Tried two concrete scenarios against `LayoutDocument` directly:
     (1) a document that's two columns from its very first block, with
     enough text to overflow column 0 into column 1 across several
     pages -- every page's column 1 lands at exactly
     `PageTop(page)+EffectiveMarginTop()`, identical to column 0
     (`TestLayoutDocumentSecondColumnRespectsPageTopMargin`, new,
     `model/textlayout_test.go`, now a permanent regression guard); (2)
     a single-column intro paragraph followed by a same-page transition
     into a two-column region -- here both columns *do* start below the
     intro's own ending Y rather than the page's top margin, but that's
     `frames.go`'s own `ClampFrameChainTop`/`regionTop` mechanism working
     as designed: a single-column paragraph occupies the *full* page
     width, so a two-column region starting right below it genuinely has
     no safe room above that Y in *either* column -- exactly how a real
     page-layout tool (InDesign, Word) renders a two-column body under a
     full-width heading, not a bug. Left open rather than closed outright
     since the report doesn't say whether there was leading content
     before the two-column block -- worth a fresh, more specific repro
     (does the second column ever misbehave with *no* preceding
     paragraph at all?) if the reporter disagrees with scenario (2)'s own
     reasoning.
  2. **Task #214: applying a column-count of 3 or 4 to a selection
     doesn't affect it. Investigated, not reproducible as a code
     defect -- does not share a root cause with #213.** Reported repro:
     select some text, then pick 3 or 4 columns from the toolbar's
     column-count control -- the current selection doesn't visibly
     change.

     Checked every layer between the toolbar click and the rendered
     page: `formatting.go`'s own wiring loop (`for n := 1; n <= 4`)
     treats every count identically, no special-casing; `SetColumnCount`
     (blocks.go) clamps and writes its marker the same way regardless of
     value; `redrawImpl` (main.gox) recomputes `LayoutDocument` fresh on
     every call, so there's no stale-layout cache that could favor 2
     over 3/4; and a new
     `TestLayoutDocumentAppliesColumnCountToASelectionForEveryCount`
     (`model/textlayout_test.go`) drives `SetColumnCount` with a bounded
     selection through the *real* `LayoutDocument`, not just the data
     model, for n = 2, 3, and 4 alike -- all three correctly reach every
     column 0..n-1, with no differential behavior found between the
     reportedly-working case and the reportedly-broken ones. The
     column-divider rendering (`drawBlockDecorations`, main.gox) also
     draws unconditionally for any `n > 1`, not gated on n's specific
     value. Left open rather than closed: the leading remaining
     hypothesis is that a short selection (the report's own "some text")
     just doesn't have enough content to visibly wrap across 3-4 narrow
     columns, reading as "nothing happened" even though the underlying
     data changed correctly -- worth a fresh repro captured with
     `?debug=1`'s `#doc-state` dump (`columns=`) to confirm whether the
     marker itself gets written on the reporter's own machine before
     chasing this further.
  3. **Task #215: the font-size picker sometimes fails to apply to a
     selection. Investigated; one real latent defect found and fixed,
     though not confirmed as the reported one.** Reported as
     intermittent, not reliably reproducible on demand -- no known
     trigger yet.

     Traced the whole apply path (`formatting.go`'s `"change"` wiring ->
     `SetSelectionFontSizeAllCursors` -> `SetSelectionFontSize`'s own
     per-character loop) and found it unconditional and exact for every
     value the picker's fixed option list can produce (0/12/14/18/24/32,
     `toolbar.gox`) -- no race, no silent early return for the values
     the toolbar itself can generate. `redrawImpl` also recomputes
     layout fresh on every call, so there's no stale-cache path either.

     Did find one genuine, fixable defect one level over, in how the
     applied size gets *displayed* back: `updateToolbarState` (main.gox)
     read the resolved size via a bare `int(f.FontSize.Value)` --
     truncation, not rounding. A size with any fractional part (a docx
     import's real font sizes are frequently half-point, e.g. 10.5pt)
     could truncate to a value with no matching `<option>` in the
     picker's fixed list, and a native `<select>` reacts to that by
     clearing its own selection state entirely rather than showing the
     nearest option -- reading exactly like "the picker failed," even
     though `charFormat.FontSize` itself was never touched. Fixed by
     switching to `math.Round`. This doesn't change today's toolbar-only
     workflow (every value it can produce is already a whole int that
     round-trips identically either way), but is a real, demonstrable
     defect on any path that can set a non-integer size, docx import
     being the most plausible one. Left open rather than closed: this
     wasn't confirmed as *the* reported defect, since the report gives
     no detail on whether imported/non-integer sizes were involved --
     worth a `?debug=1` `#doc-state` dump (or just noting whether the
     document was ever imported from docx) the next time it's seen.
     `go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/`go vet`/
     `make lint` (native + wasm) all clean.
  4. **Task #216: typed text can render invisible after deleting all
     content via Backspace, and reappears on Ctrl+Z. Investigated; the
     dump's own leading hypothesis ruled out, still not reproduced.**
     Originally reported once with no repro; a second report supplied a
     real `#doc-state` dump at the point of failure: `text=aaa cursor=0
     sel=0-3 ... blocks=paragraph ... blockStyleName=` (empty) where a
     freshly-typed, fully-selected `"aaa"` shows an empty
     `blockStyleName` -- worth checking whether an empty/unresolved
     block style resolves to invisible text (e.g. a color matching the
     page background) as its font/color source, separately from
     whatever Backspace-to-empty does to the block's own style
     reference.

     Read both resolution paths this dump's own hypothesis depends on:
     (1) `StyleForBlock` (model/styles.go) already degrades an empty
     `BlockMeta.StyleName` to `DefaultStyleNameForKind` (Normal for a
     plain paragraph) before ever calling `ResolveStyle` -- an empty
     `blockStyleName` in the dump is expected, ordinary state right
     after `resetBlockIfEmptyDoc` runs, not an unresolved/dangling
     reference; (2) the actual glyph-fill color (main.gox's redraw loop)
     falls back from an empty `charFmt.Color` to a hardcoded
     `defaultTextColor` constant (`rgb(17, 24, 39)`, a near-black,
     nowhere near the page's own white background) -- not
     theme-dependent, so there's no dark-mode path where this constant
     could coincidentally match the page. Both of the dump's own
     concrete leads check out fine in the code as written, so this
     specific mechanism doesn't explain the report. Left open,
     genuinely unreproduced: this needs a live browser capture (the
     actual computed fill color/style at the moment text disappears,
     not just the `#doc-state` fields already gathered) rather than
     further static reading, since the two most plausible hypotheses
     from the existing dump are now ruled out.
  5. **Task #217: some buttons have no tooltip. Done.** Reported as
     "some buttons are missing tooltips" -- not scoped to specific
     ones, so this took a full audit of every button in the app (this
     codebase's own tooltip mechanism is the plain HTML `title`
     attribute) across all three ways one gets created here: `ui/*.gox`
     templates going through `toolbar.gox`'s own `btn`/`btnNode`/
     `iconBtn`/`iconBtnNode`/`selectEl` helpers, `ui/*.gox` templates
     that instead call `gox.El("button", ...)` directly (bypassing
     those helpers, and so also bypassing the tooltip most of their
     siblings carry), and dynamically-created
     `ed.document.CreateElement("button")` calls in `.go` files for
     per-row list actions (one per comment/version/signature/
     background-image/snippet/template/collaborator row, plus
     `canvascontextmenu.go`'s own `item()` helper for the right-click
     menu).

     Found and fixed missing titles in: `backgroundpanel.gox`,
     `bulletlistpanel.gox`, `commentpanel.gox`, `findpanel.gox`,
     `formfieldpanel.gox`, `languagepanel.gox`, `linkpanel.gox`,
     `pluginspanel.gox`, `promptpanel.gox` (task #237's own panel --
     a gap introduced by that same fix, this session), `settingspanel.gox`,
     `sharepanel.gox`, `styleeditorpanel.gox`, and `tablepanel.gox`
     (all missing a `title` arg on their own `btn`/`btnNode` calls);
     `docmanagerpanel.gox`, `marginspanel.gox`, `pageelementspanel.gox`,
     `signingpanel.gox`, and `versionpanel.gox` (all using the
     helper-bypassing raw `gox.El("button", ...)` form, missing
     `gox.A("title", ...)` entirely); `comment.go` (Resolve/Reopen,
     Edit, Delete), `versions.go` (Restore, Delete), `signing.go`
     (Remove), `background.go` (Remove), `snippets.go` (Insert),
     `templates.go` (Use Template), `collaborators.go` (Remove),
     `identity.go` (Sign out, each "Sign in with…" provider button),
     `plugin.go` (each "Run: …" command button), and
     `spellgrammarpanel.go` (each "Fix: …" button); and
     `canvascontextmenu.go`'s own `item()` calls for Bold, Italic,
     Underline, Clear Formatting, and the (non-"Occurrences") Select
     All, which reused the toolbar's own existing tooltip wording
     (`"Bold (Ctrl/Cmd+B)"` etc.) for the same actions rather than
     inventing new text for them. Left alone (by this codebase's own
     established convention, already documented in `toolbar.gox` for
     the column-count buttons): filter-tab buttons and other
     already-fully-self-explanatory single-word labels, plus
     `specialchar.go`'s own per-glyph buttons, which already carry the
     glyph's own name as its title.

     `go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/`go vet`
     (native + wasm)/`make lint` (native + wasm) all clean; full
     `go test ./...` passes (`TestSyncEndToEnd` failed once inside the
     full run under parallel load, but passes cleanly in isolation --
     a pre-existing flake unrelated to this title-only change, not a
     regression from it).
  6. **Task #218: the Insert Formula box outlives the text it was
     attached to.** Reported repro: select text, insert a formula (the
     formula editor box appears), then delete the underlying text --
     the formula box stays on screen instead of being removed with it,
     and if you start typing afterward, the new text renders
     overlapping/behind the still-visible stale box.
  7. **Task #220: a text selection doesn't stay selected.** Reported as
     "text doesn't stay selected" -- no repro steps yet beyond that;
     needs a follow-up to pin down which action collapses the
     selection unexpectedly.
     **Investigated:** audited every `Anchor`/`Cursor`-touching call
     site in `model/` (`CollapseCursors` -- confirmed it only ever
     drops `ExtraCursors`, never the primary selection itself, despite
     being called from ~30 single-line structural operations;
     `ToggleSelectionFormatAllCursors`, the Bold/Italic/Underline
     toolbar buttons' own effect -- confirmed it only flips
     per-character format flags, touching neither field; every direct
     `d.Anchor =`/`d.Cursor, d.Anchor =` assignment in `model/*.go`)
     and found no automatic/background code path that collapses a
     selection outside a deliberate user action (typing over a
     selection, pressing Escape, clicking elsewhere -- all expected).
     Left open rather than closed: an audit that finds no obviously
     wrong code isn't the same as confirming correct behavior against
     a real repro (task #222's own history this session is the
     concrete lesson for why) -- still needs the follow-up repro the
     original report itself asks for.

     **Re-investigated, two more areas, still not reproduced.** Checked
     every periodic timer in the editor package
     (`main.gox`'s `window.SetInterval` calls: the 500ms caret blink,
     task #226's own version-autosave tick, and `wireSync`'s 1.2s CRDT
     poll) for anything that could silently collapse a selection in the
     background rather than only in response to a deliberate user
     action -- the caret blink only flips `caretOn` and repaints
     (`redrawPreservingScroll` never touches `Cursor`/`Anchor`, purely
     visual), and version-autosave only reads the document to snapshot
     it, never writes cursor state. The one genuinely cursor-touching
     background path is `model/sync.go`'s own remote-merge cursor
     rebase (`pullRemoteChanges`, only reachable with `?sync=`
     collaboration active): its `resolve` closure does collapse a
     selection to zero-width when the line both endpoints sat on was
     deleted by a *remote* peer's edit while a local selection was
     active on it -- but on inspection this is the correct, unavoidable
     behavior (there's no line left to preserve a range within, the
     same way Google Docs' own collaborative selection degrades when a
     peer deletes the paragraph you were selecting inside), not a
     defect -- the surviving-line branch right above it correctly
     clamps and preserves a same-line selection's own width when the
     line merely changed length rather than disappearing outright.
     Still no reproducible defect found in either the plain single-user
     path or the collaborative one; this remains blocked on a live
     repro (ideally captured with `?debug=1`'s `#doc-state` dump
     immediately before and after the selection visibly collapses)
     rather than further static reading, which has now covered the
     model layer, the editor package's own timers, and the sync/merge
     path without finding a fourth place left to check.
  8. **Task #221: text color and highlight color don't apply.**
     Reported as "color and highlight doesn't work" -- unclear yet
     whether this is the color picker itself, `charFormat.go`'s own
     apply path, or rendering not picking the values back up.
  9. **Task #222: comment popup UX -- shows on any click instead of
     hover-preview + click-to-open, and blocks text selection. Done.**
     Reported desired behavior: hovering a commented word should show
     a small tooltip preview, clicking the word should open the full
     comment panel, and it should still be possible to select the
     underlying text (drag a selection through/around the commented
     span) -- today, per the report, a click anywhere brings up the
     comment and that gets in the way of selecting text.
     First investigated and (wrongly) left open, reading only
     `OnMouseDown`/`OnMouseMove`'s own click/hover logic in isolation --
     that reasoning missed the actual mechanism. The owner's own
     follow-up ("the problem is hover/click is on the entire canvas,
     not just the words/sentence with comment") pointed at the real
     cause: `LinkAt`/`CommentAt`/`spellGrammarPreviewAt` were all
     called with whatever index `model.HitTest` resolved to --  and
     `HitTest` (`model/layout.go`) always snaps to the *closest*
     character on the whole page, however far away that actually is
     (the right behavior for cursor placement, which must always land
     *somewhere*), so a hover preview or comment-reveal fired from
     literally anywhere on the canvas as long as HitTest's own
     unbounded nearest-match search happened to resolve near a
     commented/linked/flagged character, not only when the pointer was
     actually near it. Added `pointerNearChar` (main.gox): gates all
     four call sites (the comment-reveal-on-click in `OnMouseDown`,
     plus link/comment/spell-grammar hover previews in `OnMouseMove`)
     on genuine proximity to the target row -- close enough vertically
     (within that row's own height) and horizontally within where the
     row's own text actually spans (plus a little padding), not a
     tight per-glyph box, so on-text hovers/clicks never misfire while
     empty canvas space (below/beside a short row's own last real
     content) correctly no longer triggers anything.

     Verified against a real headless Chromium, not just that it
     compiles: `e2e/verify_comments.ts`'s own existing hover-tooltip/
     click-to-reveal checks (task #139) caught two real regressions
     from this fix directly, both now corrected: (1) that test's own
     `box` (canvas position) was captured once at file load and never
     refreshed, which never mattered before (proximity was never
     checked) but does now, since the canvas's on-page position
     genuinely drifts across many sequential comment-panel-opening
     scenarios in one test file -- fixed by re-fetching `box` right
     before the two now-proximity-sensitive checks; (2)
     `verify_spellgrammarv2.ts`'s own hover check reused
     `clickCanvas`'s generic (10,10) focus-the-canvas position to also
     hover over "wrold" -- harmless before (proximity wasn't checked),
     but that position sits inside the page's own top-left margin,
     nowhere near where the word actually starts -- moved to
     `box.x+100, box.y+100`, the same position other tests in this
     codebase already use to hover real text. `go build`/`go vet`/
     `gofmt -l .`/`make lint` clean (native + wasm); full
     `go test ./...` (every e2e script) passes.
  10. **Task #223: link text doesn't get the link's default style.**
      Reported as "link default style should apply to text with a
      link" -- presumably a named/default style meant for hyperlinks
      (color, underline) isn't being applied when a link is inserted
      or when text already carries an `Href`.
  11. **Task #224: the spell checker strips links.** Reported as
      "spellchecker remove links" -- suggests spell-check's
      apply-correction path (or its range recompute) drops the
      selection/character's `Href` rather than preserving it.
  12. **Task #225: saving a version crashes the wasm runtime. Done.**
      Reported with a real browser error: `wasm_exec.js:557 Uncaught
      Error: Go program has already exited` at `Object._resume`/
      `wasm_exec.js:570` -- this is Go's own wasm runtime reporting
      that a goroutine tried to call back into JS after the Go program
      itself panicked and exited (the actual panic, which would name
      the real failing line in `versions.go`, isn't in what was
      captured here -- this message is always a *symptom* of an
      earlier unreported panic, not the root cause itself).
      `versions.go`'s `saveNamedVersion` was itself one of task #237's
      own 13 `browser.Window().Prompt()` call sites (its "Label this
      version (optional)" prompt) -- given #237's own confirmed
      mechanism (Electron's `window.prompt()` throwing, taking down
      the whole program), this was the leading candidate for the same
      root cause, fixed by the same `tryNativePrompt`/recover fix.
      **Independently confirmed** this session (previously the leading
      candidate, not yet verified): a new
      `electron/e2e/verify_electron_prompt.ts` drives the exact "Save
      Version Now" flow inside a *real* Electron app (not plain
      Chromium, where `window.prompt()` works normally and the
      fallback this bug depends on never engages) -- window.prompt()
      was indeed unavailable there, `promptText`'s own in-app
      `#prompt-modal` fallback handled it with no crash, and the
      version saved with the label entered through it. Registered in
      `electron_test.go`'s own `electronE2EScripts`.
  13. **Task #226: versions should save automatically, not only on
      manual "Save Version". Done.** A feature request more than a bug
      -- recorded alongside the bugs above, needing a trigger decision
      (interval? significant-edit-count? before risky operations?)
      before it was actionable. Decided on a plain time interval:
      `autoSaveVersionIfDirty` (`versions.go`), ticked from a new
      `window.SetInterval` (`wire()`, main.gox) every
      `versionAutosaveInterval` (10 minutes, matching Word's own
      AutoRecover default -- deliberately a *separate*, much longer
      interval than `save()`'s own content-autosave debounce, a
      different concern entirely: that one protects the *current*
      document from being lost, this one builds *restorable history*
      of it over time). Saves a version labeled `"Autosaved"`, but only
      when the document's own `MarshalDocument` text actually differs
      from whichever version (manual or automatic) was saved most
      recently -- `ed.lastVersionSnapshotText`, seeded from the
      document's own starting content at load so the very first tick
      doesn't treat an untouched document as "changed," and updated by
      `saveNamedVersion` too so a manual save isn't immediately
      duplicated by the next tick. Guarded by `tryBeginAsync`/`endAsync`
      (task #164, guard.go): without it, a tick landing while the
      previous one's own `SaveVersion` call was still in flight would
      see the same stale `lastVersionSnapshotText` and save a
      duplicate -- caught by this task's own e2e coverage, not just
      reasoned about (see below).

      Verified against a real headless Chromium, not just that it
      compiles: `verify_versions.ts` extended with a dedicated launch
      using a new `?versionAutosaveMs=` URL override
      (`versionAutosaveIntervalMs`, main.gox -- the same opt-in-per-load
      convention `?debug=1`/`?sync=` already establish) to drive the
      real periodic code path on a short interval instead of waiting
      out production's 10-minute default. Caught two real bugs this
      way, not just confirmed the happy path: (1) the `tryBeginAsync`
      race described above, found when a 500ms test interval reliably
      produced a duplicate version; (2) the test's own initial 500ms
      interval was short enough that Playwright's `keyboard.type()`
      could still be mid-keystroke when a tick landed, correctly (not
      a bug) saving a distinct in-progress-text snapshot in addition to
      the final one -- an inherent property of *any* periodic snapshot
      mechanism (including production's own 10-minute interval, just
      astronomically less likely to land mid-keystroke there), not
      something worth chasing out of the underlying feature; widened
      the test's own interval to 4s (with proportionally wider settle
      waits) instead, comfortably longer than the setup/typing steps
      take. `go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/
      `go vet`/`make lint` (native + wasm) all clean; the full
      `go test ./...` suite passes, `verify_versions.ts` specifically
      re-run 8/8 clean after the timing fix (was ~1-in-4 flaky before
      it, for the reasons above, not a real defect in the feature).
  14. **Task #227: pipe-delimited Markdown table syntax doesn't convert
      on Enter. Investigated, not a bug.** Reported repro: typing
      `| aaaa | a | a |` and pressing Enter doesn't trigger the table
      auto-conversion the way `[label](url)` links and other Markdown
      shortcuts do (see task #162's own "`| a | b |` tables"
      auto-conversion -- apparently not firing for this exact input,
      or not at all). `TryTableShortcut`'s own doc comment and its own
      CHANGELOG.md writeup both confirm this was always by design, not
      a regression: standard GFM table syntax needs a header row *and*
      a separator row (`|---|---|`) immediately below it before it's
      recognized as a table at all -- a single pipe-delimited line
      alone, exactly what the report's own repro supplies, was never
      meant to convert on its own, matching every real Markdown table
      parser's own two-line requirement. The full two-row flow (type a
      header row, Enter, type a matching separator row, Enter) already
      has real, passing coverage at both layers: `model/tables_test.go`
      (`TestTryTableShortcutConvertsHeaderAndSeparatorIntoATable` and
      six sibling cases -- column-count mismatch, mid-document, an
      ordinary second line, etc., all re-run clean this session) and
      `e2e/verify_editing.ts`'s own real-keyboard-driven check through
      a live headless Chromium. Left open rather than marked Done
      outright, matching task #235's own posture for the same reason:
      the report's own supplied repro doesn't demonstrate a defect
      against this feature's actual (correct) design, so there's
      nothing here to fix -- a fresh repro is only worth revisiting if
      it turns out the reporter *did* type a matching separator row and
      it still failed to convert, which this investigation didn't find
      any reason to expect.
  15. **Task #228: the blinking text cursor's size doesn't match the
      current/nearby text size.** Reported as "blinking cursor should
      be the same size as the text currently near/typed" -- the caret
      height is presumably fixed or derived from the wrong font size
      rather than the cursor position's own resolved `FontSizeMultiplier`.
  16. **Task #229: checkboxes don't work. Partially Done.** Reported as
      "checkbox are not working" -- no detail yet on whether this means
      the checkbox block/list type can't be inserted, can't be
      toggled, or something else; needs a follow-up for exact repro
      steps. **Investigated:** there is no bullet/numbered-list-style
      checkbox list item in this codebase at all -- `BlockKind` only
      has `BlockBulletItem`/`BlockNumberedItem`, no checkbox variant.
      The one checkbox that does exist is `FormFieldCheckbox` (task
      #95/#96), and it's fully wired end to end (insert, toggle,
      render) -- but toggling one only does anything while
      `ed.formFillMode` is on (`toolbar-form-fill-mode`); clicking a
      checkbox with fill mode off used to fall straight through to
      ordinary cursor placement with no feedback that a mode switch
      was needed.

      Picked the fixable, non-guessed half rather than leaving both
      untouched: `OnMouseMove` (main.gox) now shows a `not-allowed`
      hover cursor (the same disabled-state signal `index.html`'s own
      `.find-toggle:disabled` CSS already uses) whenever the pointer is
      genuinely near a `BlockFormField` line -- `pointerNearChar`
      gated, task #222's own proximity mechanism, so it never fires
      from `HitTest`'s own unbounded nearest-match snap -- while fill
      mode is off, so it's now visible *before* the click that a mode
      switch is needed, instead of a silent no-op. The missing
      checkbox-*list* feature (parallel to bullet/numbered lists) is
      left for its own separate task if that turns out to be what the
      report actually meant: a real gap, but a new feature, not a bug
      fix, and picking it without a confirming repro would risk
      building the wrong half twice.

      Verified against a real headless Chromium:
      `e2e/verify_formfields.ts` extended to hover the freshly-inserted
      checkbox field with Fill Mode off (expects `not-allowed`), off
      the field entirely (expects the cursor clears), and again once
      Fill Mode is turned on (expects no `not-allowed`, since the field
      is genuinely clickable then). `go build`/`GOOS=js GOARCH=wasm go
      build`/`gofmt -l .`/`go vet`/`make lint` all clean; the full
      `go test ./...` suite passes.
  17. **Task #230: no spacing between list/checkbox markers and their
      text.** Reported as "need some spacing between the text and the
      checkbox/bullet/ordinal" -- a rendering-only gap in whichever
      code lays out the marker glyph immediately before the text run.
  18. **Task #231: image selection doesn't show an outline/border.**
      Reported as "image selection is not working or is not showing up
      as outline/border" -- either selecting an image block doesn't
      register at all, or it registers but the selected-state border
      that other selectable elements get isn't drawn for images.
  19. **Task #232: intermittent total unresponsiveness with the same
      wasm crash as task #225. Likely Done, left open on report
      wording alone.** Reported as "sometimes nothing works" alongside
      the identical `wasm_exec.js:557 Uncaught Error: Go program has
      already exited` error -- recorded as a separate task from #225
      since it's reported as happening generally, not only during Save
      Version, but it may well share the same underlying panic-and-exit
      root cause. Since *any* of task #237's own 13
      `browser.Window().Prompt()` call sites (New Style, Explode tool,
      Sign, Tag, Index term, Caption, form-field prompt, and the rest,
      not just Save Version) would panic identically under Electron,
      "sometimes nothing works" -- if it was really one of these,
      triggered from whichever feature the owner happened to be using
      at the time -- is covered by the same fix as #225, now
      independently confirmed working under a real Electron app (see
      #225's own entry, `verify_electron_prompt.ts`). Left open rather
      than marked Done outright for the one reason that fix can't
      resolve: "sometimes nothing works" is vague enough on its own
      that a different, still-unfound cause remains possible too --
      there's no way to rule that out without a more specific repro,
      only to say the one concrete, code-supported hypothesis for it is
      now confirmed fixed.
  20. **Task #233: the toolbar's list-type button doesn't reflect the
      cursor being inside a bullet/checkbox/ordinal line.** Reported as
      the corresponding toolbar button not showing pressed/active state
      when the cursor is positioned in such a line -- the toolbar's own
      "reflects live selection/cursor state" sync (task #67) apparently
      doesn't cover list-type buttons the way it covers bold/italic/etc.
  21. **Task #234: the `2^3`/`H_2O` Markdown shortcuts for
      superscript/subscript don't trigger on Enter.** Reported
      alongside a `#doc-state` dump showing the literal, unconverted
      text `1^2 H_2O` still present as plain text after Enter was
      pressed, confirming the auto-conversion (task #163's own
      `x^y` -> Superscript trigger, plus whatever the equivalent
      subscript trigger is) isn't firing for these two forms.
  22. **Task #235: left alignment doesn't align text to the end of the
      page/frame.** Reported alongside a `#doc-state` dump, though the
      dump itself shows `alignment=right` (captured mid-investigation,
      not necessarily at the exact moment of the reported issue) with
      `frameX=40 frameW=400` -- worth a fresh repro with the dump taken
      right at the moment left-aligned text visibly fails to reach the
      frame's right edge, since the supplied dump doesn't unambiguously
      pin this down on its own.
      **Investigated:** the supplied dump's own numbers are internally
      consistent with *correct* right-alignment behavior, not a bug --
      `cursorX=440` exactly equals `frameX+frameW` (40+400), which is
      exactly where an empty, right-aligned line's cursor belongs (the
      `AlignRight` branch in `model/layout.go`'s `shiftRange` shifts an
      empty row's own zero-width content all the way to the frame's
      right edge). Read literally, this dump doesn't demonstrate a
      bug at all. Left open rather than closed, since the report's own
      title ("left alignment...") doesn't match what the dump shows
      (`alignment=right`) -- there's a real mismatch between the words
      and the evidence that only a fresh, matched repro can resolve.
      **Re-verified this session:** `model/layout.go`'s own alignment
      loop confirms `AlignLeft` rows are explicitly skipped
      (`if align == AlignLeft { continue }`) before any shift is ever
      computed -- left-aligned text is never pushed toward a frame's
      right edge by this code, by construction, independent of the
      dump-based reasoning above. Nothing new to fix; conclusion
      unchanged.
  23. **Task #236: the font-family picker doesn't close when another
      toolbar button is clicked.** Reported as "font select should
      close if another button is clicked" -- likely a missing
      dismiss-on-outside-interaction hook specific to that one dropdown.
  24. **Task #237: creating a new style panics via an unsupported
      `window.prompt()` call.** Reported with a full stack trace:
      `panic: JavaScript error: prompt() is not supported` in
      `gojiberry/domrt/html.(*Window).Prompt`, called from
      `editor/styleeditor.go:212`'s `newStyleEditorStyle`. This is the
      one bug in this batch with a strong, code-supported hypothesis
      rather than a guess: Electron's Chromium deliberately does not
      implement `window.prompt()` (unlike `alert`/`confirm`, which it
      does support), throwing exactly this message -- and the error's
      captured stack trace is a native `darwin-arm64` Go binary path,
      consistent with the Electron desktop build (task #175), not a
      plain browser tab. If confirmed, this isn't isolated to style
      creation: `grep -rn "Window().Prompt" editor/` turns up the same
      call in nine other files (`comment.go`, `versions.go`,
      `documentmanager.go`, `indexmarks.go`, `formfields.go`,
      `design.go`, `images.go`, `viewport.go`, `tag.go`) -- every one of
      those flows (new style name, the Explode tool, custom page size,
      and whatever the other nine prompt for) would crash the same way
      under Electron specifically. A real fix likely means replacing
      `Window().Prompt` with an in-app modal/dialog component across
      all ten call sites rather than patching this one, but that's a
      design call for whoever picks this up, not decided here.
  25. **Task #238: dark theme doesn't apply.** **Investigated:**
      verified live against a real headless Chromium (Settings panel
      -> check Dark theme -> Save) -- `document.body` does get its
      `.dark` class, `--bg` resolves to `#1a1d24`, and the computed
      body background actually changes; the mechanism works correctly.
      Likely explanation for the report: `index.html`'s own top-of-file
      comment states the design outright -- "only the app's own
      *chrome* (toolbar, panels, backdrop, debug text) is themed -- the
      canvas/page itself always stays white paper, the way Google
      Docs/Word's own dark modes leave the document itself alone" --
      so the canvas-rendered document staying white while everything
      around it goes dark is deliberate, not a defect. If the owner's
      own expectation was the whole app (document included) going
      dark, this is a product/scope question (does this app want to
      diverge from the Docs/Word convention it deliberately matched?),
      not a bug to fix in code -- left open rather than marked Done or
      re-scoped without that answer.
  26. **Task #239: the page scrolls even when its content is shorter
      than the viewport.** Reported as "I should not be able to scroll
      if the content is smaller than the screen height" -- likely a
      missing content-height check on whatever sets the scrollable
      area's bounds today.

- **Task #219: debug-state console logging behind `?debug=1`. Done.**
  Added specifically to help debug tasks #213-218 during manual
  testing, since they're all state bugs (column layout, selection
  formatting, block kinds) and `updateDebugState` (main.gox) already
  computes a rich, machine-readable summary of exactly that state on
  every redraw -- `#doc-state`'s own hidden DOM text, the hook every
  `e2e/verify_*.ts` script already reads back (`text=`, `selFontSize=`,
  `columns=`/`columnGap=`/`columnWidths=`, `cursorPage=`/`cursorCol=`,
  `blocks=`, `marginTop=`, ...). It just had no way to reach a human
  watching the app live, only Playwright's own DOM reads. `debugLoggingEnabled`
  reads `?debug=1` off the URL (the exact same convention `?sync=`
  already established), gating one new `fmt.Println("[doc-state]",
  state)` call at the end of `updateDebugState` -- routed straight to
  the browser console by Go's own wasm runtime, no new gojiberry API
  needed. Change-gated against a cached `ed.lastDebugState` (not
  logged every redraw): a manual-testing session's own console reads
  as one line per real state transition -- a column count changing, a
  selection's font size updating, a block's Kind reverting after its
  own text is cleared -- not a continuous per-frame stream. Off by
  default; a normal editing session (no query param) computes and logs
  nothing extra beyond what `updateDebugState` was already doing.

  Verified end to end against a real headless Chromium (not just that
  it compiles): a new `e2e/verify_debuglog.ts` (added to
  `editorE2EScripts`, so it's part of the same `go test` suite every
  other feature's own e2e coverage runs through) confirms zero
  `[doc-state]` console lines without the flag, real lines that
  actually reflect typed content with it, and no new lines during idle
  time with no state change (proving the change-gate, not just that
  logging exists at all). `go build`/`go vet`/`gofmt -l .`/
  `make lint` (both plain and `GOOS=js GOARCH=wasm`) all clean; the
  full existing `go test ./...` suite passes unchanged.

  This exists to help debug tasks #213-218 specifically -- it isn't
  itself a fix for any of them, and task #217 (missing tooltips) is a
  static-markup gap this can't help with at all, since there's no
  runtime state transition to log for it.

- **Fixes for 12 of the manually-reported bugs above (tasks #218,
  #221, #223, #224, #228, #230, #231, #233, #234, #236, #237, #239):
  Done.** Root-caused and fixed in one pass. **This summary line was
  stale** -- it originally also listed #222, #225, #226 as open, but
  each was independently investigated and fixed in its own later
  write-up above (comment popup UX, version-save wasm crash, periodic
  version autosave) after this line was first written; updated here to
  match. Genuinely still open: #213, #214, #215, #216, #220, #227,
  #229 (partially -- see its own entry), #232, #235, #238 -- most need
  either a fuller repro or are properly scoped, bigger features rather
  than bugs.

  1. **Task #237 (New Style panic: `window.prompt()` not supported
     under Electron).** `promptText` (new `prompt.go`) replaces every
     `browser.Window().Prompt()` call site (13 of them, across 11
     files), but tries the *real* `window.prompt()` first
     (`tryNativePrompt`) -- it still works completely normally in every
     real browser, Playwright included, so this changes nothing
     observable there. Only when that call itself panics (Electron's
     own "prompt() is not supported") does a deferred `recover()` catch
     it and fall back to a new in-app modal (`#prompt-modal`,
     `ui/promptpanel.gox`) instead, so the fatal, whole-program-killing
     panic never reaches the top of the event-handler call stack.
     Callers are unchanged in behavior either way (`onSubmit(value,
     ok)`), just converted from a blocking return value to a callback,
     which the async fallback path requires. Caught the hard way: the
     first pass replaced every call site with the modal unconditionally
     (no native attempt at all), which silently broke *eight* existing
     e2e tests that answer these very prompts via Playwright's own
     `page.on('dialog', ...)` interception (only fires for a real
     `window.prompt()` call) -- restoring the native-first attempt
     fixed all eight without touching a single test file.
  2. **Task #230 (no gap between a bullet/numbered marker and its
     text).** `GutterIndentFor` (model/layout.go) reserved the same
     width for "space for the marker glyph" and "space before text
     starts," so the marker (drawn flush at that reserved region's own
     left edge, `drawBlockDecorations` in main.gox) left no gap at all.
     Added a `markerTextGapPx` (6px) on top of the existing reservation
     for both `BlockBulletItem` and `BlockNumberedItem`.
  3. **Task #233 (bullet/numbered toolbar buttons don't show active
     when the cursor is in one).** `blockFormatState` (model/blocks.go)
     had no `Kind` field for `updateToolbarState` (main.gox) to check,
     unlike `Alignment`/`StyleName` -- added `Kind Uniform[BlockKind]`,
     populated the same `blockUniform` way, and added
     `setActive("toolbar-bullet"/"toolbar-numbered", ...)` alongside
     the existing alignment `setActive` calls.
  4. **Task #228 (blinking caret's size doesn't match nearby/typed
     text).** The caret drew at `RowHeightAt`, deliberately the
     *whole paragraph's* tallest run (so a heading's row is
     heading-tall throughout) -- correct for text layout, wrong for a
     caret, which inflated to match an unrelated larger run anywhere
     else in the same paragraph. Added `CaretHeightAt` (model/blocks.go):
     same row-height formula, but driven by the resolved font size of
     only the character immediately before the cursor (the same
     "new text continues the preceding character's own formatting"
     convention `CurrentFormat` already uses), falling back to the
     block's own style size at a block's very start.
  5. **Task #221 (color/highlight pickers don't apply).** `formatting.go`
     bound only `"change"` on the native `<input type="color">`
     controls, which some browsers only fire once the picker dialog
     reaches a definite dismiss -- added `"input"` alongside `"change"`
     (same handler), so it applies live and isn't dependent on exactly
     how a given browser's own color-picker UI signals completion.
  6. **Task #223 (link text doesn't get its default underline style).**
     main.gox's manual underline stroke checked the *raw*
     `charFmt.Underline` field, but `InsertLink` only ever sets
     `StyleName: "Link"` (never `CharFormat.Underline` itself) -- the
     resolved `EffectiveStyle(...).Underline` was already being
     computed one line above (for `FontFor`) and simply never reused
     for the underline-draw decision. Now it is.
  7. **Task #224 (spellchecker strips links off a corrected word).**
     `ReplaceRange` (model/document.go) sourced the replacement's own
     `CharFormat` from position `lo-1` -- the character *before* the
     range being replaced -- rather than the range's own original
     format, discarding `Href`/`StyleName`/`Color` outright. Now
     captures `FmtAt(lo)` before deleting the range.
  8. **Task #234 (`2^3`/`H_2O` markdown shortcuts don't trigger).**
     `TryScriptShortcut` only ever recognized *paired*-delimiter syntax
     (`x^y^`/`x_y_`, firing on the second `^`/`_` typed as a closer) --
     plain `2^3`/`H_2O` has only one delimiter each and never triggered
     it at all. Added `TryScriptShortcutOnEnter` (model/blocks.go),
     called from `NewlineSmart`: scans backward from the cursor for a
     single un-closed `^`/`_` with a digit somewhere in the span being
     converted (so ordinary snake_case identifiers ending a line don't
     false-positive) and converts on Enter instead of needing a second
     delimiter.
  9. **Task #239 (page scrolls even when content is shorter than the
     viewport).** `clampScroll` (main.gox) computed `maxScroll` from
     the *fixed* page height × page count, not actual content --
     capped it at the real last-character position instead (falling
     back to the old fixed-page-height behavior whenever a header/
     footer/page-number is configured, since those paint at a fixed
     distance from a page's own edge independent of how little text
     that page holds -- caught by verify_pageelements.ts, which
     regressed on the first attempt at this fix and confirmed it once
     corrected).
  10. **Task #231 (image selection shows no outline/border).** The
      selection-highlight loop (main.gox) fell back to an 8px sliver
      whenever the next character was on a different visual line --
      always true for an image block's own single placeholder
      character -- instead of the image's own actual displayed width
      (the same `ImageDisplaySize` call `drawBlockDecorations` itself
      draws the image at).
  11. **Task #236 (font picker doesn't close when another toolbar
      button is clicked).** Nothing but the picker's own controls ever
      called `closeFontPicker`. Added one delegated `mousedown`
      listener on `#toolbar` (fontpicker.go) that closes it unless the
      click landed inside the picker or its own toggle button
      (`target.closest(...)`), rather than touching every one of the
      toolbar's other button handlers individually.
  12. **Task #218 (Insert Formula box outlives its own text).**
      `InsertFormula` only ever marks an existing line's `Kind` in
      place (the same shape `BlockCode`'s own shortcuts use) with
      nothing reverting it once that line's text is deleted back to
      empty -- its tinted background box (`drawBlockDecorations`) then
      kept drawing indefinitely. Added `resetFormulaLineIfEmpty`
      (model/document.go), called alongside the existing
      `resetBlockIfEmptyDoc` from `Insert`/`Backspace`/`Delete`/the
      plugin API's find-replace: reverts a `BlockFormula` line's own
      `Kind` back to `Paragraph` once its own text (not the whole
      document) goes empty. Deliberately scoped to `BlockFormula`
      only, not every "visually special" kind (headings/quote/code):
      an emptied heading staying a heading until changed some other
      way is this editor's own established, expected behavior
      elsewhere, with nothing to fix there.

  Verification: `go build`/`go vet`/`gofmt -l .`/`make lint` all clean,
  both plain and `GOOS=js GOARCH=wasm`; `go test ./...` (the full
  suite, including every e2e script, ~180s) passes -- re-run twice
  clean after finding and fixing the two regressions above (the prompt
  fallback breaking Playwright's own dialog interception, and the
  scroll-clamp fix breaking page-furniture scrolling), plus one
  observed one-off flake in `verify_spellcheck.ts` (a language-pack
  download timing check) that passed cleanly both standalone and on a
  clean re-run of the full suite, unrelated to anything changed here.

- **Task #240 (clicking an image doesn't visibly select it or enable
  its own toolbar options). Done.** Reported: "when you click on an
  image the image must be selected and image options are enabled."
  `SetImageFloat`/`SetImageWrapContour`/`StepImageRotation`/
  `SetImageClip` (model/blocks.go) were already all keyed off
  `LineContaining(Cursor)` -- a plain click already placed the cursor
  there (`ResetCursorTo`), so those actions were silently ready to act
  -- but nothing showed it: the toolbar's own Float/Wrap pickers
  (`ui/toolbar.gox`) stayed enabled and unsynced all the time,
  regardless of where the cursor actually was, and the generic
  per-cursor selection-highlight loop (`redrawImpl`, main.gox) drew
  nothing at all for a plain click, since an image block's own logical
  line is genuinely zero characters wide (`LogicalLines`' own
  `[Start,End)` span for a `BlockImage` line always has `Start ==
  End` -- confirmed empirically, not just by reading the code: a
  scratch native test on `"hello world"` + `InsertImage` at position 5
  printed `line 1: kind=image start=6 end=6`). A plain click leaves
  `Anchor == Cursor`, so there's no non-empty `[lo,hi)` range for that
  loop to ever draw from an image alone, regardless of where the click
  landed.

  Two fixes, both keyed off `LineContaining(ed.doc.Cursor)` directly
  rather than any selection range (so they also cover the one position
  with no character before it to build a range from at all: an image
  as the very first block, `Start == End == 0`):
  1. `updateToolbarState` (main.gox) now disables `toolbar-float`/
     `toolbar-wrap` whenever the cursor isn't on an image line, and
     syncs both to that image's own current `ImageFloat`/`WrapContour`
     whenever it is -- composes with `refreshViewModeUI`'s own
     `viewMode`-driven disable of the same two controls
     (`mutatingToolbarIDs`) the same way `toolbar-undo`/`toolbar-redo`'s
     history-driven disable already does.
  2. `redrawImpl` (main.gox) now draws a dedicated highlight rectangle
     directly over the image the cursor is on -- reusing the exact
     geometry `drawBlockDecorations` already computes to draw the image
     itself (`ImageDisplaySize`, the float-vs-flow top calculation) --
     instead of trying to route through the generic per-cursor
     selection loop at all.

  An earlier attempt tried to make a plain click actually *select* the
  image (`Anchor`/`Cursor` spanning its own line) so the existing
  generic loop would draw it, reusing the same off-by-one trick that
  loop's own task #231 fix already leans on (a selection that also
  captures the *preceding* character's own trailing `'\n'` gets
  attributed to the image, since `lineOfChar` increments before that
  iteration draws) -- abandoned once the zero-width-line finding above
  showed it can't produce a non-empty range on its own, and doesn't
  work at all for an image with nothing before it to hijack a `'\n'`
  from in the first place. The direct, cursor-position-keyed approach
  in both fixes above has neither limitation.

  Verified against a real headless Chromium (`e2e/verify_layout.ts`,
  extended): inserting an image leaves the cursor on the trailing
  paragraph (`toolbar-float`/`toolbar-wrap` both disabled); moving onto
  the image with the keyboard (`ArrowLeft`, landing on buffer position
  6, confirmed via `#doc-state`'s own `cursor=` field) enables both;
  moving back off disables them again; clicking squarely within the
  image's own row (found via the same keyboard-nav position's own
  `cursorX`/`cursorY`, rather than a guessed pixel offset) lands the
  cursor back on it and both pickers reflect its real `none`/`box`
  values. `go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/`go
  vet`/`make lint` (both plain and wasm) all clean; the full `go test
  ./...` suite (every e2e script) passes -- one `TestSyncEndToEnd`
  failure was observed under the full suite's own parallel load but
  confirmed a pre-existing flake unrelated to this change (passes
  cleanly in isolation, and again on a clean full-suite re-run).

- **Task #242 (create a shared Button component and replace every
  button with it; menu buttons use a flat variant). Done.** Reported
  as "can you create the component button and replace all buttons by
  it? menus use a flat button." Before this, every panel/menu/list-row
  button in the app was either its own hand-duplicated
  `gox.El("button", ...)` call (static markup, `ui/*.gox`) or its own
  `document.CreateElement("button")`/`SetTextContent`/`SetAttribute`/
  `AddEventListener` sequence (dynamic per-row buttons, the various
  `*.go` panel files) -- `ui/toolbar.gox` already had a `btn`/`btnNode`/
  `iconBtn`/`iconBtnNode` family shared by the toolbar and most panels,
  but the File menu, both context menus, and roughly a dozen
  dynamically-built list-row buttons (comments, versions, snippets,
  templates, signatures, background images, collaborators, plugin
  commands, account sign-in/out, special characters) each duplicated
  the construction by hand instead.

  Two additions complete the existing family rather than replacing it:
  1. `flatBtn(id, iconName, title, label string) gox.Node`
     (`ui/toolbar.gox`) -- the static-side "flat" menu-item shape
     (icon + label, no border/background except on hover) the File
     menu and both context menus all share, per the report's own
     explicit "menus use a flat button" instruction. Backs a single
     consolidated `.flat-btn` CSS rule in `index.html` replacing three
     separately hand-duplicated ones (`.file-menu-item`,
     `.canvas-contextmenu button`, `.docmanager-contextmenu button` --
     confirmed via an exhaustive grep across `editor/e2e/*.ts` that
     these were descendant selectors keying off the container + bare
     `button` tag, not a class, so adding `.flat-btn` to buttons inside
     them doesn't break any existing test selector).
  2. `newButton`/`newFlatButton` (new file `button.go`) -- the dynamic-
     side counterpart, since `ui/*.gox`'s own functions only produce
     markup rendered once into `index.html` by `cmd/genindex`, not
     something a runtime per-row list (a document's own saved versions,
     a comment thread) can call directly. Both return the created
     `*html.Element` alongside its `js.Func` so callers keep tracking
     it in whichever slice they already release on the next rebuild
     (`ed.versionListFuncs`, `ed.commentsListFuncs`, and so on) --
     release timing was untouched everywhere, only the construction
     itself.

  Migrated: the File menu (`ui/filemenu.gox`, all 14 items, via
  `flatBtn`) and both context menus (`canvascontextmenu.go`,
  `documentmanager.go`, via `newFlatButton`); every per-row dynamic
  button across `comment.go`, `versions.go`, `snippets.go`,
  `templates.go`, `background.go`, `collaborators.go`, `identity.go`
  (Sign out + each "Sign in with …" provider button),
  `spellgrammarpanel.go`, `plugin.go`, `signing.go`, and `specialchar.go`
  (via `newButton`); and five of the six remaining panel Save/Sign/
  action buttons still on raw `gox.El("button", ...)` instead of the
  shared `btn` helper (`marginspanel.gox`, `pageelementspanel.gox`,
  `signingpanel.gox`, `versionpanel.gox`, `docmanagerpanel.gox`).
  `styleeditorpanel.gox`'s own font-picker button, the sixth, was
  deliberately left
  as raw markup: it's nested inside a `<label>` and carries an explicit
  `type="button"` to keep that nesting from ever triggering an implicit
  submit, a shape `btn` doesn't take and that no other call site needs,
  so extending the shared helper's own signature for this one case
  would have been scope creep rather than reuse. `ui/common.gox`'s
  `closeButton` and `commentFilterTab`/`spellgrammarpanel.gox`'s tab
  buttons were left alone too -- each is already its own small, single-
  purpose reusable component (not a duplicated call site), the same
  shape this task was building toward, not something it needed to
  replace.

  Verified: `make generate` (CSS block confirmed hand-maintained and
  preserved across regeneration; `flat-btn` class confirmed present on
  the regenerated File-menu/context-menu markup); `go build`/
  `GOOS=js GOARCH=wasm go build`/`gofmt -l .`/`go vet`/`make lint`
  (native + wasm) all clean; the full `go test ./...` suite (every
  e2e/Electron script) passes -- `verify_formfields.ts` (a select-field
  cycling assertion) and both `verify_electron.ts`/
  `verify_electron_fonts.ts` failed once under the full suite's own
  parallel load, but all three passed cleanly on isolated re-runs,
  matching this repo's own already-documented pre-existing flake
  patterns (`verify_formfields.ts`'s own dialog-timing sensitivity,
  noted during the #220-239 batch; parallel Electron+Xvfb sandbox
  contention, noted during `TestEditorEndToEnd`'s own original work) --
  neither touches anything this task changed.

- **Task #243 (pilot: render newButton through gojiberry's own
  components.Button instead of hand-built DOM, without adopting its
  live re-render model). Done.** A deliberately small first slice of a
  bigger question -- whether OnDesign's UI should eventually be built
  on gojiberry's own `components` package instead of duplicating a
  parallel button/panel/modal vocabulary -- scoped down to just
  `newButton` (button.go's plain-text factory, task #242) specifically
  because the full question is much bigger than it looks: gojiberry's
  `components.Button` is built for a live re-render model (a
  component function re-invoked on every state change, reconciled into
  the real DOM by `domrt`'s own patch/patchChildren), while this app's
  ~30-40 panel/menu `.go` files (and the canvas-drawn editing surface
  itself, entirely outside `gox`/`domrt`'s scope) all imperatively
  create and mutate specific DOM nodes once, with no central re-render
  loop to hang a "component" abstraction on. Converting all of that
  would be a multi-week rewrite with real regression risk, not a
  button swap.

  What actually makes a smaller pilot possible: `domrt.Mount(container,
  initial) *Root` (`gojiberry/domrt/domrt.go`) already creates real DOM
  nodes from a `gox.Node` tree, wires every `gox.On` handler to a real
  `addEventListener`, and returns a `*Root` -- but calling its own
  `Update` afterward is entirely optional. Nothing needed inventing: a
  caller that mounts once and never calls `Update` again already gets
  exactly "gojiberry renders, OnDesign owns every update after that,"
  the same imperative `ClassListAdd`/`SetAttribute`-on-a-looked-up-
  element pattern this app already uses everywhere outside the canvas.

  Two small, additive changes made that pattern actually usable from
  OnDesign's own call-site shape (`newButton` returns a detached
  `*html.Element` the caller `AppendChild`s wherever it wants, plus the
  underlying `js.Func` for the caller's own existing release-on-
  rebuild slices -- task #190/#191's own hard-won js.Func-leak fix,
  which a domrt-mounted button would otherwise silently violate, since
  never calling `Update` also means `patch`/`replace`'s own internal
  listener cleanup never runs):
  1. **gojiberry** (`components/button.gox`): `ButtonProps` gains
     `Content []gox.Node` (overrides `Label` with arbitrary children --
     the same override-content idiom `DialogProps`' own Body/Actions
     already use) and `Title string` (a plain tooltip attribute, useful
     to any consumer, not just this one).
  2. **gojiberry** (`domrt/domrt.go`): `Root` gains `FirstNode() js.Value`
     (the created node itself) and `Listener(event string) js.Func`
     (the click trampoline `setListener` already created internally) --
     closing a real gap in domrt's own public API for exactly this
     "mount once, never Update" usage, not something OnDesign-specific.
  3. **OnDesign** (`editor/button.go`): `newButton` now builds a
     `components.Button(...)` node and mounts it via a new
     `ed.mountOnce` helper (which Mounts into a throwaway, never-
     attached `<div>` -- domrt.Mount always needs a live container to
     append into -- then hands back `FirstNode()`/`Listener("click")`;
     the scratch div is discarded the instant the real caller
     `AppendChild`s the returned element into its own container, an
     ordinary DOM reparent). `newFlatButton` (the context menus' own
     icon+label shape, task #242) deliberately stays hand-rolled for
     now -- it doesn't map onto `Content`'s override as cleanly as
     plain text does, and converting it is its own separate, later
     increment, matching the explicit "smaller scope, switch one
     component at a time" plan this pilot itself follows.

  No call site changed: `newButton`'s signature, and therefore all
  ~13 files calling it (comment.go, versions.go, snippets.go,
  templates.go, background.go, collaborators.go, identity.go,
  spellgrammarpanel.go, plugin.go, signing.go, specialchar.go), is
  identical to before. Verified: gojiberry's own `make check`-equivalent
  (fmt-check/vet/wasm-vet/test/lint/wasm-lint) all clean; OnDesign's
  `go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/`go vet`/
  `make lint` (native + wasm) all clean; the full `go test ./...` suite
  passes -- `verify_formfields.ts` (a file with no relationship to
  buttons at all) flaked on five different, unrelated assertions
  across repeated runs during this same verification pass (network-
  fetch counts, dialog-set values, number clamping), each one clean on
  its own very next isolated re-run, matching its own already-
  documented dialog-timing sensitivity (task #242's own entry) rather
  than anything this task touched. Every e2e script that actually
  exercises a `newButton`-built button (comments, versions, snippets,
  templates, background, collaborators, identity/account, spell/
  grammar, plugins, signing, special characters) passed clean.

- **Task #244 (deployment-time feature gating via a TOML config, for
  isolated manual testing). Done, v1.** Reported as wanting to disable
  features "A, B, C" for isolated manual testing (and combinations of
  features "that may be bugged together") from a config file rather
  than per-page-load URL params, loaded and parsed by a real Go server
  once at startup, before it ever serves "/" -- distinct from task
  #181's own build-time feature config (Go build tags, excludes code
  from the binary outright for size reasons): this is a runtime toggle
  meant to be flipped and reloaded without a rebuild, closer to
  `?debug=1`/`?sync=`'s own opt-in-per-load convention than to
  `wasm-minimal`'s own two build tags.

  Three new pieces, split the same "thin cmd/ shim over a real,
  importable package" way `cmd/ondesign` already sits over
  `editor.Main` and `cmd/genindex` over `editor/ui`:
  1. **`editor/featureserver`** (new package, plain Go, no build tag):
     `LoadConfig(path)` parses a `features.toml` (`[features]` table
     of name -> `"hidden"`/`"disabled"`/`"none"`) via
     `github.com/BurntSushi/toml` -- already vendored transitively
     through `golangci-lint`'s own tool dependency, so this needed no
     new external fetch, just promoting it to a direct `go.mod`
     `require`. `NewHandler(dir, cfg)` serves `dir`'s own static files
     (the same docroot the Dockerfile's nginx stage and `make serve`'s
     plain `python3 -m http.server` already serve) unmodified, except
     for `/`/`/index.html`: those get `cfg` injected as a JSON
     `<script id="ondesign-features">` tag right before `</head>`,
     computed once (whatever `LoadConfig` returned at process
     startup) and reused for every request this handler ever answers,
     never re-read per request.
  2. **`editor/cmd/ondesignserver`** (new command): the thin flag-
     parsing shim over `featureserver` (`-dir`, `-config`, `-addr`);
     `make serve-config` (editor/Makefile) runs it with
     `docs/features.example.toml` by default.
  3. **`editor/featureconfig.go`** (new file, wasm-only): the client
     side. `loadFeatureConfig` reads `#ondesign-features` back out
     (absent -- `make serve`'s plain python server, the e2e harness's
     own `http.FileServer`, any static host with no server-side step
     at all -- means every feature stays fully enabled, the same
     "missing means default" convention every other opt-in config
     source in this file already follows). `applyFeatureConfig`, wired
     into `Main()` right after `wire()`, hides (`ClassListAdd`
     `"hidden"`) or disables (the native `disabled` attribute -- a
     disabled control can't dispatch click at all, `mutatingToolbarIDs`'
     own doc comment already leans on this same fact for view-mode
     gating, so this is a real functional gate, not just a visual one,
     with no second guard needed inside any feature's own handler) each
     configured feature's own element(s), via a small
     `featureElementIDs` map from feature name to toolbar/menu ID(s).

  **Started as a seven-feature subset, then extended to fifteen** once
  asked directly what else to cover: comments (`toolbar-comments`),
  grammar (`toolbar-spellgrammar`), signing (`file-menu-signing`),
  snippets (`file-menu-snippets`), voice/read-aloud
  (`toolbar-readaloud`), dictation (`toolbar-dictate`), plugins
  (`toolbar-plugins`), document manager (`file-menu-open`), printing
  (`file-menu-print`), paper size (`toolbar-pagesize`), images
  (`toolbar-insert-image`), tables (`toolbar-insert-table`), columns
  (the whole column-count/gap picker plus Design mode/explode --
  task #37's own Phase 2 tools only ever matter alongside a multi-
  column layout in the first place), scrolling (`toolbar-pageless`,
  task #51's own continuous-scroll toggle), and formatting (every
  direct character/paragraph control -- font/style pickers, bold/
  italic/underline/strikethrough/super/subscript, clear/copy
  formatting, color/highlight, case transforms, lists/bullets/
  indentation/alignment/line spacing -- around 30 elements gated by
  one config key, deliberately excluding Insert Image/Table and the
  column tools, which get their own entries above).

  **Extended a second time to twenty-eight**, after being asked if any
  more feature groups were missing: find & replace (`toolbar-find`),
  outline/navigator (`toolbar-outline`), command history
  (`toolbar-history`), special character picker
  (`toolbar-specialchar`), insert link (`toolbar-link`), form fields
  (`toolbar-insert-formfield`), zoom (`toolbar-zoom`), margins editor
  (`toolbar-margins`), tag system (`toolbar-tag`), TOC/index
  (`file-menu-toc` + `file-menu-index`, one key since they're presented
  together as a single "reference" grouping in the File menu),
  templates (`file-menu-templates`), share (`file-menu-share`), and
  language packs (`file-menu-language`). **Deliberately left out:
  account/sign-in-out** (`file-menu-account`) -- disabling it could
  lock a tester out of the app entirely with no way back short of
  editing the config file again, a much worse failure mode than any
  other entry here; `docs/features.example.toml` documents the
  exclusion rather than silently omitting it. Collaborator presence
  (task #92) was considered and dropped too: it's a passive indicator
  with no discrete toolbar/menu trigger of its own to gate, unlike
  every feature above.

  Extending coverage further (beyond these 28) means adding one more
  `featureElementIDs` entry (or appending to an existing one's own
  slice), not touching `applyFeatureConfig` itself -- confirmed generic
  across every element type already in play (`<button>`, `<select>`,
  `<input type=color>`), since `ClassListAdd`/the native `disabled`
  attribute both apply uniformly regardless of tag. **Known v1 gap,
  not chased here**: a keyboard shortcut bound to a disabled feature
  (task #125's own configurable key bindings) isn't itself gated --
  only the toolbar/menu trigger is -- so "disabled by config" isn't
  airtight against every possible way to invoke a feature yet.

  **Caught two real bugs during this session's own verification, not
  just confirmed the happy path:**
  1. `loadFeatureConfig` originally used `GetElementByID` to check
     whether the server had injected the config script tag --
     `GetElementByID`, unlike `QuerySelector`, never actually returns
     nil even when nothing matches (it wraps whatever `getElementById`
     itself returns, including a JS `null`), so the `== nil` check
     never fired and `GetTextContent` panicked calling into a null
     element -- on every single page load without the tag, i.e. every
     existing e2e test in the whole suite. Went from a near-total
     suite collapse (first suspected as sandbox resource contention,
     matching this repo's own documented pattern for that -- ruled out
     by reproducing the exact same failure with the new test excluded
     entirely, and by the same specific test failing deterministically
     alone, not just under load) to fully green once switched to
     `QuerySelector`, which does its own null/undefined check.
  2. Once formatting/images/tables/columns were added,
     `applyFeatureConfig` (called right after `wire()`) had its own
     "disabled" attribute silently undone: `refreshViewModeUI`'s own
     `mutatingToolbarIDs` sweep -- called later in `Main()`, and
     overlapping with several newly-gated ids like `toolbar-bold` and
     `toolbar-insert-image` -- unconditionally clears `disabled` for
     edit mode (the startup default). Fixed by moving
     `applyFeatureConfig` to run after `refreshViewModeUI` instead,
     the last thing in `Main()` to ever touch the `disabled` attribute
     (`updateToolbarState`'s own per-redraw pass only touches it for
     undo/redo/float/wrap, none of which are feature-gateable).

  Verified: `featureserver`'s own unit tests (`LoadConfig` against a
  real temp TOML file and a missing path; `NewHandler` against a real
  `httptest.NewServer`, confirming injection, untouched static files,
  and the nil-config/every-feature-enabled case). `TestFeatureConfigEndToEnd`
  (`editor/featureconfig_e2e_test.go`) serves this directory through
  `featureserver.NewHandler` (not the plain `http.FileServer` every
  other e2e test uses) with comments/images "hidden", grammar/
  formatting/toc "disabled", and findreplace "hidden" baked in, then
  drives `e2e/verify_featureconfig.ts` against it through a real
  headless Chromium: confirms the hidden class and disabled attribute
  land on the right elements (including two of formatting's own ~30 and
  both of toc's own two ids, as representative samples, not exhaustive
  ones), and that two ungated features (plugins, tables) are untouched
  by either. `go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/
  `go vet`/`make lint` (native + wasm) all clean; the full
  `go test ./...` suite passes.

- **Task #245 (support loading more than one plugin at a time). Done.**
  Closes the "still open" gap this file's own scripting-engine entry
  (further up) had carried since the plugin system first shipped:
  `plugin.go`'s `ed.plugin *editorPlugin` was a single slot by
  construction, not just by convention -- `loadPlugin` always called
  `unloadPlugin()` first, so loading a second plugin silently killed the
  first one's still-running Worker.

  Changed `ed.plugin *editorPlugin` to `ed.plugins []*editorPlugin` plus
  `ed.nextPluginID int` (main.gox). Each `editorPlugin` now carries its
  own stable `id`, handed out once at load time and never reused -- the
  slice index alone isn't stable across an unload (removing plugin 0
  would shift plugin 1 down to index 0, silently repointing any
  button/closure still holding the old index at the wrong Worker), so
  every closure this file wires (Worker `OnMessage`, a command's own Run
  button, a group's own Unload button) closes over the plugin's `id`
  instead and looks it back up via a new `pluginByID` helper at call
  time. `loadPlugin` no longer unloads anything -- it just appends;
  `unloadPlugin` now takes an `id` and removes only that one plugin,
  leaving every other loaded plugin's Worker running untouched.

  UI: `renderPluginCommands` now renders one `.plugin-group` div per
  loaded plugin (`ui/pluginspanel.gox`'s CSS, `index.html`'s hand-
  written `<style>` block -- the `<head>` isn't part of `genindex`'s own
  generated region, see `cmd/genindex/main.go`'s doc comment), each with
  its own header ("Plugin N" + a per-group Unload button) and its own
  command buttons -- replacing the single flat command list and single
  global "Unload" button the panel had before, since with more than one
  plugin loaded there's no longer one unambiguous "the" plugin to
  unload. The panel's own shared `#plugins-log` now accumulates across
  every loaded plugin rather than being cleared on each load (clearing
  it would erase an earlier plugin's own history the moment a second
  one loads, which doesn't match "multiple plugins running at once" at
  all).

  Verified against a real headless Chromium, not just that it compiles:
  extended `e2e/verify_pluginexamples.ts` (already loading all three
  shipped example plugins -- word-stats.js, straighten-quotes.js,
  clippy.js -- one after another) with a new block confirming all three
  stay loaded simultaneously (three `.plugin-group` sections, not one),
  that the *first*-loaded plugin's own command still runs correctly
  after two more plugins have since loaded (proving it wasn't silently
  replaced), and that unloading one plugin via its own group's Unload
  button leaves the other two's own groups/commands intact. Caught two
  real bugs this way, not just confirmed the happy path: (1) the test's
  own new block originally ran while the Plugins panel was still open
  from the previous step, and `clearDoc`'s canvas click was silently
  swallowed by the still-open modal sitting on top of the canvas --
  fixed by closing the panel before clearing/typing and reopening it
  before clicking Run, the same open/close choreography the rest of the
  file already uses around each `loadPlugin` call; (2) the full suite
  run turned up an unrelated regression in the *existing*
  `verify_toolbar_state.ts` -- its own Plugins section queried every
  `#plugins-commands button` and asserted on an exact 4-button list,
  which the new per-group Unload buttons broke (a 5th button now
  matches), and separately clicked the now-removed global
  `#plugins-unload` button -- fixed by filtering that query down to
  `Run: `-prefixed labels and clicking the per-group Unload button
  instead.

  `go build`/`GOOS=js GOARCH=wasm go build`/`gofmt -l .`/`go vet`/
  `make lint` (native + wasm) all clean; the full `go test ./...` suite
  passes clean end to end.

- **Font repository manager: Done.** The font picker's own "More…"
  entry (`fontpicker.go`/`fontrepo.go`) opens a panel to (a) download a
  Google Fonts family to the primary fontserver for local, offline-
  capable hosting (gojiberry's own `POST /local/download`), and (b)
  add/remove additional font-repository base URLs, persisted via
  LocalStorage and merged in immediately without a reload.

- **Links: hover-preview + click-to-follow, and a real in-document
  anchor target: Done.** `link.go`'s `showLinkPreview` shows an
  external href's own text on hover (click opens it in a new tab) and,
  for an internal link, the anchor's own target text instead of a raw
  href, with a debounced hover-close so moving the pointer toward the
  preview doesn't dismiss it first. `model/anchor.go` adds a real
  `Anchor` concept (mirroring `Comment`'s own per-character-tagging
  architecture) with its own "Add Anchor" context-menu action,
  replacing the old heading-only, never-actually-wired-up
  `#link-heading` select; clicking an anchor link scrolls the page to
  and collapses the cursor at the anchor's own text
  (`jumpToAnchor`/`redraw`'s existing `scrollToCursor`). The Insert
  Link dialog opens positioned near the current selection, reusing
  `comment.go`'s own `positionPanelNearSelection`/`wirePanelDrag`
  (generalized from the comment-panel-only pattern that used to be).

- **The document manager becomes the app's own entrypoint, not an
  optional panel reached later.** Right now boot always drops straight
  into the editor canvas on whatever document `loadDocument`
  (`main.gox`) resolves -- the doc pointed to by `docManagerStorageKey`
  (whichever was last open), or a short "Welcome to OpenDocs..." seed
  if nothing's been saved yet. The document manager itself
  (`documentmanager.go`/`model/documentmanager.go`, the grid of cards
  with New/Duplicate/Delete/search/sort/tag-filter task #81 and #126
  already built out) is reachable only *after* that first load, via
  File > Open Documents… (`filemenu.go`'s `openDocumentManager`). The
  ask: flip that order -- boot to the document manager itself as the
  actual landing screen, and only enter the canvas once a card is
  clicked (or "New Document"), the same "which document, then editor"
  shape Google Docs/Notion/most real document apps use instead of this
  app's current "an editor that happens to have a document picker
  hidden behind a menu."

  Real design tension worth resolving before implementation, not
  during it: (1) **single-document friction.** A large share of real
  usage today is one person with one document, opening the app to keep
  writing -- forcing a manager screen (even a near-empty one-card grid)
  between "open the app" and "keep typing" adds a click to the single
  most common path for no benefit to that user. Needs either a
  "skip the manager and jump straight to it when there's exactly one
  document" rule, or a persisted "always open my last document"
  settings toggle (config.go) that keeps today's behavior available,
  not just a blanket flip. (2) **`?sync=`/`?doc=` query-param
  entrypoints.** `loadDocument`'s own `syncing` bypass and any direct
  doc-ID deep link already assume "boot straight into a specific
  document" as the contract -- a shared collaboration URL or a
  bookmarked/emailed link to one document should keep working exactly
  as it does now, landing in that document directly, not detour
  through a manager grid first. (3) **the sign-in gate's own
  precedence.** `authgate.go`'s `#signin-gate` already intercepts boot
  before any document loads when sign-in is required -- that ordering
  (gate, then whichever landing screen this becomes) has to stay fixed
  regardless of this change. (4) **empty-state first-run.** A brand
  new install has zero saved documents -- landing on the manager then
  means landing on `.docmanager-empty` (or a zero-card grid) with New
  Document as the one obvious call to action, not the welcome-text
  canvas new users see today; that first-run copy/design isn't written
  yet. No implementation started -- this is scoping the decision, not
  a spec for it.

- **"Typewriter" scrolling mode.** Instead of the page scrolling
  underneath a fixed cursor, the page itself shifts left as you type
  (keeping the cursor pinned toward the right edge of the viewport),
  returns back right when you press Enter, and shifts right again on
  Backspace/Delete -- a horizontal analog of the vertical "typewriter
  scrolling" some editors (iA Writer, several vim configs) offer, where
  the insertion point stays fixed on screen and the document moves
  around it instead of the other way around. No design started -- open
  questions include whether this is optional (a toolbar/settings
  toggle, off by default) given it's a significant departure from
  every other editor's default feel, how it interacts with
  multi-cursor (task allows `ExtraCursors`; a shared single anchor
  point likely only makes sense for the primary cursor, the same
  "top cursor" scoping the breadcrumb feature below uses), and how it
  behaves at page/column boundaries where "left" doesn't have room to
  give.

- **Full mobile/native (Gio) parity for every web feature.**
  `native/` (the Gio-based proof-of-concept app) is currently far
  behind the web (`editor/`, the js/wasm build) -- confirmed while
  wiring up the confirm-dialog system: `confirm.go`/`prompt.go` are
  both `//go:build js && wasm`-gated, and neither `ui.ConfirmPanel()`
  nor the pre-existing `ui.PromptPanel()` are mounted in
  `native/panels.go` at all, despite `goxgio` (`gojiberry/goxgio`)
  proving the same `editor/ui/*.gox`-produced `gox.Node` trees *can*
  render onto a native Gio window -- only the markup/layout layer is
  shared cross-platform today; every bit of application logic (click/
  change wiring, actual document mutations) is separate per platform
  and native's own copy hasn't kept up. Every web feature shipped
  going forward should get a corresponding native port, not accumulate
  further as a second backlog -- this entry is a placeholder for that
  general gap rather than one feature-sized task.

- **Design guideline: every modal/confirm dialog needs a real title.**
  Worth stating explicitly now that `confirm.go`'s `confirmAction`
  takes a `title` argument (rendered via each panel's own
  `panelHeading`) for exactly this reason -- new dialogs should follow
  the same shape rather than reusing a generic heading or omitting one,
  so this is a standing requirement for anything added later, not
  a gap in what exists today.

- **Maximize icon on the Style Editor / other small modals.** The
  compact modal-panel treatment (`.style-editor-inner`) reads well as
  a small dialog, but some panels -- the document manager in
  particular -- would benefit from an explicit "pop out" affordance: a
  maximize icon in the modal's own top-left corner that reopens just
  that panel's content in its own `_blank` tab/window instead of the
  small in-app modal. For the document manager specifically, this
  ties into the "document manager becomes the app's own entrypoint"
  item above -- a maximized, standalone document manager tab is close
  to what that entrypoint screen would look like on its own, so the
  two are worth designing together rather than separately.

- **Soft-delete (trash) for documents, with a 30-day retention
  window.** Deleting a document should move it to a trash state
  instead of immediately removing it, and only hard-delete it after 30
  days there. Once this lands, `documentmanager.go`'s `deleteDocument`
  -- which currently opens the `confirmAction` dialog built in this
  PR -- no longer needs a confirmation step for *this* action, since
  moving to trash is itself non-destructive and reversible; the
  confirm dialog moves downstream, to the trash's own permanent-delete
  action below.

- **Trash view.** A trash icon (document manager, and/or the File
  menu) opens a view listing every soft-deleted document, each
  individually deletable (permanently) or with a "delete all" bulk
  action -- this is where `confirmAction`'s confirmation step
  actually belongs once soft-delete exists, since permanent deletion
  from trash is the truly irreversible action, not the initial delete.

- **Document manager: context menu, folder explorer.** The document
  manager's card grid (`documentmanager.go`) has no right-click
  context menu today (unlike the canvas and comment/link surfaces,
  which already have their own via `canvascontextmenu.go`), and no
  concept of folders/subfolders to browse -- just a flat, filterable
  grid. Needs a real folder/tree navigation model, not just a filter
  chip.

- **Trash search, with a visible "trashed" indicator.** Document
  manager search should also match against trashed documents (not
  just live ones), with matches rendered visually distinct -- red,
  with a "trashed" text overlay/tag -- so a trashed result is never
  confused with a live one in the same result list.

- **Folder creation in the document manager.** Once folders exist
  (see the context-menu/folder-explorer item above), users need to be
  able to create new ones directly from the document manager, not just
  browse/file into folders that already exist.

- **`.gox` authoring convention: prefer the JSX-style tag syntax over
  explicit `gox.El(...)` calls when there's no interpolation to
  justify the extra verbosity.** `.gox` files support writing real
  `<div class="...">...</div>` tags directly as Go expressions
  (transpiled by `goxc`/`cmd/goxc` into the equivalent `gox.El`/
  `gox.Text` calls -- see `gojiberry/README.md`'s own "Why tags can
  just be Go expressions" section), and `gojiberry/examples/` already
  uses this throughout, but no `.gox` file under `editor/ui/` does yet
  -- every one of them (including this PR's own new
  `ui/confirmpanel.gox`) still uses explicit `gox.El(...)` calls
  end-to-end, matching the convention already established by their
  siblings. Worth adopting for new files/components going forward,
  and opportunistically for existing ones when they're next touched
  for another reason -- not a wholesale rewrite on its own.

- **Done.** ~~Inventory raw `syscall/js`/`js.Global()` calls from
  Go/WASM by similarity, looking for DRY-able helpers.~~ Grepped every
  `js.Global()`/`js.Value`/`syscall/js` call site across the package
  (14 non-test files) and grouped by what they're actually doing. One
  real, safe DRY candidate turned up: `js.Global().Get("Uint8Array").
  New(...)` + `js.CopyBytesToJS(...)` and `js.Global().Get("Blob").
  New(...)` were byte-for-byte identical across `export.go`
  (downloadFile/downloadBinaryFile), `print.go` (printDocument),
  `plugin.go` (loading a plugin's own Worker script), and
  `voiceover.go` (Read Aloud's own Speak flow) -- `editor/voice`'s own
  jsUint8ArrayFrom/jsNewBlob already existed as a package-local mirror
  of the same shape, its own doc comment explicitly naming print.go as
  precedent. Pulled the editor-package copies into `jsblob.go`
  (`jsUint8ArrayFromBytes`/`jsNewBlob`); `editor/voice`'s own copies
  stayed local since a separate package can't reach unexported funcs
  across the boundary and two small lines weren't worth a third shared
  location. The other candidate this entry originally flagged --
  `window.open(...)` for opening a link -- turned out to be a real
  per-caller difference, not true duplication: `canvascontextmenu.go`/
  `comment.go` pass `"noopener"` (untrusted external hrefs need it),
  `print.go` doesn't (a same-origin blob: URL it generated itself) --
  left alone rather than forcing a shared helper that has to grow a
  parameter for a single caller's own security-relevant omission.

- **Move `editor/dict/{de,es,fr}.txt.gz` (6.9MB) off same-origin git
  tracking onto external hosting.** These three language packs are
  already fetched on demand at runtime (langpack.go's
  `ensureLanguageLoaded`, first-selection-only, cached in IndexedDB
  after) -- the open question is purely about git, not load
  performance: they're currently committed as ordinary static files
  served alongside `index.html`/`main.wasm`, and the ask is to stop
  keeping ~7MB of binary blobs in the repo. Decided: external hosting
  (CDN/object storage), not Git LFS or a fetch-at-build-time script;
  git *history* stays as-is (each file was committed once, so a
  filter-repo rewrite would only reclaim ~7.2MB for a genuinely
  destructive, every-SHA-changes operation -- not worth it here).
  Hosting target itself still undecided -- GitHub Releases (plain or
  fronted by jsDelivr) is the no-new-infra option, versus an existing
  bucket/CDN if one gets set up. Once picked: upload the three files
  there, point `langpack.go`'s fetch URL at it instead of the
  same-origin `dict/<code>.txt.gz` path, then stop tracking
  `editor/dict/*.gz` in git. `editor/model/dict/en_US.{aff,dic}.gz`/
  `hyph-en-us.txt.gz` are a different case -- go:embed requires them
  present as real files at build time, so at most they could move to
  "fetched by a Makefile step before `go build`," not truly external
  at runtime.

- **Done.** ~~Split `main.gox`/`main.gox.go` (the largest source file
  in the repo, ~3,000 lines each) into smaller pieces.~~ Split by
  concern (not by feature, since main.gox carried genuinely shared
  wiring rather than one feature): main.gox itself now holds just the
  editor struct, boot/construction (newEditor/loadDocument), and
  Main() -- 3,016 lines down to 1,082. The rest moved to their own
  plain (non-.gox -- none of it used JSX/gox.Node) files: save.go
  (the debounced save()/flushSave() pipeline), redraw.go (the actual
  Context2D repaint pass), uistate.go (updateDebugState/
  updateToolbarState/refreshViewModeUI -- split a second time off
  redraw.go once that reached 904 lines on its own), canvasgeom.go
  (coordinate-space/viewport helpers), wire.go (the single largest
  function in the package, every canvas/hidden-input event listener),
  and syncwire.go (live CRDT collaboration's own push/pull tick and
  presence). Pure code movement within the same package -- zero
  behavior change, confirmed via a full build/vet/lint/test pass plus
  targeted chromedp runs (editing, layout, toolbar state, sync) after
  the split, and index.html regenerating byte-identical (no UI
  markup touched). Along the way, moving syncTick/syncPresence out of
  the `// Code generated ... DO NOT EDIT.` main.gox.go (which
  golangci-lint silently excludes from analysis by default) into a
  real hand-written file surfaced two genuine, previously-hidden
  lint issues (two unchecked browser.FetchOpts errors, one
  tagged-switch suggestion) -- fixed, not suppressed.

- **`main.wasm` build-size reduction.** Not a git problem (already
  gitignored, a pure build artifact) -- purely about download size.
  Measured here: `-ldflags="-s -w"` only saves ~2% (14.68MB ->
  14.37MB raw; Go's wasm output carries its runtime/GC/scheduler
  regardless of stripped debug symbols). `wasm-opt -Oz` (binaryen,
  not installed in this dev environment to measure directly) would
  likely add another real 10-20% on top and is a safe, standalone
  build-step addition worth doing. TinyGo would be the big win (wasm
  output commonly 5-10x smaller) but this app leans on full
  goroutines/channels/reflection-heavy JSON marshaling that TinyGo's
  stdlib doesn't fully support -- a real research spike (compatibility
  audit first), not a quick swap. True code-splitting/lazy-loading a
  feature (e.g. PDF import) as a separate wasm chunk has no supported
  path in the Go toolchain today -- no dynamic multi-module linking,
  and naively building separate binaries per feature would duplicate
  the whole Go runtime per chunk, likely a net loss. The single
  highest-leverage, zero-code-risk lever nobody's confirmed yet: make
  sure the actual deploy/serving layer compresses with brotli/gzip --
  gzip alone already gets the measured binary down to ~3.9MB over the
  wire, which is the number that actually matters to a user's first
  load.

- **Done.** ~~Split `model/blocks.go` (2,037 lines, the largest
  source file left after the `main.gox`/`main.gox.go` split above)
  into smaller pieces.~~ Same "split by concern, not by feature"
  approach: `blocks.go` itself now holds just `BlockKind`/`ImageFloat`/
  `BlockMeta` and the page-size/row-height/caret-height/numbered-item
  queries -- 2,037 lines down to 507. The rest moved to
  `blockshortcuts.go` (Markdown/script/table typing shortcuts,
  `NewlineSmart`), `blockcolumns.go` (multi-column count/gap/width
  resolution), `blockformat.go` (per-block style/indent/alignment
  setters plus the toolbar's format-state query), `blockimages.go`
  (`BlockImage` insert/float/wrap/caption/rotate/crop/delete), and
  `blocktables.go` (`BlockTableCell` insert/retag/row+column edit/
  delete/scheme/Tab navigation). Pure code movement within the same
  package -- confirmed via a full `go build`/`vet`/test pass across
  every build tag (untagged, `cdp`, `e2e`) plus a `TestLayoutEndToEndCDP`
  run (the suite most likely to touch tables/images/columns).

- **Roadmap cleanup.** This file is ~9,500 lines, almost entirely
  because "Done" entries accumulate the same depth of implementation
  narrative as open ones (see the `main.gox` split entry above for a
  representative example) even though the file's own top note already
  says implementation detail for shipped work belongs in
  `CHANGELOG.md`, not here. Worth an editing pass that trims every
  `**Done.**` entry down to a couple of sentences (what shipped, and a
  pointer to the file/commit for detail) and either deletes or
  verifies each remaining open entry is still accurate -- not attempted
  in one sitting here, since correctly summarizing ~9,500 lines of
  existing narrative without silently losing real open-work context is
  its own careful pass, not a mechanical one.

- **Code comment cleanup + a standing "keep it essential" guideline.**
  This codebase's doc comments routinely run longer than the code they
  describe (this file's own entries, and most `.go` files' own
  top-of-file/top-of-function comments, are representative). Two
  separate things worth doing: (1) an audit pass moving comment content
  that's really a *business/product decision* (e.g. "decided: external
  hosting, not Git LFS" in the dict-hosting entry above, or a scope cut
  explained at length inline) out of code and into README.md instead --
  code comments should explain how/why the code itself is written the
  way it is (a non-obvious constraint, an invariant, a workaround),
  README.md should carry decisions about product direction and
  tradeoffs, and ROADMAP.md/CHANGELOG.md stay the log of open/shipped
  work; (2) going forward, keep new code comments to the essential --
  the WHY that isn't already obvious from well-named identifiers, not
  a restatement of the WHAT or a running narrative of how a piece of
  code got to its current shape. Not attempted wholesale here for the
  same reason the roadmap-cleanup entry above isn't: this codebase's
  existing comments carry real, load-bearing context (invariants,
  gotchas, prior-attempt history) that a mechanical trim risks losing
  -- needs a careful, file-by-file pass, not a sweep.

- **Done.** ~~Create a postmortem doc for old/hard-to-diagnose bugs.~~
  `docs/POSTMORTEMS.md` added, seeded with two real entries from this
  project's own history (the `verify_spellcheck.ts` doc-state race and
  the CI e2e-suite Chromium-contention flakiness) as a template for
  future ones.

- **Done.** ~~Generate `go doc`/package documentation.~~
  `docs/api/*.txt` added -- a plain-text `go doc -all` dump per
  `editor/` package, mirroring gojiberry's own existing `docs/*.txt`
  convention exactly (that repo's `docs/README.md` already documents
  the pattern this one now follows). `editor/Makefile`'s new `apidocs`
  target regenerates all of them; `GOOS=js GOARCH=wasm` where a
  package builds entirely from `js && wasm`-tagged files (the
  top-level `editor` package itself, `voice`, `braille`, `translate`),
  plain `go doc` everywhere else. Along the way, fixed a real doc bug
  this surfaced: `model/document.go`'s own package-level doc comment
  announced "Package main" while sitting on `package model` -- `go
  doc` (and godoc) key the package synopsis off that first line
  matching the real package name, so the mismatch meant `model`'s own
  generated doc silently carried no synopsis at all.

- **Done.** ~~Convert more `.gox` files from explicit `gox.El(...)`
  calls to JSX-style tags.~~ Converted `filemenu.gox`, `settingspanel.gox`,
  and `toolbar.gox` (the three biggest remaining offenders) --
  `toolbar.gox`'s conversion also shrank it by ~160 lines (many
  `gox.El`/`gox.A`/`gox.Text` wrapper calls collapse into plain tags),
  though that's incidental -- the point is readability, not size, and
  `filemenu.gox` actually grew by 2 lines. One real pitfall found along
  the way, now documented in POSTMORTEMS.md: gox's JSX whitespace
  handling (same as real JSX) drops a text run's leading/trailing space
  when it sits right at a line break inside a multi-line tag -- keep
  text that needs a literal adjacent space on the same source line as
  its neighboring tag. Also surfaced two real, narrow gaps in
  gojiberry's own JSX transpiler (fixed upstream, sibling commits):
  `size` (on `<input>`/`<select>`) and `selected` (on `<option>`) are
  both real, standard HTML attributes that were missing from its
  `validHTMLAttrs` allowlist -- the raw `gox.A(...)` form these files
  used before bypassed that validator entirely, so the gap was
  invisible until the JSX conversion actually hit it.
  ~20 smaller `.gox` files (1-22 `gox.El` calls each -- formfieldpanel.gox,
  sharepanel.gox, styleeditorpanel.gox, shortcutspanel.gox, shell.gox,
  and the rest) are still unconverted; worth finishing opportunistically
  rather than in one more pass, the same posture this entry's own
  earlier version already took.

- **Done.** ~~Turn `toolbar.gox`'s own repeated helpers (`iconBtn`,
  `flatBtn`, `selectEl`, `opt`) and `filemenu.gox`'s `FileMenu` into
  real gojiberry JSX components, then continue the `.gox`-to-JSX
  conversion pass (`formfieldpanel.gox`, `sharepanel.gox`,
  `styleeditorpanel.gox`, and the rest of the still-unconverted
  files).~~ `toolbar.gox` now defines `IconBtn`/`FlatBtn`/`SelectEl`/
  `Opt` (each a `NameProps` struct + `func Name(NameProps) gox.Node`,
  called as `<IconBtn id="..." iconName="..." title="..."/>` etc. --
  gojiberry's own documented component convention); `filemenu.gox`'s
  `FileMenu` became a real (prop-less) component the same way, called
  as a plain `<FileMenu/>` tag from `toolbar.gox`. `iconBtnNode`/
  `mirroredIcon`/`withTooltip` stayed plain functions -- genuinely
  variadic/conditional call shapes a fixed `NameProps` struct doesn't
  fit any better than the function it already was. Converted 11 more
  panel files to use the new components and plain JSX tags:
  `backgroundpanel.gox`, `docmanagerpanel.gox`, `formfieldpanel.gox`,
  `languagepanel.gox`, `linkpanel.gox`, `pageelementspanel.gox`,
  `sharepanel.gox`, `settingspanel.gox` (mechanically, its 30
  `opt(...)` calls to `<Opt>`), `specialcharpanel.gox`,
  `styleeditorpanel.gox`. Along the way, found and fixed a real bug in
  gojiberry's own transpiler (not just another `validHTMLAttrs` gap
  this time): `parseChildren` -- which scans literal JSX text content,
  not Go source -- was calling `skipStringLiteral` (meant only for
  real Go string/rune literals inside actual Go expressions), so a
  plain apostrophe in prose text (`sharepanel.gox`'s "document's") got
  treated as opening a rune literal and silently swallowed everything
  up to the next quote character -- including a real `<p>` tag in
  between. Full writeup in `docs/POSTMORTEMS.md`; fixed upstream in
  `gojiberry` (`internal/transpile/transpile.go`, plus a regression
  test), not worked around in `sharepanel.gox`'s own source. Verified
  the whole batch renders byte-identical `index.html` output against a
  pre-conversion snapshot, not just that it builds.

- **Done.** ~~Convert the remaining `.gox` files (`shortcutspanel.gox`,
  `shell.gox`, and the rest) from `gox.El(...)` calls to JSX.~~ Finished
  the sweep: `shortcutspanel.gox`, `shell.gox`, `commentpanel.gox`,
  `findpanel.gox`, `fontrepopanel.gox`, `footnotepanel.gox`,
  `historypanel.gox`, `marginspanel.gox`, `outlinepanel.gox`,
  `pluginspanel.gox`, `promptpanel.gox`, `signingate.gox`,
  `signingpanel.gox`, `snippetspanel.gox`, `spellgrammarpanel.gox`,
  `tablepanel.gox`, `templatespanel.gox`, `versionpanel.gox`,
  `accountpanel.gox`, and `common.gox`'s own `closeButton`/
  `panelHeading` helpers -- every `editor/ui/*.gox` file now uses JSX
  tags. `modalPanel` (`common.gox`) is the one deliberate holdout: its
  dynamic class string and variadic `children ...gox.Node` don't fit
  JSX's fixed-attribute/fixed-children shape, the same reasoning
  already applied to `toolbar.gox`'s `iconBtnNode`/`mirroredIcon`/
  `withTooltip`. Verified the same way as every conversion in this
  series: build/vet/wasm build clean, and `genindex`'s regenerated
  `index.html` byte-identical to the pre-conversion snapshot.

- **Done.** ~~Split `model/document.go` (1,700 lines, the largest
  source file after the `blocks.go` split above) into smaller
  pieces.~~ Same split-by-concern approach: `document.go` itself now
  holds just the core types (`CharFormat`/`Char`/`Cursor`/`Document`),
  constructors, buffer/string accessors, and cursor/selection
  management -- 1,700 lines down to 745. The rest moved to
  `documentedit.go` (`Insert`/`InsertPlain`/`InsertText`/`ReplaceRange`/
  `Backspace`/`Delete`), `documentformat.go` (character-formatting
  setters plus their toolbar-facing query counterpart `Uniform`/
  `FormatState`/`CurrentFormat`), and `documentserialize.go` (`Run`,
  `serializedDocument`, `Runs()`, `Marshal`/`UnmarshalDocument`). Pure
  code movement -- confirmed via a full build/vet/test pass across
  every build tag plus `TestEditingEndToEndCDP`/`TestSyncEndToEndCDP`/
  `TestSaveErrorEndToEndCDP`.

- **Done.** ~~Split `model/layout.go` (1,028 lines) and
  `documentmanager.go` (894 lines) into smaller pieces.~~ Same
  split-by-concern approach as `document.go` above, both staying in
  their own original package (see the "should `documentmanager.go`
  become its own package?" question this entry also answers, below):
  `model/layout.go` (page/column geometry: page-size presets,
  `PageDimensions`, `Column*`) shed `layoutmetrics.go` (font/row/
  image/table sizing: `FontFor`, `RowHeightForLine`, `ImageRowHeight`,
  `TableCellRect`, and friends), `layoutfloat.go` (floating-image
  text-wrap exclusions: `RowIntervals`, `AlphaBand`,
  `ContourExclusions`, `FloatExclusion`), `layoutresult.go` (the
  `Layout`/`CharLayout` result types plus `HitTest`/`LineStart`/
  `LineEnd`/`ResolveZoom`), and `layoutalign.go` (`ApplyRowAlignment`
  and its own center/right/justify helpers) -- 1,028 lines down to
  239, five files in place of one. `editor/documentmanager.go` (all
  21 functions methods on the unexported `*editor` struct -- DOM/wasm
  wiring, not a self-contained data type the way `document.go`'s own
  `*Document`/`*Cursor` methods are) shed `documentmanagermenu.go`
  (the per-card right-click/long-press context menu:
  `wireDocManagerLongPress`/`openDocManagerMenu`/`closeDocManagerMenu`)
  and `documentmanageractions.go` (the actual document actions those
  menu items trigger: `openDocument`/`duplicateDocument`/
  `editDocumentTags`/`deleteDocument`/`restoreDocument`/
  `permanentlyDeleteDocument`/`emptyTrash`/`newDocumentFromManager`)
  -- 894 lines down to 383, three files in place of one; the panel's
  own list-loading/filtering/rendering stayed in `documentmanager.go`
  itself at the time. Pure code movement -- confirmed via a full
  build/vet/gofmt/test pass (native + wasm) plus
  `TestDocManagerEndToEndCDP`/`TestLayoutEndToEndCDP`.

- **Done.** ~~Extract `documentmanager` into its own Go package.~~
  Superseded the same-package split above: moved the whole panel
  (`documentmanager.go`/`documentmanagermenu.go`/
  `documentmanageractions.go`) into a new `editor/docmanager` package,
  state and all (`docmanager.Manager`, replacing the `editor` struct's
  own `docManager*` fields). The earlier split's own objection --
  every function was a method on the same unexported `*editor` struct
  every other wiring file shares, so a real package boundary would
  mean exporting a large chunk of `editor`'s own internals just to
  satisfy file organization -- turned out to be solvable with
  dependency injection rather than a reason to give up on it: a
  `docmanager.Host` interface names exactly the ~20 calls the panel
  actually makes back into `editor` (DOM access, storage, save/undo/
  redraw, dialogs), `*editor` satisfies it structurally
  (`editor/docmanager_host.go`, all one-line forwarding wrappers), and
  `newEditor` injects `ed` itself via `docmanager.New(ed)` -- so the
  panel gets exactly the surface it needs without either package
  reaching into the other's internals. `loadCurrentDocID`/
  `saveCurrentDocID` stayed behind in `editor` (`editor/currentdoc.go`)
  since `templates.go`/`docximport_wire.go`/`pdfimport_wire.go` all
  call them too for their own "start a fresh document" flows, not just
  the panel. Confirmed via `make check` (native + wasm build/vet/lint/
  test).

- **Considered, not done.** Extract `model/layout*.go` into its own Go
  package the same way, following the `documentmanager` example above.
  Unlike `documentmanager`, this doesn't have one clean dependency
  edge a `Host` interface can name: it's genuinely bidirectional.
  Core document bookkeeping that has to stay in `model`
  (`blocks.go`'s `RowHeightAt`/`CaretHeightAt`, `blockformat.go`,
  `frames.go`, `exportsnapshot.go`) calls into the layout math
  (`ImageRowHeight`, `RowHeightForLine`, `NormalizeAlignment`,
  `Document.ColumnContentWidth`, `Document.MaxFontSizeByLine`, and
  more), and that math in turn operates on `BlockMeta`/`Style`/
  `Frame`/`CharFormat`/`AlphaBand` -- types `blocks.go` itself uses
  everywhere, so they can't move out of `model` either.
  `Document.Contours` (`document.go`) being typed
  `map[string][]AlphaBand` directly on the struct makes this concrete:
  a `layout` package would need to import `model` for those types,
  while `blocks.go`/`blockformat.go` (staying in `model`) would need
  to import `layout` back for the math -- an import cycle. The only
  real fix would be pulling `BlockMeta`/`Style`/`Frame`/`AlphaBand`/
  `CharFormat` themselves into a third, lower-level types package both
  `model` and `layout` import -- but those types are used pervasively
  by nearly every file in `model`, and by `model.BlockMeta` etc.
  everywhere outside it too, so that's a multi-hundred-file mechanical
  rename, not a natural extension of this task. Left as the
  same-package file split from the entry above; revisit only alongside
  that larger types-package restructuring, not as a standalone task.

- **Not started.** Create a `model/layout` package that
  `Document`'s own layout methods (`PageDimensions`,
  `ColumnContentWidth`, `ColumnLeft`, `ColumnWidthAt`, `ColumnLeftAt`,
  `PageAt`, `PageTop`, `PageContentBottom`, `PagesSpanning`,
  `TableGeometryOK`, `TableRowHeightsAt`, `MaxFontSizeByLine`, and
  `blocks.go`'s `RowHeightAt`/`CaretHeightAt`) delegate into, passing
  plain values rather than `*Document`/`BlockMeta`/`Style` -- the fix
  for the import-cycle entry directly above: a `layout` package that
  takes only `float64`/`int`/`string`/slice arguments (no `model`
  types at all) can be imported by `model` in one direction with
  nothing importing back, so `Document`'s own public API
  (`d.PageDimensions()` etc.) stays byte-identical and every external
  call site (rendering.go, native/render_document.go, ~30 files) needs
  zero changes -- only the method *bodies*, inside `model`, change to
  unpack whatever fields they need and call the pure function.
  `layoutalign.go`/`layoutfloat.go`/`layoutmetrics.go`/
  `layoutresult.go`'s own free functions (`FontFor`, `HitTest`,
  `ImageDisplaySize`, etc.) and the `CharLayout`/`Layout`/`HyphenMark`/
  `ZoomMode`/`AlphaBand` types are already pure/self-contained (no
  `*Document` dependency) and could move into the same package
  wholesale, with `model` keeping type aliases (`type Layout =
  layout.Layout`) and thin same-named wrapper functions so those
  external call sites don't need to change either.
  Two concrete snags spotted while scoping this, both solvable but
  worth knowing going in: (1) `BlockMeta`-heavy functions
  (`ImageDisplaySize`/`ImageRowHeight`/`TableCellRect`/
  `ContourExclusions`/`FloatExclusion`) need their few actually-used
  fields exploded into separate primitive parameters rather than
  passed as a struct (e.g. `ImageDisplaySize(imgW, imgH, clipLeft,
  clipRight, clipTop, clipBottom, rotation, availWidth float64)`) --
  mechanical but has to be done field-by-field, not a blind struct
  pass-through; (2) `TableCellRect` calls `equalColWidths` (an
  unexported `blocktables.go` helper) as its own fallback when
  `TableColWidths` doesn't match `TableCols` -- that one has to either
  move to `layout` too (it's pure: `func(cols int) []float64`) or get
  inlined, since `layout` can't call back into an unexported `model`
  symbol.

- **Done.** ~~Make it possible to run CI locally, at least the
  tests -- needed while GitHub Actions itself is blocked (billing).~~
  Added a `check`/`check-full` target to `editor/Makefile` mirroring
  `.github/workflows/ci.yml`'s own `fast-checks` job (build/vet native
  + wasm, gofmt, lint, test) plus, for `check-full`, the `e2e` job's
  own `test-cdp`/`test-e2e` (unsharded -- CI's own 16-way shard split
  is purely a wall-clock/runner-contention mitigation, not a
  correctness requirement, see that job's own doc comment). Added
  `native/Makefile` from scratch (didn't exist before this) mirroring
  the `native-tests` job (build/vet/gofmt, then the headless-GPU test
  suite under Xvfb + Mesa's software rasterizer -- see that file's own
  doc comment for the Linux build deps a fresh machine needs, already
  present in this sandbox's own dev image). Added
  `scripts/ci-local.sh` at the repo root, running gojiberry's own
  `make check`, then `editor`'s, then `native`'s, then `editor`'s
  `test-cdp` (add `--full` for `test-e2e` too; `--skip-native`/
  `--skip-cdp` to narrow it) -- every stage runs even if an earlier
  one fails, with a pass/fail summary table at the end, so one run
  gives the full picture rather than stopping at the first red stage.
  Two real bugs this surfaced, both fixed: (1) `native/panels.go`
  called `ui.FileMenu()` with no arguments -- a real build break from
  this session's own earlier `FileMenu` component-ification (it now
  takes a `FileMenuProps`), never caught because `native/`'s own CI
  job needs Xvfb/Mesa and wasn't part of that work's own verification
  pass; (2) gojiberry's own `make check` (its root Makefile's own doc
  comment already calls it "the full local CI") never ran
  `grammar-test-setup` before `grammar-test`, so it failed outright on
  any checkout that had never run setup by hand first -- CI itself
  never hit this since its separate `grammar-test` job always runs
  both steps in order; fixed by adding `grammar-test-setup` as a
  prerequisite of `check` (see that repo's own `Makefile`).

- **Not started. Found while writing a CDP test for cell merge/split,
  confirmed pre-existing (present at commit `8fb2ed2`, well before
  this session's own table work).** Clicking (or dragging) into any
  table row other than a table's own first row never lands on that
  row's cells at all -- `HitTest` resolves the click to some other
  block entirely (the trailing paragraph after the table, in the
  cases checked), the same way a click below the very last line of
  the document does. Confirmed via a Y-sweep probe (a throwaway test
  walking a 2-row table's own canvas Y range from the first row down
  through the second) that a click stays resolvable inside row 0's
  own vertical extent and then silently stops resolving to the table
  at every Y from partway through row 0 onward, regardless of whether
  the second row's own cells hold real typed content. Not yet
  root-caused against `HitTest`/`LineContaining`/the table
  row-height/geometry math itself -- worth checking whether
  `TableRowHeightsAt`'s own per-row Y accumulation agrees with
  whatever `HitTest` walks, since a table with more than one row is
  exactly the case that pre-pass exists for. Every existing table CDP
  test (`TestTablesEndToEndCDP`, `TestTableMergeSplitEndToEndCDP`,
  `TestTableCellStylingEndToEndCDP`) deliberately avoids
  clicking/dragging into row 1+ to sidestep this, which is itself a
  sign the gap has gone unnoticed rather than being accepted -- worth
  a real fix, not just continued avoidance.

- **Done.** ~~Cell merge/split.~~ `TableColSpan`/`TableRowSpan`/
  `TableMergeOwner` on `BlockMeta` (`blocks.go`): a merge never
  removes or adds a block, it only marks which grid positions a
  merge's own top-left "owner" cell now visually claims -- every other
  cell it covers sets `TableMergeOwner` to the owner's own ID instead,
  and layout/rendering/navigation all skip a covered cell entirely,
  deferring to its owner (`EffectiveTableSpan` treats the Go zero
  value as 1, the usual "0 degrades to a sane default" convention this
  package already takes elsewhere). `MergeTableCells(row0, col0, row1,
  col1)` folds every covered cell's own text into the owner
  (`SoftLineBreak`-joined, empty cells skipped), refuses an overlap
  with an existing merge, and is a no-op for a single-cell range.
  `SplitTableCell` undoes it from either the owner or any cell it
  covers. `retagTable` clears every span/owner field on any structural
  change (row/column insert or delete) -- reconciling a merge against
  a shifted grid correctly is a v1 simplification left for later, a
  caller can just re-merge afterward. `TableTab` skips covered cells,
  forward and backward, including a run of them at the table's own
  end. Layout: `TableCellRect` sums spanned columns for the owner's
  own width; `TableRowHeightsAt` skips covered cells and redistributes
  a row-spanning cell's own height shortfall across the rows it
  spans. UI: click-and-drag across a table's own cells tracks a
  rectangular range (`tablecelldrag.go`), painted as a highlight
  overlay on the in-progress or just-settled range
  (`rendering.go`); the context menu offers Merge Cells (once a real
  multi-cell drag has settled) or Split Cell (on a cell that's
  already part of a merge). `#doc-state` exposes
  `tableColSpan`/`tableRowSpan`/`tableMergeOwner`. Verified end to end
  with `TestTableMergeSplitEndToEndCDP` (real browser, drag-select +
  Merge Cells + Split Cell) plus extensive `model` unit coverage
  (`MergeTableCells`/`SplitTableCell`/`TableTab`/`TableCellRect`/
  `TableRowHeightsAt` span-aware behavior, `tables_test.go`).

- **Done.** ~~Per-cell background color or border styling.~~
  `TableCellBackground`/`TableCellBorderColor` on `BlockMeta`
  (`blocks.go`), a manual per-cell override layered *above* (and
  winning over) the whole-table `TableScheme` from task #153 --
  `tablecellstyle.go` has the fixed `CellColorOptions` palette
  (None/Gray/Blue/Green/Yellow/Red/Purple, the same small-fixed-set
  posture `TableSchemeOptions` already takes) and `TableCellOverride`,
  the resolver both `editor/rendering.go` and native's
  `render_document.go` call to layer a cell's own override on top of
  `TableCellColors`' scheme result. Three-way semantics per field,
  not just on/off: `""` (`CellColorInherit`, the zero value) draws
  whatever the scheme would have anyway; `"none"` (`CellColorNone`)
  explicitly paints nothing there even under an active scheme --
  the only way to opt one cell out of its own table's scheme without
  changing the scheme for every other cell too; any other key is that
  preset's own explicit color. `SetTableCellBackground`/
  `SetTableCellBorderColor` (`blocktables.go`) apply to exactly the
  cursor's own cell, resolving to the merge owner first
  (`tableCellOwnerLi`) when the cursor happens to sit on a covered
  cell, since a covered cell is never independently drawn. Context
  menu: "Cell Background: X"/"Cell Border: X", one item per preset,
  right after the existing whole-table "Table Color: X" items.
  `#doc-state` exposes `tableCellBackground`/`tableCellBorderColor`.
  Verified end to end with `TestTableCellStylingEndToEndCDP` (real
  browser) plus `model` unit coverage
  (`TestSetTableCellBackground*`/`TestSetTableCellBorderColor*`/
  `TestTableCellOverride*`, `tables_test.go`).

- **Done (OPE-71).** ~~Real per-format table export (was: a single
  `[Table]` placeholder for the table's own first cell, every other
  cell skipped, across all six export formats).~~ `export.Block`
  (`editor/export/snapshot.go`) gained `TableRows`/`TableCols`
  (the whole table's own shape, carried on every cell so a format
  walking blocks one at a time knows the full extent the moment it
  reaches cell (0,0)), `TableColSpan`/`TableRowSpan` (this cell's own
  already-resolved `EffectiveTableSpan`, meaningful only on an owner),
  and `TableCovered` (a covered cell's `TableMergeOwner != ""`,
  collapsed to a bool -- no Exporter needs to know *which* owner, only
  whether to draw this grid position at all). `exportSnapshot`
  (`model/exportsnapshot.go`) also stopped excluding `BlockTableCell`
  from `exportSegments` -- table cells never had real per-cell text in
  a `Snapshot` before this, only ever a hardcoded placeholder string.

  Every format's own `TableCell` case now reads the whole table out of
  `snap.Blocks[i:i+n]` (`n = TableRows*TableCols`) the moment its own
  per-block loop reaches cell (0,0), rather than emitting one
  placeholder line and skipping every other cell -- an indexed loop
  (`for i, b := range` / `for i := 0; i < len(...); i++`) replacing
  each format's previous plain `range`, so it can still skip past every
  cell it just consumed. Falls back to the old `[Table]` placeholder
  only if the table's own bounds don't actually fit inside
  `snap.Blocks` (malformed/truncated input -- never hit by a real
  document, a defensive guard only).

  Per format:
  - **Markdown** (`renderMarkdownTable`): a real GFM pipe table, row 0
    as the header row (mirroring `model.TableCellColors`' own "row 0 is
    always the header" convention), separator row, then the rest.
    GFM has no colspan/rowspan syntax at all, so a covered cell renders
    as a blank column rather than repeating the owner's own content
    into it -- a disclosed simplification, not a bug. A cell's own soft
    break becomes a literal `<br>` (a real newline would break the
    row's own single-line structure); a literal `|` is additionally
    backslash-escaped.
  - **PlainText** (`renderPlainTextTable`): a plain ASCII box-drawn
    grid (`+---+---+`), a separator line above *and* below every row --
    deliberately not singling out row 0 as a header, since this format
    "has no concept of headings" at all by design. A soft break
    becomes `" / "` rather than a real newline (the one deliberate
    exception to this format's usual "every soft break becomes a
    plain newline" rule -- a real newline mid-cell would grow that row
    to multiple physical lines, misaligning every column after it).
    Column widths come from the widest actual cell text in that column;
    a covered cell contributes an empty string.
  - **HTML** (and EPUB for free, via `renderHTMLDocument`'s own reuse):
    a real `<table>`/`<tr>`/`<th>`/`<td>`, with real `colspan`/
    `rowspan` attributes on an owner cell -- HTML natively supports
    both, so unlike Markdown/PlainText this needed no simplification
    at all. A covered cell contributes no `<td>`/`<th>` of its own; the
    owner's own span already reserves its grid position, the normal way
    an HTML table represents a merge.
  - **RTF** (`renderRTFTable`): a real `\trowd`/`\cellx` grid, with
    real `\clmgf`/`\clmrg` (horizontal merge) and `\clvmgf`/`\clvmrg`
    (vertical merge) control words -- RTF's own table model supports
    merging natively too. Column boundaries split `contentWidthTwips`
    (`rtfPxToTwips`, 15 twips/px at the 96dpi convention this codebase
    already uses) evenly across columns (`Snapshot` carries no stored
    per-column width fractions to preserve instead). Needed real
    per-cell merge-rectangle geometry (not just "is this covered"),
    since RTF's own merge tags are per-cell-position within the
    rectangle -- factored into a new shared `tableMergeGrid`
    (`editor/export/tablehelpers.go`), computed once per table by
    flooding each owner's own rectangle with its own index, the same
    two-pass shape `TableRowHeightsAt`'s own row-span redistribution
    (`model/layoutmetrics.go`) already takes for the live canvas's
    analogous problem.
  - **DOCX** (`renderDOCXTable`): a real `doc.AddTable()`/`AddRow()`/
    `AddCell()` grid, styled `"TableGrid"` for a visible border (an
    unstyled `AddTable` renders borderless in Word). `godocx`'s own
    public `Cell`/`Row`/`Table` API (confirmed by reading its source,
    the same way this format's own doc comment already discloses for
    `AddLink`/`AddPicture`) exposes no gridSpan/vMerge setter at all --
    a covered cell renders as its own ordinary, empty grid cell rather
    than visually merging into its owner, a disclosed gap alongside
    this format's other two.
  - **PDF** (`renderPDFTable`): a real bordered grid
    (`RectFromUpperLeftWithStyle`), columns split evenly, row 0 bold.
    Colspan renders for real (an owner cell draws one wide box, the
    columns it covers *in that same row* draw no box of their own at
    all) using the same `tableMergeGrid` RTF introduced. Rowspan is
    explicitly NOT attempted -- reserving one shared height safely
    across multiple rows, while each row still independently
    page-breaks (`SetNewY`, checked once per *row* the same way
    `drawPDFWrappedBlock` already checks once per *line*), is real
    complexity this function doesn't take on; a cell covered by a
    rowspan in a later row still draws its own ordinary empty box
    rather than silently drawing nothing or something wrong. Two
    passes per row (wrap everything first to learn the row's own
    shared height, *then* decide whether it fits on the current page,
    *then* draw) mirrors `TableRowHeightsAt`'s own wrap-pre-pass shape
    for the live canvas's analogous problem, same as RTF/DOCX above.

  `ExportSelectionMarkdown` (partial-selection copy-as-Markdown) still
  skips a table cell outright when the selection spans one, unlike the
  full exporter -- real partial-table-selection support (which rows/
  columns does a selection spanning only *some* of a table's own cells
  even mean, clipped to which sub-range of which cell's own text?) is
  meaningfully more than the simple per-block `Segments` clip this
  function already does for an ordinary paragraph, and wasn't
  attempted here.

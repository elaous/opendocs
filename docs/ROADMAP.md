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
  run never shrinks a row below its style's own height). Still open: a
  fuller font *catalog* (today's picker is a fixed short list), and
  local machine fonts once an Electron desktop build exists (a browser
  tab can't read the filesystem for this; Electron's main process
  can).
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
  questions about the approach itself). That six-method surface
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

  Layout (`layout.go`'s `layoutDocument`, `model/layout.go`'s
  `tableCellRect`/`tableRowHeightsAt`/`tableGeometryOK`) treats a
  table row as one reservation in the outer row/page/column flow
  (`advanceRow`, the same mechanism an image row already uses) sized
  to the *tallest* cell in that row, then positions every cell in the
  row at its own X (`tableCellRect`, an even `TableColWidths` split of
  the table's own frame width) without reserving any additional
  outer-flow space for cells after the first -- a table's own rows
  paginate exactly the way an ordinary tall row already would. **v1
  cells don't word-wrap**: this is the deliberate scope cut that keeps
  the whole feature tractable -- a real word-wrap-within-a-cell needs
  a wrap pre-pass no other part of this layout engine has a precedent
  for (a grid whose own row heights depend on each cell's *wrapped*
  content, computed before that content can be positioned), which
  `docs/ROADMAP.md`'s own pre-existing "doesn't fit today's block
  model" callout for tables was gesturing at. Overflowing text simply
  renders past its cell's own nominal width
  (`tableCellOverflowSlack`) rather than wrapping or clipping.
  Rendering (`main.gox`'s `drawBlockDecorations`) draws each cell's
  own bordered/shaded background before the shared glyph-drawing loop
  paints its text on top, the same background-then-glyphs order
  `BlockCode`'s own row shading already uses. Every export format
  (Markdown/Text/HTML/RTF/DOCX/EPUB/PDF) draws a single `[Table]`
  placeholder for the table's own first cell and skips the rest,
  matching `BlockImage`'s own placeholder treatment in the formats
  that don't decode/embed it for real -- a real per-format table
  render (Markdown's own `|a|b|` syntax, a real HTML `<table>`, ...)
  is future work, flagged by the exporter research itself as the
  single biggest design fork in extending any of these six per-block
  export loops to a construct that spans more than one block.
  `documentPreview`/`outline()` need no changes at all: a cell's real
  text already flows through the same `strings.TrimSpace`d preview
  line every other block gets, and `outline()`'s own `default:
  continue` already skips any non-heading Kind.

  Still open beyond word-wrap: cell merge/split, per-cell background
  color or border styling, and (like `BlockImage`'s own `ImageSrc`
  already) a table's own `TableRow`/`TableCol`/`TableRows`/`TableCols`/
  `TableColWidths` fields don't survive a live sync merge with a
  remote peer -- `sync.go`'s `docSync` only carries `ID`/`Kind`
  (string)/`Content`/`Order` into a `gojiberry/crdt.Block`, a
  pre-existing, documented gap this simply inherits.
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
- **UI internationalization (i18n) and localization (l10n): not
  started at all.** A genuinely different gap from the adapter plan
  above, which is about *document content* (hyphenation patterns,
  grammar rules, template text) -- this one is about the *app's own
  chrome*: every toolbar tooltip, menu item, panel label, dialog
  message, and `Alert`/`Confirm` prompt across every `ui/*.gox` file
  and every wasm-only `.go` file's own inline strings is a hardcoded
  English literal, with zero message-catalog infrastructure to swap
  them for another language at all -- a Spanish-speaking user gets a
  Spanish-checked, Spanish-hyphenated document inside an entirely
  English-labeled toolbar.

  Library choice, evaluated against two purpose-built options plus one
  that came up and doesn't hold up on inspection:
  - **[nicksnyder/go-i18n](https://github.com/nicksnyder/go-i18n)
    (v2)** -- the recommended pick. Message files in whichever of
    JSON/TOML/YAML a translator finds easiest to edit (TOML reads
    cleanest for short UI strings), full CLDR pluralization across
    200+ locales, and -- the deciding factor given how many strings
    already exist to migrate -- its own `goi18n` CLI extracts
    `Message` literals straight out of Go source and manages
    merging/syncing translation files across languages as new strings
    get added, rather than requiring every one of the ~150 existing
    hardcoded strings across ~30 `ui/*.gox` files to be found and
    wrapped by hand.
  - **[golang.org/x/text/language](https://pkg.go.dev/golang.org/x/text/language)**
    -- not a competing choice, a complementary one: just the BCP-47
    language-tag parsing/matching piece (`language.MatchStrings` and
    friends), useful for matching a browser's own `navigator.language`
    against whichever locales OnDesign actually ships translations
    for. `golang.org/x/text/message` (the *rest* of that module, its
    own full message-catalog system) would be the natural alternative
    to go-i18n specifically, but go-i18n's own extraction tooling and
    simpler `Localizer.Localize(...)` API make it the more practical
    fit for retrofitting an existing, string-heavy codebase rather
    than one built catalog-first from day one.
  - **[qiuzhanghua/i10n](https://github.com/qiuzhanghua/i10n)** --
    considered and set aside: its own README is a single descriptive
    line ("like Java") with no documented API, no comparison to either
    option above, and no visible sign of the maturity/adoption either
    established alternative already has. Nothing about it justifies
    picking it over a well-known, actively-maintained option for a
    problem two solid libraries already solve.

  Shape of the work once a library's picked: a small `T(key string,
  args ...any) string`-style helper (or whatever go-i18n's own
  `Localizer` wrapper ends up being called) threaded through every
  `ui/*.gox` component in place of today's literal `gox.Text("...")`/
  `gox.A("title", "...")` calls, a new `AppConfig.UILanguage` field
  (Settings panel, the same shape `SpellCheckLanguage` already takes)
  picking which bundle loads, and per-locale TOML files under a new
  `editor/locales/` (or similar) directory that `goi18n extract` seeds
  from the current English strings as its own first pass. A genuinely
  large-surface-area change (every `ui/*.gox` file touched at least
  once) but a mechanical one, not an architectural one -- unlike the
  document-content adapters above, there's no existing per-language
  lookup pattern to extend here, since nothing like it exists yet at
  all. Not started.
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
  Two more useful shapes instead: (1) switch OnDesign's own spell
  checker from today's flat lowercase word list (task #79's
  `spell.go`) to real Hunspell `.dic`/`.aff` parsing, which taps
  directly into every one of these existing sources' own affix-
  compressed data for free -- smaller downloads, far broader language
  coverage, no per-language sourcing/relicensing legwork like task
  #105's own manual `lorenbrichter/Words` pick required; (2) if a
  *hosted* service is still wanted -- consistent versioning, a CDN in
  front of upstream's own raw files, one contribution workflow across
  dictionary+hyphenation+grammar instead of three separate ones --
  build it as a thin proxy/normalizer over these existing sources
  (`fontserver` is this app's own working precedent for exactly that
  shape), not a new data-collection effort from scratch.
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
  ahead of the feature that actually needs it. Neither a document's
  own tags nor a block's own tag survive a live sync merge with a
  remote peer, the same pre-existing `sync.go`/`docSync` gap every
  other document-level or block-level field added this session already
  inherits.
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
- **Later, explicitly lower priority:** full user-facing app
  documentation with screenshots (distinct from this file's own
  developer-oriented architecture notes), and a handful of real example
  plugins built on the scripting API to show it off in practice --
  including one just-for-fun idea, a Clippy-style helper offering
  unsolicited tips through the same `OnDesign.*` API any other plugin
  uses.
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
- **Performance testing and memory-leak detection: not started.** The
  rendering benchmarks task #128 added (`gojiberry/examples/domrt-
  bench`) measure a single `patch`/`patchChildren` call's own CPU cost
  in isolation -- nothing today measures what happens to a *long-lived*
  editing session, which is the shape actual memory leaks take in a
  WASM SPA that's designed to stay open in one tab for hours. Concrete
  risk surfaces specific to this codebase, roughly in order of how
  likely each is to actually leak:
  - **`domrt`'s own `patch`/`patchChildren`.** Every diff/patch cycle
    replaces some subtree of real DOM nodes; if any removed node is
    still referenced from a Go-side closure or event listener (`js.Func`
    values registered via `Call("addEventListener", ...)` are the classic
    culprit -- a `js.Func` that's never `.Release()`d keeps both the JS
    closure *and* the Go-side function alive forever, and keeps whatever
    DOM node it's attached to unreachable by the browser's own GC even
    after `patch` detaches it from the tree), that node and its whole
    subtree becomes a detached-node leak invisible to `domrt`'s own
    bookkeeping. Worth auditing every `jsFuncOf`/`Call("addEventListener"
    ...)` site in `editor/` for a matching `.Release()` on
    teardown/re-render, not just assuming Go's GC will eventually
    collect a `js.Func` the JS side isn't done with.
  - **Undo/redo and document-version history.** `Document` snapshots
    accumulate on every push to the undo stack and again on every
    `SaveVersion` (task #157) -- both are unbounded today (no LRU cap
    seen in `undo.go`/`versions.go`), so a long editing session with
    frequent saves keeps every past snapshot resident in the WASM heap
    for the lifetime of the tab. Worth measuring what "long" actually
    means in practice (heap size after N edits/versions) before deciding
    whether a cap or an eviction policy is even needed.
  - **Panel open/close cycles.** Settings, comments, templates, find &
    replace, and the other dialog-style panels each wire their own
    `jsFuncOf` event handlers when opened; if any panel's close path
    doesn't release every handler it registered on open, repeatedly
    opening/closing the same panel leaks a little more each time --
    exactly the kind of slow, easy-to-miss leak a single manual QA pass
    (`docs/MANUAL_TESTING.md`, task #122) wouldn't surface, but a
    scripted "open/close 500 times, compare heap before and after" check
    would.
  - **Raw WASM heap growth over time**, independent of any specific
    leak above -- `performance.memory` (Chrome-only, but Playwright's
    own bundled Chromium qualifies) or `WebAssembly.Memory`'s own
    `buffer.byteLength` sampled at intervals through a scripted long-
    running session (type, format, undo, save, repeat for N minutes)
    would give a first empirical signal of whether *any* of the above
    is a real problem in practice before investing in fixing a
    specific one.

  No design taken further than this sketch yet. The natural next step
  is a new Playwright-driven script (mirroring `domrt-bench`'s own
  pattern of driving a WASM page and reading measurements back out, but
  sampling heap size over a scripted sequence of realistic actions
  rather than timing a single patch call) rather than a native Go
  benchmark, since the thing being measured -- browser-side heap
  behavior, detached DOM nodes, `js.Func` reference lifetimes -- only
  exists once the WASM module is actually running in a real browser.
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
  Google directly (task #173).** See [PRIVACY.md](PRIVACY.md) for the
  full evaluation of where this project's own "safe, ad-free, private,
  no tracking" framing does and doesn't hold up today -- short
  version, everything except this one gap already does:
  `editor/index.html` unconditionally loads Google Fonts' CSS for the
  Lora family and Google's own Material Symbols icon font (the
  toolbar/menu icon set the entire UI chrome depends on) from
  `fonts.googleapis.com`/`fonts.gstatic.com` on every single page
  load, with no opt-out and no configuration gating it the way every
  real backend integration in this app (translate, grammar-LLM, voice,
  remote storage, sign-in, the optional font *catalog* behind
  `?fonts=`) already requires. Font choice itself isn't the open
  question -- Lora's already a fine, already-integrated pick, no
  reason to relitigate it -- how the bytes reach the browser is.

  Decided approach: **fetch once through a single, shared, controlled
  identity and vendor the result**, not a live per-request runtime
  proxy every page load has to hit. `gojiberry/fontserver` already
  proxies *part* of Google Fonts this exact way --
  `handleGoogleFonts`/`fetchGoogleFonts` (`fontserver/server.go`)
  fetches the Google Fonts Developer API's own catalog listing through
  one server-side API key (never the browser's own identity) and
  serves a TTL-cached result, with `fetchGoogleFonts` deliberately
  swappable so tests never hit the real network -- exactly the
  "one shared identity talks to Google, not each end user" shape
  wanted here, just applied today to catalog *metadata* (family names/
  variants for the font picker), not the actual CSS+font-file bytes
  `index.html` loads unconditionally. Extending that same
  shape -- a cached route serving real font bytes instead of just
  metadata -- to fetch Lora's three cuts (regular/bold/italic, the
  same ones `index.html`'s current `<link>` requests) and a
  Material-Symbols subset limited to exactly the glyphs `toolbar.gox`'s
  own `iconSpan` ligature list uses (subset via a tool like
  `fonttools`' `pyftsubset`, not the full multi-MB variable font),
  then checking the fetched `.woff2` files into this repo and
  referencing them via local `@font-face` rules in `index.html`'s own
  hand-maintained `<style>` block, removes the Google dependency from
  runtime entirely -- no live proxy has to be running just to load the
  editor, matching the existing "fully offline-capable by default"
  posture (PRIVACY.md) rather than trading one always-on Google call
  for an always-on proxy call. The one piece that does need periodic
  re-running (not a live service, a `make`-style regenerate step) is
  Material Symbols: new features add new icons to `iconSpan`'s own
  list over time, so the vendored subset needs regenerating -- through
  that same shared/controlled fetch path, never an individual
  contributor's own machine hitting Google's CDN directly -- whenever
  that list grows. Not started.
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
  first place. Researched rather than assumed nothing exists: two real
  candidates match "code-first infra abstraction, self-hostable, not
  Terraform" reasonably well --
  [**Nitric**](https://nitric.io) is the closer DX match to Encore
  itself -- resources declared directly in application code
  (`nitric.NewBucket`, `nitric.NewApi`, ...) in Go/TypeScript/Python,
  open source, no forced hosted cloud, deploying the same code to
  AWS/GCP/Azure -- worth evaluating first since it's the most direct
  like-for-like swap for what Encore's own DX already trained this
  codebase's prior direction to expect.
  [**Crossplane**](https://www.crossplane.io) takes a different,
  Kubernetes-native shape -- infra "Compositions" defined once,
  consumed via simple claims, control-loop reconciliation instead of
  HCL plan/apply -- more mature and more widely production-proven than
  Nitric, at the cost of needing a Kubernetes cluster to run on rather
  than being cloud-agnostic all the way down.
  [**Pulumi**](https://www.pulumi.com) is the fallback if neither
  fits -- still IaC-flavored (you write per-resource infra code, not
  Encore/Nitric's higher-level "declare a bucket, get a bucket"
  abstraction), but at least real Go rather than HCL, which was the
  specific objection to Terraform.

  Given real candidates exist, building a bespoke abstraction from
  scratch isn't the first move -- evaluating Nitric (and Crossplane as
  the fallback if Nitric's own maturity or Kubernetes-free story
  doesn't hold up under real use) against this codebase's actual five
  services is. Either way, the concrete deliverable worth having
  regardless of which backend wins is a small Go interface this
  codebase defines and owns (a `Deployer`/`ResourceProvisioner`-shaped
  contract the `deployment` enum dispatches on) that Nitric, Crossplane,
  or a hand-rolled implementation could each satisfy -- so picking a
  concrete backend later doesn't mean re-deciding the shape of
  `deployment`/`platform` again from scratch.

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
- **Storage remaining/quota per backend (task #177).** Directly
  motivated by [LIMITS.md](LIMITS.md)'s own finding that most storage
  backends here have no enforced ceiling at all -- knowing *how much
  is actually left* is a different, complementary question worth its
  own answer regardless of whether a hard cap ever gets added. Shape
  differs by backend, since "how much space is left" isn't a question
  every backend can even answer the same way: `LocalStorageAdapter`/
  `IndexedDBAdapter` (`editor/storage/browser.go`) can ask the browser
  directly -- the Storage API's own `navigator.storage.estimate()`
  reports `{usage, quota}` for the current origin, a real number
  `gojiberry/domrt/browser` doesn't expose a binding for yet, the
  first piece of new surface this needs. `RemoteAdapter` (talking to
  `docstore`) is the harder case: Postgres/MongoDB/S3/LocalFS each
  have their own notion of "space left" (a configured disk quota, a
  database's own size limit, a bucket's billing-tier cap) that
  `docstore.Adapter`'s own interface has no method for at all today --
  a new optional `QuotaReporter` interface (`Usage(ctx) (used, quota
  int64, err error)`, an adapter implementing it if it can answer the
  question and simply not implementing it -- "quota: not available"
  displayed exactly like today's other honestly-unknown states,
  e.g. `dictFor`'s own "language not available" -- if it can't) is the
  natural shape, mirroring `docstore.Adapter`'s own existing pattern
  of narrow, optional-feature interfaces rather than forcing every
  adapter to answer a question some of them structurally can't.
  Surfaced somewhere in the Document Manager or Settings panel once
  built. Not started.
- **Opt-in, command-only telemetry for debugging (task #178).**
  Deliberately scoped narrower than analytics: which commands/
  keyboard shortcuts fire (a fixed, enumerable set of command
  identifiers -- "bold", "insert-table", "export-pdf", and so on) and
  coarse counts/timing, never raw keystrokes, never selection or
  document content, never a document's own ID/filename/tags, and never
  the authenticated identity task #141's sign-in system establishes --
  a hard payload allowlist, not just a stated intention, the same way
  `comment.go`'s own `CommentID`-per-character field is a real
  structural constraint rather than a policy note. Deliberately
  designed to preserve, not quietly erode, the "no tracking" framing
  [PRIVACY.md](PRIVACY.md) documents: unlike task #173's fonts/icons
  fix (removing an accidental default-on leak), this is a genuinely
  new capability, so it needs to earn its place under the same opt-in
  rules every real backend integration here already follows --
  `AppConfig` gains a `TelemetryBackendURL` (Settings panel, empty/
  off by default, no hardcoded vendor endpoint, the identical shape
  `TranslateBackendURL`/`GrammarLLMBackendURL` already take) rather
  than a bundled analytics SDK phoning home to a fixed address, so a
  deployment that never configures it never sends anything, and a
  deployment that does is pointed at whatever collector *that
  deployer* runs or trusts, not a vendor this project picked for them.
  The toggle itself needs to be a real, visible, off-by-default
  Settings switch with the exact payload shape shown right next to it
  -- for a self-hosted multi-user deployment specifically, "opt-in"
  has to mean the person using the editor consents, not just the
  operator flipping a build flag on for everyone silently. Not
  started.
- **Electron desktop port (task #175).** Packaging the existing
  `main.wasm`/`index.html` bundle inside an Electron shell for a real
  installable desktop app -- the canvas-rendered editor itself needs
  no change at all (Electron's own Chromium provides the identical
  DOM/`Context2D` APIs this app already targets), so this is
  packaging and a thin main-process integration layer on top of an
  unmodified renderer, not a rewrite. What Electron's main process
  buys over a plain browser tab, concretely: real OS Open/Save dialogs
  in place of today's download/upload-file round trip (`images.go`'s
  own `readImageSrc`/download-then-replace pattern, `docximport_wire.go`'s
  file-input-based import, and every `exportAs` download all currently
  go through the browser's own file-picker/download APIs, which
  Electron's `dialog` module could make a real native save-in-place
  instead of), and local machine font enumeration for the font picker
  -- already flagged as blocked on exactly this in ROADMAP.md's own
  Typography entry above ("local machine fonts once an Electron
  desktop build exists"), since a browser tab has no filesystem access
  to read installed fonts from and Electron's main process does. Not
  started; a design sketch (packaging shape, which of the
  download/upload round trips above are worth upgrading to native
  dialogs first) rather than a build in progress.
- **A real, navigable accessible text surface -- what task #88's own
  "Done, v1" doesn't cover, surfaced specifically by a braille-display
  question (task #179).** Checked directly against the code rather
  than assumed: task #88's entire screen-reader story is `#a11y-live`
  (`a11y.go`/`model/a11y.go`), an `aria-live="polite"` region that
  announces `DescribeCursorContext`'s own short "the current line" or
  "N characters selected: `<text>`" summary, and only when the cursor
  moves or the text changes. There is no stable, navigable text
  surface anywhere -- `#editor-hidden-input` carries `role="textbox"`
  for its own accessible name, but its own `"input"` listener
  (`main.gox`) treats any non-empty value as freshly-typed content and
  immediately clears it, so it can never hold the real document text
  either. That shape is fine for *speech*: a screen reader speaking a
  transient announcement each time the cursor moves reads naturally,
  the same way it would narrate a live chat. It's a materially worse
  fit for a **braille display** specifically -- those work best
  mirroring a stable buffer a user pans across at their own pace using
  their own virtual/browse-mode cursor, not a value that changes out
  from under them on every visual-cursor move, with nothing to pan
  back to once it's gone.

  The fix is a second, genuinely different accessible surface from
  `#a11y-live`, not a bigger version of the same thing: a visually-
  hidden, read-only text mirror of the document's own current content
  (`d.String()`, already the same plain-text projection `outline()`/
  `documentPreview` already compute elsewhere) kept in sync on redraw
  the same way `#a11y-live` is, but *not* wired to any `"input"`
  listener at all -- so assistive tech's own browse-mode cursor (what
  a braille display actually follows) can move through it
  independently of the canvas's own cursor, without that navigation
  ever being mistaken for typed input the way writing into
  `#editor-hidden-input` would be. Keeping the *canvas* cursor and the
  *mirror's* own browse-mode position in sync in the other direction
  (jumping the real cursor to wherever a braille/screen-reader user
  navigated to) is real, unsolved follow-on design -- worth having the
  read-only mirror surface first and proving it's actually navigable
  in a real screen reader before taking on that harder, bidirectional
  half. Not started.
- **Braille transcription/embossing export (task #180).** A
  genuinely different, and genuinely bigger, ask from task #179 above
  -- not about *reading* the app's own UI via a braille display, but
  producing real contracted (Grade 1/Grade 2) braille output from a
  document's own content, either as a downloadable `.brf` (Braille
  Ready Format, the plain-text-with-braille-cell-mapping format real
  embosser hardware and braille-display software both consume) or
  routed straight to a connected embosser. Real transcription --
  correctly applying Grade 2's own contraction rules -- is
  language-dependent, standardized, non-trivial logic no one should
  hand-roll here: [**liblouis**](https://liblouis.io) is the
  standard, actively-maintained open-source braille translation
  engine (LGPL, used by NVDA's own braille support among others) and
  the only realistic foundation for this. liblouis is a C library
  with no native Go binding in this stack today, but it ships its own
  `lou_translate` CLI -- the exact shape `gojiberry/voiceserver`
  already establishes for exec'd, optionally-configured external
  tooling (`PiperBinary`/`WhisperBinary`, gated by an env-configured
  path, `/speak`/`/transcribe` both answering a graceful "not
  configured" without one -- `voiceserver/server.go`'s own
  `exec.Command` calls), rather than a new client-side WASM-embedded
  approach the way `editor/model/hyphenation.go`'s own embedded
  pattern file is for its much smaller Latin-hyphenation problem.

  Shape of the work, following that same precedent: a new
  `gojiberry/brailleserver` (or a new route on `voiceserver`, if the
  "optional external accessibility tooling, exec'd, gracefully absent
  without it" grouping reads as one concern rather than two) wrapping
  `lou_translate`, `editor/export`'s existing `Exporter` interface
  gaining a `BRF` implementation the same way `DOCX`/`EPUB`/etc.
  already plug in, and a File-menu Export item alongside the existing
  format list (`fileMenuExportFormatIDs`, `filemenu.go`). Not started
  -- a real, separately-scoped feature from task #179's own
  accessibility gap, not a natural extension of it.
- **A build-time feature config -- flags or a TOML manifest to compile
  out whole subsystems for constrained deployments (task #181).**
  Motivation: everything shippable today assumes a device with room to
  spare -- a constrained deployment (older hardware, a kiosk, a low-
  power embedded browser) may want a materially smaller, lighter
  `main.wasm` with whole optional subsystems simply absent, not just
  configured-off at runtime the way translate/grammar-LLM/voice/remote
  storage/sign-in already are (all of those still ship their full code
  in every build; "opt-in" there means "no network call without
  configuration," not "not present in the binary at all").

  **Explicitly sequenced after real perf/memory measurements exist --
  not started until then.** ROADMAP.md's own "Performance testing and
  memory-leak detection" entry above is itself still just a design
  sketch, no actual numbers yet -- and numbers are the entire point
  here: a feature-flag file's own comments claiming "this one's
  expensive" without a real measurement behind it would be exactly the
  kind of unverified assertion this project's own documentation
  culture (LIMITS.md, PRIVACY.md -- checked against the code, not
  assumed) explicitly avoids. The right order is measure first
  (per-feature heap growth, `js.Func`/DOM listener counts, WASM binary
  size contribution), *then* build the config with each flag's own
  measured cost written directly into its comment -- not guess at
  which features are "heavy" and let a stale guess sit in a config
  file indefinitely.

  Shape of the work, once that measurement exists: this codebase is
  already close to shaped for this. Task #144 already split `main.gox`
  into one dedicated wiring file per feature, each with its own
  `wireX()` entry point `Main()` calls directly (`wireVoiceOver`/
  `wireDictation`/`wireSigningPanel`/`wireSpecialCharPicker`/
  `wireSharePanel`, and roughly two dozen more) -- the natural
  granularity for a real build-tag-driven exclusion, not a new
  decomposition this would have to invent. Each optional feature's own
  file would gain a real Go build tag (e.g. `//go:build
  ondesign_voice`), paired with a tiny always-present stub file under
  the negated tag providing a no-op `wireVoiceOver`/etc., so `Main()`
  itself never needs conditional logic sprinkled through it -- the
  same "one file compiles in, a matching stub compiles out, the caller
  never branches" shape task #170's own `authgate.go` already
  established with ldflags-set build variables, just via build tags
  instead of ldflags here since the goal is excluding code from the
  binary outright, not just branching on a linked-in flag. A single
  `editor/features.toml` would be the human-readable source of truth
  -- one entry per optional feature, on by default (nothing here is
  default-off today), each with its own doc comment carrying that
  feature's measured resource cost once known -- with a small
  generator (mirroring `goxc`/`genindex`'s own "generate from a
  checked-in source of truth" pattern) turning a chosen subset into
  the actual `-tags` string `make wasm` passes to `go build`, the same
  way `wasm-signin-required`/`wasm-dev` already are separate Makefile
  targets for separate build variants.

  Worth deciding deliberately, once this is actually built, which
  features *shouldn't* be flaggable at all -- accessibility (task #88)
  is the clearest candidate: unlike Voice/Signatures/Comments, it's
  not a discretionary feature a constrained deployment would
  reasonably want to shed, and shipping it unconditionally (the same
  footing it landed on originally) is worth keeping regardless of how
  configurable everything else becomes. Not started; this entry itself
  is the sketch, gated on the perf-testing entry above landing first.

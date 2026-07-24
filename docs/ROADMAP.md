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

  Still open, a smaller UI-layer slice independent of phase 3: today's
  toolbar exposes exactly four separate buttons
  (`toolbar-columns-1`..`toolbar-columns-4`, `main.gox`'s own
  `SetColumnCount(count)` wiring), each an equal-width split
  (`columnContentWidth`'s own even division). A real column-layout
  picker, closer to what Word/Pages/InDesign expose, would replace
  those four buttons with **one** "Columns" toolbar icon (a 2-column
  glyph, since that's the most reached-for non-default layout) that
  opens a dropdown menu -- the same open/backdrop/item shape
  `canvascontextmenu.go`'s own `item` helper already establishes --
  listing every layout option as its own icon **plus** label, each
  icon literally the layout it names: a set of parallel vertical
  lines divided the way that option divides the page, so "2+1" reads
  as two lines close together then a gap then one line further right
  (a wide column then a narrow one), "1+2" the mirror image (narrow
  then wide), and 1/2/3/4 each just that many evenly-spaced lines --
  new custom icon assets, not existing Material Symbols glyphs (no
  stock icon set draws "unequal column split" at this level of
  literalness). The layout set itself: **1, 2, 3, 4** (today's even
  splits, unchanged), plus **2+1** and **1+2** -- three columns total
  where two of them are merged into one wide column, wide-then-narrow
  or narrow-then-wide -- which needs `BlockMeta.ColumnCount` to carry
  more than a bare integer (an explicit width-ratio list, the same
  shape `TableColWidths` already establishes for a table's own
  columns above, e.g. `ColumnWidths []float64` alongside it, nil
  meaning "even split" so every existing document/test keeps its
  current 1/2/3/4 meaning unchanged).

  The same menu would add two items with no toolbar equivalent today
  at all: **Add Column Break**, a forced break that moves whatever
  comes after the cursor to the start of the *next* column
  immediately (InDesign/Word's own "column break," distinct from
  `SetColumnCount`'s "how many columns from here on" mode switch --
  needs a new marker layout.go's own column-flow math recognizes,
  since nothing today lets a user force an early column boundary
  independent of where content naturally overflows one), and a
  **Column spacing** number input exposing `columnGap` (hardcoded at
  24px today, `layout.go`) as a per-document or per-region
  setting instead of a fixed constant -- most naturally another
  `BlockMeta` field alongside `ColumnCount`/`ColumnWidths`, following
  the same sparse "0 means inherit the value in effect before this
  block" marker convention `ColumnCount` itself already uses.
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
- **Rapid/repeated button clicks aren't guarded anywhere** -- raised as
  a question, then audited (no code changed yet). Two genuinely
  different problems hide under "what if the user mashes buttons":
  1. **Buttons that kick off real async work with nothing guarding a
     second click.** `translateSelection` (`clipboard.go`) spawns an
     unguarded goroutine hitting the configured
     `AppConfig.TranslateBackendURL` (`translate/translate.go`) once
     one is set (a synchronous `window.open` otherwise); every
     `documentmanager.go` action (open/duplicate/delete/tag-edit) runs
     through whatever `storage.Adapter` task #121 configured --
     genuinely slow over `Remote`/IndexedDB; `identity.go`'s
     `refreshCurrentUser`/`fetchAuthProviders`/`signOut` and
     `fontpicker.go`'s `loadFonts` both fetch over HTTP with no guard
     at all. `langpack.go`'s `ensureLanguageLoaded` is the one existing
     exception, gated by `ed.spellLanguageLoading`. None of the rest
     disable their own button, or otherwise no-op a repeat click, until
     the first response/timeout/user-abort actually lands -- two rapid
     clicks race, and whichever response resolves last silently wins.
  2. **Buttons/menu items whose own click handler returns before the
     real work finishes.** Copy Formatting's arm/consume pattern
     (`copyformat.go`) is already self-contained -- a second real click
     either applies or re-arms it, no observable in-between state.
     Every `Window.Prompt`-based flow (tag/caption/comment-edit
     prompts) is safe by construction, since a native prompt blocks the
     JS thread outright. The non-modal Link (`link.go`) and Insert
     Table (`table.go`) panels are the real gap: they stay open across
     other clicks, and their own `commitXPanel` reads whichever
     selection/cursor is *current* when finally confirmed, not the one
     live when the panel opened -- clicking a different formatting
     button while either sits open can land the eventual insert
     somewhere the user no longer expects.

     Ordinary single-shot handlers (Bold, alignment, column count, and
     the rest of the toolbar) need no guard at all: with no goroutine
     spawned and no prompt/panel wait inside them, JS's own
     single-threaded event loop already makes two clicks impossible to
     interleave -- the fix belongs to the two categories above, not a
     blanket "disable every button while any one is busy" rule, which
     would make ordinary fast sequential use (toggle Bold, then Italic)
     feel broken. **Not started.** Two separate, deliberately distinct
     mechanisms once picked up: a per-action busy/in-flight flag
     (category 1, disabling only that action's own button until it
     resolves, errors, times out, or the page is abandoned) and a
     "one open non-modal panel/deferred flow at a time" gate scoped to
     button-triggered commands specifically -- explicitly **not**
     keyboard shortcuts, which stay exactly as synchronous/unguarded as
     they are today (category 2).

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
- **Table color scheme.** A gallery of built-in table style presets
  (banded/alternating row shading, a distinct header-row fill, a
  border color/weight) applied to a whole table at once from the
  table context-menu submenu (`tableTab`'s own onTable branch,
  `canvascontextmenu.go`) or a toolbar picker -- distinct from, and a
  layer above, the per-cell manual background/border override the
  Tables entry above already flags as open: a scheme is one click for
  the *whole* table's look, the same way a paragraph Style is one
  click instead of formatting each run by hand, while per-cell manual
  overrides (once they exist) would still win over whatever the
  active scheme paints, the same most-specific-wins cascade
  `charFormat` already uses everywhere else. Needs a per-table
  "which scheme, if any" field (probably `BlockMeta`, alongside the
  rest of a table's shared fields) and a small fixed set of built-in
  schemes to start (no user-authored custom schemes yet -- that's the
  same follow-on the Style Editor was for named paragraph/character
  styles).
- **Markdown auto-conversion: links and tables.** Today's
  `markdownShortcut` map (`blocks.go`) only covers whole-*line* Kind
  conversions -- `#`/`##`/`###`, `-`/`*`, `1.`, `>`, and code's
  triple-backtick, each triggered by typing the one character right
  after the recognized prefix (a space, or the third backtick) and
  consuming that trigger text. Links and tables need two genuinely
  different mechanisms, neither built yet:
  - **Link syntax, `[label](url)`.** Unlike the existing shortcuts,
    this converts a *span* mid-line, not a whole line's own Kind, so
    it can't reuse `TryMarkdownShortcut`'s line-Kind-only shape
    directly -- it needs its own hook, triggered the moment the
    closing `)` is typed: scan backward on the current line for a
    well-formed `[...](...)` immediately before the cursor (bounded
    by the line start or wherever the last successful conversion left
    off, so it can't reach back across an earlier, already-settled
    part of the line), validate the URL the same conservative way
    `looksLikeURL` already does for paste-a-URL-over-a-selection
    (clipboard.go), then delete the whole matched span and replace it
    with just the label text carrying `StyleName: "Link"` and `Href`
    -- exactly `Document.InsertLink`'s own existing shape (`link.go`),
    just fed a range this hook computed instead of the Insert Link
    dialog's own selection. An incomplete or malformed pattern (no
    closing paren yet, an unbalanced bracket, a URL that fails the
    loose check) simply doesn't trigger, leaving the typed text alone
    -- the same "no match, no-op" posture `TryMarkdownShortcut` already
    takes.
  - **Table syntax, `| a | b |`.** A real markdown table is normally a
    header row, a separator row (`|---|---|`), and one or more data
    rows -- detecting the whole shape (not just one row in isolation)
    is what lets the column *count* and the *real* row count both be
    inferred from what was actually typed, rather than needing a
    separate row/column prompt the way the toolbar's Insert Table
    button still would. The natural trigger point is the Enter right
    after a separator row is completed: at that point the header row
    above it fixes the column count, and `InsertTable(rows, cols)`
    (`blocks.go`) converts the whole typed block into a real
    `BlockTableCell` grid in one shot, dropping the pipe/dash syntax
    entirely and copying each header/data cell's own text into its
    matching cell. Simpler alternative, if the multi-line parse proves
    fragile in practice: convert on the very first `| a | b |` row
    alone (no separator row required), immediately, the same
    single-line-trigger shape every existing shortcut already uses --
    fewer typed characters recognized correctly, but one mechanism
    instead of two, and still upgradable to the fuller header+
    separator detection later without changing the data model. Either
    way, undo is free: both would go through `InsertLink`/
    `InsertTable`, ordinary buffer mutations `save()`'s own snapshot-
    based undo already covers with no extra wiring, the same as every
    existing shortcut.
- **Subscript formatting, plus a `x^y` Markdown trigger for
  Superscript.** Two related, but separate, pieces of work:
  - **Subscript formatting: done.** Mirrors `Superscript`
    (`document.go`) at every layer: `CharFormat.Subscript bool` plus
    its own `FormatSubscript` toggle-command constant and `fieldOf`
    case; `FontFor` (`layout.go`) shrinks it the same `0.65`x
    Superscript uses (`f.Superscript || f.Subscript`, one shared
    branch, since the shrink itself doesn't differ, only the draw-time
    baseline direction does); `main.gox`'s draw loop lowers the glyph
    by `FontSize*0.15` (Superscript raises by `FontSize*0.35` --
    subscripts conventionally drop less than superscripts rise); a
    `#toolbar-subscript` button and active-state reflection; a default
    `Ctrl+,` keybinding (`Ctrl+.` is Superscript's own, both
    rebindable per task #125); a `selSubscript` `#doc-state` field
    alongside `selSuperscript`; round-trips through marshal/unmarshal
    and the export `Segment` DTO; real `<sub>`/`\sub` in HTML/RTF/
    Markdown (Markdown via the same inline-HTML fallback Underline/
    Superscript already use), and the same documented "dropped rather
    than approximated badly" fallback PDF/DOCX already give
    Superscript. Superscript and Subscript are also now mutually
    exclusive -- toggling one on for a selection clears the other,
    since a glyph can't be simultaneously raised and lowered and the
    font-size shrink doesn't stack (`toggleSelectionFormat`,
    `document.go`). The scripting plugin API's `ParseFormatKind`
    (`pluginapi.go`) also recognizes `"subscript"` now, alongside
    `"superscript"`.
  - **A `^` Markdown trigger for (already-existing) Superscript** is
    the other half, and needs its own new hook the same way the link/
    table shortcuts above do -- none of today's `markdownShortcut` map
    entries apply mid-run character formatting, only whole-line Kind
    conversions. Two designs, differing in how the span's own end gets
    decided: **closing-caret** (Pandoc's own convention: `x^2^`,
    triggering the instant the *second* `^` is typed, turning
    everything between the two carets into one Superscript span and
    consuming both delimiters) handles a multi-character exponent
    (`x^10^`) correctly and unambiguously, the same "trigger consumes
    its own delimiters" shape the link syntax above already takes;
    **single-character** (matching the user's own literal `x^y`
    example: `^` immediately toggles Superscript on for exactly the
    next character typed, then back off, no closing delimiter needed
    at all) is simpler to implement and matches simple chemistry/math
    notation (`H^2` for a superscript 2) but can't express a multi-
    character exponent in one uninterrupted trigger. Whichever is
    picked, applying it is just `ToggleSelectionFormatAllCursors`/
    `CharFormat.Superscript` on the matched span -- Subscript above
    would want the exact same trigger mechanism made available for a
    `_` (underscore) delimiter once it exists, `x_2_`/`x_2` for CO_2-
    style subscripts, the same way this file's own convention already
    pairs Superscript/Subscript everywhere else they're mentioned.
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

  Grammar checking (task #115) is **Done, v1**: a real rule engine
  (subject-verb agreement, tense, word choice) is the LanguageTool-
  scale problem this section's own Language Hub entry below already
  says isn't something to hand-roll or ship inside a wasm binary, so
  v1 ships three purely mechanical, offline, no-backend-needed checks
  instead -- `grammar.go` (no build tag, `GrammarCheckRanges`, the
  same pure-logic split `spell.go` takes): a repeated word ("the the",
  case-insensitive, blocked by any punctuation or a paragraph break
  between the two so "wait, wait" is left alone), a run of two or more
  spaces, and a lowercase letter right after a sentence-ending
  `.`/`!`/`?` plus a space -- each `GrammarIssue` already knows its own
  exact fix (unlike spelling's several candidates), so the context
  menu offers one "Fix: ..." item, not a list.
  `grammarcheck.go` (wasm-only) mirrors `spellcheck.go` almost
  exactly: `grammarIssues` caches by document text (no language
  dimension to key on, unlike spell-check's dictionary), `redrawImpl`
  draws a small blue zigzag (spelling's own red squiggle, offset a few
  more pixels down so a span both checkers flag shows two distinct
  waves), and `appConfig.GrammarCheckEnabled` (on by default) is a
  plain checkbox on the general Settings panel -- unlike spell
  checking, there's no language to pick, so this didn't need its own
  dedicated panel the way task #105's downloadable dictionaries did.
  Known, accepted false-positive/negative gaps, each documented on its
  own rule function: the missing-capitalization check skips a one- or
  two-letter word right before the punctuation on an "it's probably an
  abbreviation" heuristic (catches "e.g. hello", misses "etc. hello"/
  "vs. reality"); nothing here catches an actual grammar mistake that
  isn't one of these three mechanical shapes. Still open: the real
  LanguageTool-backed path the Language Hub entry below describes --
  `translate.go`'s own config-gated-external-backend shape (empty URL
  = off, no-op fallback) is the template a `GrammarBackendURL` field
  and self-hosted LanguageTool `/v2/check` client would follow, merging
  backend-found issues into the same `GrammarIssue` list these three
  offline rules already populate; not attempted here since the async
  request/debounce design that keeps a live-as-you-type checker from
  hammering a network endpoint on every keystroke is a genuinely
  separate problem from the rules themselves.

  Further spell/grammar work sketched out (not started):
  - **Automatic language detection**
    ([pemistahl/lingua-go](https://github.com/pemistahl/lingua-go),
    Apache-2.0, no network call -- it ships its own per-language
    n-gram models) to set `appConfig.SpellCheckLanguage` (and a future
    grammar-rule language selector) from the document's own text
    instead of requiring a manual pick in `#language-panel` every
    time -- naturally a `document.go`-level check (run once on load,
    and again whenever typed text diverges enough from the active
    language to suggest a switch, not per-keystroke) rather than
    something `spellRanges`/`grammarIssues` do on every redraw.
  - **A local LLM (via [Ollama](https://ollama.com), a local HTTP
    server on `localhost:11434`) as a real grammar backend** --
    genuinely different from the LanguageTool path above, since a
    small instruction-tuned model can catch context-dependent
    agreement (subject-verb number, a pronoun's gender/plurality
    against its antecedent) no fixed pattern rule like this file's
    own three ever could, without needing a hosted API key the
    `translate.go`/`TranslateBackendURL` doc comment above explains
    OnDesign itself can't hold safely -- Ollama running locally sidesteps
    that exact problem, callable straight from the browser the same
    way `translate.go`'s `browser.FetchOpts` already POSTs to a
    self-hosted backend, no secret involved. Would need its own
    `AppConfig` field (`GrammarLLMBackendURL` or folded into a general
    `GrammarBackendURL` alongside a `GrammarBackendKind` selector,
    "languagetool" vs. "ollama") and its own response contract
    (Ollama's `/api/generate`/`/api/chat`, prompted to return
    structured `{offset, length, message, suggestion}` matches the
    same way `GrammarIssue` already shapes an offline rule's own
    output) -- and, since an LLM call is far slower than a pattern
    match or even a LanguageTool call, the same async/debounce design
    gap the LanguageTool path above already calls out applies here
    even more.
  - **Inline squiggle interaction, well beyond today's "right-click
    for suggestions" baseline**: on hover over a flagged span (red for
    spelling, blue for grammar -- already the two squiggle colors
    `redrawImpl` draws), a tooltip showing the top suggested
    correction, the same `showLinkPreview`/`showCommentPreview`
    overlay pattern `main.gox`'s `OnMouseMove` already runs for
    `LinkAt`/`CommentAt` (a third, parallel `spellRangeAt`/
    `grammarIssueAt` check in that same handler, not a new
    mechanism); a mouse click anywhere on the flagged span applies
    that top suggestion directly, without going through the context
    menu at all; the primary cursor merely *landing* anywhere within
    the span (beginning, middle, or end -- not just a click) offering
    the same tooltip/one-key-replace; and Tab, with the cursor on a
    flagged span, applying the suggestion -- which needs its own
    precedence decision against `OnKeyDown`'s existing Tab chain
    (`TableTab` -> `tryAutocomplete` -> bullet-level indent,
    `main.gox`): probably slotting in right after `tryAutocomplete`
    (autocompletion targets an unflagged partial word being typed,
    a flagged span is a different, essentially non-overlapping case,
    but this needs deciding, not assuming). Grammar's own "plural and
    gender through context" flagging specifically depends on the LLM
    backend above -- the three offline pattern rules today have
    nothing to say about agreement.
  - **A dedicated spelling/grammar panel or modal** (Word's own
    "Editor" pane, or Google Docs' spelling-and-grammar sidebar, are
    the closest existing shapes) *in addition to* the inline squiggle
    interaction above, not instead of it -- a single scrollable list
    of every flagged span in the document (spelling and grammar
    together, or filterable, following the comments panel's own
    filter-tab convention, `ui/commentpanel.gox`), each entry
    click-to-jump-to plus its own inline Fix/suggestion button, for
    reviewing a whole document's issues at once rather than one
    right-click at a time.
- **Internationalization: rendering non-Latin scripts.** Today's canvas
  text rendering (`main.gox`'s own per-character `Context2D.FillText`
  loop, `layout.go`'s per-character `X`/width measurement) assumes
  one Unicode codepoint is always one independently-positioned glyph --
  true enough for Latin, Cyrillic, Greek, and CJK (Chinese/Japanese/
  Korean are mostly monospaced ideographs or pre-composed syllable
  blocks with no contextual reshaping, so closer in difficulty to Latin
  than to the scripts below), but breaks for any script whose correct
  rendering depends on a whole *run* of characters, not each one alone:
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
    per codepoint.
  - **African scripts** split into two very different difficulty
    tiers: languages already written in Latin plus combining marks
    (Yoruba, Swahili, Hausa's Boko orthography) are no harder than
    Vietnamese; a distinct script (Ge'ez/Ethiopic for Amharic/
    Tigrinya, N'Ko, Vai, Tifinagh for Tamazight/Berber, Adlam for
    Fula -- itself RTL) each needs its own shaping rules and font
    coverage most web-safe font stacks don't include at all.

  The fix isn't "load a font with the right glyphs" (`fontFor`/
  `fontpicker.go` already support arbitrary font families) -- it's
  teaching `layoutDocument`/`redrawImpl` to detect script runs and
  shape+measure+draw each run as a unit, falling back to today's
  per-character model only where a script doesn't need more, plus a
  paragraph-level RTL mode (mirrored alignment/cursor movement/
  toolbar) for Arabic/Hebrew/Adlam. A rendering-engine change, not a
  data-sourcing one -- complementary to, not solved by, the download/
  cache machinery task #105 already built for dictionaries.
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
  its own line item anywhere in this file. Document templates (start
  from pre-filled content+styles rather than a blank page, plus saving
  the current document as one) feed the manager's own "New Document
  from Template."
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
- **Document versioning.** The fuller version of the "Revision
  history/restore" gap the Collaboration entry above already flags in
  passing: today `storage.go`'s adapters only ever hold *current*
  state -- saving overwrites, there's no timeline of past ones to look
  back through at all, autosave or otherwise. Needed: a snapshot taken
  on some cadence (autosave already debounces saves on a timer,
  `main.gox`'s `ed.save()` -- a version could piggyback on a coarser
  version of that same timer, or a store-a-snapshot-only-when-it's-
  meaningfully-different heuristic instead of one per save to avoid
  drowning small documents in near-duplicate versions), or on demand
  (an explicit "Save a named version" action, the same "let a real
  moment be findable later" reasoning tags/named styles already use
  elsewhere in this app); a `StorageAdapter`-level (or sibling) place
  to persist them keyed by document ID + timestamp, since today's
  `List`/`Save`/`Load`/`Delete` interface has no notion of "which
  version" at all, only "the document"; and a UI -- most naturally a
  panel reachable from the document manager card's own context menu
  (`documentmanager.go`) or the File menu -- to browse a document's own
  version list (timestamp, and a named-version's own label) and
  restore one, most simply by loading it as the current state (a real
  three-way merge against live edits is a further, harder step, not
  needed for a first cut: restoring just replaces, the same way
  opening a different document already does). A version diff view
  (what changed between two versions, not just "here's the whole
  content back then") is natural follow-on work once plain restore
  exists, not required for v1. Like a table's own `TableRow`/`TableCol`
  and a comment's own `CommentID` (see the Tables and Collaboration
  entries above), this only ever needs to work against one adapter's
  own local timeline -- it has no interaction with `sync.go`'s live
  CRDT merge at all, a different, already-live mechanism for
  reconciling concurrent edits in real time rather than restoring a
  past snapshot.
- **Forms.** Insertable form fields (text, number, checkbox, select,
  number range), each with their own properties (text: min/max length,
  autocomplete; number: min/max/step) -- a new content kind, the same
  "doesn't fit a single formatted-line `BlockKind`" situation tables/
  formulas are in. A fill-out mode for actually entering/collecting
  data into those fields, distinct from editing them, follows once the
  fields themselves exist.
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
  below). A table of contents (auto-generated from headings; a
  **document outline/navigator** covering the in-app "jump to a
  heading" need is **Done**, see `outline.go`/`model/outline.go` above,
  but that's editor chrome, not real document content, so a generated
  table of contents inserted into the document itself remains a
  distinct, separate gap) and a back-of-book index (page-number
  references collected across the document) are all still open too --
  see the Tag system and Background images entries above for what
  shipped there (both were also once described in this same bullet,
  back when neither existed yet).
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
- **Go toolchain/tooling debt.** Both `go.mod`s (root and `legacy/`,
  and gojiberry's own) already declare `go 1.25.0`, and every build
  this session has resolved cleanly -- but only because `GOTOOLCHAIN=
  auto` (the default) transparently downloads and caches a matching
  toolchain on demand; the actually-*installed* `go` binary in this
  environment is 1.24.7. That's a real, if usually invisible,
  network-at-build-time dependency for any environment that isn't
  already carrying a cached 1.25.x toolchain -- worth deciding
  deliberately (pin the `go` directive to a version the base image
  actually ships, e.g. 1.24, so a cold environment never needs the
  auto-download at all; or keep 1.25.0 and accept the dependency,
  documenting it) rather than leaving it as an accident of whichever
  toolchain happened to write the file. Separately, and regardless of
  which `go` version is pinned: neither repo tracks its dev-tool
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
- **Real, multi-service integration tests.** Today's "integration"
  coverage is narrower than it sounds: `sync_e2e_test.go`/
  `fontpicker_e2e_test.go` do start a real `syncserver.Server`/
  fontserver instance in-process (an `httptest`-style server inside
  the same test binary, not a separate container) alongside the
  editor's own file server, and drive real cross-service traffic
  through a real headless browser -- genuine integration tests, just
  narrow ones. Everything else that talks to a backend is mocked at
  the browser layer instead: `verify_canvascontextmenu.ts`'s own
  Translate-with-a-configured-backend test intercepts the `/translate`
  request via `page.route` rather than running a real
  `translateserver`; `storage.RemoteAdapter` (the docstore client) has
  native Go tests against an `httptest.NewServer`, but nothing drives
  it through the actual browser+WASM app end to end the way sync/
  fontpicker get. And nothing today exercises task #143's own
  `docker-compose.yml` stack as a whole -- real containers, real
  networking between them, a document actually round-tripping through
  `docstore`'s HTTP API from a real headless browser hitting the
  `nginx`-served client, not just the one-off manual `docker compose
  up --build` smoke test that entry's own writeup describes. A real
  version of this would need its own test tier (likely a separate `go
  test` target or CI job, since `docker compose up`/image builds are
  far too slow to run on every local `go test ./...`): build every
  image, bring the stack up, point a headless-browser e2e run at the
  compose network's own published ports the same way `docker-
  compose.yml`'s top comment already documents for a human deployer,
  and tear it down after -- covering the exact cross-container paths
  today's mocked/in-process tests can't: a save actually reaching
  `docstore` over the compose network, `syncserver`/`fontserver`/
  `translateserver` all running as their own real, separately-built
  containers rather than linked into the test binary. Not started.
- **Error fallback when a save actually fails -- a real, confirmed gap
  today, not a hypothetical.** `flushSave` (`main.gox`)
  calls `storage.Save(docID, []byte(s))` and discards the returned
  error outright, then unconditionally calls
  `setSaveStatus(saveStatusSaved)` -- so a `RemoteAdapter.Save` failure
  (the network's down, `docstore` is unreachable, or it answers with a
  non-2xx status -- `storage/browser.go`'s own `RemoteAdapter.Save`
  already returns a real `error` for exactly these cases) shows
  "Saved" in the toolbar's `#save-status` indicator while the edit
  silently never left the browser. `LocalStorageAdapter`/
  `IndexedDBAdapter` can fail too (quota exceeded, private-browsing
  restrictions, a corrupted IndexedDB), same blind spot. The fix
  belongs in `flushSave` itself: on a non-nil error from the
  configured backend, fall back to writing the same already-marshaled
  bytes to a local adapter (LocalStorage, always available, as the
  backstop under IndexedDB/Remote the way it already effectively is
  the default backend) instead of just dropping them, surface a
  distinct status (e.g. "Not saved -- using local backup", not the
  same "Saved" text success already uses) so the user actually knows
  their edit didn't reach the real backend, and retry the real
  backend's own save on the *next* successful `flushSave` (or a
  shorter dedicated retry timer while the failure persists) rather
  than requiring the user to notice and manually resave. Needs its own
  design pass, not just an error check: how this interacts with the
  opt-in CRDT sync path (`?sync=`, a genuinely different replication
  mechanism from `storage.Save`) if both are active on the same
  document; whether a local fallback write should be flagged
  (`AppConfig`- or per-document-level) so a later reconnect can tell
  "this local copy is newer than what's on the remote backend" apart
  from an ordinary save; and how long a local-only document should be
  allowed to drift before the UI escalates past a quiet status-text
  change. Not started.

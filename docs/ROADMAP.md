# Roadmap

Known gaps, not oversights — see the top-level
[README](../README.md) for the project overview,
[ARCHITECTURE.md](ARCHITECTURE.md) for the file-by-file
breakdown, and [TESTING.md](TESTING.md) for how it's verified.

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
  24px today, `layoutmodel.go`) as a per-document or per-region
  setting instead of a fixed constant -- most naturally another
  `BlockMeta` field alongside `ColumnCount`/`ColumnWidths`, following
  the same sparse "0 means inherit the value in effect before this
  block" marker convention `ColumnCount` itself already uses.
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
  6. **Still open — Metadata: clean geo data, import a legend from it**
     (task #130). Two related, currently-unbuilt pieces, both hanging
     off the fact that `ImageSrc` today is just whatever bytes
     `file.ReadAsDataURL()` handed back (`main.gox.go`'s
     `image-file-input` change handler) -- the original file's own
     EXIF/IPTC/XMP metadata, if any, rides along untouched inside that
     data URL, completely unexamined and unstripped:
     - **Clean geo data**: an opt-in "strip metadata before inserting"
       step -- GPS geolocation tags especially (EXIF `GPSLatitude`/
       `GPSLongitude` and friends), the same privacy leak a phone photo
       dropped into a shared document already has a well-known history
       of causing, but really any EXIF block a user didn't intend to
       publish (camera serial number, owner name). Needs an actual
       EXIF parser reachable from wasm (pure Go, no existing dependency
       in this repo covers it) to find and excise the metadata segment
       from the raw image bytes before they're ever turned into the
       saved data URL -- unlike the Export side's own PDF/DOCX work
       (`exportpdfmodel.go`/`exportdocxmodel.go`), which only ever
       *decodes* pixels and never touches metadata, this reaches
       further upstream, at insert time, not export time.
     - **Import a legend from it**: a caption/legend feature doesn't
       exist at all yet (`BlockMeta` has no caption field; every
       `ExportHTML`/`ExportEPUB` `<img>` tag's own `alt=""` is always
       empty -- see `exportmodel.go`/`exportepubmodel.go`). Once a real
       caption field exists (its own UI: an editable text line under or
       beside an image block, plus threading through layout and every
       `ExportX`'s own image-block case), a natural companion is
       auto-populating it from whichever of the source image's own
       metadata fields carry a human description -- EXIF
       `ImageDescription`, IPTC `Caption`/`Credit`/`Source`, XMP
       `dc:description` -- when present, leaving it blank (today's
       status quo) otherwise. The same EXIF/IPTC/XMP parser the
       geo-cleaning step above needs would cover reading these too.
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
  are **Done, v1** (task #78) -- see the dedicated entry below for
  what shipped and what's still deliberately out of scope (cell
  word-wrap, merge, per-cell borders/shading). Formulas are still part
  of the "tables, formulas, hr" gap flagged earlier in this section;
  snippets (dictionary, bibliography, reference, and quote entries,
  among others) are smaller, reusable pre-formatted block templates,
  closer in spirit to the document-templates item below than to
  tables/formulas.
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
  neighbor (`model.go`), and `tryMarkdownShortcut`/`toggleListKind`/
  `moveLineUp`/`moveLineDown`/`duplicateLine` all skip a table cell
  outright. A selection that spans *across* more than one cell and
  gets typed over or deleted is **not** guarded -- a real, documented
  v1 gap (matching this codebase's own practice of flagging a known
  limitation rather than solving everything up front, e.g. sync.go's
  own CRDT gap below), since catching every such selection would need
  a broader invariant check on every `insert`/`deleteRange` call, not
  a few targeted per-command guards.

  Layout (`layout.go`'s `layoutDocument`, `layoutmodel.go`'s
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
- **Language.** A spell checker is **Done** (task #79): `spellmodel.go`
  (no build tag, the same "pure logic gets a plain native unit test"
  split `layoutmodel.go`/`configmodel.go` establish) embeds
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
  #105) are also **Done**. `spellmodel.go`'s `wordBeforeCursor`/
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

  `spellmodel.go`'s `availableLanguages` lists English (the only one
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

  Still open: hyphenization
  (a language-dependent algorithm feeding into `layout.go`'s own
  word-wrap -- a plain pattern-matching algorithm over downloadable
  data, so it fits the exact same client-side "fetch a pack, cache it,
  no backend needed" shape task #105 already built for dictionaries;
  see the Language Hub entry below for where the actual pattern data
  would come from).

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
  `document.replaceRange` (`model.go`, renamed and generalized from the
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
- **Internationalization: rendering non-Latin scripts.** Today's canvas
  text rendering (`main.gox`'s own per-character `Context2D.FillText`
  loop, `layoutmodel.go`'s per-character `X`/width measurement) assumes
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
  `spellmodel.go`) to real Hunspell `.dic`/`.aff` parsing, which taps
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
  the same slice. Collaborator presence (live cursors/names for other
  replicas) needs per-replica cursor broadcast over the sync relay
  plus a rendered label/color per remote cursor. Share (a link with
  view/edit permission levels) needs a real backend to mint/check that
  link against -- storage no longer blocks this the way it used to
  (the `Remote` adapter/`docstore` server, `storagemodel.go`/
  `storage.go`, gives every document a server-reachable home), but the
  permission model and the link/access flow itself are still unbuilt.

  Four specific v2 requests on top of v1, none started (tasks
  #137-#140): a **filter control** on the comments sidebar (To Me /
  All / Resolved / Open) -- All/Resolved/Open are a pure client-side
  filter over `document.Comments` and could ship standalone, but To Me
  needs a real "who am I" to filter against, which this app doesn't
  have (see below); **@mention** syntax in a comment's own text
  (`@Fulano`) to flag one or more of the document's collaborators,
  triggering an **email notification** to the mentioned user; a
  **hover tooltip** over commented text previewing the comment, with
  **click** opening/jumping to it in the sidebar (the reverse
  direction of the panel's existing click-to-jump: canvas text ->
  comment, not comment -> canvas text); and **per-user document
  sharing** with an Owner/Editor/Viewer permission level per invitee
  (distinct from the link-based share described just above -- this is
  inviting specific people, not minting a shareable link), enforced
  server-side (Viewer read-only, similar in spirit to today's local
  View mode toggle but not bypassable client-side the way a local UI
  toggle is; Editor full access; Owner can manage the sharing itself).

  All four sit on the same unbuilt foundation: this app has **no
  user-identity/accounts system anywhere** -- every per-user setting
  today (spell check language, translate target, autosave interval)
  is local-browser-only config with no server-side notion of "a
  user" at all (`comment.go`'s own `commentAuthor = "You"` constant is
  the concrete symptom: there's no real name to attach to a comment,
  let alone a resolvable `@mention` target). "To Me" filtering,
  `@mention` autocomplete/resolution, and enforced per-invitee
  permissions all need that identity layer first, plus (for sharing) a
  real ACL concept in `storagemodel.go`/`storage.go` (today's storage
  is a server-reachable blob per document with no owner/collaborator
  list at all) and (for email) an outbound email-sending backend,
  neither of which exists yet either. The hover-tooltip/click item is
  the one piece of this group that's independent of all that -- it
  only needs canvas-coordinate hover tracking (today's `hitTest` only
  runs on click) and a positioned tooltip element reading straight off
  the existing `commentAt`/`commentRange` -- and could ship on its
  own ahead of the rest.
- **Review comments (task #80), v1.** A comment is anchored to a text
  range the same way a Link's own `href` already is -- not a
  separately-tracked `[lo, hi)` pair rebased on every edit (the way
  cursors themselves need `forEachCursorDescending`'s own delta
  bookkeeping), but a new `charFormat.CommentID` field carried on the
  characters it covers (`model.go`). This is what lets a comment
  survive ordinary editing for free: typing inside a commented range
  inherits `CommentID` the same way it inherits `Bold` (`insert`'s own
  "formatted like the character immediately before" rule), and
  deleting from it just shrinks the run -- no extra position-rebasing
  logic anywhere `insert`/`deleteRange`/`backspace`/`delete` didn't
  already need for any other per-character field. `commentmodel.go`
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
  task): `setCommentText` (`commentmodel.go`) overwrites `Comment.Text`
  in place -- a no-op for an unknown id or an empty result, the same
  Cancel-is-a-no-op posture `tag.go`'s `openBlockTagPrompt` takes for
  its own single-field `Window.Prompt`, which this reuses rather than
  adding a second textarea dialog: the comments panel's own new Edit
  button and the canvas context menu's own new "Edit Comment" item
  (`comment.go`'s `editComment`) both just prompt for a new value,
  prefilled with the current one.
- **Background images (task #82).** **Done** for Fixed and Random;
  **by page tag deliberately not attempted** -- see below.
  `backgroundmodel.go` is the pure-logic layer: `BackgroundMode`
  (`""`/`"fixed"`/`"random"`, unrecognized values degrading to `""`
  the same way `parsePageSizeName`/`parseBlockKind` degrade) and
  `BackgroundImages []string` (data URLs, the same storage shape
  `BlockImage.ImageSrc` already uses) are new per-document fields
  (`model.go`) -- a document-wide setting like `PageSize`/`Pageless`,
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
  `Alignment` already take) -- `tagmodel.go` is the pure-logic layer
  (`AddDocumentTag`/`RemoveDocumentTag`/`SetDocumentTags` for the
  document-level set; `SetBlockTag`/`clearBlockTag`/`blockTagAt` for
  the block-level singular tag), natively testable with no browser at
  all, the same split every other feature this session established
  (`commentmodel.go`, `backgroundmodel.go`) already takes.

  Document tags are the document manager's own job:
  `documentmanagermodel.go`'s `filterDocumentSummariesByTag`/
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
- **Export**. **Done** -- all seven formats (task #72: PDF, MD, TXT,
  RTF, DOCX, HTML, EPUB), staged one at a time:
  1. **Done — Markdown.** `ExportMarkdown` (`exportmodel.go`, pure/
     native, no `js`/`wasm` dependency) walks `d.Blocks` paired with
     `d.logicalLines()` -- the same index-for-index pattern
     `outline()` already established -- emitting each block's own
     Markdown prefix (`#`/`##`/`###` for headings, `-`/nested `  -`
     for bullets by `Level`, numbered via `numberedItemIndex`, `> `
     for quotes with the marker repeated after each soft break, a
     fenced ` ``` ` block verbatim for code, `![](ImageSrc)` for
     images since `ImageSrc` is already a self-contained `data:` URL).
     Inline formatting (`exportInlineMarkdown`) groups each block's
     text into maximal runs of identical `charFormat` -- `runs()`'s
     own whole-document idea, scoped to one block's `[lo,hi)` range --
     wrapping each run in `**bold**`/`*italic*`/`~~strikethrough~~`/
     `<u>underline</u>`/`<sup>superscript</sup>`/`[text](href)` (for
     `StyleName == "Link"`) as needed, with `escapeMarkdownText`
     backslash-escaping Markdown's own special characters in plain
     runs and a soft line break becoming `"  \n"`. `export.go` (`js`/
     `wasm`-only) wires the toolbar's Export button
     (`ed.wireExport`/`#toolbar-export`) to a `downloadFile` helper
     that turns the exported string into a real browser download via
     a `Blob` + object URL + a momentarily-created `<a download>`
     element -- `editor/e2e/verify_export.ts` drives the button
     through a real browser and inspects the downloaded file's own
     content, not just that clicking it didn't throw. A toolbar format
     `<select>` (`#toolbar-export-format`) alongside the Export button
     picks which `ExportX` serializer `exportCurrentDocument` calls;
     adding a further format is one new `case` there plus one new
     `<option>` in `toolbar.gox`, nothing else in the wiring changes.
  2. **Done — Text.** `ExportText` (`exportmodel.go`) is the simplest
     format by design: TXT has no concept of headings, lists, quotes,
     code fences, or inline formatting at all, so every one of those
     is dropped outright (no plain-text stand-in syntax attempted)
     rather than approximated -- just each block's own characters,
     `logicalLines()` joined by blank lines, a soft line break staying
     a plain newline, and an image block's always-empty line becoming
     a `"[Image]"` placeholder.
  3. **Done — HTML.** `ExportHTML` (`exportmodel.go`) produces a
     standalone `<!doctype html>` document (`<title>` from
     `documentTitle`), reusing `exportInlineMarkdown`'s own
     maximal-charFormat-run-grouping approach for inline content
     (`exportInlineHTML`) with HTML tags (`<strong>`/`<em>`/`<s>`/
     `<sup>`/`<u>`/`<a href>`) and `escapeHTMLText`/`escapeHTMLAttr`
     in place of Markdown's own syntax/escaping. Unlike Markdown/TXT,
     bullet/numbered lists need *real* nested `<ul>`/`<ol>` markup
     (not Markdown's flat `"  - "` indent convention), so block-level
     emission walks a stack of currently-open list tags -- one entry
     per nesting depth -- opening a deeper list inside the still-open
     parent `<li>`, closing back up on dedent, and swapping the tag
     itself if a bullet list turns numbered (or back) at the same
     depth with no dedent in between.
  4. **Done — RTF.** `ExportRTF` (`exportmodel.go`) is the last format
     hand-written from scratch the same way Markdown/Text/HTML are:
     RTF is fundamentally 7-bit ASCII text with backslash "control
     words," not a binary format, so no third-party library or new
     dependency was needed (unlike PDF/DOCX/EPUB below).  Each block
     becomes its own `{\pard ... \par}` group -- RTF scopes a control
     word to its enclosing `{}`, so closing a block's own group
     already resets formatting for whatever follows, no explicit
     "\b0"-style reset needed. Lists get no real nesting or native
     list numbering (RTF's own `\pn` list machinery is real complexity
     these blocks don't need): a bullet item is a hanging-indent
     paragraph with a literal `\bullet` character, a numbered item
     writes its own literal "N." the same way `ExportMarkdown` already
     does, both indented by `Level`. Non-ASCII text becomes RTF's own
     `\uN?` Unicode escape (`escapeRTFText`); an image block falls back
     to the same `"[Image]"` placeholder `ExportText` uses rather than
     embedding the actual image data (a hex dump of raw decoded bytes
     plus width/height in twips -- a meaningfully separate feature,
     not attempted here). Automated rendering validation wasn't
     possible in this sandbox (headless LibreOffice fails to load even
     a minimal hand-written valid RTF file here, an environment
     limitation, not a content problem -- confirmed by testing a
     trivial known-good file the same way); correctness instead rests
     on `exportmodel_test.go`'s per-control-word assertions, a
     brace-balance sanity check, and the RTF spec's own group-scoping
     rules followed carefully during design. Worth a real open/render
     check in an actual Word/LibreOffice/TextEdit install outside this
     sandbox before calling this fully done.
  5. **Done — EPUB.** `ExportEPUB` (`exportepubmodel.go`) is the first
     genuinely binary format, and turned out not to need the
     third-party library originally assumed (`go-shiori/go-epub` --
     see the candidate list below, now trimmed to just PDF/DOCX): an
     EPUB file is a zip archive with a required internal structure
     (the OCF container plus the OPF package format), but its own
     content is just a handful of small XML files plus one XHTML
     chapter, squarely inside the standard library's territory once
     `archive/zip` is doing the container work. The document becomes a
     single-chapter book: `mimetype` (the archive's required first
     entry, stored uncompressed via `zip.Store` since readers check
     these exact bytes at a fixed offset before parsing any XML),
     `META-INF/container.xml` (OCF's fixed entry point), `OEBPS/
     content.opf` (the package document -- `dc:identifier`/`dc:title`/
     `dc:language`/`dcterms:modified` metadata, all four required by
     the EPUB3 spec; `d.replica`, already a unique per-document-
     instance identity, doubles as the identifier's value since each
     export is a point-in-time snapshot, not a synced/re-imported
     EPUB), `OEBPS/nav.xhtml` (EPUB3's required table of contents,
     one entry for the single chapter), and `OEBPS/content.xhtml`
     (the chapter itself, reusing `ExportHTML`'s own block-walking
     shape verbatim except for XHTML's stricter well-formedness --
     void elements self-close, `<br/>` and `<img .../>`, where plain
     HTML's own output leaves them open). Confirmed
     `GOOS=js GOARCH=wasm` builds cleanly with `archive/zip` in the
     mix. Since the resulting zip bytes aren't valid UTF-8,
     `export.go` needed a binary-safe download path alongside the
     existing string-based one: `downloadBinaryFile` copies the bytes
     into a JS `Uint8Array` via `js.CopyBytesToJS` before handing them
     to the `Blob` constructor, since `downloadFile`'s own
     string-based path would corrupt arbitrary bytes by round-tripping
     them through JS's UTF-16 string representation.
     `editor/e2e/verify_export.ts`'s own EPUB coverage shells out to
     `unzip` on the real downloaded file (listing entries, reading
     `mimetype` and `content.xhtml` back out) rather than reading it
     as UTF-8 text the way every other format's own assertions do.
  6. **Done — PDF.** `ExportPDF` (`exportpdfmodel.go`) is the first
     format needing a real third-party library
     ([signintech/gopdf](https://github.com/signintech/gopdf), a direct
     OnDesign dependency -- confirmed to build under both native and
     `GOOS=js GOARCH=wasm`): PDF is a genuine fixed-layout page-
     description format, not text/zip-of-small-files the way RTF/EPUB
     turned out to be, so this is also the first ExportX that does its
     own word-wrapping and pagination from scratch rather than leaving
     layout to the reader. gopdf needs a real embedded TTF (it has no
     built-in standard-14 glyphs) and no font file exists anywhere in
     this repo, so the Go project's own "Go" font family
     (`golang.org/x/image/font/gofont/{goregular,gobold,goitalic,gobolditalic,gomono}`)
     is embedded directly as Go byte slices instead -- no font file, no
     extra download. Font sizes (12pt body, 18/16/14pt H1/H2/H3) and
     list/quote indents (18pt/level, 36pt) deliberately mirror
     `ExportRTF`'s own `\fsNN`/twip numbers, so PDF and RTF read as the
     same document at a glance. Page geometry comes straight from the
     document's own `pageDimensions()`/margin constants (already used
     by the canvas editor's own pagination) converted from CSS px to
     points at the same 96dpi convention gopdf's own unit math uses, so
     a Letter document exports as an exact 612x792pt page, not an
     approximation. Wrapping (`pdfTokenize`/`wrapPDFTokens`) measures
     each word with its own real run font (not one block-wide guess),
     greedily packing lines against `gopdf.MeasureTextWidth`; drawing
     (`drawPDFWrappedBlock`) page-breaks per line via `SetNewY` so a
     block taller than one page still splits correctly. Bold/Italic
     (real font-variant switches), Underline/Strikethrough (manually
     drawn `Line()`s under/through each run, since gopdf's own
     text-drawing calls carry no decoration), and Link (a real
     clickable `AddExternalLink` annotation, additionally always drawn
     underlined even without an explicit Underline run -- unlike
     HTML's `<a>`/RTF's `HYPERLINK` field, neither of which needs the
     exporter itself to supply that affordance since the reader styles
     the tag/field automatically, a PDF link annotation is otherwise
     invisible) are all supported inline; Superscript deliberately
     renders as plain same-baseline text rather than an inaccurate
     approximation (no font-metric-based baseline-shift math
     attempted), and Color/Highlight are dropped, matching every other
     ExportX (none of them render those either). Multi-column blocks
     export as plain single-column text -- real multi-column PDF
     layout is a separate feature. Images decode via the standard
     library (`image.Decode`, backed by blank-imported `image/png`,
     `image/jpeg`, `image/gif`) and embed as real pixels via gopdf's
     own `ImageFrom`, scaled to fit the content width; an undecodable
     image (e.g. an SVG) falls back to the same `"[Image]"` placeholder
     RTF/EPUB already use rather than failing the whole export.
     Verified two ways: structural native tests
     (`exportpdfmodel_test.go`) asserting on the PDF's own
     never-stream-compressed object dictionaries (`%PDF-`/`%%EOF`,
     `/MediaBox`, page-object count, `/BaseFont` registrations,
     `/URI` link hrefs, `/Subtype /Image` presence/absence) -- gopdf's
     subset-embedded fonts mean the actual drawn glyphs in a content
     stream are opaque per-font CIDs, not literal ASCII, so text
     *content* can't be substring-matched from the raw bytes -- and a
     `pdftotext`-gated content test (skipped, the same way
     `editor_test.go`'s own Playwright/Chromium/bun lookups already
     skip, when the tool isn't on `PATH`) confirming real visible text
     for headings/bullets/numbered items/quotes/code/links.
     `editor/e2e/verify_export.ts`'s own PDF coverage does the same
     `pdftotext` extraction on a real downloaded file from a real
     headless-Chromium run.
  7. **Done — DOCX.** `ExportDOCX` (`exportdocxmodel.go`) is task #72's
     seventh and last format, needing a real third-party library
     ([gomutex/godocx](https://github.com/gomutex/godocx) v0.1.5,
     confirmed to build under both native and `GOOS=js GOARCH=wasm`)
     since OOXML's own schema is real complexity RTF/EPUB's own
     stdlib-only scope didn't have to cover. Unlike gopdf, godocx's own
     API is paragraph/run-oriented, not coordinate-based -- a Word
     reader still does its own line-wrapping, so (like RTF/HTML/
     Markdown, and unlike PDF) this needed no wrapping/pagination logic
     of its own, just one call per block (`doc.AddEmptyParagraph()` +
     `.Style(...)`) and one per inline run (`.AddText(...).Bold(...)`
     etc.). Block kinds map onto godocx's bundled template's own
     built-in Word styles, confirmed by inspecting that template's own
     `word/styles.xml`/`word/numbering.xml` rather than assumed:
     `Heading1`/`Heading2`/`Heading3` for headings, `IntenseQuote` for
     quotes (a real indent+border+italic Word style, closer to RTF's
     own `\li720\i` than the plainer, unindented `Quote` style),
     `ListBullet`/`ListNumber` (each already wired to a real
     `w:numPr`/`numId` in the template, so bullets/numbers are genuine
     Word auto-numbering, not literal text) for lists, and `MacroText`
     (a real built-in Word style backed by Courier, confirmed via its
     own `w:rFonts`) for code blocks. Bold/Italic/Strikethrough/
     Underline are all real run properties; Superscript has no public
     setter anywhere on godocx's own `Run` type (its underlying
     `RunProperty.VertAlign` field is never exposed), so -- like
     `ExportPDF` -- it renders as plain text rather than an unsupported
     approximation. Two features every other binary/zip ExportX
     supports don't have a *working* public API in this godocx version,
     confirmed by reading its own source: `Paragraph.AddLink` is
     commented-out dead code (never wired to the
     `addLinkRelation` it would need), and `Paragraph.AddPicture` only
     reads an image from a real filesystem path
     (`internal.FileToByte` -> `os.Open`) -- this editor's own
     `wasm_exec.js` provides no filesystem shim at all (every `fs.*`
     call is a stubbed `ENOSYS`), so a path-based read can never
     succeed in the browser this actually runs in, and there's no
     lower-level public entry point to bypass it with (the relevant
     `RootDoc`/`Paragraph` fields and the relationship-adding
     `addRelation`/`addDrawing` methods are all unexported). Both
     degrade rather than silently drop content: a link becomes
     `"text (href)"` in Word's own standard hyperlink blue (`0563C1`)
     with an underline (reads as a link, just isn't a clickable field),
     and an image becomes the same `"[Image]"` placeholder RTF/EPUB
     already use. A nested list (`Level > 0`) still gets the right
     `numId`/bullet character, but the template's own two default list
     definitions only define an explicit numbering level 0, so there's
     no distinct per-level indent/glyph for nesting the way Markdown/
     HTML/RTF's own hand-rolled nesting gives -- a real, flagged gap
     specific to this format's underlying template, not attempted
     further since godocx's public API gives no way to define a custom
     multi-level numbering part. Verified by unzipping a real generated
     `.docx` and inspecting `word/document.xml` directly (LibreOffice
     conversion hit the same sandbox limitation RTF's own validation
     already ran into in this environment -- confirmed independent of
     this change's own content, same as before) -- native tests
     (`exportdocxmodel_test.go`) and `e2e/verify_export.ts`'s own DOCX
     coverage both do the same real-file unzip-and-inspect rather than
     reading it as UTF-8 text.

  Bonus, not part of task #72's own original seven-format list: ODF
  via
  [multiprocessio/go-openoffice](https://github.com/multiprocessio/go-openoffice),
  worth a look given LibreOffice/OpenOffice's own install base -- not
  started.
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
- **Canvas/editor surface right-click context menu (task #112).**
  **Done, first pass.** `canvascontextmenu.go` wires
  `html.Element.OnContextMenu` on the canvas the same way task #126's
  document-manager context menu and task #81's own card menu already
  do, hit-tests the click position the same way `OnMouseDown` does
  (`canvasLocal` + `hitTest`), and renders `#canvas-contextmenu`
  (`position: fixed`, its own CSS, not shared with
  `.docmanager-contextmenu*`) at the click point -- either an
  image-only menu (Float: None/Left/Center/Right, Wrap: Box/Contour,
  Delete Image, once the click lands on an image line) or a text menu
  (Bold/Italic/Underline/Link…/Select All, plus Open Link when the
  click landed on one). Every action reuses an existing function
  (`SetImageFloat`, `SetImageWrapContour`, `toggleSelectionFormatAllCursors`,
  `openLinkPanel`, `selectAll`, `linkAt`) except two new ones this task
  added: `deleteImageBlock` (`blocks.go`) and `openLinkURL`
  (`canvascontextmenu.go`, a bare `js.Global().Call("open", ...)` --
  gojiberry has no `window.open` wrapper, the same reasoning
  `export.go`/`plugin.go` already reach `js.Global()` directly for
  `Blob`/`Uint8Array`).
  A right-click landing inside the current selection keeps it (so
  Bold/Italic/etc. from the menu act on it); outside the selection it
  collapses the cursor there first, the same as a plain click. This
  needed one real fix in `main.gox`'s own `OnMouseDown`, not just new
  code in this file: `html.MouseEvent` (gojiberry, `domrt/html/
  mouseevent.go`) gained a `Button` field (0/1/2, from the DOM's own
  `MouseEvent.button`) because `OnMouseDown` was unconditionally
  resetting the cursor -- destroying any existing selection -- on
  *every* mousedown, including a right-click's own (mousedown fires
  for every button, not just the primary one, and only afterwards does
  the browser synthesize `contextmenu`); `OnMouseDown` now returns
  immediately when `evt.Button != 0`, leaving a right-click's cursor
  placement entirely to this file's own selection-aware logic.
  `deleteImageBlock` needed its own real fix too, caught by this task's
  own manual smoke testing before the real e2e coverage below existed:
  the natural approach -- reusing `deleteRange`, the same helper
  backspace/insert/Markdown-shortcut removal all share -- turned out to
  be structurally wrong for this one case. `deleteRange` always keeps
  the `Blocks` entry containing its own `lo` argument and drops the
  entry(ies) *after* it (exactly the shape line-merging wants, and
  literally incapable of ever removing `Blocks[0]`, since its own
  removal index is `lineContaining(lo)+1`); "Delete Image" needs the
  opposite -- drop the block a deletion *starts on*, keep its neighbor
  -- so `deleteImageBlock` now splices `d.Blocks` directly instead of
  going through `deleteRange` at all. Covered by three native tests in
  `images_test.go` pinning each shape (image with a following
  paragraph, image last with a preceding one, image as the document's
  only block) plus a no-op-off-an-image-line case, and end to end by
  `e2e/verify_canvascontextmenu.ts`.
  **Deliberately left out of this first pass**, tracked here rather
  than assumed done: Cut/Copy/Paste (no clipboard integration exists
  anywhere in this app yet -- the canvas has no native browser text
  selection to hook, since it's 100% custom-rendered, non-
  `contenteditable` -- see task #90/#111) and Edit Link/Remove Link
  (would need span-detection logic for an existing link's own
  boundaries, e.g. "select the whole linked run starting from
  `linkAt`'s hit position," which doesn't exist yet; `linkAt` today
  only answers "is there a link exactly before this position").
- **Edit mode / View mode + full text context menu (tasks #111/#133).**
  **Done.** Two new global document modes -- `e` (Edit, the default and
  every prior behavior) and `v` (View, read-only) -- toggled by a new
  toolbar button (`#toolbar-viewmode`, icon-only like every other
  toolbar control since the icon-only pass, its own icon/tooltip
  swapping between "edit"/"View mode -- read only" via
  `refreshViewModeUI`). View mode is genuinely read-only across the
  whole app, not just the context menu: `mutatingToolbarIDs`
  (main.gox) disables every mutating toolbar control outright (a
  disabled control can't dispatch click/change at all), and every
  mutating keyboard shortcut/typing path (the "input" listener,
  Backspace/Delete/Enter/Tab, Ctrl+B/I/U/./Shift+U/L, Ctrl+Z/Y,
  Alt+Up/Down line move/duplicate, paste-image, drop-image) checks
  `ed.viewMode` individually right after its own `PreventDefault` --
  navigation/selection (arrows, Home/End, Ctrl+A, Escape) is
  untouched. The canvas context menu's own item set (canvascontextmenu.go)
  is gated the same way: Copy/Select All/Define/Search/Link…/Clear stay
  available in both modes; Bold/Italic/Underline/Cut/Paste/Paste as
  text/Translate are Edit-only, and the whole image submenu
  (Float/Wrap/Delete Image) is Edit-only too.

  clipboard.go adds the actions this pulled in: Copy/Cut (real system
  clipboard via `browser.WriteClipboardText`, each wrapped in its own
  goroutine -- calling a blocking `domrt.Await`'d Promise directly
  inside a DOM event callback freezes the single-threaded JS event
  loop the Promise itself needs to ever resolve, which wasm's runtime
  detects and fatally exits on; `insertImageFile`'s own
  `ReadAsDataURL` call already established this pattern, just not
  documented as the *reason* until this bug surfaced here), Paste/
  Paste as text (`browser.ReadClipboardText`, inserted via
  `document.insert`/new `document.insertPlain` respectively -- the
  latter a small refactor of `insert` into a shared `insertText(text,
  inherit bool)`, since there's no *rich* clipboard format anywhere in
  this app to strip, so "without styles" means "don't inherit the
  cursor's own current formatting" instead), Clear (`document.delete`
  on the selection, no clipboard write), and Define/Search/Translate
  (all three just `openLinkURL` a search/translate URL for the
  selection in a new tab -- no dictionary API key, no translate
  backend; Translate here is a stopgap, not task #106's own real
  integration, see the "Language" entry below for the distinction and
  a concrete Go client to use for the real one).

  Pasting a URL (Ctrl/Cmd+V) while text is selected inserts a link over
  the selection instead of replacing it with the raw URL text -- the
  selection's own text becomes the link label, the pasted URL becomes
  its `href` (`document.insertLink`, already existed for the Link…
  dialog), the same "paste a link over a selection" affordance Google
  Docs/Notion both have; a plain (non-URL) paste, or a paste with no
  selection, falls through to the ordinary native-paste-into-hidden-
  input path untouched. This lives in the same raw `"paste"` DOM
  listener `insertImageFile`'s own paste-an-image handling already
  added -- the one existing entry point that sees the real
  `ClipboardEvent`/`clipboardData`, there being no typed
  `ClipboardEvent` wrapper in `domrt/html` at all (a raw-JS-event
  escape hatch, like `DragEvent`/`KeyEvent` elsewhere in this file).

  Covered by `TestInsertInheritsFormatButInsertPlainDoesNot`
  (model_test.go, the `insert`/`insertPlain` format-inheritance
  difference) and a substantial e2e addition to
  `verify_canvascontextmenu.ts`: the View mode toggle's own toolbar-
  disabling and menu-narrowing, Copy/Cut/Paste/Paste as text against a
  real (permission-granted) system clipboard, Define/Search/Translate
  against a stubbed `window.open` (the same technique the file's own
  pre-existing Open Link coverage already used), Clear, and the paste-
  URL-over-selection link behavior via a real `Ctrl+V` keypress.
- **Toolbar/menu icons + full tooltip coverage.** **Done.** All 80
  controls across the toolbar, the File menu, and both context menus
  (canvas, document manager) now carry a Material Symbols icon (where
  one applies) and a tooltip -- an inventory pass first counted every
  control's own current label/tooltip (54 on the toolbar, 11 in the
  File menu, 13 in the canvas context menu, 2 in the document
  manager's), finding 45 with no `title` attribute at all, mostly ones
  whose plain-text label already read as self-explanatory (Bold, 1/2/
  3/4, Design mode…) -- exactly the set an icon-only or icon+label
  redesign would make *less* self-explanatory without one.
  Icons load via [Material Symbols](https://fonts.google.com/icons), a
  single variable web font: `<span class="material-symbols-outlined">
  icon_name</span>`, the browser substituting the vector glyph for the
  literal ligature text via the font's own OpenType features -- no
  build step, no SVG sprite, no bundled asset. `index.html`'s own
  `<link>` subsets the request to just the 54 icon names this app
  actually uses (`&icon_names=`, alphabetical/comma-separated --
  Google's own documented optimization: the plain, unsubsetted request
  loads all 3,800+ icons for ~295KB, this one is under 1KB) plus
  `&display=block` to avoid a flash of raw ligature text before the
  font arrives. Every one of the 54 names was checked against Google's
  own live icon metadata (`fonts.google.com/metadata/icons`) before
  use, not guessed -- a wrong name would otherwise render as literal
  fallback text instead of a blank icon, easy to miss at a glance.
  `ui/toolbar.gox` gained `iconSpan` (the ligature span itself),
  `iconBtn`/`iconBtnNode` (icon-and-tooltip-aware counterparts to the
  existing `btn`/`btnNode`, added as new functions rather than
  changing those two's own signature, so the five *other* `ui/*.gox`
  panels that already call `btn`/`btnNode` -- bulletlistpanel,
  findpanel, linkpanel, pluginspanel, settingspanel, styleeditorpanel
  -- didn't all need touching just to give this toolbar row icons),
  and `mirroredIcon` (`.icon-mirror`, `index.html`: `transform:
  scaleX(-1)`) for the right-indent and bullet-decrease buttons, which
  reuse the left-indent/increase icons flipped horizontally rather
  than hunting for a second, visually-unrelated glyph -- same icon
  family, opposite side, legible at a glance. The two imperatively-
  built context menus (`canvascontextmenu.go`, `documentmanager.go`'s
  `openDocManagerMenu`) build the same icon-span-plus-text-node shape
  by hand, since they're not `.gox` components.
  A few labels changed along the way, all confirmed safe first by
  checking no e2e test selects a toolbar/menu control by its text
  content rather than id (`grep`, not assumed): the four alignment
  buttons and the Ω special-character button dropped their own
  ad hoc unicode glyphs (⇤⇆⇥☰, Ω) now that a real icon carries that
  role; the bullet/numbered list toggles became "Bullets"/"Numbering"
  (both previously read "List", indistinguishable without an icon or a
  hover tooltip); Superscript dropped its "x²" pseudo-glyph text for a
  plain label plus the new icon.
  **Glyph rendering itself confirmed working, separately from the
  Google Fonts CDN.** This sandbox's own headless Chromium can't reach
  `fonts.googleapis.com` (`net::ERR_CONNECTION_RESET`, including
  through the session's own HTTPS proxy), the same pre-existing
  limitation the app's Lora web font already has and
  `e2e/testkit.ts`'s `report()` already tolerates ("Failed to load
  resource" is filtered as expected degradation, not a real failure)
  -- so the first screenshots taken here showed every icon span's own
  ligature *text* (`format_bold`, `content_copy`, …) in exactly the
  right place, correctly wired, but not yet substituted for the vector
  glyph. Pointing a throwaway local copy of `index.html` at a
  self-hosted copy of the exact same subset font file (a real browser
  can reach the CDN fine; the `.woff2` it fetched was pulled from
  there and used for this one-off local verification only -- the
  shipped app still loads the font from Google Fonts, unchanged) let
  the same screenshots be retaken with real glyphs rendering
  throughout the toolbar, File menu, and both context menus, which
  also surfaced one real, now-fixed polish gap: the two imperatively-
  built context menus and the File menu's own items had no space
  between icon and label (`display: flex; gap: 0.35em` added to
  `.canvas-contextmenu button`/`.docmanager-contextmenu button`/
  `.file-menu-item` in `index.html`, matching `#toolbar button`'s own
  existing gap) -- invisible with ligature-text fallback (which reads
  as two separate words already) but glaring once a tight icon glyph
  sat flush against the label.
- **Document lifecycle (task #81).** **Done, core** -- a
  Google-Drive-style document manager, not just a plain list:
  `documentmanagermodel.go`/`documentmanager.go` add a real panel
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
  `model.go`, with an old-save migration story falling back to the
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
- **Page elements: page numbers, header/footer (task #84), v1.**
  **Done** for page numbers and a running header/footer; **footnotes
  deliberately not attempted** -- see below. `pageelementsmodel.go` is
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
  `commentmodel.go`'s own doc comment draws between comments (v1,
  shipped) and track changes (still open) -- left as its own follow-up
  task. A margins editor is now **Done** (task #85, see its own entry
  below). A table of contents (auto-generated from headings; a
  **document outline/navigator** covering the in-app "jump to a
  heading" need is **Done**, see `outlinemodel.go`/`outline.go` above,
  but that's editor chrome, not real document content, so a generated
  table of contents inserted into the document itself remains a
  distinct, separate gap) and a back-of-book index (page-number
  references collected across the document) are all still open too --
  see the Tag system and Background images entries above for what
  shipped there (both were also once described in this same bullet,
  back when neither existed yet).
- **Margins editor (task #85).** **Done.** Every page's own left/top/
  right/bottom margin -- fixed at a single 96px (1in) package constant
  for every page regardless of page size before this task -- is now a
  per-document override (`document.MarginLeft`/`MarginTop`/
  `MarginRight`/`MarginBottom`, `marginsmodel.go`), resolved via
  `marginLeft()`/`marginTop()`/`marginRight()`/`marginBottom()`
  wherever margin geometry is needed: `columnContentWidth`/
  `columnLeft`/`pageContentBottom` (`layoutmodel.go`), the Pageless
  frame and `defaultFrame` (`layout.go`/`frames.go`), page/margin-guide/
  page-element rendering (`main.gox`'s `drawPages`/`drawPageElements`),
  and PDF export margins/content-width/image placement
  (`exportpdfmodel.go`). 0 means "use the default", the same footing
  `PageW`/`PageH`/`BackgroundMode` already take -- so an older save (or
  a document that's never opened the Margins panel) keeps today's
  fixed-1in behavior completely unchanged; there is deliberately no way
  to set a genuine 0 (edge-to-edge) margin through this, the same limit
  `PageW`/`PageH`'s own 0-means-unset footing already has.

  `ui/marginspanel.gox`/`margins.go` add the manager panel
  (`#margins-panel`, a new toolbar button) -- four inch fields (a more
  natural unit to type than a raw pixel count, the same choice the
  page-size picker's own "Custom page width/height" prompt already
  makes; `pxToInches`/`inchesToPx` at the fixed 96px/in CSS-96dpi ratio
  `pageSizePresets` already assumes), saved together via one explicit
  Save button. Reopening the panel shows the *resolved* value (e.g. a
  fresh document's own real 1in), never a blank/zero field, so there's
  no ambiguity between "never touched" and "explicitly set to the
  default." Saving calls `resizeCanvas` in addition to the usual
  `redraw`/`save` every other document-setting panel already does -- a
  margin change reflows every page's own content (column widths, frame
  heights), not just what's drawn on top of an unchanged layout, so it
  needs the same "recompute geometry, not just repaint" treatment a
  page-size change already gets.
- **User identity/accounts (task #141).** **Done, v1.** A real signed-
  in identity, via OpenID Connect -- "Sign in with Google/Microsoft/
  any OIDC-compliant provider" -- rather than a bespoke account system,
  the foundation task #137 ("To Me" comment filter), #138 (@mention by
  real handle/email), and #140 (invite-by-user sharing) were all
  blocked on all session.

  Server side (`gojiberry/auth`, a new package): one generic
  `Manager`/`Config`/`Provider` implementation driven entirely by an
  issuer URL plus a client ID/secret (`golang.org/x/oauth2` +
  `github.com/coreos/go-oidc/v3`), so Google/Microsoft/Okta/Auth0/any
  other OIDC-compliant provider all work through the same code, no
  per-provider branching anywhere. `User` carries only `ID`
  (`"{provider}:{sub}"`, so two providers' own subject claims can never
  collide), `Email`, `Name` -- no picture/locale/verified-email-bool/
  etc, per this task's own "just required fields" scope. Sessions are
  bearer tokens (`Authorization: Bearer <token>`), not cookies: every
  server in this repo already answers CORS with a wildcard
  `Access-Control-Allow-Origin`, which a credentialed cookie session
  can't safely ride along with, and a bearer token sidesteps that
  entirely while matching how this app already keeps everything else
  (documents, local config) in the browser's own storage rather than a
  server-set cookie. `Manager.Routes()` mounts `GET /auth/providers`,
  `GET /auth/{provider}/login` (redirects to that provider's own
  consent screen behind a server-generated, single-use, 10-minute CSRF
  `state`), `GET /auth/{provider}/callback` (verifies the ID token via
  `go-oidc`, mints a 30-day-default session, redirects back to the
  caller's own `return_to` with the session token in the URL
  *fragment* -- `#auth_token=...`, never a query parameter, so it never
  lands in a server access log on whatever page loads next), `GET
  /auth/me`, `POST /auth/logout`. `gojiberry/docstore` is the first
  consumer: `GOJIBERRY_DOCSTORE_AUTH_PROVIDERS`/`_BASE_URL`/
  `_SESSION_TTL` env vars optionally mount `/auth/*` alongside the
  existing `/docs/*`; unset (the default) leaves docstore's own
  behavior completely unchanged.

  Client side (OnDesign): `identitymodel.go` (pure -- URL builders,
  `parseAuthTokenFragment` for pulling `auth_token` back out of the
  callback's own URL fragment) and `identity.go` (browser wiring).
  Reuses `config.StorageRemoteURL` as the auth server's own base URL
  rather than adding a second configured URL, since docstore mounts
  `/auth/*` on that same server. The session token lives under its own
  dedicated `ondesign-auth-token` LocalStorage key -- not folded into
  `appConfig`'s JSON blob the way theme/autosave-interval are, since a
  session token is a runtime credential, not a user preference (it
  shouldn't round-trip through the settings panel's own load/save form
  or survive a "reset to defaults"). A new Account panel
  (`ui/accountpanel.gox`, opened from the File menu's new "Account…"
  item, the same "menu item opens a dedicated panel" precedent
  Language… already set) renders either one "Sign in with ..." button
  per configured provider or the signed-in user's own name plus a Sign
  Out button, built with `CreateElement`/`AppendChild` rather than
  `SetInnerHTML(htmlString)` since a provider's `DisplayName` or a
  user's `Name`/`Email` is untrusted server-supplied text. `main()`
  consumes any `#auth_token=...` off the URL and resolves the current
  session before the first redraw. `comment.go`'s old fixed `"You"`
  placeholder author became `commentAuthorName()`: the signed-in
  user's own name/email when there is one, `"You"` otherwise -- the
  first real consumer of this identity anywhere in the app.

  Caught and fixed along the way, in `gojiberry` itself:
  `domrt/html.Window.Prompt` returned the literal 6-character string
  `"<null>"` on Cancel instead of `""` (`syscall/js`'s `Value.String()`
  renders any non-string JS value, including `null`, as a placeholder
  rather than an empty string) -- silently would have broken every
  "Cancel means no-op" prompt in this app (the style editor's "New
  style name", the page-size picker's custom width/height, this
  session's own new Tag/comment-edit prompts) had it gone unnoticed.
  Also added `Window.ReplaceState`, needed to scrub the token fragment
  from the address bar without a full navigation.

  Deliberately out of scope for this task, left for #86/#137/#138/
  #140 to build on top of: document ownership/sharing/permission
  gating (`gojiberry/auth` resolves a bearer token to a `User` and
  nothing more -- `docstore`'s `/docs/*` routes don't check it against
  anything yet), @mention/notification, the "To Me" filter, and a
  local "your name" preference for a browser that never signs in at
  all (a comment's `Author` is `commentAuthorName()`'s own signed-in-
  or-"You" choice, with no in-between).
- **Share -- link-based sharing (task #86).** **Done, v1.** A "Share…"
  item in the File menu (`ui/sharepanel.gox`/`share.go`, next to
  Duplicate) generates a link that reopens *this exact document*
  directly, in a chosen mode (View only, the default, or Can edit) --
  `?doc={id}&server={remoteURL}&share={view|edit}` (`sharemodel.go`'s
  `buildShareURL`/`parseShareParams`). Only meaningful with the Remote
  storage backend configured (`canShareByLink`): a document saved
  through LocalStorage/IndexedDB never leaves the sender's own
  browser, so a link to one would just 404 for anyone else -- Share
  shows an explanation instead of a mode picker/link in that case.
  Opening a share link (`newEditor`, `main.gox`) overrides which
  document loads and which server it loads from for that one page
  load only -- deliberately *not* persisted via `saveCurrentDocID`/
  `ed.config`, so it's a one-time detour: reloading the same tab
  without the URL's own params resumes this browser's own last-open
  document exactly as before. `?share=view` forces `ed.viewMode` true
  on load (task #133's own Edit/View toggle), so a "View only" link
  actually opens read-only rather than merely suggesting it.

  Deliberately not real access control, stated plainly in share.go's
  own top doc comment: `gojiberry/docstore`'s `/docs/*` routes don't
  check a request's identity (task #141) against anything yet, so
  "View only" is a client-side default a recipient's own browser can
  freely override (the Edit/View toggle was never a security boundary
  either) -- real per-user permission enforcement is task #140's job,
  layered on top of #141's identity once it exists.

  Caught during review: the Share panel's own `#share-unavailable`/
  `#share-available` divs toggle a `hidden` class exactly like a dozen
  other panels already do, but `index.html`'s CSS only ever defines
  `.hidden` scoped to the *specific* ids/classes that already use it
  (`#style-editor-form.hidden`, `.file-menu.hidden`, etc.) rather than
  a bare `.hidden { display: none }` -- so a new id needs its own rule
  added, or toggling the class silently does nothing. `verify_share.ts`
  caught this immediately (the "unavailable" and "available" halves
  both stayed visible at once); fixed by adding
  `#share-unavailable.hidden, #share-available.hidden,
  #share-copied-hint.hidden { display: none; }` alongside the others.
- **Document sharing: invite users with Owner/Editor/Viewer permission
  (task #140).** **Done, v1.** Real, server-enforced per-user
  permissions, layered on top of #86's link and #141's identity: a
  document's own Share panel now has a "People with access" section
  (`ui/sharepanel.gox`/`collaborators.go`) listing its Owner plus any
  Editor/Viewer grants, with an invite-by-email row and a Remove button
  per grant.

  Enforcement lives server-side (`gojiberry/docstore/acl.go`, a new
  file), not just in the client: an `ACL{Owner, Grants map[email]Role}`
  is stored as an ordinary document in the *same* pluggable `Adapter`
  every real document already uses, under a reserved `"acl:" + id` key
  -- no new backend-specific code needed for Postgres/Mongo/S3/LocalFS/
  Memory to support it, per this project's standing rule that external
  resources (storage included) always go through an adapter so the
  operator can choose where data lives. `GET`/`PUT /docs/{id}/acl`
  (`handleACL`) are the only routes that touch that keyspace directly;
  every other `/docs/{id}` GET/PUT/DELETE now calls `checkPermission`
  first, which is a pure no-op (always allowed) both when no
  `auth.Manager` is configured at all and when a document simply has no
  ACL yet -- the overwhelmingly common case, so this is fully
  backward-compatible and opt-in, exactly like #141's own auth mount.
  Ownership bootstraps on first `PUT .../acl`: the server always
  overwrites the request body's own `Owner` field with the caller's own
  authenticated identity, never trusting client input for it. Accepted
  v1 gap: since `Adapter` has no concept of document authorship, the
  *first* signed-in user to `PUT` a given document's ACL becomes its
  Owner, whoever they are -- there's no "creator" record to check
  against. Arguably still a net improvement over pre-ACL docstore
  (anyone who knew a document's ID could already read/write it
  unconditionally; now that access is at least gated once claimed), but
  a real fix needs `Adapter` itself to carry a creator/owner field,
  which is a larger storage-layer change than this task's own scope.

  Client side, `aclmodel.go` mirrors `docstore.ACL`'s JSON shape (the
  same hand-kept-in-sync relationship `identitymodel.go`'s
  `identityUser` already has with `gojiberry/auth.User`) and
  `collaborators.go` wires four mutually exclusive People-with-access
  states (sign-in required, owner-only/403, error, real content) plus
  invite/remove, rendering collaborator emails via
  `CreateElement`/`AppendChild` rather than `SetInnerHTML(htmlString)`
  since they're untrusted server-supplied text (same reasoning
  `identity.go`'s account panel already documents). Caught during this
  task, not by a test: `storage.go`'s `remoteAdapter` sent no
  `Authorization` header on `Save`/`Load`/`Delete`/`List` at all, so a
  legitimately-invited Editor/Viewer's completely ordinary "open this
  document" flow would have 401'd against any ACL'd document even after
  signing in -- fixed by adding `remoteAuthHeaders()` and threading it
  into all four methods, before any test caught it live.

  Deliberately out of scope: revoking/transferring ownership itself (an
  Owner can invite/remove Editors and Viewers, but there's no "make
  someone else Owner" or "Owner leaves" flow); a directory/search of
  existing users to invite by name rather than typing a full email;
  invite-by-link-with-signup for someone who doesn't have an account
  yet at all.
- **Comments panel: filter tabs (task #137).** **Done, v1.** Four
  mutually exclusive tabs above the comments list -- All (default), To
  Me, Open, Resolved -- backed by a pure `filterComments(comments,
  filter, myEmail)` (`commentfiltermodel.go`) so the filtering logic
  itself has no browser/DOM dependency to test around. Open/Resolved
  split on the existing `Comment.Resolved` bool; To Me reuses task
  #138's own `mentionsUser` (see below) against the signed-in user's
  email, and deliberately matches *nothing* -- not everything -- when
  nobody's signed in, since there's no identity to check a mention
  against. An unrecognized filter value falls back to behaving like
  All, defensively.
- **Comments: @mention collaborators (task #138).** **Done, v1** for
  the visual/filterable half; email notification is a deliberate scope
  cut (see below). `mentionmodel.go` is pure: `parseMentions` finds
  every `@user@domain.tld`-shaped mention in a comment's text (deliberately
  anchored to a real email shape via regex, not a bare `@word`, so "the
  meeting @ 3pm" or an X/Twitter-style handle never misparses as a
  mention), `mentionsUser` checks whether a given email is among them
  (an empty/no-one-signed-in email never matches), and
  `commentSegments` splits a comment's text into plain/mention pieces
  for rendering. `comment.go`'s `renderComments` builds each comment's
  text as a mix of plain text nodes and `<span class="comment-mention">`
  elements per those segments, rather than one `SetTextContent` call.

  Deliberately out of scope: bare-handle mentions (`@alice` with no
  real directory to resolve against -- task #140's own grant list is
  the closest thing to a directory, but nothing requires using it, so
  this task didn't build on that assumption); autocomplete while typing
  `@`; and actual email notification on mention, the biggest cut --
  this stack has zero outbound-email-sending infrastructure anywhere (a
  pre-existing gap this roadmap already named before this task started),
  and standing one up (real SMTP/transactional-email integration, with
  all the deliverability/abuse-prevention concerns that come with it)
  was judged a materially larger, security-sensitive undertaking than
  this task's own slice. Today a mention is purely visual (a
  highlighted span) and filterable (task #137's own To Me tab) --
  nothing else observes it yet.
- **Signing.** Digital signatures via both a web-standard signing path
  and regional signature systems reached through the plugin API (not
  baked into the core app, since those systems vary a lot by
  jurisdiction).
- **Configurable key bindings.** Today every shortcut is a hardcoded
  `switch e.Key` (`main.gox`'s `OnKeyDown` handler, ~25 cases keyed on
  `e.Key` -- e.g. `case "b", "B":` -- each with its own inline
  `e.CtrlKey`/`e.MetaKey`/`e.ShiftKey`/`e.AltKey` checks) -- the
  **Done** Keyboard Shortcut Reference panel (`#shortcuts-panel`, see
  that entry above) is only a static table
  describing those hardcoded cases, not connected to them, so there's
  no way today to see a binding and actually change it. Needed:
  1. A key-binding table -- `[]keyBinding{Command, Key, Ctrl, Meta,
     Shift, Alt}` -- loaded from a dedicated LocalStorage JSON key
     *before* `wire()` sets up `OnKeyDown`, the same load/parse/
     fallback-to-defaults shape `loadConfig`/`parseConfig`
     (config.go/configmodel.go) already establish for settings: a
     missing or corrupt save falls back to the built-in defaults
     rather than crashing startup, and an unrecognized/removed
     `Command` name in an old save is just skipped rather than failing
     the whole load.
  2. The `OnKeyDown` handler itself needs to change shape to use it:
     rather than matching `e.Key` directly in a hardcoded `switch`,
     it'd look up the pressed combination in the loaded table to get a
     `Command` name, then dispatch that name against a
     `map[string]func(*editor){...}` command registry -- the existing
     `switch` cases become that registry's own values almost
     unchanged, just addressed by name instead of matched inline.
  3. A key-binding editor panel (alongside, or replacing, the static
     Shortcuts reference table): one row per command, showing its
     current binding and a "click to record a new one" control that
     captures the next keydown as the replacement (with the obvious
     conflict check -- warn, don't silently let two commands share one
     binding), plus a "Reset to defaults" action. Saves through the
     same LocalStorage key the startup load above reads.
  4. Worth designing alongside (not necessarily building at the same
     time as) the scripting API's own `OnDesign.registerCommand`
     (`plugin.go`) -- a plugin-registered command is already a named,
     runnable action with no keyboard binding of its own today; once a
     general command-name-keyed binding table exists, giving a
     plugin's own commands a slot in it (not just the built-in ones
     above) is a natural, small extension rather than a second,
     separate binding system.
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
- **Maintenance/tooling debt, not a user-facing feature:** the
  top-level README had grown large enough (1870+ lines) that some
  readers/tools reportedly saw it truncated -- **Done**: split into a
  short top-level `README.md` plus `docs/ARCHITECTURE.md` (the
  file-by-file editor/ walkthrough), `docs/TESTING.md` (what's
  verified and how), and this `docs/ROADMAP.md`, each linking back to
  the others. `docs/ARCHITECTURE.md` itself then grew to 1150+ lines
  covering ~20 files in one flat bullet list -- also **Done**: it's
  now a short index page linking to
  `docs/architecture/document-model.md`,
  `docs/architecture/feature-panels.md`, and
  `docs/architecture/rendering-shell.md`, split at the same "data in,
  features on top, rendered to the screen" boundaries the app itself
  has. The parallel problem on the test side -- one single ~2000-line
  `e2e/verify.js` Playwright script that every native `go test ./...`
  run drove serially end to end -- is also **Done**: it's now
  `e2e/testkit.ts` (shared helpers) plus
  `verify_editing.ts`/`verify_layout.ts`/`verify_toolbar_state.ts`
  (and the pre-existing `verify_fontpicker.ts`/`verify_specialchar.ts`/
  `verify_sync.ts`), each running as its own `t.Parallel()` subtest --
  see [TESTING.md](TESTING.md).
- **`index.html` growing into a second ever-growing flat file** (the
  same shape the README/ARCHITECTURE.md problem above had, just in
  markup instead of prose): its `<body>` was 502 lines of hand-written
  toolbar/panel HTML with no per-feature boundaries at all. **Done**:
  moved into `editor/ui/` as gox component functions -- one file per
  panel (`toolbar.gox`, `findpanel.gox`, `linkpanel.gox`,
  `shortcutspanel.gox`, `outlinepanel.gox`, `specialcharpanel.gox`,
  `bulletlistpanel.gox`, `settingspanel.gox`, `pluginspanel.gox`,
  `styleeditorpanel.gox`), matching the same feature boundaries
  `docs/architecture/feature-panels.md` already documents, plus a
  small `editor/cmd/genindex` generator that renders and splices the
  result into `index.html` between `GENERATED:BEGIN`/`GENERATED:END`
  markers (wired into `make generate`/`go generate ./...`) -- see
  `docs/architecture/rendering-shell.md` for the full design and why
  `index.html` still has to exist as a checked-in file either way.
  Verified id-for-id/class-for-class against the file it replaced, and
  by the full e2e suite (which exercises nearly every element in it)
  passing unchanged.
- **`main.gox` itself was the single largest refactor candidate in the
  codebase, 2888 lines by the time this got done.** **Done, v1**: split
  down to 1909 lines by pulling each feature's own event-wiring block
  out into a real home, matching the `featurename.go` (DOM wiring) +
  `featurenamemodel.go` (pure logic) pair every other feature already
  had -- `main.gox` was the one file that never got that split, since
  it also owned cross-feature concerns no single feature file could
  (element lookups/`wire()`, keyboard/mouse/wheel dispatch, canvas
  drawing, `editor` struct's own fields). Five new files: `images.go`
  (image insert/decode/contour-scan + its own toolbar wiring, pulled
  out from being inline in `main.gox`), `design.go` (Design mode's
  frame overlay/hit-test/Explode tool, `dragFrameState`), `rendering.go`
  (`drawPages`/`drawPageBackground`/`drawPageElements`/
  `drawBlockDecorations` -- the actual per-frame canvas paint, as
  opposed to `main.gox`'s own `redrawImpl` which orchestrates *when* a
  frame paints), `formatting.go` (every character/paragraph toolbar
  control -- bold/italic/color/highlight/case/lists/indent/alignment/
  line-spacing/column-count -- previously ~250 lines with no home of
  their own), `viewport.go` (page size/zoom/Pageless/View Margins/View
  mode/shortcuts-panel -- "how the document is displayed" as opposed to
  formatting's "what the document contains"). Existing feature files
  (`link.go`, `table.go`, `comment.go`, `tag.go`, `background.go`,
  `pageelements.go`, `margins.go`, `outline.go`) each gained their own
  `wireXPanel()`/`wireXUI()` method for wiring that used to sit inline
  in `main.gox`'s `wire()`, matching `fontpicker.go`'s pre-existing
  `wireFontPicker()`/`comment.go`'s `wireCommentFilterTabs()`
  convention rather than inventing a new one. What's left in
  `main.gox` is genuinely cross-cutting and has nowhere else to live:
  `element`/`on`/`jsFuncOf`, the `editor` struct and `newEditor`/
  `loadDocument`, the save/redraw lifecycle
  (`save`/`flushSave`/`redraw`/`redrawImpl`), `updateDebugState`/
  `updateToolbarState` (read nearly every feature's own state to
  populate `#doc-state`/toolbar button classes, so can't be owned by
  any one feature), `canvasLocal`/`resizeCanvas`/`scrollToCursor`/
  `moveVertical`, `wire()`'s own top-level dispatch (mouse/wheel/drag/
  keyboard, plus now mostly a flat list of `ed.wireX()` calls into the
  files above), and `wireSync`/`syncTick`. Verified by the full native
  + 16-script e2e suite passing with zero regressions both immediately
  after the split and again once more after further edits, exactly as
  strictly as any feature-adding task on this roadmap.
- **`package main` everywhere, and whether `editor/` (108 files, ~29k
  lines) should become real subpackages.** Investigated across two
  passes. The first found `editor/` splits cleanly in half by a
  mechanical test (33 files with zero `*editor` references and no
  `js`/`wasm` build tag, vs. 36 wasm-only DOM-wiring files that all
  reference `*editor`) -- but that the pure-logic half isn't a set of
  independent feature slices the way the wiring half is: it's one
  thing, `document` (`model.go`) and its methods, spread across every
  `*model.go` file plus `blocks.go`/`linewise.go`/`layout.go`/
  `styles.go`/`undomodel.go`/`frames.go`/`sync.go`. Export's own
  `ExportMarkdown`/`ExportHTML`/etc. were literally `func (d
  *document) ExportX()` at the time, not a separate consumer calling
  into `document` from outside -- which seemed to rule out piloting
  the subpackage split on export first, since there was no small
  self-contained piece to pilot on at all, only the whole ~33-file
  cluster moved together in one pass.
  
  **Done, v1: `editor/export` is now a real subpackage** -- the second
  pass found a way around that wall the first pass missed. The actual
  blocker was never "methods vs. functions," it was that export's own
  functions read `document`'s fields directly, and those field types
  are defined in package `main`, which nothing can import. The fix:
  decouple the interface from `document`'s own types entirely. A new
  `Exporter` interface (`Export(Snapshot) ([]byte, error)`) and seven
  implementations (`Markdown`/`PlainText`/`HTML`/`RTF`/`EPUB`/`PDF`/
  `DOCX`, each its own file) live in `editor/export`, operating only
  on `Snapshot` -- a plain data structure (`Block`/`Segment`/`Format`)
  built entirely from `editor/export`'s own exported types, with zero
  dependency on `document`'s internal representation (a gap buffer
  plus per-character formatting, read via `runeAt`/`fmtAt`).
  `document.exportSnapshot()` (a new `exportsnapshot.go`, staying in
  the same package `document` itself lives in) walks the live document
  exactly once into a `Snapshot`; the
  seven `ExportX` methods every call site already used become one-line
  adapters (`export.Markdown{}.Export(d.exportSnapshot())`) rather
  than disappearing, so `export.go` (the wasm download-trigger file)
  and all 51 existing export tests needed zero changes. A genuine
  simplification fell out of this too: five formats used to each
  independently walk the document's characters into maximal-
  identical-format runs (`exportInlineMarkdown`/`exportInlineHTML`/
  `exportInlineRTF`/`exportInlineDOCX`/`exportInlineXHTML`, effectively
  the same loop copy-pasted five times); `exportSnapshot`'s own
  `Segments` does that walk exactly once, and every `Exporter` just
  consumes the result. EPUB's own XHTML rendering also collapsed from
  a near-duplicate of HTML's block-walking loop into one shared
  `renderHTMLDocument(snap, xhtml bool)`. Verified against the full
  existing export test suite (all 51 tests, plus `verify_export.ts`'s
  own e2e coverage) passing completely unchanged, byte-for-byte, since
  they only ever called the public `document.ExportX()` surface.
  
  **Done, v1: `editor/storage` and `editor/translate` too.** Checking
  the same pluggable-strategy question against these two (task #121/
  #106) turned out to need less work than export, not more:
  `storage.go`'s `StorageAdapter` interface already spoke entirely in
  `string`/`[]byte`/`error` -- no dependency on `document`'s own types
  at all, since it persists already-marshaled bytes, not the live
  document -- so it moved into `editor/storage` with *no* DTO
  translation step, unlike export's own `Snapshot`. The two places a
  concrete adapter used to reach into this app's own globals directly
  (`localStorageAdapter`'s hardcoded legacy LocalStorage key,
  `remoteAdapter`'s package-level `remoteAuthHeaders` call) became
  constructor fields instead (`LocalStorageAdapter.LegacyDefaultKey`,
  `RemoteAdapter.AuthHeaders func() map[string]string`) -- the package
  itself now knows nothing app-specific, `storageadapter.go` (back in
  `editor`, the app's own package) supplies both. `translate.go`'s
  `fetchTranslation`
  needed even less: already just `func(backend, text, targetLang
  string) (string, error)`, no interface at all (there's only one real
  implementation, an HTTP POST -- the "pluggable" part is the backend
  *URL* being configurable, not multiple Go implementations), so it
  became `editor/translate`'s exported `Fetch` with a straight
  rename. Every existing test for both (the storage backend-name
  constant tests, `TestCanShareByLink`, the full document-manager/
  share/canvascontextmenu e2e coverage) passed unchanged once updated
  to import the new package's own names.

  **Done, v1: `editor/` itself is no longer `package main`.** Once
  export/storage/translate had already carved three real subpackages
  out, the rest of `editor/`'s own ~104 files -- `document`'s core,
  every wiring file, `main.gox` -- turned out not to need the
  `Snapshot`-style interface trick at all to stop being `package
  main`: they're all *one* package regardless, so nothing was actually
  crossing a boundary that needed decoupling. The whole directory
  became `package editor` in a single mechanical rename (every file's
  own `package main` line, `main.gox`'s own top doc comment, and its
  `func main` becoming exported `func Main`), because Go's only real
  constraint is that *some* package be named `main` to produce a
  buildable binary -- it doesn't have to be this one. A new
  `editor/cmd/ondesign/main.go`, five lines, is that package now: it
  just imports `editor` and calls `editor.Main()`, the same "thin
  shim, real logic lives in the imported package" shape
  `editor/cmd/genindex` already had over `editor/ui`. `native_stub.go`
  (renamed `generate.go`) lost its own `func main(){}` stand-in
  entirely -- an ordinary importable package never needed one; it only
  existed so this directory could keep satisfying `package main` on
  non-wasm platforms. `Makefile`'s `wasm` target and
  `editor_test.go`'s own `buildWASM` now build `./cmd/ondesign` instead
  of `.`; nothing else about the build/serve/test path changed, since
  `-o main.wasm` still controls where the binary lands regardless of
  which directory it's built from.

  This doesn't touch the *organization* problem `document`'s own
  ~33-file cluster still has -- `go doc`/IDE navigation still sees one
  105-file package, and nothing here made blocks.go's own mutation
  logic any more independently testable or import-cycle-safe than it
  was. What it does fix is the narrower, purely nominal complaint this
  bullet originally opened with: `editor/` no longer declares itself
  `package main` (a name Go tooling treats as "this isn't a real,
  documented library," `go doc` skips it by convention), and a
  hypothetical future tool could `import "github.com/elaous/OnDesign/
  editor"` the way `editor/cmd/genindex` already imports `editor/ui`,
  something flatly impossible before this rename. Splitting
  `document`'s own core into a real `editor/model` subpackage --
  exporting every currently-unexported type/method the wiring files
  reach into, rewriting every `ed.doc.X`/bare-type reference to a
  `model.X`-qualified form, with no safe halfway point along the way
  -- is still the large, mechanical, high-risk-of-import-cycle rewrite
  described above, genuinely unrelated to and not shrunk by this
  rename. Best attempted as its own dedicated pass with a full
  session's budget, not folded into unrelated feature work.
- **Go toolchain: `go 1.25.0` kept deliberately, dev tools tracked via
  `go get -tool`, a linter adopted.** **Done**, both here and in
  gojiberry: `go.mod`'s `go 1.25.0` directive stays as-is (not pinned
  down to whatever the base image happens to ship, e.g. 1.24 --
  `GOTOOLCHAIN=auto`'s on-demand download is an accepted, deliberate
  trade for staying current rather than an accident to fix); a `tool
  github.com/golangci/golangci-lint/v2/cmd/golangci-lint` line, added
  via `go get -tool`, is now `go.mod`'s first tracked dev-tool
  dependency, resolved and version-locked the same way a regular
  import is rather than needing a separate global `go install` every
  contributor has to remember; and `.golangci.yml` (`standard` preset)
  plus `editor/Makefile`'s new `lint`/`wasm-lint` targets give this
  repo an actual clean lint baseline for the first time -- both a
  native pass and a `GOOS=js GOARCH=wasm` one (`main.gox` and anything
  only it references is invisible to a native-only pass; a host-
  native `golangci-lint` binary with `GOOS`/`GOARCH` set in its own
  environment covers the wasm half, since `go tool` itself would try
  to cross-compile the linter into wasm and then fail to execute it).
  The three genuine wasm-only-visibility false positives this
  surfaced (`selectMatch`, `frameInstance`, `rowBoxTop`) are marked
  `//nolint:unused` with an explanation rather than worked around by
  restructuring anything. Still open: no CI to actually run `make
  lint`/`wasm-lint` automatically (see the bullet above); `govulncheck`
  and `gofumpt` remain reasonable next additions, tracked the same
  `go get -tool` way.
- **TypeScript for the e2e suite.** **Done**: `e2e/testkit.ts` and
  every `verify_*.ts` script (9 files total) are real, strict-mode
  TypeScript now, run directly by [bun](https://bun.sh) -- the native
  TypeScript runtime the previous version of this bullet was waiting
  on arrived. `bunx tsc --noEmit` (a `typescript` devDependency in
  `e2e/package.json`, since bun itself strips types at runtime rather
  than checking them) catches the exact class of mistake that
  motivated this in the first place -- a typo'd `#doc-state` field
  name, or a `null`/`undefined` value used where a real string was
  assumed (`tsconfig.json`'s `strict`/`noUncheckedIndexedAccess`) --
  at edit time instead of mid-suite. `playwright` moved from a global
  npm install (`NODE_PATH`-based resolution) to a local
  `e2e/node_modules` dependency (`bun install`, tracked via
  `e2e/package.json`/`e2e/bun.lock`), which bun's own same-directory
  module resolution finds with no `NODE_PATH` plumbing needed at all.
- **Further test-runtime improvements**, beyond the `t.Parallel()`
  split already **Done** above: **Done** -- `requirePlaywright`'s own
  availability probe (bun on `PATH`, the chromium executable, the
  local playwright install) is now cached behind one `sync.Once` for
  the whole test binary run instead of re-shelling out (`npm root -g`
  plus a probe subprocess, ~500ms combined) on every one of the up to
  eight e2e tests that call it -- a real, unconditional win, since it
  never adds contention.
  **Investigated, and not adopted -- but the evidence turned out to be
  noisier than it first looked, which is itself worth recording.**
  Three more-concurrent variants of the existing two-phase split
  (`TestEditorEndToEnd`'s five subtests running together, then the
  three sibling top-level tests `TestFontPickerEndToEnd`/
  `TestSpecialCharPickerFontBrowseEndToEnd`/`TestSyncEndToEnd` running
  together once that whole test -- including its own paused parallel
  subtests -- finishes) were built and timed end to end, repeatedly, on
  this package's own 4-core sandbox: (1) also declaring
  `TestEditorEndToEnd` itself `t.Parallel()`, so all eight scripts
  launch their own Chromium process at once instead of five-then-three;
  (2) adding a `runtime.NumCPU()`-sized semaphore on top of that so at
  most four run at once; (3) reverting (1) but keeping that semaphore,
  so it only throttles this test's own five subtests down to four. Six
  consecutive full-suite runs across the plain baseline and these three
  variants landed at 147s, 168s, 164s, 179s, 185s (a rerun of the plain
  baseline's own exact code) -- that last number is the tell: *identical
  code* to the very first 147s run measured 185s, 38s slower, purely
  from being the sixth consecutive run of an eight-real-Chromium-process
  suite on the same sandbox. That's cumulative load on the sandbox
  itself (thermal, scheduler noise, whatever else six back-to-back runs
  of this weight disturb), not a real per-variant difference -- which
  means the earlier "168s/164s/179s, all worse than 147s" comparison
  was confounded by run order, not a clean read on any one variant's
  own merit. None of the three more-concurrent variants was kept
  regardless: none showed a clear, repeatable win over the plain
  two-phase baseline in this data, so the simpler, already-working
  shape stayed rather than adding scheduling complexity on unproven
  grounds. Re-measure properly (randomized run order, an idle machine,
  enough repeats to separate signal from this kind of drift) before
  trying this again -- and see `TestEditorEndToEnd`'s own doc comment
  in `editor_test.go` for the same finding kept close to the code.
  Reusing one already-launched Chromium instance across subtests (a
  separate `BrowserContext`/page per subtest, closed after, rather than
  a whole new process each time) was investigated two different ways.
  Across separate processes (what a shared browser *server* would need,
  each e2e script still its own `bun` process connecting in): ruled out
  entirely, not just deprioritized -- `chromium.launchServer()` +
  `chromium.connect(wsEndpoint)` (and `connectOverCDP`) both work fine
  under Node, but hang indefinitely under bun (confirmed directly:
  `launchServer` succeeds, then `connect`/`connectOverCDP` time out
  waiting on the WebSocket handshake), an apparent gap in bun's own
  WebSocket-client compatibility with Playwright's remote-connection
  protocol rather than anything fixable on this project's side. Revisit
  if bun's Playwright compatibility improves. Within a single process
  (one `chromium.launch()`, several `browser.newContext()`s -- no
  `connect()` involved, so no bun incompatibility either): works fine,
  and was measured in isolation, away from full-suite load, at ~500ms
  saved across four concurrent pages versus launching each separately
  (202ms + 599ms for one launch plus four contexts, versus 1345ms for
  four independent launches) -- real, but small next to any one
  script's own 15-125s runtime, since the actual bottleneck is CPU-bound
  rendering/interaction work inside each page (typing, canvas
  rendering, compositing), which a shared top-level browser process
  doesn't reduce -- Chromium still spins up its own renderer process
  per page regardless. Not worth the restructuring (today's 8
  independent IIFE scripts would need to become composable modules a
  single entrypoint could run against shared contexts) for that small a
  return. `@playwright/test`'s own worker pool reuses a browser the
  same in-process way per worker, so it would hit the same ceiling for
  the same reason -- not investigated further given that, on top of the
  real trade-off adopting it would already mean (a new devDependency, a
  different `test()`/`expect()` assertion style replacing today's bare
  scripts, and reworking how `editor_test.go` invokes and parses
  results). Native (non-e2e) tests could still run as a fast first
  stage that fails the build before ever paying for a WASM build +
  browser launch, rather than interleaved with the slow e2e ones in one
  `go test ./...` invocation -- that one's independent of all the
  above and still worth doing.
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
- **A Docker container (or compose stack) to run the whole app --
  not started.** Today, running this for real means building the
  client by hand (`make wasm`, or `make run`) and separately starting
  whichever `gojiberry` backend binaries a given deployment actually
  wants (`docstore` -- now optionally serving `/auth/*` too, task
  #141 -- `fontserver`, `syncserver`, `translateserver`), each its own
  env-var-configured process with no shared entrypoint tying them
  together. `legacy/docker-compose.yml` is a real Docker Compose file
  in this repo already, but it's the *old*, pre-WASM Encore-based
  implementation's own Postgres container -- unrelated to `editor/`,
  the app every task on this roadmap actually targets. Nothing here
  containerizes the current app at all yet.

  A real "run the entire thing" stack needs: a Dockerfile per
  `gojiberry` binary (a standard two-stage Go build -- `golang:1.25`
  builder, a minimal `scratch`/`distroless` runtime image, matching
  the single-static-binary shape each of `docstore`/`fontserver`/
  `syncserver`/`translateserver` already has); a Dockerfile (or a
  build stage) that runs `make wasm` and serves the resulting
  `editor/` directory as static files (nginx or Caddy, or reusing
  Go's own `http.FileServer` the way `editor_test.go`'s own e2e
  harness already does for tests); and a `docker-compose.yml` wiring
  all of them onto one Docker network with real container-hostname
  URLs, then getting those URLs into the client -- most of them are
  already runtime-configurable via `?sync=`/`?fonts=` URL query
  params or the Settings panel's own `StorageRemoteURL`/
  `TranslateBackendURL` fields (no rebuild needed), but there's no
  single place today that assembles "here's the compose-network
  hostname for each service" into the URLs the static bundle actually
  ships with, so a deployer still has to configure each by hand
  post-deploy (or template `index.html` at container-build time,
  itself a new step). `docstore`'s own optional `/auth/*` mounting
  (`GOJIBERRY_DOCSTORE_AUTH_PROVIDERS`/`_BASE_URL`) adds a second
  layer to that same problem: an OIDC provider's own registered
  redirect URI has to be the compose stack's real externally-reachable
  address, not a container-internal hostname, so local/self-hosted
  sign-in needs either a fixed public URL or documented instructions
  for registering a provider against whatever address the deployer
  actually exposes.

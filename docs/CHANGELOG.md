# Changelog

Implementation writeups for shipped, fully-closed roadmap items -- moved
out of [ROADMAP.md](ROADMAP.md) once there was nothing open left to
track, purely because that file's own length was making genuinely
pending work harder to find. See ROADMAP.md's own opening line for what
stays there: gaps, not oversights. Entries below are in the order they
originally appeared in ROADMAP.md, oldest first; each is otherwise
unedited from its original text.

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

- **Editing fundamentals.** Undo/redo is **Done** (see
  `undo.go`/`model/undo.go` above). Find & Replace is also **Done**
  (see `findreplace.go`/`model/findreplace.go` above) -- Ctrl+F,
  search-as-you-type highlighting, next/prev (wrapping),
  Replace/Replace All, and Match Case/Whole Word/Regex/Find in
  Selection VSCode-style toggle buttons (Alt+C/Alt+W/Alt+R). Regex
  mode and scoping a search to the current selection are both also
  **Done** now (see `findreplace.go`/`model/findreplace.go` above) --
  the two natural follow-ons flagged when Find & Replace first
  shipped. Word/character/page count is
  also **Done** (see `wordcount.go`/`model/wordcount.go` above) --
  `#wc-count`, live in the toolbar area near `#save-status`, switching
  to a selection-only count whenever there is one.

- **Structural content that doesn't fit today's block model.** Tables
  are **Done, v1** (task #78) -- see the dedicated entry below for
  what shipped and what's still deliberately out of scope (cell
  word-wrap, merge, per-cell borders/shading). Formulas are now also
  **Done, v1** (task #99, see the dedicated entry below). Snippets
  (dictionary, bibliography, reference, and quote entries) are now
  also **Done, v1** too (task #102, see the dedicated entry below) --
  smaller, reusable pre-formatted block content, inserted at the
  cursor of the document already open, closer in spirit to the
  document-templates item below than to tables/formulas, which is
  exactly why it needed its own insertion logic rather than reusing
  either.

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
     on `export_test.go`'s per-control-word assertions, a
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
     (`exportpdf_test.go`) asserting on the PDF's own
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
     (`exportdocx_test.go`) and `e2e/verify_export.ts`'s own DOCX
     coverage both do the same real-file unzip-and-inspect rather than
     reading it as UTF-8 text.

  Bonus, not part of task #72's own original seven-format list: ODF
  via
  [multiprocessio/go-openoffice](https://github.com/multiprocessio/go-openoffice),
  worth a look given LibreOffice/OpenOffice's own install base -- not
  started.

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
  (document_test.go, the `insert`/`insertPlain` format-inheritance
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

- **Margins editor (task #85).** **Done.** Every page's own left/top/
  right/bottom margin -- fixed at a single 96px (1in) package constant
  for every page regardless of page size before this task -- is now a
  per-document override (`document.MarginLeft`/`MarginTop`/
  `MarginRight`/`MarginBottom`, `margins.go`), resolved via
  `marginLeft()`/`marginTop()`/`marginRight()`/`marginBottom()`
  wherever margin geometry is needed: `columnContentWidth`/
  `columnLeft`/`pageContentBottom` (`layout.go`), the Pageless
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

  Client side (OnDesign): `identity.go` (pure -- URL builders,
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
  `?doc={id}&server={remoteURL}&share={view|edit}` (`share.go`'s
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

  Client side, `acl.go` mirrors `docstore.ACL`'s JSON shape (the
  same hand-kept-in-sync relationship `identity.go`'s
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
  filter, myEmail)` (`commentfilter.go`) so the filtering logic
  itself has no browser/DOM dependency to test around. Open/Resolved
  split on the existing `Comment.Resolved` bool; To Me reuses task
  #138's own `mentionsUser` (see below) against the signed-in user's
  email, and deliberately matches *nothing* -- not everything -- when
  nobody's signed in, since there's no identity to check a mention
  against. An unrecognized filter value falls back to behaving like
  All, defensively.

- **Comments: @mention collaborators (task #138).** **Done, v1** for
  the visual/filterable half; email notification is a deliberate scope
  cut (see below). `mention.go` is pure: `parseMentions` finds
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
  thing, `document` (`document.go`) and its methods, spread across every
  `*document.go` file plus `blocks.go`/`linewise.go`/`layout.go`/
  `styles.go`/`undo.go`/`frames.go`/`sync.go`. Export's own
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

  **Done, v1: `document`'s own core is now a real `editor/model`
  subpackage.** The remaining piece: `document` (`document.go`) and every
  other file in its own ~28-file pure-logic cluster (`blocks.go`,
  `linewise.go`, `layout.go`/`model/layout.go`, `styles.go`,
  `undo.go`, `frames.go`, `sync.go`, every remaining `*document.go`
  file, plus `exportsnapshot.go` -- `document`'s own `ExportX` methods
  have to live in whichever package `document` itself does) moved into
  `editor/model`, taking their 37 native test files with them.
  `document` itself became exported `Document`, and every other
  type/method/func/field/const/var the ~35 wasm-tagged wiring files
  (plus `main.gox`) reach into directly needed the same
  capitalize-and-requalify treatment: about 250 identifiers total.

  Doing that by hand, or with a blind repo-wide `sed`, wasn't a serious
  option -- many of the names needing export are short, common words
  (`run`, `char`, `layout`, `selection`, `cursor`, `insert`, `delete`,
  `record`, `undo`, `redo`, `clamp`, `uniform`) that also show up as
  unrelated local variables, Go builtins, or substrings elsewhere in
  the same files; a text-level rename risks renaming the wrong thing
  silently rather than failing loudly. Installed `gopls` (`go install
  golang.org/x/tools/gopls@latest`) instead and drove its `rename`
  subcommand programmatically -- type-checked, scope-aware, so it only
  ever touches the actual declared symbol and its real references,
  never a same-named local or an unrelated builtin call. Cross-
  referencing every top-level declaration in the pure-logic files
  against what the wasm-tagged wiring files (and `main.gox`) actually
  used produced the ~250-name list; running `gopls rename -w` once per
  name (with `GOOS=js GOARCH=wasm` set so gopls's own build view
  included the wasm-tagged call sites, not just the native-visible
  ones) capitalized each one and updated every real reference across
  the module in the same pass.

  Caught along the way, all before any test could have caught them
  live: (1) the very first rename (`document` -> `Document`) was run
  once with `-d` (diff preview only) to confirm the tool worked, then
  mistakenly treated as if it had also been applied with `-w` --
  caught by the compiler itself once the physical package split made
  every un-renamed `document` reference a real cross-package error,
  not a silent no-op; (2) `identity.go` was missed entirely from
  the original file inventory that drove the rename list (a plain
  oversight, not a build-tag edge case), so `trimBaseURL`/
  `parseAuthTokenFragment`/`identityUser`/`identityProviderInfo` and
  friends were never on the list at all until the compiler flagged
  every one of `identity.go`'s own references to them; (3) the
  cross-reference scan only ever considered top-level `func`/`type`/
  `var`/`const` declarations, never struct fields, so `document`'s own
  `contours`/`replica` fields and `undoState`'s `stack`/`redoStack`/
  `current` fields -- all read directly by wiring files -- were caught
  the same way, by the compiler's own "cannot refer to unexported
  field" errors once the split was physically in place; (4) one
  genuine naming collision: capitalizing `marginLeft`/`marginTop`/
  `marginRight`/`marginBottom` (resolver methods that fall back to a
  default when the stored value is 0) would have collided with the
  already-exported `MarginLeft`/`MarginTop`/`MarginRight`/
  `MarginBottom` struct fields -- `gopls rename` refused with a clear
  conflict error rather than silently breaking anything, resolved by
  renaming to `EffectiveMarginLeft`/`Top`/`Right`/`Bottom` instead,
  matching this codebase's own `effectiveStyle`/`effectiveColumnCount`
  naming convention for "resolved, not raw" values; (5) one line
  (`collaborators.go`'s own em dash in a string literal) tripped a
  byte-offset-vs-rune-offset mismatch between the Go compiler's column
  numbers (bytes) and a naive Python string index (runes) in the
  scripted fix-up pass, caught by a self-check that verified the
  expected identifier actually sat at the computed column before
  editing, rather than trusting the arithmetic blindly.

  `spell.go`'s `//go:embed dict/en.txt.gz` directive also had to
  move: an `embed` pattern can't reach outside the directory tree
  rooted at its own file (no `..` allowed), so `en.txt.gz` physically
  moved into `editor/model/dict/` alongside `spell.go`, while
  `es.txt.gz`/`fr.txt.gz`/`de.txt.gz` (fetched over HTTP at runtime,
  never embedded) stayed in `editor/dict/`, served as static files
  alongside `index.html`/`main.wasm` the way they always were --
  `editor/dict/README.md` explains the split.

  Verified by `go build`/`go vet` (native and `GOOS=js GOARCH=wasm`),
  both `golangci-lint` passes (zero new issues -- the two pre-existing
  `errcheck` hits in `spell.go` predate this move), and the full
  native + 16-script e2e suite passing unchanged throughout, including
  once more after `make generate` regenerated `main.gox.go` from
  `main.gox` for real (every manual edit during the rename had gone
  into the generated `.go` file first, then been copied back into the
  `.gox` source by hand -- confirmed identical to goxc's own real
  regeneration before trusting it).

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

- **`editor/model`'s own filenames dropped their now-redundant `model`
  suffix.** `configmodel.go`/`layoutmodel.go`/`model.go`/etc. (and
  their `_test.go` counterparts) only ever needed that suffix to avoid
  colliding with their wiring counterparts (`config.go`/`layout.go`)
  back when both lived in the same flat `editor/` package -- see this
  file's own "package main everywhere" entry above for that split's
  history. Once the pure-logic half had its own `editor/model`
  package/directory, two files could never collide by name regardless,
  so the suffix was pure noise: a plain `git mv` dropped it across all
  46 files (`aclmodel.go` -> `acl.go`, `layoutmodel.go` -> `layout.go`,
  and so on). `model.go`/`model_test.go` were the one extra wrinkle --
  a file named after the *package* it's already in reads oddly
  regardless of the suffix question -- renamed to `document.go`/
  `document_test.go` instead, matching the `Document` type they
  define.

  A pure rename needs no code changes (Go doesn't care about
  filenames), but this codebase's own extensive "see `xmodel.go`'s own
  doc comment" self-references needed updating across every `.go`
  file, both `.gox` sources (`main.gox`, `editor/ui/*.gox`) and their
  generated `.gox.go` counterparts, and several architecture docs --
  applied as one scripted find-and-replace across all of them, since
  the mapping (46 old-name/new-name pairs) is fully mechanical and
  string-literal, not identifier-level (no risk of the short-common-
  word collisions the actual code rename had to worry about, since
  these are `.go`-suffixed filename tokens in comments/prose, not bare
  identifiers).

  Caught along the way: several docs (`docs/architecture/
  feature-panels.md`, `document-model.md`, `docs/ARCHITECTURE.md`,
  `docs/ROADMAP.md`) described a wiring file and its model-file pair by
  name together, e.g. "`config.go`/`configmodel.go`" -- after the
  blind rename both halves read as the literal same name
  ("`config.go`/`config.go`"), silently losing the distinction the
  prose was making. Fixed by qualifying the second (model-package) name
  with its own path (`config.go`/`model/config.go`) everywhere this
  pattern appeared, rather than leaving the duplicate text in place.

  Verified by `go build`/`go vet` (native and `GOOS=js GOARCH=wasm`,
  Go doesn't care about filenames so this was never expected to catch
  anything -- confirmed clean anyway), both `golangci-lint` passes (the
  same two pre-existing `errcheck` hits, now in `spell.go`), and the
  full native + 16-script e2e suite passing (one full run hit the
  already-documented `verify_spellcheck.ts`/full-suite-contention flake
  and a `verify_sync.ts` timeout from the same cause; both passed clean
  re-run in isolation, confirming neither was a real regression), plus
  `make generate` regenerating every `.gox.go` file from its
  now-updated `.gox` source for real rather than trusting a manual
  text copy.

- **Configurable key bindings.** Every shortcut used to be a hardcoded
  `switch e.Key` in `main.gox`'s `OnKeyDown` handler (~25 cases keyed
  directly on `e.Key`, each with its own inline `e.CtrlKey`/
  `e.MetaKey`/`e.ShiftKey`/`e.AltKey` checks), and the Keyboard Shortcut
  Reference panel (`#shortcuts-panel`) was only a static table
  *describing* those hardcoded cases -- no way to see a binding and
  actually change it. Now there's a real rebindable-command layer:

  `editor/model/keybinding.go` (pure logic, native-tested) defines a
  `KeyBinding{Command, Key, Ctrl, Shift, Alt}` table -- deliberately no
  separate `Meta` field, since this codebase has always treated Ctrl
  and Cmd/Meta as interchangeable via `e.CtrlKey || e.MetaKey`, so a
  distinct field would just be permanently mirrored and add nothing.
  `DefaultKeyBindings()` gives each of the 13 rebindable commands
  (Select All, Bold/Italic/Underline/Superscript, UPPERCASE/lowercase,
  Undo/Redo, Open Find & Replace, Move Line Up/Down, Duplicate Line)
  exactly one row, and `ReplaceBinding` always replaces a command's
  existing row rather than appending a second one, so "record a new
  binding" has clean, unambiguous semantics -- Ctrl+Y for Redo stays a
  fixed, non-rebindable hardcoded alias in `OnKeyDown` itself rather
  than fighting that one-row-per-command invariant. `FindCommand`
  matches all three modifier booleans exactly (not "at least these
  held"), so e.g. Alt+ArrowUp (Move Line Up) and a hypothetical
  Alt+Shift+ArrowUp don't collide on a shared Alt bit. `ParseKeyBindings`
  mirrors `parseConfig`'s own established contract: empty/corrupt saved
  JSON falls back to the built-in defaults wholesale; a saved row whose
  `Command` isn't recognized is silently dropped rather than failing
  the whole load; if every row ends up unrecognized, it falls back to
  defaults wholesale too.

  `editor/keybindings.go` (wasm-only) is the thin browser-side layer on
  top: `loadKeyBindings()` restores a saved table from LocalStorage
  before `wire()` sets up `OnKeyDown`, so the very first keypress
  already dispatches against whatever the user last saved; `OnKeyDown`'s
  own `default` case now looks up the pressed combination via
  `model.FindCommand` and dispatches the matched command through a
  `commandRegistry() map[string]func()` instead of matching `e.Key`
  inline -- the old `switch` cases became that registry's own values
  almost unchanged. The Shortcuts panel (`shortcutspanel.gox`) grew a
  Commands table above the existing static reference table: each row
  shows a command's live current binding and a "Change" button that
  puts the panel into a capture mode (via a keydown listener on
  `document.Body()`, not any one panel element, so it fires regardless
  of which descendant happens to hold focus) -- the next keydown is
  recorded as the new binding, with a conflict check that keeps
  recording active and names whichever other command already holds
  that combination rather than silently double-binding it, Escape
  cancels an in-progress capture, and a "Reset to Defaults" button
  restores every command at once. All of it round-trips through the
  same `ondesign-keybindings` LocalStorage key, so a rebind survives a
  reload.

  Caught along the way: a real, non-obvious browser-event-model bug.
  Pressing a modifier+key combination (e.g. Ctrl+M) fires *two* separate
  keydown events -- first one with `e.Key == "Control"` (the modifier
  alone), then a second with `e.Key == "m"` (`CtrlKey` already `true`).
  The first version of the capture handler treated that first,
  modifier-only keydown as the actual binding being recorded, producing
  a nonsensical `"Ctrl+Control"` binding and ending capture mode before
  the real "m" keydown ever arrived -- every rebind attempt silently
  no-op'd. Diagnosed by standing up a disposable Playwright script
  (served directly over `python3 -m http.server`, bypassing the full Go
  e2e harness) with extra `console.log`/`page.evaluate` instrumentation
  to inspect the actual post-press binding value, which is what
  revealed the bogus `"Ctrl+Control"` result. Fixed with an explicit
  early-return guard for bare-modifier `e.Key` values (`"Control"`,
  `"Shift"`, `"Alt"`, `"Meta"`, `"OS"`) during capture, ignoring them and
  continuing to wait for the real key.

  Deliberately not built: a plugin-facing slot in the same binding
  table for the scripting API's own `OnDesign.registerCommand`
  (`plugin.go`) commands -- worth designing alongside a future pass on
  that API, not required to make the built-in commands above
  rebindable.

  Verified by 15 new native tests in `editor/model/keybinding_test.go`
  (default-bindings coverage, conflict-free defaults, every
  `ParseKeyBindings` fallback path, exact-modifier matching,
  replace-not-append semantics, conflict detection, formatting,
  marshal round-trip), a new `verify_keybindings.ts` e2e script
  (default display, successful rebind with both the old key no longer
  firing and the new key working, conflict rejection, Escape
  cancelling capture, Reset to Defaults, and persistence across a
  reload), the full native + 17-script e2e suite (zero failures), and
  both `go build`/`go vet`/`gofmt`/`golangci-lint` passes, native and
  `GOOS=js GOARCH=wasm` (clean except the two already-known
  pre-existing `errcheck` hits in `editor/model/spell.go`).

- **Clear Formatting (task #111).** `Document.ClearSelectionFormatAllCursors`
  (`document.go`) resets every direct visual `charFormat` override
  across the selection -- Bold/Italic/Underline/Strikethrough/
  Superscript/StyleName/FontSize/FontFamily/Color/Highlight -- back to
  "inherit from the block/paragraph Style", the same 0/""-means-
  inherit convention every other direct override already uses. `Href`
  and `CommentID` are deliberately left alone: a hyperlink's
  destination and a comment thread's anchor are data associations, not
  visual formatting, the same distinction real word processors' own
  Clear Formatting commands draw (it strips how a link looks, not that
  it's a link). Wired as a toolbar button (Ctrl/Cmd+\\ by default,
  rebindable via the key-binding system above as `CommandClearFormatting`),
  a canvas-context-menu item alongside Bold/Italic/Underline, and a
  row in the Shortcuts panel's Commands table -- disabled in View mode
  like every other document-mutating toolbar control.

  Verified by native tests in `editor/model/formatting_test.go`
  (every field reset, `Href`/`CommentID` untouched, multi-cursor
  scope) and e2e coverage in `verify_editing.ts` (toolbar button,
  Ctrl+\\ shortcut, context-menu item name not colliding with the
  pre-existing "Clear" delete-selection item -- `menuItem`'s own
  Playwright locator needed exact-name matching once two menu labels
  in the same menu shared a prefix), plus the full native + e2e suite
  and both `golangci-lint` passes.

- **Copy Formatting, "Format Painter" (task #154).** The direct
  complement to Clear Formatting above: `Document.SelectionFormat`
  snapshots the primary cursor's own selection's visual format (the
  first selected character's, the same "first character decides"
  convention `toggleSelectionFormat` already uses), and
  `Document.ApplySelectionFormatAllCursors` paints a snapshot onto
  every live cursor's own selection -- both go through a shared
  `visualFormat` helper that zeroes `Href`/`CommentID` on the way in
  and preserves each target character's own existing values on the way
  out, so painted formatting can never carry a copied selection's own
  hyperlink or comment thread onto unrelated text (the same visual-
  vs-data split Clear Formatting already draws; `StyleName` itself
  *is* overwritten, since it's a visual field like the rest).

  `editor/copyformat.go` (wasm-only) is the arm/disarm state machine
  on top: a toolbar button snapshots the active selection into
  `ed.copiedFormat *model.CharFormat` when clicked while unarmed, or
  cancels when clicked again while already armed; a canvas-context-
  menu item only ever arms (`ed.armCopyFormat`, shared with the
  toolbar's own arm branch); Escape cancels; and the actual paint step
  hooks into `main.gox`'s own `OnMouseUp` (`applyCopyFormatIfArmed`),
  since a drag-select's mouseup is the one existing funnel point for
  "the user just finished selecting something new" -- deliberately a
  one-shot: painting (or an empty click, which is left armed rather
  than silently spent) both disarm, no "keep painting across several
  selections" lock-on mode in this first cut. Default binding is
  Ctrl/Cmd+**Alt**+C, not Ctrl+Shift+C: the latter is a reserved
  Chrome DevTools shortcut ("Inspect Element") intercepted at the
  browser-chrome level before any page JS ever sees it, so a default
  binding there would have silently never fired in Chrome -- caught
  before it shipped, not after. Alt+C instead matches Google Docs' own
  "Copy formatting" default on Windows/ChromeOS.

  Verified by native tests in `editor/model/formatting_test.go`
  (snapshot excludes Href/CommentID, paint overwrites StyleName but
  preserves each target's own Href/CommentID, multi-cursor scope, an
  empty selection isn't copyable) and e2e coverage in
  `verify_editing.ts` driving a real drag-select mouseup end to end
  (arm via toolbar click, paint a separate region via drag, confirm
  the original copy-source is untouched, Escape-cancels-armed, and
  click-to-cancel-when-already-armed), plus the full native + e2e
  suite and both `golangci-lint` passes.

- **Commented text: hover tooltip + click opens full comment
  (task #139).** The reverse direction of `renderComments`' own
  existing click-to-jump body (sidebar -> canvas): hovering over
  commented text now shows a small preview tooltip of the comment's
  own text, and clicking it reveals the comment in the sidebar --
  canvas -> sidebar. `editor/comment.go` adds `showCommentPreview`/
  `hideCommentPreview` (`#comment-preview`, sharing `#link-preview`'s
  own CSS rule and pointer-following-`clientX`/`clientY` positioning
  in `index.html`) and `revealComment(id)`, wired from `main.gox`'s
  `OnMouseMove`/`OnMouseDown` the same way `LinkAt`'s own hover
  preview already is -- alongside ordinary cursor placement, not
  instead of it, since a click landing on commented text still needs
  to be able to position the cursor there for editing. `revealComment`
  switches the sidebar to the All filter before scrolling to the
  comment's own `#comment-item-<id>` (`ScrollIntoView`), since
  whichever tab happened to be selected (e.g. Open) might not include
  the one just clicked (e.g. it's actually resolved) -- each
  `renderComments` item now carries that id, previously nothing
  distinguished one from another in the DOM at all.

  Caught along the way: `CommentAt`, like `LinkAt`, uses an
  "immediately before pos" convention, so hovering right at a
  commented range's own leading edge (position 0, or the very start of
  a document) reports no comment at all even though the range visually
  begins there -- affects only that one-pixel-wide edge case, not
  regular hovering a little further in, but worth noting since it
  shaped the e2e test's own hover coordinates.

  Verified by e2e coverage in `verify_comments.ts` (tooltip text
  matches the comment, hides on moving off, click reveals with a
  forced filter switch, `ScrollIntoView` actually brings the item into
  the viewport), plus the full native + e2e suite and both
  `golangci-lint` passes.

- **Image metadata: clean geo data (task #130).** `editor/model/
  imagemeta.go` is a minimal, pure-Go JPEG marker-segment walker
  (`walkJPEGSegments`) plus just enough EXIF (TIFF IFD0) and XMP
  parsing on top of it for two operations: `ParseImageMetadata` reads
  a human description (EXIF `ImageDescription` or XMP
  `dc:description`) and reports whether the image carries GPS location
  data at all (EXIF's own `GPSInfo` IFD pointer, tag `0x8825` --
  presence checked, not decoded, since nothing here needs the actual
  coordinates); `StripImageMetadata` removes the EXIF/XMP (both share
  the APP1 marker, distinguished only by which of two signatures the
  payload starts with) and Photoshop/IPTC (APP13) segments entirely,
  regardless of what they contain -- whole-segment removal rather than
  field-level surgery, since the privacy goal only needs "is metadata
  here at all," and it's strictly simpler and safer than trying to
  re-encode a TIFF blob with just the sensitive fields excised.

  Wired as an opt-in Settings panel checkbox ("Strip image metadata
  (GPS, camera info) when inserting", `AppConfig.StripImageMetadata`,
  defaulting to false): `images.go`'s new `readImageSrc` takes the
  plain, direct `ReadAsDataURL` path when it's off (today's unchanged
  behavior), or a slower `ReadAsArrayBuffer` -> `StripImageMetadata`
  -> re-encode-to-base64 path when it's on.

  Deliberately not a general-purpose EXIF/XMP/IPTC library: no IPTC
  IIM (Photoshop's own binary metadata format) field-level parsing --
  `StripImageMetadata` removes that whole segment regardless of its
  contents, but `ParseImageMetadata`'s own `Description` never reads
  from it; JPEG-only (PNG/WebP/HEIC carry metadata in their own
  different container formats). **Still open**: "import a legend"
  (auto-populating a caption field from `Description`) needs a
  caption/legend feature that doesn't exist anywhere in this app yet
  -- see docs/ROADMAP.md's own entry, split out as its own follow-on
  task rather than attempted here.

  Verified by 9 native tests in `editor/model/imagemeta_test.go`
  (hand-constructing synthetic JPEG/TIFF/XMP byte streams --
  `buildTIFFWithIFD0`/`buildTestJPEG` -- to cover EXIF description +
  GPS-flag reading, XMP's own nested-`rdf:Alt`/`rdf:li` and flat
  description forms, EXIF winning over XMP when both are present,
  stripping removing EXIF/IPTC while leaving APP0/JFIF and scan data
  untouched, and both functions no-op'ing cleanly on non-JPEG input)
  and e2e coverage (`verify_toolbar_state.ts`'s own Settings-panel
  round-trip check gains the new checkbox; `verify_layout.ts` inserts
  a real browser-generated JPEG through the strip-metadata code path
  end to end, confirming the alternate `ReadAsArrayBuffer`-based route
  still produces a real, decodable image block -- the byte-level EXIF/
  XMP correctness itself is the native tests' own job), plus the full
  native + e2e suite and both `golangci-lint` passes.

- **Image clip/rotate (task #108).** **Done, v1**: crop and 90-degree
  rotation for a `BlockImage`, both reachable only from the canvas
  right-click image menu (`canvascontextmenu.go`'s existing Float/
  Wrap/Delete Image submenu, now also Rotate/Crop/Reset Crop) rather
  than new always-visible toolbar controls -- matching the existing
  menu's own already-contextual posture (it only shows up at all when
  the cursor is on an image line), unlike the Float/Wrap toolbar
  pickers, which are always visible and simply no-op off an image.

  `BlockMeta` gained five new fields: `ImageClipTop/Right/Bottom/Left`
  (each a 0..1 fraction of the *source* image's own width (Left/
  Right) or height (Top/Bottom) trimmed off that edge, applied against
  the image's original, unrotated axes) and `ImageRotation` (0/90/180/
  270 only -- no free-angle rotation, the same scope cut
  `ImageDisplaySize`'s own doc comment already explains: continuous
  rotation would need real bounding-box trigonometry threaded through
  layout, not just a width/height swap). `Document.SetImageClip`
  clamps each inset to [0, 1] and additionally scales a pair of
  opposing edges (top+bottom, left+right) down proportionally if their
  sum would otherwise exceed 1 (which would crop the image away to
  nothing) -- `clampOpposingInsets` (`blocks.go`). `StepImageRotation`
  cycles the single `ImageRotation` field by 90 degrees clockwise per
  click, wrapping 270 back to 0. Both are no-ops off an image line,
  the same posture `SetImageFloat`/`SetImageWrapContour` already take.

  `ImageDisplaySize` (`layout.go`) now applies crop before rotation:
  it trims `ImageW`/`ImageH` by the four insets first, *then* swaps
  the resulting width/height for a 90/270 rotation -- so a rotated
  float's exclusion rect (`FloatExclusion`) and a rotated row's own
  reserved height (`ImageRowHeight`) both automatically reflect the
  final, on-page shape with no separate changes needed at either call
  site, the same "one function, every caller agrees" property the
  original crop-free/rotation-free version already had.

  Actually drawing a crop needed a new gojiberry binding:
  `Context2D.DrawImageClipped` (`domrt/html/canvas2d.go`), the
  9-argument source-rect-plus-dest-rect form of the underlying
  `drawImage` (only the 2-arg and 4-arg-scaled forms existed before).
  Rotation needed no new binding -- `Save`/`Restore`/`Translate`/
  `Rotate` were already there. `rendering.go`'s image draw case now:
  computes a source rect from the four clip insets; for `ImageRotation
  == 0`, draws that rect straight into the row's own box exactly as
  before (byte-for-byte the same call the crop-free/rotation-free path
  always made); otherwise, saves, translates to the *final* (already
  rotation-swapped) box's own center, rotates by the stored angle, and
  draws the (already-cropped) source at its *pre-rotation* size
  centered on the origin -- a 90/180/270 rotation of a rectangle about
  its own center never moves that center, so this lands the rotated
  image exactly inside the same box `ImageDisplaySize` reserved for it
  in layout, with no separate reconciliation needed.

  Verified with 8 native tests in `editor/model/images_test.go`
  (`ImageDisplaySize`'s crop-then-scale and rotation-swap behavior
  including a fully-cropped-away 0x0 case, `StepImageRotation`'s own
  four-step cycle and image-only no-op, `SetImageClip`'s clamping and
  opposing-edge scale-down, and both fields round-tripping through
  marshal/unmarshal) and e2e coverage in
  `verify_canvascontextmenu.ts` (the image menu's full item list in
  order including the new Rotate/Crop entries, Reset Crop appearing
  only once some crop is applied and disappearing again back at zero,
  and each new action's own `#doc-state` field --
  `imageRotation`/`imageClipTop/Right/Bottom/Left` -- actually
  sticking), plus the full native + e2e suite and both `golangci-lint`
  passes.

  **Known issue, not introduced by this feature:** while validating
  rotation visually (pixel-sampling the actual canvas output, not just
  `#doc-state`), a pre-existing `layoutDocument` bug surfaced --
  confirmed independently with a plain, unrotated, uncropped tall
  image, so it predates this task entirely: a `BlockImage` row taller
  than roughly one margin's worth of height renders with its top
  clipped off-canvas when it lands as the very first row of a page/
  column, because `layoutDocument` positions a fresh frame's first row
  using the frame's own top directly rather than reserving that row's
  own height above it (every other row transition -- `advanceRow`'s
  ordinary path -- gets this right). Small dummy images in every
  existing test fixture, and ordinary text rows being short enough for
  the resulting few-pixel discrepancy to be imperceptible, are why
  this was never caught before. Rotating a landscape image to portrait
  can double its own effective row height, making the bug far easier
  to trigger by accident than it was previously -- tracked as its own
  task (#159) for a proper fix, since correcting it shifts every
  first-row-of-a-frame's Y position (including plain text documents)
  and needs a full regression pass against the existing e2e suite's
  many hardcoded Y-coordinate assertions, well beyond this task's own
  scope.

- **Images: edit/open with an external editor (task #119).** **Done,
  v1**: a browser sandbox has no way to hand a file straight to an
  arbitrary OS app and get the edited result back automatically, so
  "editing with an external editor" is a download-then-replace round
  trip instead of a single "open in" action, both reachable only from
  the canvas right-click image menu (no toolbar controls of their
  own, the same "context-menu only" posture task #108's Rotate/Crop
  already took).

  "Download Image" (`downloadCurrentImage`, `images.go`) saves the
  image block under the primary cursor to disk, so it can be opened in
  whatever app the user likes. Since `ImageSrc` is already a `data:`
  URL, this needed no Blob/object-URL round trip the way
  `export.go`'s `downloadFile`/`downloadBinaryFile` need for their own
  in-memory string/byte content -- a `data:` URL is itself already a
  valid `<a download>` href. `imageExtensionFromDataURL` picks a
  plausible file extension (`.jpg`/`.png`/`.gif`/`.webp`/`.bmp`, or
  `.png` as a safe fallback) from the data URL's own mime type, purely
  so the downloaded filename opens in something sensible -- it doesn't
  need to be exact, since the user can rename it.

  "Replace Image…" is the other half of the round trip: it opens a new
  hidden `<input type=file>` (`image-replace-file-input`, no toolbar
  button of its own, only ever opened from the context menu), and its
  own `change` handler (`replaceImageFile`) reads the picked file the
  same way `insertImageFile` already does (including task #130's own
  opt-in metadata-stripping path), then calls
  `Document.ReplaceImageSrc(src, w, h)` -- a new `blocks.go` method,
  the same "resolve against the cursor's own image line, no-op
  otherwise" shape `SetImageFloat`/`StepImageRotation`/`SetImageClip`
  already take, except it swaps `ImageSrc`/`ImageW`/`ImageH` in place
  on the *existing* block rather than inserting a new one the way
  `InsertImage` does -- so the edited file lands back in the exact
  same spot in the document, keeping its float, wrap, crop, and
  rotation exactly as they were.

  "Download Image" only ever reads the block, so unlike every other
  image-menu action (all of which mutate) it's offered in View mode
  too -- the same "read-only actions stay available" split the
  canvas menu's own text-selection items (Copy/Select All/Define/
  Search/Link…/Clear) already take.

  Verified by 2 native tests in `editor/model/images_test.go`
  (`ReplaceImageSrc` keeping every other image property untouched
  while swapping src/w/h, image-only no-op, and rejecting invalid
  input) and e2e coverage extending `verify_canvascontextmenu.ts`'s
  own "Image menu" section: the full ordered item list including
  Download Image and Replace Image…, a real Playwright download event
  for Download Image (asserting `suggestedFilename()` and that the
  document itself is untouched), a real file re-pick through
  `#image-replace-file-input` for Replace Image… (asserting the block
  shape and float/wrap/rotation all survive), and a View-mode check
  that the image menu narrows to Download Image alone -- plus the full
  native + e2e suite and both `golangci-lint` passes.

- **Grammar check (task #115).** **Done, v1**: a real rule engine
  (subject-verb agreement, tense, word choice) is exactly the
  LanguageTool-scale problem docs/ROADMAP.md's own "Language Hub"
  entry already says isn't something to hand-roll or ship inside a
  wasm binary, so v1 ships three purely mechanical, offline checks
  instead, mirroring the spell checker's own architecture (task #79)
  almost exactly.

  `editor/model/grammar.go` (no build tag, the same pure-logic split
  `spell.go`/`layout.go` already take) holds `GrammarCheckRanges` and
  `GrammarIssue{Range, Message, Suggestion}`. Unlike spelling's several
  *candidate* corrections, a grammar rule here always knows exactly
  what it wants to replace the flagged span with, so there's only ever
  one fix to offer. Three rules: a repeated word ("the the",
  case-insensitive, blocked by punctuation or a paragraph break between
  the two occurrences so "wait, wait" is left alone -- the flagged
  range covers the duplicate plus its own leading space, so the fix
  collapses it cleanly); a run of two or more spaces (fixed to one); a
  lowercase letter right after a sentence-ending `.`/`!`/`?` plus a
  space (fixed by capitalizing it) -- this last rule skips a one- or
  two-letter word right before the punctuation on an "it's probably an
  abbreviation" heuristic, a known, documented, imperfect tradeoff
  (catches "e.g. hello", misses "etc. hello"/"vs. reality").

  `editor/grammarcheck.go` (wasm-only) is the thin wiring on top,
  mirroring `spellcheck.go`'s own shape: `grammarIssues` caches by
  document text only (no language dimension to key on, unlike spell
  check's dictionary), `redrawImpl` (`main.gox`) draws a small blue
  zigzag right after spelling's own red one (offset a few pixels
  further down, so a span both checkers flag shows two distinct
  waves), and the canvas context menu (`canvascontextmenu.go`) offers
  one "Fix: <message>" item when a right-click lands on a flagged
  span -- Edit-mode only, since applying it mutates the document, the
  same posture spelling suggestions already take. `AppConfig.GrammarCheckEnabled`
  (`json:"grammarCheckEnabled"`, on by default) gates the whole pass;
  unlike spell check's own dedicated `#language-panel` (there's no
  language to pick here), this is a plain checkbox on the general
  Settings panel next to "Strip image metadata".

  **Still open**: the real LanguageTool-backed path
  docs/ROADMAP.md's own "Language Hub" entry describes --
  `translate.go`'s config-gated-external-backend shape (empty URL =
  off, graceful no-op fallback) is the template a future
  `GrammarBackendURL` field and self-hosted LanguageTool `/v2/check`
  client would follow, merging backend-found issues into the same
  `GrammarIssue` list these three offline rules already populate.
  Deliberately not attempted here: the async request/debounce design
  that keeps a live-as-you-type checker from hammering a network
  endpoint on every keystroke is a genuinely separate problem from the
  rules themselves, and a much larger scope than this task's own v1.

  Verified by 8 native tests in `editor/model/grammar_test.go`
  (each rule's own positive/negative cases -- case-insensitivity,
  punctuation/paragraph-break blocking the repeated-word rule, tabs
  not triggering the double-space rule, the abbreviation heuristic,
  decimal numbers and end-of-text not triggering the capitalization
  rule -- plus issue ordering and an empty-text no-op) and e2e coverage
  in the new `verify_grammarcheck.ts` (flagging surfaced via
  `#doc-state`'s own `grammarRanges` field, the context menu's "Fix"
  item for both a capitalization and a repeated-word issue, View mode
  hiding it, and the Settings checkbox actually gating the squiggle
  end to end -- disable, confirm `grammarRanges` empties out, re-
  enable, confirm it's back), plus the full native + e2e suite and
  both `golangci-lint` passes.

- **Collaborator presence -- live cursors/names (task #92).** **Done.**
  Every other replica's own cursor now shows up as a thin colored
  caret plus a small name label directly on the canvas, alongside the
  real document sync task #14 already wired up -- riding the same
  `?sync=` opt-in and the same 1.2s `syncTick` cadence, not a second
  timer or a separate opt-in of its own.

  `gojiberry/syncserver` gained a second, deliberately ephemeral
  channel alongside `/ops`: `POST /presence` lets a replica broadcast
  its own `Presence` (replica ID, display name, color, plus a
  client-defined block ID/offset the relay never interprets), and
  `GET /presence?replica=X` returns every *other* still-live replica's
  own last-broadcast one, excluding the caller's own. Unlike an Op, a
  Presence is never merged into the relay's `doc` or persisted --
  entries older than `presenceTTL` (10s, several sync ticks' worth of
  grace against one slow round trip) are pruned lazily on every read
  rather than by a background sweep, so a closed tab or a dropped
  network genuinely disappears from its peers within a few seconds
  instead of lingering forever.

  `editor/model/presence.go` is the client-side pure logic: `PresencePeer`
  mirrors `syncserver.Presence`'s own JSON shape field-for-field;
  `LocalPresence` builds this replica's own payload from the document's
  current primary cursor, naming its position the same "stable block
  ID plus an offset within it" way `sync.go`'s own `cursorAnchor`
  already does (not a raw absolute buffer offset, which a concurrent
  edit anywhere before that position would silently invalidate);
  `ResolvePeerCursor` locates a peer's own last-broadcast position
  back within *this* document's current buffer at redraw time --
  clamping the offset if the line's shrunk, reporting `ok = false` if
  the block's gone entirely, so a stale or deleted peer position is
  simply skipped rather than drawn somewhere nonsensical.
  `PeerColorFor` hashes a replica ID into one of eight hand-picked,
  visually-distinct colors (`fnv.New32a`, not a raw hash-to-hue, which
  can land two different replicas on near-identical shades) -- the
  same replica always renders in the same color on every peer's own
  browser, with zero coordination through the relay.

  `main.gox`'s `syncTick` now also calls the new `syncPresence`: POSTs
  this replica's own `LocalPresence` (name from `ed.currentUser`'s own
  display name when signed in, "Anonymous" otherwise -- deliberately
  not `commentAuthorName`'s own "You" fallback, which only makes sense
  in first-person context, not a label shown on someone *else's*
  screen), then refreshes `ed.peers` from the relay's own response.
  `drawPeerCursors` (called every redraw, right where the local caret
  already draws) paints each resolved peer as a 2px vertical caret in
  their own color with a small filled name-label pill above it. A new
  `#doc-state` `peerCount`/`peerNames` pair (comma-joined, in whatever
  order the relay's own map iteration happened to return -- no
  ordering guarantee, so a test asserts membership, not position) is
  the machine-readable hook e2e coverage reads back, the same role
  every other `#doc-state` field plays for something a canvas has no
  DOM text to read directly.

  Verified by new native tests in both repos --
  `gojiberry/syncserver/server_test.go`
  (`TestPresenceRoundTripsAndExcludesSelf`,
  `TestPresenceExpiresAfterTTL`, the latter using `Server`'s own
  injectable `now` func to fast-forward past `presenceTTL`
  deterministically instead of a real sleep) and
  `editor/model/presence_test.go` (`LocalPresence`'s own block/column
  math, `ResolvePeerCursor`'s found/clamped/deleted-block cases,
  `PeerColorFor`'s stability and palette membership) -- plus
  `verify_sync.ts`'s existing two-separate-browser-context setup
  extended with presence assertions: each tab's own `#doc-state`
  reports exactly one peer (the other tab), correctly excluding
  itself, through the real relay end to end.

- **Hyphenization (task #97).** **Done.** A discovery made while
  scoping this task turned out to matter more than the task itself:
  `layoutDocument` (`editor/layout.go`) never actually word-wrapped at
  all -- it measured and placed one character at a time, wrapping the
  instant a row ran out of room regardless of whether that landed
  mid-word (`Layout`'s own pre-existing doc comment already said as
  much: "this is a character-based wrap, not word-based"). So
  "hyphenization" here is really two things: a small, deliberately
  scoped word-lookahead added to that same loop (only for a word that
  wouldn't fit its row as a whole -- everything else is byte-for-byte
  the same character wrap as before), and the actual hyphenation
  decision layered on top of it once that lookahead exists.

  The algorithm itself is [Liang's](https://www.tug.org/docs/liang%20/liang-thesis.pdf),
  the same one TeX has used since the 1980s, via
  [speedata/hyphenation](https://github.com/speedata/hyphenation) (cc0/
  public domain) -- not reimplemented here, since a correct, already-
  tested Go port already exists. Pattern data is the real,
  canonical `hyph-en-us` set from
  [hyphenation/tex-hyphen](https://github.com/hyphenation/tex-hyphen)
  (Gerard D.C. Kuiken, 1990/2004/2005 -- free redistribution with
  copyright/license notice preserved, see `dict/README.md`), gzip-
  compressed to ~17KB and embedded via `go:embed` the same way
  `dict/en.txt.gz` is (`spell.go`'s own precedent) rather than fetched
  on demand -- small enough not to need task #105's own download-and-
  cache shape, and English-only for now (a genuine per-language pack
  is future work, see the Language Hub entry above).

  `editor/model/hyphenation.go` is the pure half: `HyphenatePositions`
  wraps the library (`Leftmin`/`Rightmin` both 2, so a break always
  keeps at least 2 real letters on each side -- without that the raw
  algorithm happily proposes ugly fragments like "a-larm"); a new
  `HyphenationBreak` picks the *latest* candidate break point whose own
  prefix (plus the hyphen glyph's own measured width) still fits the
  row's remaining space, given each rune's own width the caller
  already measured -- pure geometry, no Context2D dependency, so it's
  natively unit-testable with fake widths.
  `editor/layout.go`'s own integration is a single, bounded addition:
  spotting the start of a word, measuring it whole (once per word, not
  once per character) against the row's remaining width, and -- only
  if it doesn't fit *and* the word is marked eligible (see the
  redesign below) -- forcing the row to end exactly there instead of
  wherever the plain per-character check would have landed, recording
  the inserted "-" glyph's own position on the returned `Layout`'s new
  `Hyphens` field for `main.gox`'s redraw to paint. Nothing is ever
  written into the document's own buffer -- a soft, computed-every-
  redraw hyphen, the same way word-wrap itself has always been
  recomputed from scratch rather than persisted, so an edit anywhere
  earlier in the paragraph naturally moves or removes it along with
  everything else.

  **Redesigned after initial review**, based on direct feedback: this
  was first gated by a global `HyphenationEnabled` config field
  (default true, an always-on, whole-document toggle mirroring
  `SpellCheckEnabled`/`GrammarCheckEnabled`). That's the wrong shape --
  hyphenation should be on-request and scoped to whatever text the
  user actually selected, not a single document-wide switch. Replaced
  with a new `CharFormat.Hyphenatable bool` (`model/document.go`), the
  same "attach metadata to the character itself, not a separately-
  tracked buffer position" trick `Href`/`CommentID` already use --
  toggled via the existing generic `formatKind`/
  `ToggleSelectionFormatAllCursors` machinery (a new
  `FormatHyphenatable` constant, on exactly the same footing as
  Bold/Italic/Underline/Strikethrough/Superscript/Subscript) from a new
  canvas-context-menu "Hyphenate" item, offered only when there's a
  real selection to mark (`canvascontextmenu.go`). `layoutDocument`'s
  own word-lookahead math is otherwise unchanged -- only its trigger
  condition moved from a global boolean parameter to
  `d.FmtAt(i).Hyphenatable`. Like Href/CommentID, `Hyphenatable` is
  deliberately excluded from Clear Formatting/Copy Formatting's own
  "visual formatting only" scope (`visualFormat`) -- it's a data
  association the user explicitly asked for, not a visual style. The
  Settings panel's own Hyphenation checkbox and `AppConfig.
  HyphenationEnabled` are gone entirely; there is no longer a document-
  wide switch to gate.

  Verified by native tests in `editor/model/hyphenation_test.go`
  (`HyphenatePositions` against real known words -- "developers"/
  "computer" match the library's own README examples once narrowed by
  Leftmin/Rightmin=2 -- plus `IsHyphenWordChar` and `HyphenationBreak`'s
  own geometry logic with fake rune widths), `editor/model/
  formatting_test.go`'s `TestToggleSelectionFormatAllCursorsHyphenatable`
  and the `Hyphenatable` case in
  `TestClearSelectionFormatAllCursorsResetsVisualFieldsOnly`, and the
  `verify_hyphenation.ts` e2e: a long word narrowed to 4 columns stays
  on the plain character wrap (`hyphens=0`) until its own selected text
  is marked via the context menu's "Hyphenate" action, at which point
  the very next redraw hyphenates it (`hyphens>0`); toggling the same
  selection again turns it back off; marking only half of a two-copy
  document hyphenates that half alone, and marking the still-unmarked
  half adds further breaks -- proving the feature is genuinely scoped
  to selected text, not automatic or document-wide; and the Settings
  panel no longer has a Hyphenation checkbox at all.

- **Command history panel (task #118).** **Done.** A read-only
  `#history-panel` (toolbar button, mirroring `#outline-panel`'s own
  shape) listing every recorded edit's own description and timestamp,
  newest first -- no click-to-restore, that's task #157's own, still-
  open Document versioning, not this one.

  The interesting design question was where a *description* comes
  from at all: undo (`undo.go`) is deliberately snapshot-based, not
  command/operation-based, specifically so that none of this app's
  dozens of toolbar/menu/keyboard-shortcut call sites ever needs to
  describe its own intent -- teaching each one to do that for History
  would have undone that whole design. Instead, `model/history.go`'s
  `DescribeChange(prev, next string) string` diffs the exact same pair
  of `marshalDocument` snapshots `UndoState.Record` already receives,
  in priority order: structural block changes first (image/table
  inserted or removed, a block added/removed/changed kind -- checked
  first since, e.g., Enter both splits a block *and* inserts the "\n"
  character that did it, and the block-level signal is the more useful
  one to report); then total text content (typed/deleted/replaced,
  rune-counted); then per-character formatting (Bold/Italic/.../link/
  color/highlight/comment/style, whichever field's own rune-weighted
  count actually changed); then document-level settings (page size,
  margins, tags, styles, header/footer, background, frames); then a
  generic fallback. This is a best-effort heuristic, not a real
  command log -- a rare edit that touches two categories in one
  coalesced burst (e.g. typing while also toggling Bold) only reports
  its single most prominent signal -- but it gets a genuinely readable
  label with zero changes to any existing call site.

  `UndoState` gained `History`/`RedoHistory []HistoryEntry` fields,
  index-aligned with `Stack`/`RedoStack` and moved between them by
  `Undo`/`Redo` the same way (an undone edit stops appearing in the
  panel until/unless Redo brings it back), and `Record`'s own
  coalescing branch re-describes the *group's* net effect against
  where the group started (not just the latest keystroke) each time it
  extends, so a fast typing burst reads as one "Typed N characters"
  entry covering the whole burst once it settles, not just its first
  character.

  Verified by `model/history_test.go` (`DescribeChange` against real
  documents built with `newTestDoc`/`newDocument` -- typed/deleted/
  replaced text, Bold applied/removed, an image and a table inserted/
  removed, a block kind conversion, a page-size change, a tag added,
  the empty-prev and invalid-JSON fallback cases) and new cases in
  `model/undo_test.go` (one history entry per fresh checkpoint, none
  for the very first edit, in-place updates while coalescing, and the
  History/RedoHistory move on Undo/Redo) -- plus `verify_layout.ts`'s
  own e2e coverage: the panel opens with real entries already listed
  from the session's own earlier edits, each with a non-empty
  description and timestamp, and a fresh edit made after closing the
  panel (past `undoCoalesceWindow` so it starts its own checkpoint)
  shows up as exactly one new, most-recent entry the next time it
  opens.

  Also fixed in passing: the Subscript toolbar button's own Google
  Fonts icon subset request (`index.html`) was missing `subscript`
  from its `icon_names=` list -- a latent bug from Subscript
  formatting's own PR that the e2e suite's DOM-level assertions
  couldn't catch (a missing icon glyph doesn't fail a click handler or
  a `#doc-state` check, it just silently shows blank/fallback text).
  `history` was added to the same list for the new History button.

- **Convert selection to multi-cursor, end of line/paragraph (task
  #155).** **Done.** VSCode's own Shift+Alt+I ("Add Cursors to Line
  Ends"): converts the current selection into one collapsed cursor per
  logical line it spans, each landed at that line's own end, ready to
  type the same trailing text onto every one of them at once (e.g.
  adding a suffix to every line in a pasted list). `model/linewise.go`'s
  new `AddCursorsToLineEnds` reuses that same file's own
  `LogicalLines`/`LineContaining` -- exactly VSCode's own "line"
  granularity, not layout's word-wrapped visual rows -- and builds on
  `Document.ExtraCursors`/`setCursors`, the same mechanism Alt+Click
  already uses to add one cursor, just deriving a whole batch from one
  selection's own span instead of one click at a time. Collapses to
  the primary cursor's own selection first (`CollapseCursors`, the
  same "no well-defined merge rule for a pre-existing multi-cursor
  selection" reasoning `moveLineUp`/`moveLineDown`/`duplicateLine`
  already give). The selection's own exclusive upper bound is looked
  up via `hi-1`, not `hi`: a selection ending exactly at a later
  line's own start (nothing of that line actually selected, just the
  previous line's trailing `\n`) would otherwise wrongly credit that
  untouched line with its own cursor.

  Wired as `CommandAddCursorsToLineEnds` through task #125's own
  rebindable-command table (default `Shift+Alt+I`, matching VSCode) --
  not viewMode-gated, since only cursor/selection state changes, no
  document content, the same footing `CommandSelectAll` already
  stands on -- and as a new canvas-context-menu item ("Add Cursors to
  Line Ends"), offered only when a real selection exists, right next
  to Select All.

  Verified by new native tests in `model/linewise_test.go`
  (one-cursor-per-line across two and three spanned lines, the
  boundary-exclusion case, a single-line selection collapsing to one
  cursor rather than a no-op, no-op with no selection, and a
  pre-existing multi-cursor selection collapsing to the primary first)
  and new e2e coverage in `verify_editing.ts` (the keyboard shortcut
  end to end, including that typing afterward really fans out to both
  new cursors at once) and `verify_canvascontextmenu.ts` (the menu
  item's own presence/absence gating and effect).

- **Select All Occurrences of the current selection (task #156).**
  **Done.** VSCode's own Ctrl+D ("Add Selection to Next Find Match")
  and Ctrl+Shift+L ("Select All Occurrences of Find Match") -- the
  latter as Ctrl+Alt+L here, since Ctrl+Shift+L was already this app's
  own `CommandLowercase` default (the same "pick a free combination
  when the natural one is taken" call `CommandCopyFormat`'s own
  Ctrl+Alt+C already makes). Both reuse `findreplace.go`'s own
  `FindAll` (already Find & Replace's "Replace All" own search-all-
  matches logic) rather than a second string-search implementation,
  exactly the natural reuse this entry originally flagged.

  `Document.SelectNextOccurrence` (Ctrl+D): with no selection,
  bootstraps by selecting the word touching the cursor (a new
  `wordRangeAt` helper, independently scanning backward and forward
  from the cursor so it correctly handles the cursor sitting before,
  inside, or after a word); with a selection, finds the next
  occurrence of its own text (case-sensitive literal substring, not
  whole-word-only -- selecting part of a word still matches that
  substring inside longer words too, VSCode's own behavior) starting
  just past the current selection and wrapping to the document's
  start, skipping any occurrence a live cursor already covers, and
  adds it as a new cursor alongside every cursor already live --
  repeated presses build up one more occurrence at a time, the same
  incremental shape VSCode's own Ctrl+D has. A no-op once every
  occurrence is already selected.

  `Document.SelectAllOccurrences` (Ctrl+Alt+L): same no-selection
  bootstrap, then selects every occurrence at once -- replacing
  whatever cursor(s) were live, unlike `SelectNextOccurrence`'s own
  incremental add. Also reachable from a new "Select All Occurrences"
  canvas-context-menu item, offered only with a real selection, next
  to Add Cursors to Line Ends.

  Verified by new native tests in `model/findreplace_test.go`
  (`wordRangeAt` from inside/before/after a word and from whitespace
  with a word further on or none at all; `SelectNextOccurrence`
  bootstrapping from the word at the cursor, adding the next match,
  wrapping around, a no-op once every occurrence is covered, and
  matching a substring inside a longer word; `SelectAllOccurrences`
  bootstrapping from the cursor's own word, replacing pre-existing
  cursors, and a no-op with neither a selection nor a word at the
  cursor) and new e2e coverage in `verify_editing.ts` (Ctrl+D building
  up multiple cursors one at a time, a no-op once every occurrence is
  covered, typing fanning out to all of them at once, and Ctrl+Alt+L
  selecting every occurrence in one shot including its own no-
  selection bootstrap) and `verify_canvascontextmenu.ts` (the menu
  item's own effect).

- **Image caption/legend field (task #158).** **Done, v1.** The
  bigger, previously-unbuilt half of task #130's own original scope --
  see that entry above for the metadata-cleaning half. A new
  `BlockMeta.ImageCaption string` field (no JSON tags anywhere on
  `BlockMeta` already, so no extra (un)marshaling code needed), edited
  via two new canvas-context-menu items on an image block: "Edit
  Caption…" (a `Window.Prompt` dialog, mirroring `tag.go`'s own
  `openBlockTagPrompt` -- both Cancel and an explicitly-blanked prompt
  return `""`, so an empty answer is "no change," not "clear") and
  "Clear Caption" (shown only once a caption is actually set, mirroring
  "Reset Crop"'s own conditional-visibility pattern).

  Scoped to non-floating (in-flow) images only for v1: a floating
  image can still carry a caption in the data model via the new
  `SetImageCaption`/`ClearImageCaption` methods, but it isn't rendered
  and reserves no extra layout space -- a floating image's own
  exclusion rect is already load-bearing for text wrap around it
  (`layout.go`'s `FloatExclusion`/`ContourExclusions`), and growing it
  to also fit a caption is a meaningfully separate wrapping problem,
  not attempted here.

  Layout: a new `ImageCaptionExtraHeight` constant (one `LineHeight`)
  grows `ImageRowHeight`'s own return value whenever a non-floating
  image carries a caption -- guarded inside `ImageRowHeight` itself so
  all three of its call sites (`model.RowHeightAt`, the wasm-only
  `layoutDocument`, and `rendering.go`'s own decoration pass) stay
  consistent regardless of a pre-existing, unrelated inconsistency
  between them (two of the three already special-case a floating image
  to skip `ImageRowHeight` entirely; the third doesn't, but its own
  result there is only used for gutter-line drawing, not the image's
  actual draw position, so it was left alone as out of scope).
  Rendering needed no adjustment to the image's own draw position at
  all: `RowBoxTop` grows a row's box *upward* from its baseline, and a
  non-floating image already draws anchored to the box's *top* edge
  (`rendering.go`'s own `BlockImage` case), so the extra reserved
  height simply lands as empty space at the bottom of the box -- the
  caption text draws directly into that strip, small/italic/muted gray
  (`rgb(107, 114, 128)`), the same "page furniture, not document
  content" styling `drawPageElements`' own header/footer text already
  uses.

  Export: every `ExportX` now threads `ImageCaption` through, each in
  the shape that format actually supports -- HTML wraps a captioned
  `<img>` in a real `<figure>`/`<figcaption>` and sets a real (rather
  than always-empty) `alt`; EPUB gets this for free (its own exporter
  already reuses HTML's renderer); Markdown sets the caption as `alt`
  *and* writes it again as a separate italic line directly below the
  image, since GitHub-flavored Markdown (and most other renderers)
  never actually displays `alt` text, only a tooltip/accessibility
  attribute a visible caption can't rely on; DOCX/RTF/PlainText each
  append the caption text right after their own existing `[Image]`
  placeholder; PDF draws the caption as its own wrapped text block
  below the real embedded image, or below the `[Image]` fallback
  placeholder on the (rare) undecodable-image path, reusing the same
  token-wrap/draw pipeline every other PDF text block already goes
  through.

  **Still open:** auto-populating a newly-inserted image's own caption
  from `model.ParseImageMetadata`'s own `Description` field (EXIF
  `ImageDescription` or XMP `dc:description`) when present -- task
  #130's own entry already flagged this as "a small follow-on, not a
  new parsing effort" once a caption field existed to populate, and
  that's still true; not attempted in this pass to keep it scoped to
  the field/layout/export/UI work above.

  Verified by new native tests in `model/images_test.go`
  (`ImageRowHeight` growing only for a non-floating captioned image,
  `SetImageCaption`/`ClearImageCaption` only affecting an image line,
  and the caption round-tripping through marshal/unmarshal),
  `model/export_test.go` (Markdown's alt-plus-italic-line, HTML's
  `<figure>`/`<figcaption>`/real `alt`, RTF's appended placeholder
  text, and PlainText's appended placeholder text),
  `model/exportdocx_test.go` (the appended placeholder text), and
  `model/exportpdf_test.go` (both the real-image and undecodable-image
  paths still produce a valid PDF with a caption set), and new e2e
  coverage in `verify_canvascontextmenu.ts` (the "Edit Caption…"/
  "Clear Caption" menu items' own presence/absence gating, a
  successful caption edit, and a cancelled prompt leaving the caption
  untouched).

- **Subscript formatting, plus `x^2^`/`x_2_` Markdown triggers for
  Superscript/Subscript (task #163).** **Done.** Subscript mirrors
  `Superscript` (`document.go`) at every layer: `CharFormat.Subscript
  bool` plus its own `FormatSubscript` toggle-command constant and
  `fieldOf` case; `FontFor` (`layout.go`) shrinks it the same `0.65`x
  Superscript uses (`f.Superscript || f.Subscript`, one shared branch,
  since the shrink itself doesn't differ, only the draw-time baseline
  direction does); `main.gox`'s draw loop lowers the glyph by
  `FontSize*0.15` (Superscript raises by `FontSize*0.35` --
  subscripts conventionally drop less than superscripts rise); a
  `#toolbar-subscript` button and active-state reflection; a default
  `Ctrl+,` keybinding (`Ctrl+.` is Superscript's own, both rebindable
  per task #125); a `selSubscript` `#doc-state` field alongside
  `selSuperscript`; round-trips through marshal/unmarshal and the
  export `Segment` DTO; real `<sub>`/`\sub` in HTML/RTF/Markdown
  (Markdown via the same inline-HTML fallback Underline/Superscript
  already use), and the same documented "dropped rather than
  approximated badly" fallback PDF/DOCX already give Superscript.
  Superscript and Subscript are also mutually exclusive -- toggling one
  on for a selection clears the other, since a glyph can't be
  simultaneously raised and lowered and the font-size shrink doesn't
  stack (`toggleSelectionFormat`, `document.go`). The scripting plugin
  API's `ParseFormatKind` (`pluginapi.go`) also recognizes
  `"subscript"` now, alongside `"superscript"`.

  The `^`/`_` Markdown triggers are `TryMarkdownShortcut`'s own sibling
  (`TryScriptShortcut`, `model/blocks.go`) -- needed a new hook since
  none of `markdownShortcut`'s map entries apply mid-run character
  formatting, only whole-line Kind conversions. Uses Pandoc's own
  closing-delimiter convention (weighed against a simpler single-
  character alternative that couldn't express a multi-character span):
  triggers the instant the *second* matching delimiter (`^` for
  Superscript, `_` for Subscript) is typed, scanning backward on the
  current line for the nearest unmatched opening delimiter of the same
  rune, and if one exists with at least one character between the two,
  removes both delimiters and turns everything that was between them
  into one Superscript/Subscript span via `toggleSelectionFormat` --
  correctly handling a multi-character span (`10^23^`, `CO_2_`) in one
  uninterrupted trigger. No match (no opening delimiter yet, or an
  empty `^^`/`__`) is a no-op, leaving the typed text alone, the same
  "no match, no-op" posture `TryMarkdownShortcut` already takes. Wired
  into `main.gox`'s own "input" listener right alongside
  `TryMarkdownShortcut`. Unlike that function, no `BlockTableCell`
  guard is needed -- this only ever touches `CharFormat`, never a
  block's own `Kind`, so it works the same inside a table cell as
  anywhere else. Multi-cursor support isn't implemented, for the same
  reason `TryMarkdownShortcut`'s own doc comment gives: only collapses
  to the primary cursor when a span actually converts, so ordinary
  multi-cursor typing that never happens to complete a pair is
  unaffected.

  Verified by native tests in `model/document_test.go`
  (`TestTryScriptShortcut*`: single- and multi-character spans for both
  delimiters, no match without an opening delimiter, no match for an
  empty span, ExtraCursors collapsing only when a span actually fires,
  and working the same inside a table cell) and new `verify_editing.ts`
  e2e coverage (`x^2^`/`CO_2_`/`10^23^` converting and applying the
  right format, and a lone `^` with no opening delimiter left alone).

- **Table color scheme presets (task #153).** **Done**, canvas
  rendering only for this pass -- see "still open" below. A small
  fixed set of built-in schemes (`model/tablescheme.go`:
  `TableSchemeDefault`/`TableSchemeBanded`/`TableSchemeBordered`, plus
  `TableSchemeOptions` for a picker to iterate) applied to a whole
  table at once (`SetTableScheme`, `blocks.go`), not per-cell -- one
  click for the *whole* table's look, the same way a paragraph Style
  is one click instead of formatting each run by hand. No user-authored
  custom schemes yet, the same follow-on the Style Editor was for named
  paragraph/character styles; still nothing for a scheme to lose to,
  since the per-cell manual background/border override the Tables
  entry (docs/ROADMAP.md) already flags as open doesn't exist yet
  either.

  `BlockMeta.TableScheme` is shared across every cell of one table, the
  same way `TableRows`/`TableCols`/`TableColWidths` already are --
  `retagTable` (called after any row/column insert or delete) now
  threads it through explicitly rather than re-deriving it, since
  `InsertTableRow`/`InsertTableColumn` can place a fresh (so far
  zero-valued) cell at the table's own start index when inserting
  before the first row/column; the scheme has to be captured *before*
  that mutation in those two cases (both already captured `widths` the
  same way, for the same reason) -- `DeleteTableRow`/`DeleteTableColumn`
  are safe to read it straight from `Blocks[start]` afterward, since
  deleting only ever removes cells, never fabricates new ones. No
  changes needed to marshal/unmarshal or the live-sync bridge: `Blocks
  []BlockMeta` already round-trips through plain `encoding/json`
  reflection over the whole struct, the same as every other `BlockMeta`
  field with no explicit `json` tag of its own.

  `TableCellColors(scheme, row)` (a pure function, natively testable)
  returns the fill/border colors a cell should draw with, given its own
  zero-based row (row 0 doubles as "is this the header row" -- there's
  no separate header-row flag of this app's own tables) --
  `TableSchemeDefault` reproduces the exact fixed colors
  (`rgb(249, 250, 251)` fill / `rgb(209, 213, 219)` border) every table
  cell already drew with before this task, so a document saved before
  the feature existed renders unchanged; `rendering.go`'s own
  `BlockTableCell` case calls it instead of the old hardcoded pair.
  Reachable from the canvas context menu's own table submenu
  (`canvascontextmenu.go`): one "Table Color: <label>" item per
  `model.TableSchemeOptions` entry, applying `SetTableScheme` to the
  whole table and re-rendering.

  **Still open:** export doesn't reflect a table's own scheme at all --
  every `ExportX`'s own table-cell handling renders exactly as it
  always did, colorless, regardless of `TableScheme`. Threading a
  scheme through all seven export formats (`editor/export`, its own
  separate package with its own separate test suite per format) is a
  meaningfully larger, cross-cutting change deliberately not attempted
  in this pass, the same "documented v1 scope cut" every other feature
  in this file takes rather than trying to do everything reachable from
  one data-model addition at once.

  Verified by native tests in `model/tables_test.go`
  (`TestSetTableScheme*`, `TestTableSchemeSurvives*` across insert/
  delete row/column, `TestTableCellColors*` for all three built-ins,
  `TestTableSchemeOptionsIncludesEveryBuiltinScheme`) and new
  `verify_tables.ts` e2e coverage (a fresh table starting on Default,
  the submenu's own three items, applying Banded Rows and confirming a
  *different* cell in the same table reports the same scheme, and
  clearing back to Default).

- **Markdown auto-conversion: links and tables (task #162).** **Done.**
  Today's `markdownShortcut` map (`blocks.go`) only ever covered
  whole-*line* Kind conversions (`#`/`##`/`###`, `-`/`*`, `1.`, `>`,
  code's triple-backtick); links and tables needed two genuinely
  different mechanisms, since neither is a whole-line conversion.

  **Link syntax, `[label](url)`** (`model/link.go`): converts a
  mid-line *span*, not a whole line's own Kind, so it can't reuse
  `TryMarkdownShortcut`'s line-Kind-only shape -- `TryLinkShortcut`
  fires the moment the closing `)` is typed, scanning backward on the
  current line for a well-formed, immediately-adjacent
  `[label](url)`: the `(` right before the `)`, a `]` immediately
  before *that* (Markdown's own no-gap-between-them syntax), then the
  `[` matching it, aborting early on any unrelated bracket/paren hit
  along the way (so it can never reach back across an earlier,
  already-converted part of the line -- that text no longer contains
  any brackets/parens of its own once `InsertLink` has replaced it).
  `LooksLikeURL` (moved here from `clipboard.go`, which now calls this
  copy instead of keeping its own) validates the destination the same
  conservative "`http(s)://` prefix only" way paste-a-URL-over-a-
  selection already did. An empty label/url, a non-URL destination, or
  a malformed/gapped pattern simply doesn't fire, leaving the typed
  text alone -- the same "no match, no-op" posture every existing
  shortcut takes.

  **Table syntax, `| a | b |`** (`model/blocks.go`): fires from
  `NewlineSmart`, the moment Enter completes a separator row
  (`|---|---|`, `tableSeparatorCols` validates the shape -- each cell
  only `-` with optional `:` alignment markers, parsed but not applied
  anywhere, since this table model has no per-column alignment concept
  yet) immediately below a matching pipe-row header
  (`tablePipeRowCells`) with the same column count. `TryTableShortcut`
  drops both rows' own pipe/dash syntax entirely and converts them into
  a real single-row `BlockTableCell` grid (the same `retagTable`
  machinery `InsertTable` itself uses), each header cell's own typed
  text copied into its matching cell, with one trailing empty
  paragraph left after the table to keep typing on -- exactly
  `InsertTable`'s own "empty paragraph converts in place, one trailing
  line after" shape. Column count/header cell mismatch, a non-pipe-row
  header, or an ordinary line simply doesn't fire.

  **Still open:** the table conversion only fires completing the
  *document's own last line* -- mid-document, deciding what happens to
  whatever already follows the separator row (splitting it around the
  new table the way `InsertTable`'s own two-branch shape already knows
  how to, but only for an *empty* insertion point) is a meaningfully
  bigger problem than this pass attempts, the same "documented v1 scope
  cut" every other feature in this file takes. Multi-row tables (a
  header plus real data rows, not just the header alone) aren't
  auto-detected either -- typing further `| a | b |` rows below an
  already-converted table doesn't append to it; a user can still do
  that manually via the toolbar/context menu's own row-insert actions.

  Verified by native tests in `model/link_test.go`
  (`TestLooksLikeURL`, `TestTryLinkShortcutConvertsAWellFormedSpan`,
  `TestTryLinkShortcutDoesNotFireForANonURLDestination`,
  `TestTryLinkShortcutRequiresNoGapBetweenBracketAndParen`,
  `TestTryLinkShortcutDoesNotFireForAnEmptyLabelOrURL`,
  `TestTryLinkShortcutCollapsesCursorsOnlyWhenItFires`,
  `TestTryLinkShortcutWorksInsideATableCell`,
  `TestTryLinkShortcutIgnoresAnEarlierUnrelatedParenPair`) and
  `model/tables_test.go` (`TestTableSeparatorCols`,
  `TestTablePipeRowCells`,
  `TestTryTableShortcutConvertsHeaderAndSeparatorIntoATable`,
  `TestTryTableShortcutConvertsAThreeColumnTable`, plus the
  no-match cases), and new `verify_editing.ts` e2e coverage for both
  the link conversion (including a non-URL destination left untouched)
  and the table conversion.

- **Document versioning (task #157).** **Done, v1.** Today's
  `storage.Adapter` (`storage.go`) only ever held *current* state --
  saving overwrites, with no timeline of past states to look back
  through at all. `storage/versions.go` adds a deliberately separate
  `VersionStore` interface (`SaveVersion`/`ListVersions`/`LoadVersion`/
  `DeleteVersion`, keyed by document ID *plus* a version's own
  identity, a dimension `Adapter`'s plain per-ID methods have no room
  for) rather than a second method set bolted onto `Adapter`: version
  history deliberately does **not** follow a document's own
  configurable live storage backend choice (LocalStorage/IndexedDB/
  Remote) at all -- it always persists through its own dedicated
  IndexedDB database (`"ondesign-versions"`, `storage/
  browserversions.go`'s `IndexedDBVersionStore`), entirely separate
  from the live document's own `"ondesign"` database, regardless of
  which backend the document itself is saved through. Teaching all
  three existing backends this same second, timeline-shaped operation
  (and, for Remote, a whole server-side API addition to
  `gojiberry/docstore`) was judged a meaningfully larger, separate
  change, not attempted here -- the same documented v1 scope cut every
  other feature in this file takes. `formatVersionID` renders a
  nanosecond-precision UTC timestamp in a fixed-width, lexicographically
  sortable layout, so `sortVersionsNewestFirst` needs no separate
  timestamp parse-and-compare step; `IndexedDBVersionStore` has no
  secondary index to filter by document ID (gojiberry's own IndexedDB
  wrapper doesn't expose one) -- `ListVersions` fetches the whole
  `"versions"` object store via `GetAll()` and filters/sorts
  client-side instead, plenty cheap at this app's single-user local-
  editor scale.

  v1 is an explicit, user-triggered "Save Version Now" action only
  (optionally labeled via a `Window.Prompt`, `versions.go`'s
  `saveNamedVersion`) -- not an automatic autosave-cadence snapshot.
  Unlike `tag.go`'s own `openBlockTagPrompt` (where a cancelled/blank
  prompt means "no change", to avoid silently wiping existing data), an
  unlabeled version is a valid, common, low-risk outcome, not a
  destructive one -- so `saveNamedVersion` always saves regardless of
  what the prompt returns, showing an unlabeled version as
  "Unlabeled" in the list rather than treating "" as "abort". A new
  "Version History…" File menu item (`ui/filemenu.gox`, a "restore"
  Material Symbols glyph added to `index.html`'s own subsetted
  `icon_names=`) opens `VersionPanel` (`ui/versionpanel.gox`, modeled
  directly on the read-only `HistoryPanel` command-history panel but
  adding the Save button that one doesn't need), listing every saved
  version newest first with Restore/Delete actions per row. Restoring
  mirrors `documentmanager.go`'s own `openDocument` almost exactly --
  "restoring just replaces, the same way opening a different document
  already does" -- flushing any pending autosave first, replacing
  `ed.doc` wholesale, and resetting undo history (`ed.initUndo()`), not
  trying to make the restore itself undoable via the in-app undo stack;
  it also explicitly re-saves through `ed.storage` afterward, unlike
  `openDocument`, since restoring overwrites what "current" means for
  the *same* document ID (switching to a different document's own
  storage record needs no such re-save, since that record is already
  correct and untouched).

  **Still open:** no automatic autosave-cadence snapshotting (ROADMAP's
  own pre-existing sketch flagged the "avoid drowning small documents
  in near-duplicate versions" risk this would need to solve first) and
  no version diff view (what changed between two versions, rather than
  just the whole content back then) -- both natural follow-on work, not
  required for v1.

  Verified by native tests in `storage/versions_test.go`
  (`TestFormatVersionIDIsFixedWidthAndSortableChronologically`,
  `TestVersionKeyDisambiguatesDocuments`,
  `TestSortVersionsNewestFirst`), and new `verify_versions.ts` e2e
  coverage driving the full save (labeled and unlabeled)/list/restore/
  delete cycle through the real File menu, panel, and browser
  prompt/confirm dialogs.

- **Form fields (task #95) and fill mode (task #96).** **Done, v1.**
  Five insertable field kinds -- text, number, checkbox, select, and
  number range -- as a new `BlockFormField` content kind
  (`model/formfields.go`), the same "empty logical line, real content
  lives on `BlockMeta`" shape `BlockImage` already established rather
  than a formatted-line `BlockKind`. Every kind shares one flat
  `BlockMeta.FormFieldValue string` rather than a typed union (a bool
  for checkbox, a float64 for number/number-range, ...): a single flat
  field `marshalDocument`/`unmarshalDocument` already serializes for
  free as part of `BlockMeta`, with every mutator
  (`SetFormFieldValue`/`ToggleFormFieldChecked`/`CycleFormFieldOption`)
  validating against the field's own `FormFieldType` before writing,
  so nothing downstream needs the Go type system to enforce it.
  `InsertFormField` mirrors `InsertImage`'s own "convert an empty
  paragraph in place, otherwise split around a fresh line" shape,
  rejecting an unlabeled field outright the same way `InsertImage`
  rejects a blank `src`.

  A new Insert Form Field toolbar button opens `#formfield-panel`
  (`ui/formfieldpanel.gox`, `editor/formfields.go`) -- a label + type
  picker, with the type `<select>`'s own "change" event
  (`refreshFormFieldPanelVisibility`) showing only the property group
  relevant to the selected kind (text: placeholder/min/max
  length/autocomplete; number and number range share Min/Max/Step;
  select: a comma-separated options list). Rendering
  (`rendering.go`'s new `drawFormField`, dispatched from
  `drawBlockDecorations`'s existing per-`BlockKind` switch, the same
  place `BlockImage`/`BlockTableCell` already draw their own pixels)
  draws a bold label above a bordered input box showing the current
  value or a greyed placeholder, except checkbox (a single inline row:
  glyph + label, like a real `<input type=checkbox>`) and number range
  (a slider track, filled portion, and thumb instead of a text box --
  visually distinct from a plain number field). `FormFieldRowHeight`
  (`model/formfields.go`) is a fourth `ImageRowHeight`-style row-height
  dispatch site, needed in all four places this codebase's own
  per-`BlockKind` row-height math is independently duplicated
  (`layout.go`'s `layoutDocument`, `main.gox`'s `redrawImpl`,
  `rendering.go`'s `drawBlockDecorations`, and `model.RowHeightAt`).

  **Fill mode** (`ed.formFillMode`, a plain independent toggle from
  `ed.viewMode` -- see `formfields.go`'s own top doc comment for why a
  View-mode share-link recipient can still fill out a form without
  being able to edit the surrounding document) is a new toolbar
  toggle button; while on, a left-click on a `BlockFormField` line's
  own row (`wire`'s `OnMouseDown`, gated the same "char-index
  `HitTest` then `Kind` check" way `canvascontextmenu.go`'s own
  image/table detection already works, no rect-based hit test needed)
  fills it in instead of placing the text cursor there: checkbox
  toggles and select cycles to its next option immediately on click,
  while text/number/number-range prompt for a new value
  (`Window.Prompt`, the same complexity-avoidance trade Insert Link's
  own label/href dialog and the page-size Custom prompt already take
  over real in-place canvas text editing or a drag-driven slider
  thumb). A cancelled/blank prompt leaves the field's own prior value
  untouched -- tag.go's own `openBlockTagPrompt` precedent, since a
  filled-in form value is exactly the kind of real data silently
  wiping would be destructive to (unlike task #157's own
  `saveNamedVersion`, which always saves regardless of what the prompt
  returns -- an unlabeled version isn't destructive the same way). A
  number/number-range value outside `[FormFieldMin, FormFieldMax]`
  clamps rather than rejects, matching how a real `<input type=number
  min max>`/`type=range` already clamps in a browser.

  A form field has no dedicated `export.BlockKind` -- there's no
  meaningful "interactive widget" concept in a static Markdown/HTML/
  RTF/EPUB/PDF/DOCX export, so `exportBlockKind` maps `BlockFormField`
  to `export.Paragraph` and `FormFieldExportText` renders its current
  state as one plain text line (`"Label: value"`, or a Unicode
  checkbox glyph plus label) that every existing Exporter already
  knows how to render as an ordinary paragraph, with no changes to
  `editor/export` itself needed.

  **Still open:** no drag-to-set-the-slider (number range's own value
  only ever changes via the same prompt every other kind uses, not by
  dragging its own thumb), no in-place typing (every value entry goes
  through `Window.Prompt`, not real canvas text input), and no
  required-field validation (an unfilled form saves/exports exactly
  as-is, the same way an empty document does) -- all documented v1
  scope cuts, not oversights.

  Verified by native tests in `model/formfields_test.go`
  (`TestFormFieldTypeStringAndParseRoundTrip`,
  `TestInsertFormFieldConvertsAnEmptyParagraphInPlace`,
  `TestInsertFormFieldSplitsANonEmptyLineAroundTheField`,
  `TestInsertFormFieldRejectsAnEmptyLabel`,
  `TestFormFieldRowHeightIsSmallerForCheckboxThanEveryOtherKind`,
  `TestSetFormFieldValueOnText`,
  `TestSetFormFieldValueOnNumberClampsToBounds`,
  `TestSetFormFieldValueOnSelectRequiresAKnownOption`,
  `TestSetFormFieldValueOnWrongLineOrKindFails`,
  `TestToggleFormFieldChecked`,
  `TestCycleFormFieldOptionWrapsAndStartsAtTheFirst`,
  `TestCycleFormFieldOptionRejectsNoOptionsOrWrongKind`,
  `TestFormFieldExportText`), and new `verify_formfields.ts` e2e
  coverage driving the Insert dialog's own type-dependent property
  visibility and a full insert/fill/read-back cycle for every field
  kind through the real toolbar, panel, and canvas clicks.

- **Digital signatures (task #98).** **Done, v1**, for the "web-
  standard signing path" half of this task's own ROADMAP entry --
  "regional signature systems reached through the plugin API" (that
  entry's own second half) stays exactly where the entry always
  scoped it, the plugin API (task #71), not attempted here, since
  those vary too much by jurisdiction to bake into the core app.
  `model/signing.go` is a real cryptographic signature over a
  document's own content (ECDSA P-256/SHA-256, Go's standard
  `crypto/ecdsa`) rather than a drawn/typed signature widget inserted
  into the document (that's closer to a form field, task #95's own
  scope) -- pure, portable Go code that compiles identically for a
  native unit test and for `GOOS=js GOARCH=wasm`, with no browser
  SubtleCrypto interop needed at all. `Document.Signatures []Signature`
  is document-level, not anchored to any block/text range (signing is
  an act over the *whole document's* content at a point in time, the
  same flat-slice posture Comments/Tags already take), letting
  multiple people each sign the same document -- a real multi-party
  contract's own shape.

  `SignDocument` hashes a `serializedDocument` snapshot with its own
  `Signatures` field cleared first (so a document's own accumulated
  signatures never feed back into what each one covers) and signs that
  hash; the resulting `Signature.PublicKey` (x509 PKIX DER, base64)
  travels inside the document itself, so anyone who opens it --not
  just the original signer -- can call `VerifySignature`, which always
  *re-hashes the document's current content* rather than trusting the
  stored `ContentHash`, so any edit made after signing is caught by
  the cryptographic check itself. `editor/signing.go` generates this
  browser's own signing key once and persists it in LocalStorage
  (`"ondesign-signing-key"`, the same "this browser's own identity"
  footing `authTokenStorageKey` already takes for a session token) --
  entirely separate from a saved document's own embedded public key,
  and unrelated to task #141's own OIDC sign-in (`SignerName` is free
  text, only *defaulted* from a signed-in user's own display name via
  `commentAuthorName`).

  A new "Signatures…" File menu item opens `#signing-panel`
  (`ui/signingpanel.gox`, modeled on `VersionPanel`'s own shape): the
  document's current content fingerprint, a "Sign Document" button
  (prompting for a signer name -- an empty/cancelled prompt aborts the
  whole action outright, unlike a version's own optional label or a
  form field's "leave the prior value alone" precedent, since there's
  no prior value here to preserve and a signature with no identified
  signer would be actively misleading), and a list of every signature
  with a live Verified/Tampered status (re-verified on every render,
  not a cached flag) plus a Remove action. `#doc-state`'s new
  `signatures=` field (`"N/valid"`/`"N/invalid"`, or `""` for an
  unsigned document) is the e2e hook for all of this, since a
  signature's own validity isn't something canvas pixels alone can
  confirm.

  **Still open:** no export integration (a signed document's own
  PDF/DOCX/etc. export carries no visible "signed by" mark or
  signature block -- exporting was judged a separate, meaningfully
  larger problem than verifying inside the app itself, not attempted
  here) and no way to *import* someone else's signing key across
  browsers/devices (today's key is generated once per browser and
  never leaves it, so the same person signing from two different
  browsers gets two different, independently-valid identities rather
  than one portable one) -- both natural follow-on work, not required
  for v1.

  Verified by native tests in `model/signing_test.go`
  (`TestSigningKeyEncodeDecodeRoundTrip`,
  `TestDecodeSigningKeyRejectsGarbage`,
  `TestSignDocumentAndVerifySignature`,
  `TestVerifySignatureDetectsTampering`,
  `TestVerifySignatureRejectsAWrongKey`,
  `TestVerifySignatureRejectsMalformedFieldsWithoutError`,
  `TestSignDocumentTwiceAllowsMultipleSigners`, `TestRemoveSignature`,
  `TestHashDocumentContentIsStableAndChangesWithContent`), and new
  `verify_signing.ts` e2e coverage driving a full sign/tamper-detect/
  remove cycle through the real File menu, panel, and browser prompt/
  confirm dialogs.

- **Insert formula (task #99).** **Done, v1.** A new `BlockFormula`
  content kind for math-expression lines -- real, editable text
  content, the same "just another simple-formatted-line kind" shape
  `BlockCode` already has, not an empty-line-plus-widget the way
  `BlockImage`/`BlockFormField` are. There's no math-typesetting
  engine anywhere in this codebase (or a portable Go one to reach
  for), so a formula's own "layout" is just its raw expression text
  rendered in a visually distinct style -- italic serif
  (`FontFor`'s new `BlockFormula` case) on a light-lavender tinted
  background (`rendering.go`'s `drawBlockDecorations`, mirroring
  `BlockCode`'s own light-gray fill) -- the same honest degradation
  `ColumnBreak`'s own static export already takes rather than
  attempting real 2D glyph layout (fractions/exponents/radicals) this
  codebase has no engine for.

  Two ways in, both converting the cursor's *current* line in place
  (no split, no trailing paragraph added, since a formula needs more
  typing right there, unlike an image/table/form field's own inserted-
  then-move-past shape): typing `"$$ "` at the start of a line
  (`markdownShortcut`'s new `"$$"` entry, `model/blocks.go`) --
  Notion/Pandoc's own convention for this -- or a new "Insert Formula"
  toolbar button (`InsertFormula`, `editor/formula.go`). No dialog
  needed for either: a formula has no properties to collect, the same
  "no panel" shape converting to a code block already has.

  No dedicated `export.BlockKind` either -- `exportBlockKind` maps
  `BlockFormula` to `export.Code`, the same honest "render the raw
  text verbatim/monospace" equivalent a code block already gets,
  needing no changes to `editor/export` itself.

  Verified by native tests in `model/formula_test.go`
  (`TestMarkdownShortcutDollarDollarConvertsToFormula`,
  `TestMarkdownShortcutDollarDollarDoesNotFireMidLine`,
  `TestInsertFormulaConvertsTheCursorsCurrentLine`,
  `TestInsertFormulaIsANoOpOnATableCell`,
  `TestBlockFormulaStringAndParseRoundTrip`,
  `TestFontForBlockFormulaIsItalicSerif`), and new `verify_editing.ts`
  e2e coverage for both the `"$$ "` shortcut and the toolbar button.

- **Guard buttons against rapid/concurrent double-fire (task #164).**
  **Done.** The audit this item started from (see this file's own
  history) split "what if the user mashes buttons" into two genuinely
  different problems; both are closed now.

  Category 1 -- buttons that kick off real async work with nothing
  guarding a second click -- gets a new shared, keyed re-entrancy
  guard (`guard.go`'s `tryBeginAsync(key)`/`endAsync(key)`,
  generalizing `langpack.go`'s single-purpose
  `ed.spellLanguageLoading` bool to every other call site the audit
  named without each needing its own dedicated field): a second call
  under the same key while the first is still in flight is silently
  ignored (`tryBeginAsync` returns `false`, and the caller returns
  immediately) rather than racing it -- "whichever response resolves
  last silently wins" is exactly the failure mode this closes off.
  Wired into `clipboard.go`'s `translateSelection` (key
  `"translate"`), `documentmanager.go`'s `openDocument`
  (`"doc-open"`), `duplicateDocument` (`"doc-duplicate"`, both its
  live-document and other-document branches share one key),
  `editDocumentTags` (`"doc-tags"`, only its other-document branch --
  the live-document branch is already safe by construction, since a
  blocking `Window.Prompt` call makes a second click impossible while
  it's showing), `deleteDocument` (`"doc-delete"`, after the
  confirmation prompt), `identity.go`'s `openAccountPanel`
  (`"account-refresh"`) and `signOut` (`"account-signout"`, only its
  fire-and-forget logout request -- local state already clears
  synchronously), and `fontpicker.go`'s `loadFonts` (`"load-fonts"`,
  added defensively per the audit's own naming even though it's not
  reachable from any button today).

  Category 2 -- the non-modal Link (`link.go`) and Insert Table
  (`table.go`) panels reading whichever selection/cursor is *current*
  when finally confirmed, not the one live when the panel opened --
  gets a capture-at-open/restore-at-commit fix, the same pattern
  `findreplace.go`'s existing `toggleFindScope` already established
  for its own "search within selection" toggle
  (`ed.findScopeLo`/`findScopeHi`). `openLinkPanel` now captures the
  selection into `ed.linkPanelLo`/`linkPanelHi`; `openTablePanel`
  captures the cursor into `ed.tablePanelCursor`. Each panel's own
  `commitXPanel` restores that captured value onto
  `ed.doc.Cursor`/`Anchor` (clamped to `[0, ed.doc.Len()]` via a new
  `guard.go` helper, `clampInt`, in case the document shrank while the
  panel sat open) immediately before calling `InsertLink`/
  `InsertTable`, since those `model` methods always act on whatever
  the *current* cursor/selection is. Clicking a different formatting
  target on the still-clickable canvas underneath while either panel
  sits open no longer moves where the eventual insert lands.

  Ordinary single-shot handlers (Bold, alignment, column count, and
  the rest of the toolbar) needed no guard, per the audit's own
  reasoning: with no goroutine spawned and no prompt/panel wait
  inside them, JS's own single-threaded event loop already makes two
  clicks impossible to interleave.

  Both categories are wasm-only code (`guard.go`, like every file it
  touches, carries the `js && wasm` build tag) with no native-test
  entry point of their own, so verification is new `verify_guard.ts`
  e2e coverage instead: the Link panel's own label-prefill and
  capture-at-open/restore-at-commit behavior (selecting "Hello",
  opening the panel, clicking into an unrelated later line while it
  stays open, confirming the link lands on the originally-selected
  text and nowhere else); the same capture-at-open contract for
  Insert Table, proven through the resulting block order rather than
  exact cursor offset, since `InsertTable` keys off which *line* the
  captured cursor sits on; and `tryBeginAsync`/`endAsync` itself,
  proven against `duplicateDocument` by firing its Duplicate button's
  own JS click listener twice back-to-back (bypassing the context
  menu's normal close-on-click, which would otherwise make a second
  real UI click impossible) against the IndexedDB storage backend --
  the default LocalStorage backend's `Save` call is synchronous with
  no channel/`Await` for the goroutine to ever suspend on, so it runs
  to full completion (including `endAsync`) before a second,
  separately-dispatched call could ever race it, leaving nothing for
  the guard to actually reject; IndexedDB's genuinely asynchronous
  `onsuccess` completion reproduces the real overlap window the guard
  exists for. Confirms exactly one duplicate from the two overlapping
  calls, and that the guard releases afterward (a later, genuinely
  separate Duplicate still works).

- **Index and table of contents (task #87).** **Done.** The ROADMAP's
  own long-standing distinction -- the document outline/navigator
  (task #110) is editor chrome, not real document content, so a real,
  inserted table of contents remained its own gap -- is closed by two
  new, deliberately one-shot generators: `model.GenerateTableOfContents`
  (`model/toc.go`) formats `Document.Outline()`'s own heading list into
  a static block of leader-dotted "label ... page" lines, 2-space-
  indented per level beyond the first; `model.GenerateIndex`
  (`model/indexmarks.go`) formats every marked `IndexMark` into an
  alphabetized (case-insensitively grouped, deduped-and-sorted-by-page)
  back-of-book listing. Neither is a live-updating field -- like
  Word's own un-updated TOC, or this app's own BlockFormula ("no real
  math typesetting"), each reflects the document exactly as it stood
  the moment its own File menu item ran, and doesn't reflow on later
  edits; re-running the same command replaces it with a fresh one.

  Both are pure functions taking a `pageOf(pos int) int` callback
  rather than computing page numbers themselves, so neither needs a
  real layout pass (or any js/wasm dependency) to unit test -- the
  wasm-only halves (`toc.go`/`indexmarks.go`) supply the real one,
  `charPage`, backed by `layoutDocument`'s own
  `Layout.Chars[pos].Page` (already computed, per character, for every
  other page-aware feature -- page-number footers, `pagesSpanning`, and
  so on -- to read).

  `IndexMark` (`Term` plus the position it was marked at) is a plain
  `document.IndexMarks` slice entry -- a raw position, not a per-
  character anchor the way `Comment`'s own `CommentID` is
  (`charFormat.CommentID`'s own doc comment): an index entry has no
  highlighted range of its own to keep in sync as text is edited
  elsewhere, so a per-character field would buy nothing a plain `Pos`
  doesn't already give more simply. The honestly-documented tradeoff
  (`IndexMark`'s own doc comment) is the same one a printed book's own
  index already has against a later reprint's changed pagination: a
  mark's own page number can go stale until Insert Index is re-run.
  Marking is the canvas context menu's own new "Mark for Index…" item
  (gated Edit-mode-and-has-a-selection, the same as Add Comment),
  prompting for the term (prefilled with the selection) via a real
  `Window.Prompt`.

  Both generators are new File menu items -- Insert Table of Contents,
  Insert Index -- inserted via `Document.InsertPlain` (embedded `\n`s
  become real paragraph blocks, the same mechanism a plain multi-line
  paste already relies on).

  Verified by native tests (`model/toc_test.go`, `model/indexmarks_test.go`,
  plus an `IndexMarks` round-trip case in `model/document_test.go`) and
  new `verify_toc.ts` e2e coverage: a two-heading document's own
  generated TOC (indentation, leader dots, page numbers), and a full
  Mark for Index → Insert Index cycle through the real context menu
  and its `Window.Prompt` dialog.

- **Enhancement: style-driven outline/TOC levels, so adding or
  removing a style rebuilds what the outline panel and Table of
  Contents include (task #87/#110 follow-on).** **Done.** Both
  `Document.Outline()` (the outline navigator's own data source, which
  `GenerateTableOfContents` formats -- see the entry above) and the
  outline navigator panel used to decide "is this block a heading"
  purely from `BlockKind`: a hardcoded three-way switch on
  `BlockHeading1/2/3`, with no way to add a fourth level or to have any
  say over which styles counted at all, and completely blind to the
  document's own style sheet -- `builtinStyles` already shipped
  "Heading 4" through "Heading 6" (task #46), but a block styled that
  way (`Kind` staying `BlockParagraph`, `StyleName` carrying the rest --
  see `styles.go`'s own doc comment on why `Kind` and `Style` are
  deliberately separate) was invisible to both features.

  Fixed at the root: a new `Style.OutlineLevel int` field (0, the zero
  value, means "not a heading, don't list it"; 1-6 means "list it at
  this level") that `Document.Outline()` now reads via
  `StyleForBlock(li).OutlineLevel` instead of switching on `Kind` at
  all. `builtinStyles`' own "Heading 1" through "Heading 6" ship with
  `OutlineLevel` 1 through 6 (everything else -- Normal, Title,
  Subtitle, Link -- stays 0, so a document that's never touched a
  style editor renders/outlines identically to before this field
  existed); a document that already has `Kind: BlockHeading1/2/3`
  blocks with no explicit `StyleName` keeps resolving through
  `DefaultStyleNameForKind` to "Heading 1/2/3" exactly as before, so
  every existing document's own outline/TOC is unchanged. Since
  `builtinStyles` is compiled-in, not serialized per-document, this
  needed no migration or backfill step for existing saved documents at
  all -- the new field simply exists the next time `ResolveStyle` reads
  through to the built-in table.

  What's actually new: **any** style, built-in or wholly custom, can
  now be assigned an Outline level via the Style Editor (a new
  "Outline level" `<select>` field, None through Level 6, wired
  alongside the existing Bold/Italic/Underline checkboxes in
  `styleeditor.go`/`ui/styleeditorpanel.gox`) -- so a user can, say,
  create a "Section Heading" style for a plain paragraph and have it
  build the outline/TOC exactly like "Heading 2" would, or set an
  existing style's own level back to None to stop it from being
  listed. Because detection is entirely style-driven, this happens on
  the *next* Outline()/TOC run automatically -- adding or removing a
  style's own Outline level is the whole mechanism, not a separate
  "which styles build the outline" list to keep in sync by hand. The
  outline panel's own `outline-level-N` CSS class (already generic,
  `itoa(e.Level)`) needed only two new stylesheet rules
  (`.outline-level-4/5/6` in `index.html`) to extend its existing
  bold/indent/font-size-by-level look through the newly-reachable
  levels; `GenerateTableOfContents`'s own indentation
  (`strings.Repeat("  ", e.Level-1)`) was already level-agnostic and
  needed no change at all.

  Verified: `model/outline_test.go` gained coverage for a Heading-5-
  styled paragraph (Kind staying `BlockParagraph`) showing up correctly,
  and for the literal add/remove scenario -- a custom style starts
  invisible to `Outline()`, becomes visible once given an `OutlineLevel`,
  and disappears again once it's cleared, all without touching the
  block itself; `model/styles_test.go` gained a guard that every
  built-in "Heading N" carries `OutlineLevel: N` and every non-heading
  built-in stays at 0. New `e2e/verify_toc.ts` coverage drives the
  real Style Editor end to end: create a custom style, assign it
  Outline level 2, apply it to a paragraph, confirm both the outline
  panel (right CSS class) and a freshly generated TOC (correct
  indentation) include it, then clear the style's own level back to
  None and confirm both the outline panel (back to its own empty
  state) and a re-run TOC (a no-op, matching `insertTableOfContents`'s
  own documented behavior for zero headings) stop including it.

  Caught and fixed along the way, unrelated to this feature but found
  while regenerating `editor/ui/*.gox.go`: an earlier session's own
  `js.Func`-leak fix (`releaseJSFuncs` and the dozen-plus
  `docManagerCardFuncs`-shaped tracking fields on `editor`) had been
  hand-edited directly into the *generated* `main.gox.go` instead of
  its real source, `main.gox` -- invisible until something else
  triggered a regeneration (`go run ./cmd/goxc`, needed here for the
  new Style Editor field), which silently wiped all of it back out
  since goxc always fully regenerates its own output from source.
  Ported the entire lost block over to `main.gox` verbatim; confirmed
  the regenerated `main.gox.go` now matches the previously-committed
  version byte-for-byte (`git diff` empty) and every other
  already-regenerated `.gox.go` file was untouched by this pass
  (`git diff --stat` showed only this change's own new
  `style-editor-outlinelevel` field in `styleeditorpanel.gox.go`) --
  a reminder that hand-editing must always target `.gox` sources, never
  their own generated `.go` output.

  A second, real bug caught by the full e2e suite (`verify_editing.ts`'s
  own pre-existing "heading picker" check, unrelated to this feature's
  own new tests) rather than in review: `TryMarkdownShortcut`
  (`model/blocks.go`) converts a line's `Kind` (e.g. "# " → 
  `BlockHeading1`) but never touched its `StyleName` -- harmless before
  this change, since `Outline()` read `Kind` directly, but now a real
  correctness bug: `StyleForBlock`'s own "an explicit `StyleName`
  always wins over `Kind`'s default" rule (`styles.go`) means a line
  that happened to already carry an explicit `StyleName` (even
  `"Normal"`, written literally by an earlier `SetBlockStyle` call
  rather than left `""`) silently kept resolving to that stale style
  after a Markdown shortcut converted its `Kind` -- so a freshly-typed
  "# " heading could still look and outline-detect as whatever style
  was already sitting on that exact line, the shortcut's own visual and
  structural intent silently defeated. Root-caused via a native
  reproduction (`d.TryMarkdownShortcut` after manually setting
  `StyleName`, confirming the resolved style stayed stale) once a
  bisected, instrumented e2e repro (a `println`-based scratch build,
  discarded once done) narrowed it down to exactly the
  `TryMarkdownShortcut` call site. Fixed by clearing `StyleName` back
  to `""` in both of `TryMarkdownShortcut`'s own branches (the
  backtick-triggered code-block path and the prefix-map-triggered
  heading/bullet/quote/etc. path) whenever it actually converts a
  line's `Kind` -- so a shortcut-created block always resolves through
  its own new `Kind`'s `DefaultStyleNameForKind`, the same as a freshly
  created line already would. New
  `TestMarkdownShortcutClearsAStaleExplicitStyleName`
  (`model/document_test.go`) covers both branches directly. This is a
  real, independently-valid fix regardless of the `OutlineLevel` work
  above -- before it, a block converted this way could visually look
  like whatever its stale style was (wrong font size/weight), a latent
  bug this session's own style-driven Outline() change happened to
  surface via a failing outline-count assertion, not one it introduced.

- **Accessibility / screen reader support (task #88).** **Done, v1.**
  Closes this app's own longest-standing "no screen-reader story at
  all today" gap: a canvas-rendered document has no DOM text of its
  own for assistive technology to read (see `index.html`'s own intro
  text -- "there is no contenteditable or `<textarea>` anywhere").

  A new, dedicated `aria-live="polite"` region (`#a11y-live`,
  visually-hidden the same way `#editor-hidden-input` already is)
  gets kept in sync, once per redraw, with a new pure function,
  `model.Document.DescribeCursorContext` (`model/a11y.go`): the full
  text of the block the (collapsed) cursor sits in -- the same "hear
  the paragraph you're editing" contract typing into an ordinary
  `<textarea>` already gives for free -- or, with a real selection, a
  short "N characters selected: `<text>`" summary, so committing
  Bold/Italic/a Link/etc. to a selection is intelligible without
  requiring sighted confirmation of what was acted on. Deliberately a
  *separate* element from `#editor-hidden-input`, not a reuse of it:
  that input's own "input" event listener (`main.gox`) treats any
  non-empty value as freshly-typed content to insert into the
  document and immediately clears it -- writing an announcement into
  its value would corrupt the document instead of merely announcing
  it. The wasm-only half (`a11y.go`) is a thin `updateA11yLive`,
  called from `redrawImpl` alongside `updateDebugState`/
  `updateToolbarState`/`updateWordCount`, that no-ops when the text
  hasn't actually changed (`ed.a11yLastAnnounced`) so an ordinary
  repaint (scrolling, zooming, a formatting toggle that touched
  neither the text nor the cursor's own line/selection) doesn't
  re-trigger a screen reader's own announcement of content it already
  read.

  Alongside the live region, a toolbar-wide static-markup pass:
  `#toolbar` itself now carries `role="toolbar"` plus a real
  `aria-label`; `#editor-hidden-input` carries `role="textbox"`/
  `aria-multiline="true"`/a real `aria-label` instead of being an
  unlabeled plain `<input>`; and `ui/toolbar.gox`'s own `iconBtn`/
  `iconBtnNode` helpers -- shared by essentially every toolbar/panel
  button in the app -- now set `aria-label` from the same string
  already passed as `title` whenever one exists, rather than leaving
  an icon-only button's accessible name resting on `title` alone
  (inconsistently honored as an accessible-name source across screen
  readers, unlike a real `aria-label`). One centralized change,
  applied everywhere those helpers are already used.

  **Still open:** this is a v1, not a full WCAG pass -- keyboard-only
  navigation of the canvas itself (moving the cursor without a mouse
  already works via arrow keys/Home/End/etc., but there's no "skip to
  toolbar"/focus-trap story for panels yet), and richer live
  announcements for non-text state changes (a toggled Bold/column
  count/table structure change) beyond what `DescribeCursorContext`
  already covers, are both natural follow-on work.

  Verified by native tests (`model/a11y_test.go`) and new
  `verify_a11y.ts` e2e coverage: the static role/aria-label markup,
  and `#a11y-live` actually announcing a typed line, a selection's own
  length summary, and the collapse back to plain-line announcement,
  live.

- **Print/print-preview styling (task #93).** **Done.** A new File
  menu item, Print…, opens the current document as a real PDF in a
  new tab -- reusing `export/pdf.go`'s own already-correct pipeline
  (real page geometry and fonts, no browser rendering involved) rather
  than the `@media print`/`window.print()` route this item's own
  original ROADMAP framing considered: a `<canvas>` prints at whatever
  resolution/pagination it happens to be rendered at on screen, not a
  real page size, so aiming `window.print()` at this app's own canvas
  would print however the current zoom/scroll happened to look, not
  the document. The browser's own PDF viewer supplies both the print
  button (Ctrl/Cmd+P against it goes straight to the OS print dialog,
  already correctly paginated) and the preview itself, so neither
  needed building separately.

  `print.go`'s own `printDocument` deliberately doesn't revoke the
  object URL the way `downloadFile`/`downloadBinaryFile` do
  immediately after their own `<a download>` click: those have already
  captured the bytes into a completed download by the time they
  revoke, but a PDF viewer tab keeps reading from this URL for as long
  as it stays open -- the browser reclaims it itself once that tab
  closes or navigates away.

  Verified by new `verify_print.ts` e2e coverage: `window.open` is
  stubbed to capture the URL (the same technique
  `verify_canvascontextmenu.ts`'s own Open Link case already uses,
  rather than letting headless Chromium try to spawn a real popup
  tab), confirming it's a `blob:` object URL whose own bytes really do
  start with the `%PDF-` magic bytes.

- **Spell/grammar check v2: language detection, local LLM backend,
  inline squiggle UX, dedicated panel (task #160).** **Done** -- all
  four pieces the "Further spell/grammar work sketched out" section
  above used to describe as not-started.

  **Automatic language detection** (`model/langdetect.go`, no build
  tag) is a deliberately scoped-down alternative to the section
  above's original `lingua-go` suggestion: rather than a general-
  purpose n-gram classifier, `DetectLanguage` only distinguishes among
  the four languages `model.AvailableLanguages` already ships
  dictionaries for (en/es/fr/de), each via its own ~19 highest-
  frequency stopwords, requiring at least 12 sample words and at least
  3 stopword matches with no tie before returning a language at all --
  short or ambiguous text just reports `ok=false` rather than
  guessing. Wired up as a `document.go`-level, on-load check exactly
  as the sketch called for (`langdetect.go`'s wasm-only
  `checkLanguageMismatch`, called from `openDocument`'s own success
  path), not a per-keystroke one: detecting a mismatch against
  `appConfig.SpellCheckLanguage` prompts with `browser.Window().Confirm`
  (the same "ask before acting" pattern `deleteDocument`'s own
  destructive-action confirm already uses) rather than silently
  switching, and only then updates the language, downloads its
  dictionary if needed, and refreshes the spell-check status.

  **A local LLM as a real grammar backend** builds on top of task
  #164's own `scripts/start-ollama.sh` (already **Done** as of that
  entry) with the actual client-side integration this section
  described as still open: `AppConfig` gained `GrammarBackendURL`/
  `GrammarBackendModel` (empty URL is the off default, mirroring
  `TranslateBackendURL`'s own opt-in shape), two new Settings-panel
  fields, and a new `editor/grammarllm` subpackage split the same way
  task #148/#149's own subpackage extractions were: `grammarllm.go`
  (no build tag) parses Ollama's `/api/generate` response -- extracted
  from the model's own possibly-noisy wrapper text by locating the
  outermost `[...]` via `strings.IndexByte`/`LastIndexByte` rather
  than requiring the whole response to already be valid JSON -- into
  `[]Issue`, independently unit-tested against synthetic noisy/
  malformed/out-of-range responses with no real Ollama server needed;
  `fetch.go` (`js && wasm`) is the thin `browser.FetchOpts` POST
  itself. `grammarcheck.go`'s `grammarIssues` now merges the LLM's own
  issues into the same three offline rules' output once a check
  resolves, debounced 2000ms after the text last changed
  (`scheduleGrammarLLMCheck`, mirroring `save()`'s own autosave
  debounce timer fields, just a longer delay since an LLM call is far
  slower than a local write) and guarded against overlap via task
  #164's own `tryBeginAsync`/`endAsync`. A result is dropped rather
  than applied if the document's text has moved on by the time it
  resolves (`ed.grammarLLMIssuesText == text`, checked both when the
  goroutine stores its result and when `grammarIssues` reads it back)
  so a slow, now-stale LLM response can never clobber a newer edit.

  **Inline squiggle interaction** (`spellgrammarinline.go`) adds the
  hover tooltip and Tab-to-fix this section asked for, as a third
  `OnMouseMove` check alongside the existing Link/Comment preview
  overlays (`showSpellGrammarPreview`/`hideSpellGrammarPreview`,
  sharing `#link-preview`/`#comment-preview`'s own CSS rule under a
  new `#spellgrammar-preview` id) and a new case in `OnKeyDown`'s own
  Tab chain, slotted in right after `tryAutocomplete` exactly as this
  section's own precedence discussion called for (`trySpellGrammarFix`).
  Deliberately *not* attempted, each explained in the file's own doc
  comment: a plain click anywhere on a flagged span silently applying
  its top suggestion (a real behavior change to what an ordinary click
  does today, with no visible affordance) and showing the tooltip when
  the cursor lands on a flagged span via keyboard navigation rather
  than the mouse (would need a document-position-to-client-coordinates
  conversion nothing in this codebase does today; `canvasLocal` only
  goes the other way).

  **A dedicated spelling/grammar panel** (`spellgrammarpanel.go`,
  `ui/spellgrammarpanel.gox`) mirrors `comment.go`'s own filter-tab/
  render-from-scratch shape (task #137) closely: a single scrollable
  `#spellgrammar-list`, three filter tabs (All/Spelling/Grammar) atop
  it, each entry click-to-jump-to (moves the cursor, closes the panel)
  plus its own inline Fix button, opened from a new toolbar button
  reusing the `spellcheck` icon already in the Material Symbols
  subset. One bug caught by the new e2e coverage below and fixed
  before landing: the Fix button was gated on `suggestion != ""`,
  which is correct for a spelling entry (no dictionary candidate found
  at all) but wrong for a grammar entry -- `repeatedWordIssues`'
  own empty `Suggestion` (`model/grammar.go`) means "delete the
  flagged span", the exact case `describeGrammarFix`'s context-menu
  equivalent already spells out as "nothing (removes the repeated
  text)" rather than "no fix available". `spellGrammarEntry` now
  carries its own explicit `hasFix` bool (always true for a grammar
  entry, `suggestion != ""` for a spelling one) instead of overloading
  an empty string with two different meanings.

  Verified by native tests (`model/langdetect_test.go`,
  `model/config_test.go`, `grammarllm/grammarllm_test.go`) and new
  `verify_spellgrammarv2.ts` e2e coverage across all four pieces:
  opening a saved Spanish document through the document manager
  prompts to switch languages and really does on accept; the panel
  lists both a misspelled word and a repeated-word grammar issue,
  filters correctly, and its Fix buttons actually fix (including the
  empty-suggestion grammar case above); click-to-jump moves the
  cursor to the right offset; the hover tooltip shows the right
  suggestion; Tab applies it. The local-LLM backend itself isn't
  covered end to end there -- no real Ollama server is available in
  the sandboxed test environment -- so `grammarllm`'s own request/
  response parsing is what carries that coverage natively instead.

- **Document templates (task #94).** **Done, v1.** A fixed, curated
  set of four built-in starting points -- Meeting Notes, Resume,
  Business Letter, Project Report -- an otherwise-blank new document
  can be pre-filled from instead of starting from one empty paragraph.
  `model/templates.go` (no build tag) is the pure data + logic half:
  `Template`/`TemplateLine` (a line's own `BlockKind`/`Level`/starting
  text, mirroring `BlockMeta`'s own fields), `BuiltinTemplates`, and
  `ApplyTemplate(d *Document, t Template)`, which fills an otherwise-
  fresh document (`NewDocumentWithReplica`'s own single empty
  paragraph) by joining every line's text with `"\n"` into one
  `Insert` call -- growing `Blocks` to exactly `len(t.Lines)` entries
  the same way any newline-containing insert already does -- then
  overwriting each new block's `Kind`/`Level` to match, in order.
  Deliberately the fixed built-in set only, not a whole templates
  subsystem: no user-authored/saved templates, and no "save the
  current document as a template" yet either -- the same "ship a
  curated list, not a whole subsystem" scope cut task #73's default
  bullet symbol and task #105's bundled dictionaries already took.

  On the browser side, `templates.go` (`js && wasm`) is the thin
  wiring: a new File menu item, "New from Template…"
  (`file-menu-templates`, `dashboard_customize` added to index.html's
  own curated Material Symbols subset), opens `#templates-panel`
  (`ui/templatespanel.gox`) -- one card per `model.BuiltinTemplates`
  entry, its own `.template-item`/`-label`/`-meta`/`-actions` classes
  sharing CSS declarations with `VersionPanel`'s own `.version-item`
  family (`index.html`, combined selectors) rather than duplicating
  the rules, since a template card is the same "title, one line of
  detail, an action button" shape a saved version already is -- but
  deliberately *not* the literal same class names. That was the first
  attempt, and the new `verify_templates.ts` e2e coverage below caught
  the bug it created before landing: `verify_versions.ts`'s own
  version-count assertion locates saved versions via an unscoped
  `page.locator('.version-item')`, so a shared class silently inflated
  that count by however many template cards also happened to be in
  the DOM (the templates panel renders its static list once at boot,
  regardless of which panel is open) -- a real cross-feature test
  collision, not a flaky one, since it failed the same way in
  isolation. `newDocumentFromTemplate` mirrors `newDocumentFromManager`'s
  own flush-current/fresh-ID-and-replica/save-immediately shape
  exactly, just calling `model.ApplyTemplate` instead of leaving the new
  document's single default paragraph alone, then resetting the
  cursor to position 0 -- the natural place to start filling a
  template in, rather than `ApplyTemplate`'s own default of leaving it
  at the end of the inserted text.

  Verified by native tests (`model/templates_test.go`: every built-in
  template's own block count/kinds round-trip through `ApplyTemplate`
  correctly, an unknown ID looks up as not-found) and new
  `verify_templates.ts` e2e coverage: the panel lists all four
  templates by name, and picking Meeting Notes starts a new document
  whose text and block-kind sequence (`heading1`, ..., `heading2`,
  `bullet`, ...) match that template exactly, cursor reset to the top.

- **Internationalization v1: script-aware cursor movement (task
  #134).** **Done, v1** -- see ROADMAP.md's own updated entry for the
  larger rendering-engine work (real Arabic/Hebrew shaping, a
  paragraph-level RTL mode, Thai/Devanagari glyph reordering, word-wrap
  not splitting a cluster across rows) still open beyond this slice.

  CJK, Korean, Cyrillic, and Greek needed no code change at all --
  confirmed, not assumed, by new e2e coverage typing a mix of all four
  and reading the exact text back through `#doc-state`: each of their
  own codepoints is already an independently-positioned glyph the
  existing per-character `layoutDocument`/`redrawImpl` model measures,
  wraps, and draws correctly, and the canvas's own generic
  `sans-serif` font family already triggers the browser's normal
  per-script system-font fallback -- there was nothing here to fix,
  only to verify.

  The genuinely new piece is `model/graphemes.go` (no build tag):
  `IsCombiningMark` classifies a rune as Unicode
  Nonspacing_Mark/Spacing_Combining_Mark/Enclosing_Mark (Thai vowel/
  tone signs, Devanagari vowel signs, Hebrew niqqud, Arabic harakat --
  Go's own `unicode` package tables, no new dependency), and
  `NextGraphemeBoundary`/`PrevGraphemeBoundary` step a whole base
  character plus every combining mark stacked on it as one atomic
  unit, mirroring `WordBoundaryForward`/`WordBoundaryBackward`'s own
  shape exactly. `main.gox`'s plain (non-Ctrl) ArrowLeft/ArrowRight
  case now calls these instead of a flat `pos ± 1`, so the cursor can
  no longer land in the middle of a Thai consonant-plus-marks cluster
  the way a naive per-codepoint step would -- this matters specifically
  for Thai (which has no precomposed forms the way Vietnamese's
  Latin-plus-diacritic letters usually do, so a base consonant and its
  vowel/tone marks are always separate codepoints) and Devanagari/
  Hebrew/Arabic diacritics. `isWordChar` (`linewise.go`) now also
  counts a combining mark as part of its word, so Ctrl+Left/Right word
  jumps get the same one-atomic-cluster treatment rather than stopping
  mid-cluster. Backspace/Delete are deliberately left alone -- removing
  one combining mark at a time (the existing per-codepoint behavior) is
  itself a reasonable, common editor convention for correcting just a
  diacritic without retyping the whole cluster, not a bug to fix here.

  Verified by native tests (`model/graphemes_test.go`,
  `model/linewise_test.go`) and new `verify_i18n.ts` e2e coverage: a
  mixed CJK/Korean/Cyrillic/Greek string round-trips exactly; typing a
  Thai cluster (ก + ี + ่) followed by a plain letter, ArrowLeft/
  ArrowRight each land the cursor at the cluster's own edge in one
  keypress (never between the base consonant and its marks), and
  Ctrl+ArrowLeft jumps the whole cluster-plus-letter word in one step.

- **Voice over (task #116) and Dictation (task #117).** **Done** --
  see ROADMAP.md's own updated entry for the full reasoning behind
  going with a local Piper/whisper.cpp backend instead of the
  browser's own built-in `SpeechSynthesis`/`SpeechRecognition` APIs
  (Chrome's own `SpeechRecognition` phones home to Google, the exact
  problem `TranslateBackendURL` already exists to avoid).

  `gojiberry/voiceserver` (new package, `cmd/voiceserver`) is the
  small standalone HTTP shim neither tool needs Ollama's own precedent
  needed -- Piper and whisper.cpp are both pure CLI tools with no
  server mode of their own, unlike Ollama, which already speaks HTTP
  and so needed nothing beyond a startup script
  (`scripts/start-ollama.sh`, task #160). `POST /speak` execs Piper
  (`--model voice.onnx --output_file <tmp>`, text piped to stdin,
  reads the WAV back); `POST /transcribe` execs a whisper.cpp-
  compatible CLI (`-m model.bin -f <tmp.wav> -otxt -of <tmp> -nt`,
  reads the `.txt` back) against an uploaded multipart WAV file. Both
  `execPiper`/`execWhisper` sit behind swappable `Server.speak`/
  `Server.transcribe` func fields (the same shape `fontserver`'s own
  `fetchGoogleFonts` field and `translateserver`'s own `translator`
  interface already use), so `voiceserver/server_test.go` covers every
  HTTP-layer behavior (503 with no binary configured, 400 on a missing
  audio field/empty text, 502 propagating a subprocess failure, the
  real request/response shapes) without needing a real Piper/whisper
  install in CI. `cmd/voiceserver/Dockerfile` is deliberately not
  `FROM scratch` the way `translateserver`'s is -- it execs a real
  subprocess, so it needs a base image with a working shell/libc, and
  (unlike bundling a DeepL API key) doesn't try to bundle Piper/
  whisper.cpp's own binaries or model weights either, since which
  voice/model an operator wants is very much their own choice; point
  `GOJIBERRY_VOICESERVER_PIPER_BINARY`/`_WHISPER_BINARY` at paths
  inside a mounted volume, or extend the image directly.

  On OnDesign's own side, `editor/voice` (new `js && wasm` package) is
  the thin fetch client -- `Speak`/`Transcribe`, one flat file the
  same shape `editor/translate` already takes (no pure half to split
  out, unlike `editor/grammarllm`, since there's no real parsing here
  to unit test independent of the network call). A new
  `AppConfig.VoiceBackendURL` field (Settings panel, "Voice backend
  URL") gates both features the same opt-in way `GrammarBackendURL`
  already does: empty by default, an `Alert` nudge (not a silent no-op)
  if a toolbar button is clicked before it's configured.

  `voiceover.go` wires the toolbar's own Read Aloud toggle
  (`#toolbar-readaloud`): speaks the current selection, or the whole
  document with nothing selected, playing the WAV `voice.Speak`
  returns through a real `<audio>` element (`#voiceover-audio`,
  `ui/shell.gox`) via the same Blob-then-object-URL shape `print.go`
  already uses for a generated PDF -- native playback timing/buffering
  for free, rather than anything hand-rolled. `HTMLMediaElement.play()`
  returns a Promise that rejects (`AbortError`) if `pause()` runs
  before it resolves, a real possibility when Stop is clicked
  immediately after Play within the same event-loop turn; a no-op
  `.catch` on that Promise keeps this expected, already-handled case
  from surfacing as an unhandled-rejection console error -- caught by
  the new e2e coverage itself, not assumed away.

  `dictation.go` wires the toolbar's own Dictate toggle
  (`#toolbar-dictate`): `navigator.mediaDevices.getUserMedia` grants
  microphone access, then a `ScriptProcessorNode` (deliberately not the
  newer `AudioWorkletNode`, which would need its own separate JS
  module file loaded via `audioContext.audioWorklet.addModule` -- a
  `ScriptProcessorNode`'s `onaudioprocess` bridges into Go the same way
  every other DOM event handler in this app already does, despite
  being the deprecated API) accumulates raw PCM chunks at whatever
  sample rate the browser's own `AudioContext` picked, routed through a
  muted (`gain.value = 0`) `GainNode` to the destination -- required
  for `onaudioprocess` to fire at all (a browser rule: the processor
  node must be part of a live graph reaching the destination), without
  actually routing the raw microphone input back out to the speakers.
  Stop tears the graph down (context closed, stream tracks stopped, the
  `onaudioprocess` `js.Func` released) and, if anything was captured,
  resamples/encodes it (`model.ResamplePCM`/`model.EncodeWAV16`, both
  pure and natively tested -- linear-interpolation resampling to 16kHz,
  a standard 44-byte-header 16-bit-PCM WAV, `model/audio_test.go`
  covers header correctness, sample round-tripping through 16-bit
  quantization, and clamping out-of-range input) and calls
  `voice.Transcribe`, inserting the recognized text at the cursor
  (`ed.doc.Insert`) on success.

  Verified by native tests (`model/audio_test.go`,
  `voiceserver/server_test.go`) and new `verify_voiceover.ts`/
  `verify_dictation.ts` e2e coverage -- the real Piper/whisper.cpp
  backend isn't reachable from the sandboxed test environment (and a
  synthetic fake microphone track, from headless Chromium's own
  `--use-fake-device-for-media-stream` flag, has no real speech in it
  to recognize even if it were), so `/speak`/`/transcribe` are mocked
  via `page.route` the same way `verify_canvascontextmenu.ts`'s own
  configured-Translate-backend case already mocks `/translate`: this
  exercises OnDesign's own request-shape/response-handling end to end
  (no backend configured shows the nudge; Read Aloud sends the whole
  document with nothing selected and just the selection otherwise, the
  toolbar icon tracks play/pause state accurately, and a manual stop
  mid-playback actually pauses the `<audio>` element; Dictation's own
  toolbar icon tracks the recording state, and a mocked transcription
  response really lands at the cursor after Stop) -- not Piper's real
  audio quality or whisper.cpp's real recognition accuracy, which need
  an actual model and a human voice to judge at all.

- **Save-error fallback to local cache, and real multi-service
  integration tests (task #161).** **Done** -- see ROADMAP.md's own
  former writeup of both gaps for the full original problem
  statement.

  `flushSave` (`main.gox`) used to call `storage.Save` and discard the
  returned error outright, unconditionally showing "Saved" in
  `#save-status` even when the write never actually reached the
  configured backend. It now checks the error: on failure,
  `handleSaveFailure` writes the same already-marshaled bytes to a
  plain `storage.LocalStorageAdapter` instead (always available
  regardless of which backend is actually configured -- the same
  "local is the universal backstop" reasoning `storage.DefaultBackend`
  already rests on), reports a distinct status ("Not saved -- using
  local backup", or the more severe "Not saved -- edits may be lost"
  if even that local write fails too), and arms `scheduleSaveRetry`, a
  short timer (`saveRetryDelayMs`, separate from `save()`'s own per-
  edit debounce) that keeps retrying the real backend every few
  seconds for as long as the failure persists -- so a transient outage
  (the network blipping, `docstore` restarting) recovers back to
  "Saved" on its own, with no further typing required. Along the way,
  `storage.LocalStorageAdapter.Save` itself gained a `recover()`: a
  full quota or a browser blocking LocalStorage in private-browsing
  mode makes the underlying `setItem` throw a JS exception, which
  `syscall/js` surfaces to Go as a **panic**, not a returned error --
  previously this would have crashed the goroutine outright (including
  flushSave's own new fallback path, the very last resort once a
  configured backend has already failed); now it reports cleanly as an
  `error` instead. Deliberately still open, flagged as its own
  follow-on design pass rather than attempted here: how a local-
  fallback write interacts with the opt-in CRDT sync path (`?sync=`, a
  different replication mechanism entirely) if both are active on the
  same document, and flagging a fallback write so a later reconnect
  can tell "this local copy is newer than the remote" apart from an
  ordinary save. `gojiberry/domrt/browser`'s own IndexedDB wrapper has
  the same "a thrown JS exception panics instead of erroring" exposure
  `LocalStorageAdapter` had -- not fixed here, since it's a deeper,
  separate audit of every `js.Value.Call` site in that package, not a
  one-line `recover()`.

  New `integration` package (`go test -tags=integration -timeout 10m
  ./integration/...`, deliberately gated behind its own build tag and
  excluded from `go test ./...` -- bringing up a multi-container
  Compose stack, image builds included, is far too slow for that)
  brings task #143's own `docker-compose.yml` stack up for real (every
  image built fresh, real containers, real networking between them),
  drives a real headless-Chromium session against the `nginx`-served
  client, types a document, and confirms it actually round-trips
  through the real `docstore` container's own HTTP API over the
  compose network -- not the in-process `httptest.Server`s
  `sync_e2e_test.go`/`fontpicker_e2e_test.go` already cover, and not
  the `page.route`-mocked-at-the-browser-layer coverage every other
  backend-touching e2e script here settles for. `compose_test.go`
  skips (doesn't fail) when Docker/Compose/a reachable daemon, a
  gojiberry sibling checkout, or the usual Playwright infra aren't
  available. This test earned its keep immediately: it caught a real
  bug in `gojiberry/cmd/voiceserver/Dockerfile` before it could ship
  (task #116/#117's own new service) -- an `apk add --no-cache
  ca-certificates` line copy-pasted from `translateserver`'s own
  Dockerfile, where it's genuinely needed for DeepL's own outbound
  HTTPS call, but voiceserver makes no outbound network call at all
  (it only execs a local subprocess and serves plain HTTP), so the
  package was both unnecessary and, in a network-restricted build
  environment, an outright build failure for a dependency the image
  never used in the first place -- removed, with the reasoning
  documented on that Dockerfile directly. With that fix in place, the
  full six-service stack was verified building, starting, and passing
  its own real docstore round-trip end to end during development of
  this change.
- **Copy as Markdown.** A new canvas context-menu item, right
  alongside plain Copy (`clipboard.go`'s `copySelectionAsMarkdown`):
  copies the current selection to the system clipboard as Markdown
  text -- bold/italic/underline/strikethrough/superscript/subscript/
  links and heading/list/quote block structure preserved -- instead of
  the plain-text-only content plain Copy already writes. Distinct from
  the existing whole-document Markdown *file* export (task #72,
  `export/markdown.go`'s `Markdown.Export`, which downloads a `.md`
  file): this copies inline Markdown ready to paste straight into a
  GitHub issue, a Slack message, or another Markdown-aware editor, no
  file round-trip in between.

  `model.Document.ExportSelectionMarkdown` (`exportsnapshot.go`) builds
  the same `export.Snapshot`/`export.Block` shape `ExportMarkdown`
  already builds for a whole document, just scoped to the subset of
  blocks the selection touches -- `exportSegments`'s own arbitrary-
  `[lo, hi)` splitting (already used per-block by the whole-document
  path) needed no changes at all to also clip the first/last touched
  block down to the selected sub-range, so the actual new code is
  small: walk `d.Blocks`, skip anything entirely outside the
  selection, clip the edges, hand the result to the *existing*
  `export.Markdown{}.Export`. A simpler design than the ROADMAP's own
  original sketch (which anticipated needing per-block-kind formatting
  pulled out of `Export` into its own reusable helper first) --
  turned out unnecessary once `Snapshot` was built directly instead of
  bypassing it for a segment-only render.

  Image/table-cell/form-field blocks are skipped outright when a
  multi-block selection spans one, the same content the whole-document
  exporter already has nothing better than a placeholder (or nothing
  at all) to offer for those kinds. One deliberate deviation from the
  ROADMAP sketch's own "with nothing selected, the whole document"
  fallback: this returns "" with no selection instead, matching plain
  Copy's own existing no-op-with-nothing-selected behavior
  (`copySelection`) rather than introducing a "select nothing, get the
  whole document" surprise plain Copy doesn't have either.

  New tests: `model/export_test.go`'s
  `TestExportSelectionMarkdown*` (no selection, a partial in-block
  selection with formatting, a selection spanning a heading and a
  paragraph each keeping its own prefix, first/last-block clipping
  across three blocks, and an image block contributing nothing to a
  multi-block selection); `e2e/verify_canvascontextmenu.ts`'s own
  extended Copy/Cut/Paste coverage (real system clipboard, confirming
  Bold formatting survives as `**...**`).
- **Timeout/cancellation for third-party backend fetches.**
  `gojiberry/domrt/browser`'s `FetchOptions` gained a `Timeout
  time.Duration` field: when set, `FetchOpts` (and the new
  `FetchTimeout` convenience for a plain-GET call) wires a real
  `window.AbortController` into the request and races a
  `setTimeout` against it, so a backend that accepts a connection and
  then simply never responds gets its request cancelled and returns a
  real error instead of leaving the calling goroutine blocked in
  `domrt.Await` forever. Zero (the field's own default) preserves the
  original unbounded wait, so no caller written before `Timeout`
  existed is affected -- this is purely additive.

  Every third-party-backend fetch in OnDesign now sets one: 15s for
  ordinary REST-ish calls (`editor/translate`, `storage.RemoteAdapter`'s
  Save/Load/Delete/List, `collaborators.go`'s ACL fetch/put,
  `identity.go`'s account refresh/sign-out, `fontpicker.go`'s two
  fetches, `specialchar.go`'s symbol lookup, all sharing one
  `guard.go`-defined `backendFetchTimeout` constant since they're
  exactly the `tryBeginAsync`-guarded call sites this fix exists for),
  30s for `langpack.go`'s dictionary download (a real, if small, file
  transfer, not just a JSON round trip), and a more generous 90s for
  `editor/grammarllm` and `editor/voice` (both do real local-model
  inference/subprocess work whose own runtime scales with input size,
  not a typical API call). `storage.RemoteAdapter`'s own case is the
  most consequential: without a timeout, a hung `Save` would never
  reach task #161's own save-error fallback at all, since that
  fallback triggers off `Save` *returning* an error -- a request that
  never returns, success or failure, never gives the fallback a chance
  to run.

  New `e2e/verify_fetchtimeout.ts`: configures a Remote backend whose
  own PUT is mocked via `page.route` to never call
  `fulfill()`/`continue()`/`abort()` at all (a genuine hang, not a
  slow-but-eventually-answering response -- the one scenario that was
  completely untestable before this fix existed, since it would have
  hung the test itself forever), then confirms task #161's own
  save-error fallback status still appears within
  `storage/browser.go`'s 15s `remoteFetchTimeout` plus margin, proving
  the abort actually fired rather than the request simply being
  abandoned to run forever server-side while the client moved on.
  Runs for real wall-clock time (no way to fake `AbortController`'s
  own timing from the test side without also faking the very
  mechanism being tested) -- kept in its own script, not folded into
  `verify_saveerror.ts`'s faster failing-backend cases, so its ~30s
  cost doesn't slow down the rest of that file's own iteration speed.
- **A login page + a dev/test auth-bypass build flag.** Task #141
  already built real OIDC sign-in end to end, but signing in stayed
  entirely optional -- this adds an actual gate blocking the whole app
  until someone's signed in, and a separate build-time bypass for
  local dev/test/CI. Both stay deliberately opt-in: neither `make wasm`
  (the default) nor anything reachable from it changes at all -- the
  fully-offline, no-backend-configured experience this app was built
  around by default is completely unaffected unless a build explicitly
  opts in.

  `authgate.go`'s `requireSignInBuildFlag`/`devAuthBypassBuildFlag` are
  ldflags-settable strings (Go's `-ldflags "-X ..."` only sets string
  package-level vars) baked in at compile time, not read from
  `AppConfig` or an env var at runtime -- a real *deployment* decision
  belongs in the compiled bundle a deployer chooses to ship, not a
  client-side setting a browser could just clear. Two new Makefile
  targets: `make wasm-signin-required` (gates the app) and `make
  wasm-dev` (gates it too, but installs a fixed, obviously-fake
  identity -- `dev-user@local.test` / "Dev User" -- instead of ever
  showing the gate) alongside the unchanged default `make wasm`.

  `Main()` (`main.gox`) now resolves identity (consume any
  `#auth_token=...`, refresh the current session, then fall back to
  the fixed dev identity if `devAuthBypassActive()` and nobody's really
  signed in) *before* anything else, and returns early into a new
  `#signin-gate` overlay (`ui/signingate.gox`, `authgate.go`'s
  `showSignInGate`) when `signInRequired()` and still nobody's signed
  in -- before `ed.wire()` or any of the rest of normal startup ever
  runs, so no toolbar/canvas interaction is wired at all while the gate
  is up. The gate reuses `identity.go`'s own provider-button rendering
  directly (`appendSignInProviderButtons`, extracted out of
  `renderAccountPanel` once the gate needed the exact same list a
  second time) rather than duplicating it; clicking a provider button
  is the same `beginSignIn` real-page-navigation redirect the Account
  panel already uses, so completing sign-in is an ordinary fresh page
  load landing back with a token to consume, not a state the gate
  itself has to track.

  Two real bugs caught along the way, both in existing code the dev
  bypass exposed rather than anything new: `renderAccountPanel`
  checked "is a document server configured" before "is anyone signed
  in," so a dev-bypassed identity with no server configured showed the
  "configure a server" hint instead of "Signed in as Dev User" -- fixed
  by checking `ed.currentUser` first, since a signed-in identity is
  meaningful regardless of *how* it got there. `refreshCurrentUser`
  unconditionally nil'd `ed.currentUser` whenever there was no
  token/server to check against -- harmless for a real session (there
  was never anything to lose), but it silently signed the dev identity
  back out every time `openAccountPanel`'s own goroutine called it
  again (i.e. every time anyone opened the Account panel) -- fixed to
  leave `ed.currentUser` untouched under `devAuthBypassActive()`.

  New `authgate_test.go`: unlike every other e2e test here, which all
  share one plain `make wasm`-equivalent build via `buildWASM`/
  `TestEditorEndToEnd`'s own shared httptest server, these build flags
  only take effect at compile time, so testing them for real needs a
  genuinely different compiled `main.wasm` per combination -- new
  `buildWASMVariant` builds one into its own temp directory with the
  given `-ldflags` and serves it from its own httptest server.
  `TestSignInGateEndToEnd`/`e2e/verify_signingate.ts` drive the
  `wasm-signin-required` build: the gate with no server configured (a
  "contact your administrator" message, no button to click), and with
  a provider registered (a real "Sign in with Google" button that
  navigates the whole page to its own login URL on click).
  `TestDevAuthBypassEndToEnd`/`e2e/verify_devauthbypass.ts` drive the
  `wasm-dev` build: the gate never shows, typing works immediately (
  proving `ed.wire()` actually ran, not just that the overlay happens
  to be invisible), and the Account panel confirms the fixed dev
  identity is really signed in.

  Still open: the bypass only fabricates identity client-side, so it
  won't satisfy `docstore`'s own server-side ACL enforcement -- see
  ROADMAP.md's own note on a fake-but-real OIDC provider as the
  follow-on for actually exercising those paths end to end.
- **Import document(s) from Google Docs or Word 365 (task #171), v1.**
  A new File menu item, Import Word Document…, reads a real `.docx`
  file (Word 365 natively, or a Google Doc via its own File > Download
  > Microsoft Word) and replaces the current session with a brand new
  document built from it -- the same flush-current/fresh-ID-and-
  replica/save-immediately shape `newDocumentFromManager`/
  `newDocumentFromTemplate` already share. Both sources normalize to
  the same OOXML interchange format, so one importer covers both --
  nothing here talks to either service's own API, or needs to.

  New `editor/docximport` package (no `js`/`wasm` build tag, no
  `editor/model` dependency, same footing `editor/export` already
  stands on): `FromBytes` parses real `.docx` bytes into an
  `editor/export.Snapshot` -- the exact same plain, format-agnostic
  shape every `ExportX` method already builds going the other way,
  reused rather than inventing a second one. `packager.Unpack(content
  *[]byte)`, the real OOXML-zip unpacker `godocx.OpenDocument` itself
  just wraps around `os.ReadFile`, is called directly on the fetched/
  dropped bytes -- resolving a gap the ROADMAP's own original entry
  had flagged as unverified (whether reading would need Go/WASM's
  virtual filesystem at all): it doesn't, there's a lower-level
  in-memory entry point the whole time.

  New `model.Document.ImportSnapshot` (`importsnapshot.go`) is the
  write half, the exact reverse of `exportsnapshot.go`'s own
  `exportSnapshot`: mirrors `ApplyTemplate`'s own two-pass shape (one
  bulk `Insert` call with `"\n"` as the block separator, then a second
  pass walking `d.Blocks` to set each one's own `Kind`/`Level` and, new
  here, each character's own `CharFormat` via `SetFmtAt`) rather than
  touching the gap buffer directly, so every safety property
  `Insert`/`SetFmtAt` already have (multi-cursor rebasing, undo-history
  entries) comes along for free and no new low-level buffer-invariant
  code exists at all. A link imports via the same `StyleName == "Link"`
  convention every other link in this app already uses (`InsertLink`,
  paste-a-URL-over-a-selection), so an imported link is indistinguishable
  from one created any other way -- hover preview, Edit Link, and Clear
  Formatting's own "visualFormat only" exclusion all already know how
  to treat it with no special-casing needed.

  Scoped deliberately in this v1, matching the same limits
  `ExportDOCX`'s own doc comment already draws going the other way:
  paragraph text, inline bold/italic/underline/strikethrough and
  hyperlinks, and heading/quote/list block structure import; tables
  become a single "[Table]" placeholder block, embedded images aren't
  read at all, and a numbered list imports indistinguishably from a
  bulleted one (real numbered-vs-bulleted resolution needs parsing
  `word/numbering.xml`'s own abstract numbering definitions -- not
  attempted).

  One confirmed bug found in `github.com/gomutex/godocx` v0.1.5
  itself, not a gap in this codebase's own logic: `Paragraph.UnmarshalXML`
  has no case for a `<w:hyperlink>` element at all (only `"r"`/`"pPr"`),
  so it falls into the default branch's `d.Skip()` -- which discards
  the *entire* subtree, the link's own visible text included, not just
  the href. Confirmed by reading that function's own source, and
  isolated with two tests rather than one: `TestImportParagraphHyperlink`
  calls this package's own import logic directly against a
  hand-built `ctypes.Hyperlink` (proving the logic itself is correct),
  while `TestRealHyperlinkRoundTripLosesItsOwnText` documents that a
  *real* `Write`-then-`Unpack` round trip loses that text today --
  kept as a canary, not a comment that could rot silently, so a future
  godocx upgrade that fixes the bug gets caught by a newly-failing
  test rather than the fix going unnoticed.

  New tests: `docximport_test.go`'s own suite (round-tripping through
  `export.DOCX{}.Export` for headings/lists/quotes/inline formatting/
  tables, since that's real OOXML produced by a genuinely different
  implementation of the same format, not a hand-rolled fixture that
  might only ever happen to match this package's own assumptions,
  plus the two hyperlink tests above); `model/importsnapshot_test.go`
  (block kinds/levels, inline formatting, links, soft breaks, cursor
  reset); `editor/docximport_e2e_test.go`'s own `TestDocxImportEndToEnd`
  (unlike every other e2e test here, needs a real file on disk for
  Playwright's `setInputFiles` to pick, so it builds one with godocx's
  own public API -- genuinely independent of the code under test,
  the same "don't test a bug against its own broken output" reasoning
  the round-trip tests above already follow -- and gets its own
  dedicated httptest server rather than joining `editorE2EScripts`).
- **A MinIO-specific `docstore` adapter (task #176).** `docstore/s3.go`'s
  own doc comment already called its `S3Adapter` usable against
  "S3 (or S3-compatible: MinIO, R2, etc.)" -- true of the adapter's
  actual `PutObject`/`GetObject`/`DeleteObject`/`ListObjectsV2` calls,
  plain AWS SDK v2 calls that work against any S3-compatible server.
  What wasn't true: `S3Config` (`docstore.go`'s
  `RegisterAdapter("s3", ...)`, driven by
  `GOJIBERRY_DOCSTORE_BACKEND=s3` the same way `docker-compose.yml`
  already configures `localfs`) only ever decoded a `bucket`/`prefix`
  and built the AWS client via `awsconfig.LoadDefaultConfig` -- no
  custom endpoint, no path-style-addressing toggle, both of which
  MinIO (and most other S3-compatible servers) need and real AWS
  doesn't -- so the env-var-driven deployment path this app's own
  Settings panel and `docker-compose.yml` actually exercise genuinely
  couldn't point at MinIO, even though the adapter code underneath
  technically could if a caller hand-built the `*s3.Client` in Go
  instead of going through `ConfigFromEnv`.

  `S3Config` (`gojiberry/docstore/s3.go`) gained `Endpoint string` and
  `ForcePathStyle *bool` -- a pointer, not a plain `bool`, specifically
  so an explicit `"forcePathStyle": false` in `BackendConfig` can be
  told apart from simply not setting it at all. Both thread into
  `s3.NewFromConfig`'s own functional options
  (`s3.Options.BaseEndpoint`/`UsePathStyle`) inside a new
  `newS3AdapterFactory(backendPathStyleDefault bool)` -- no change to
  `S3Adapter` itself, which already didn't care what's on the other
  end of the AWS SDK calls it makes. `resolvePathStyle` (config's own
  explicit choice wins; `backendPathStyleDefault` applies otherwise)
  is pulled out as a small pure function specifically so this one real
  decision has a plain native test, rather than needing a live
  MinIO/AWS endpoint just to exercise a two-way branch.
  `RegisterAdapter("minio", newS3AdapterFactory(true))` sits alongside
  the existing `RegisterAdapter("s3", newS3AdapterFactory(false))` --
  the identical adapter and config either way, `"minio"` only
  differing in which way `ForcePathStyle` defaults, so a deployer
  pointing at a self-hosted MinIO instance doesn't need to know the
  AWS-vs-MinIO addressing distinction exists at all to configure it
  correctly (`{"bucket":"docs","endpoint":"http://minio:9000"}` is
  enough). `docker-compose.yml`'s own `docstore` service comment and
  `gojiberry/README.md`'s own `docstore` section both now document
  `"minio"` as a real, named alternative to `localfs`, not just an
  implied side effect of `"s3"` happening to also work against it.

  New tests: `docstore/s3_test.go`'s `TestResolvePathStyle*` (explicit
  config wins over either backend's own default; each backend's own
  default applies when unset) and `TestS3ConfigDecodesEndpointAndForcePathStyle`;
  `docstore/build_test.go`'s `TestBuildAdapterMinioRequiresBucket`/
  `TestBuildAdapterMinioBuildsAnS3Adapter` (mirroring the existing `"s3"`
  coverage exactly).
- **Import CLI (task #172), CLI half only.** `editor/cmd/import` is a
  new native binary (`editor/cmd/genindex`'s own thin-`main`-over-a-
  real-package shape) over the exact same `docximport.FromBytes`/
  `model.ImportSnapshot` pipeline `docximport_wire.go`'s browser-side
  `importDocxFile` already drives -- both `editor/docximport` and
  `model.ImportSnapshot` were already plain, no-build-tag Go, so this
  needed no new parsing/conversion logic, just a second entry point.
  `run(args, stdout)` (`cmd/import/main.go`) reads a file, dispatches
  on its extension (`formatFor` -- `.docx` only today, the one point a
  second import format becomes a new `case`, not a new tool), builds a
  fresh `model.Document` (`NewDocumentWithReplica` + `SetPageSize` +
  `ImportSnapshot`), and either writes `model.MarshalDocument`'s own
  output to stdout (default), a `-out <path>` file, or `PUT`s it
  straight to a `docstore` server's `/docs/{id}` route with
  `-remote <baseURL>` (`-docid` picks the ID, otherwise a fresh
  `model.NewDocumentID()`) -- printing the ID actually used either
  way stdout wasn't already the destination. `-remote` is plain
  `net/http`, not a reuse of `editor/storage`'s `RemoteAdapter`, since
  that type is built on `gojiberry/domrt/browser`'s `Fetch` and only
  ever compiles under `GOOS=js` -- this is a native binary, so it
  needs its own client. `make import-cli` builds it.

  New tests (`cmd/import/main_test.go`, `docxFixture` building a real
  `.docx` via `export.DOCX{}.Export`, the same "genuinely different
  implementation of the format" reasoning `editor/docximport`'s own
  tests already follow): stdout output is valid JSON containing the
  imported text; `-out` writes to a file instead of stdout;
  `-out`/`-remote` together is rejected; an unsupported extension and
  a missing input file both error; `-remote` against a real
  `httptest.Server` asserts the exact `PUT /docs/{id}` method, path,
  and body a live `docstore` would see, and a non-2xx response from
  that server surfaces its own response body in the returned error.

  Not attempted here, and tracked as the still-open half of task #172
  in ROADMAP.md: moving a slow import to a real long-running,
  cancelable job with progress reporting -- today's `.docx`-only
  scope parses well under a second either from the CLI or the
  browser, so this stays a single synchronous call on both sides,
  matching what `importDocxFile` already does; that changes once a
  network-fetch-based import format (Google Docs/Drive) exists.
- **A real, navigable accessible text surface for braille displays
  (task #179).** Task #88's own "Done, v1" accessibility pass
  (`#a11y-live`, an `aria-live="polite"` region announcing
  `DescribeCursorContext`'s own short per-cursor-move summary) works
  fine for *speech* but is a poor fit for a **braille display**
  specifically, confirmed by reading the code directly rather than
  assumed: those work best mirroring a stable buffer a user pans
  across at their own pace via their screen reader's own browse-mode
  cursor, not a value that changes out from under them on every
  cursor move with nothing to pan back to once it's gone --
  `#editor-hidden-input` (`role="textbox"`) can't fill that role
  either, since its own `"input"` listener (`main.gox`) treats any
  non-empty value as freshly-typed content and immediately clears it.

  `#a11y-document-text` (`ui/shell.gox`) is a new, third element,
  genuinely different from both -- not a bigger version of
  `#a11y-live`: a visually-hidden `<div role="region"
  aria-label="Document text (read-only)">` (the same `.hidden-input`
  CSS technique -- absolute-positioned 1px, `opacity: 0`, never
  `display: none`/`visibility: hidden`, both of which would also hide
  it from assistive tech -- `#a11y-live`/`#editor-hidden-input`
  already use), carrying **no** `aria-live` attribute at all, since
  unlike `#a11y-live` this is meant to be *read* via browse mode, not
  *announced*. `role="region"` plus a real `aria-label` makes it a
  discoverable, named landmark (a screen reader's own "Regions" list),
  not just incidentally present in the page.

  `a11y.go`'s new `updateA11yDocumentText` keeps its `textContent` in
  sync with `model.Document.String()` (the document's own full plain
  text, block separators included) on every redraw, right after
  `updateA11yLive` -- the same no-op-when-unchanged guard
  (`ed.a11yDocTextLastRendered`, a sibling field to
  `a11yLastAnnounced`) so an ordinary repaint that touched neither the
  document's text nor its cursor doesn't rewrite the DOM or risk
  disturbing wherever a screen reader's own browse-mode cursor
  currently sits within it.

  Verified end to end (`e2e/verify_a11y.ts`, extended rather than a
  new script, since it already drives task #88's own accessibility
  markup): the static `role`/`aria-label` markup and the *absence* of
  `aria-live`; typing populates it with the *whole* document's text
  (both lines typed, not just the current one the way `#a11y-live`
  only ever holds) -- proving it's a real full-document mirror, not
  another per-line announcement; and selecting text (no text actually
  changed, just the cursor) leaves it untouched while `#a11y-live`
  does change to a selection summary, proving the two elements are
  genuinely decoupled rather than the same content duplicated twice.

  **Still open, tracked in ROADMAP.md's own task #179 entry**: this
  v1 is read-only in one direction only -- keeping the *canvas*
  cursor in sync with wherever a user's own browse-mode cursor
  navigates to *within* the mirror (jumping the real edit cursor
  there) is real, unsolved follow-on design, deliberately not
  attempted before proving the read-only surface is actually
  navigable in a real screen reader first.
- **Privacy-by-default: self-host fonts/icons instead of calling
  Google directly (task #173).** `index.html` used to load Lora's web
  font and the Material Symbols icon font from
  `fonts.googleapis.com`/`fonts.gstatic.com` unconditionally on every
  page load -- the one default-on third-party network call in an
  otherwise fully opt-in app (docs/PRIVACY.md documents every other
  real backend integration here as genuinely opt-in). Decided
  approach: fetch once through a single controlled request and vendor
  the result, not a live per-request runtime proxy every page load
  would have to hit -- keeps the "fully offline-capable by default"
  posture intact rather than trading one always-on Google call for an
  always-on proxy call.

  Both are now vendored under `editor/assets/fonts/` and referenced
  via local `@font-face` rules in `index.html`'s own hand-maintained
  `<style>` block. Lora's scope is deliberately restricted to Latin +
  Latin Extended unicode ranges (4 `.woff2` files: normal 400/700 and
  italic 400, each split latin/latin-ext) rather than all 7 ranges
  Google's own default request serves (Cyrillic, Greek/Math symbols,
  Vietnamese, ...) -- matching the western-European language support
  this app already documents (README.md's own "Language support"
  section), not a realistic need for a serif *body-text* font here.
  Material Symbols Outlined is a single vendored file -- Google's own
  `&icon_names=` subsetting had already reduced it to just the glyphs
  `toolbar.gox`'s own `iconSpan` ligature list uses (under 10KB, down
  from ~295KB unsubsetted), so vendoring it was fetching that exact
  already-subsetted response once rather than re-subsetting anything
  locally. `.material-symbols-outlined`'s own base CSS rules
  (font-family, line-height, feature-settings, and so on -- previously
  supplied by Google's own stylesheet) are now merged into this file's
  existing toolbar-specific override rule, since there's no longer a
  separate Google-served stylesheet to split them from.

  Verified end to end with a new dedicated script
  (`e2e/verify_selfhostedfonts.ts`, since it needs its own request
  listener attached *before* navigation -- `testkit.ts`'s own shared
  `launchEditor` navigates internally, too late to catch the very
  requests that matter here): zero requests to either Google host ever
  fire; every vendored font file is actually served with real content
  (a deterministic check, not dependent on the CSS Font Loading API's
  own lazy-load timing); and a real toolbar icon glyph renders with a
  nonzero width. That last, seemingly-redundant check caught a real
  bug during development: a CSS comment inside the new `@font-face`
  block was accidentally closed with `-->` (HTML comment syntax)
  instead of `*/` (CSS), silently swallowing the Material Symbols
  `@font-face` rule itself into the unterminated comment -- the
  toolbar still rendered *something* (literal fallback text like
  "format_bold" instead of the bold icon), so a plain "did an element
  exist" check would have missed it; only actually looking at
  `document.fonts`/a real screenshot surfaced it. `testkit.ts`'s own
  `report()` doc comment, which used to list "the Google Fonts link
  unreachable in a sandboxed test environment" as expected,
  filtered-out degradation, is updated too -- a failed font fetch is a
  real bug now, not an artifact of a test environment with no outbound
  internet access.

  **Still open, tracked in ROADMAP.md's own task #173 entry**:
  Material Symbols' vendored file needs re-fetching (the same
  controlled, fetch-once process) whenever a new icon is added to
  `iconSpan`'s own list -- not automated, a manual step for whoever
  adds the next icon.
- **Storage remaining/quota per backend (task #177).** Directly
  motivated by [LIMITS.md](LIMITS.md)'s own finding that most storage
  backends here have no enforced ceiling at all -- knowing *how much
  is actually left* is a different, complementary question worth its
  own answer.

  `gojiberry/docstore` gained `QuotaReporter` (`Usage(ctx) (Quota,
  error)`), an `Adapter`'s own optional sibling mirroring
  `docstore.Adapter`'s existing "narrow, optional-feature interface"
  shape -- an adapter implements it only if it has a real, checkable
  answer, so `Postgres`/`MongoDB`/`S3`/`Memory` simply don't (none has
  a generic, queryable notion of "quota" this package could answer for
  them). `LocalFSAdapter` does, via the underlying disk's own free
  space (`diskusage_linux.go`'s `syscall.Statfs`, Linux-only --
  `diskusage_other.go`'s stub covers every other `GOOS` honestly rather
  than pretending to support them). `Server` gained `GET /quota`
  (`handleQuota`), type-asserting its own configured `Adapter` against
  `QuotaReporter` and reporting `{"available":false}` -- always `200`,
  never an error status, since "this backend can't answer that" is a
  normal, expected response shape here -- rather than a wrong or
  made-up number for one that doesn't implement it.
  `gojiberry/domrt/browser` gained `EstimateStorage`
  (`navigator.storage.estimate()`, erroring cleanly on an older
  browser with no `StorageManager` API at all rather than panicking).

  On the OnDesign side, `editor/storage` gained its own mirrored
  `Quota`/`QuotaReporter` (a separate type from `docstore.Quota`,
  deliberately -- `LocalStorageAdapter`/`IndexedDBAdapter`'s own answer
  comes from the browser's Storage API, nothing to do with `docstore`
  at all, so neither should have to import it just to satisfy this
  interface), implemented by all three client adapters:
  `LocalStorageAdapter`/`IndexedDBAdapter` both via
  `browser.EstimateStorage` (reporting the same origin-wide
  LocalStorage+IndexedDB+Cache-Storage estimate either way, since
  neither backend has its own separate quota API), `RemoteAdapter` via
  a `GET /quota` round trip to the configured `docstore` server,
  surfacing `available:false` as an ordinary error so a caller's own
  "not available" handling stays uniform whether an adapter doesn't
  implement `QuotaReporter` at all or implements it and reports
  exactly this. `storage.FormatByteSize64` mirrors
  `model.formatByteSize`'s own KB/MB/GB formatting over `int64` instead
  of `int` -- a disk's own `Quota.Total` can run well past what a
  32-bit `int` holds on this app's wasm32 target, unlike the
  per-document byte counts the `int` version was written for.

  The Settings panel's new `#settings-storage-quota` line
  (`ui/settingspanel.gox`, `config.go`'s `refreshStorageQuota`) reports
  the *currently saved* backend's own answer -- `storageAdapterFor(ed.config)`,
  not whatever the backend picker above happens to show unsaved --
  refreshed in its own `tryBeginAsync`-guarded goroutine every time the
  panel opens (`openAccountPanel`'s own established shape, task #141),
  since both the browser's own Storage API check and especially a real
  `GET /quota` network round trip can genuinely block.

  New tests: `docstore/server_test.go`'s quota-route coverage (not
  available when the adapter doesn't implement `QuotaReporter`, a real
  answer via a small `fakeQuotaAdapter` when it does, 405 on the wrong
  method); `docstore/localfs_test.go`'s
  `TestLocalFSAdapterUsageReportsRealDiskSpace` (skipped outside
  Linux); `editor/storage/adapter_test.go`'s `TestFormatByteSize64`;
  and a new `e2e/verify_storagequota.ts`, confirming the Settings panel
  actually resolves to a real "X used of Y" answer (not "not
  available") for the default LocalStorage backend in a real browser.

  **Still open**: only `LocalFSAdapter`/`RemoteAdapter`-talking-to-
  `LocalFSAdapter` have a real answer today -- Postgres/MongoDB/S3
  report "not available," honestly, not attempted here.

- **GitHub Actions CI (free tier only), plus a local pre-push lint
  hook (task #182).** Nothing ran this repo's own checks automatically
  before this -- `make test`/`make lint` (and `go build`/`go vet`/
  `gofmt -l .` for both native and `GOOS=js GOARCH=wasm`) only ever ran
  when a contributor remembered to run them by hand.

  `.github/workflows/ci.yml` adds two jobs, both plain `ubuntu-latest`
  GitHub-hosted runners -- no macOS/Windows runners (both consume a
  private repo's own monthly free-minutes budget at a multiplier even
  though the job itself runs no faster), no larger paid runners, no
  self-hosted fleet. The one real structural wrinkle: this repo's own
  `go.mod` `replace`s `github.com/elaous/gojiberry` with `../gojiberry`,
  so every job checks out `elaous/gojiberry` as a second, explicit
  `actions/checkout` step (`path: gojiberry`) alongside the primary
  repo (`path: OnDesign`) -- both paths resolve relative to the same
  shared parent directory, landing as true siblings on the runner's own
  filesystem, exactly what the `replace` directive (and local dev)
  already assumes. `fast-checks` runs on every push and PR: build/vet
  (native + wasm), `gofmt -l .`, and `make lint` (both golangci-lint
  passes) -- each fast enough for Go's module/build caching
  (`actions/setup-go`'s own) to keep cheap on every push. `e2e` is
  split out and gated to `pull_request` events and pushes to `main`
  only, not run on every branch push: the full Playwright suite takes
  ~150-270s even with a warm Chromium, and a bare runner also pays for
  its own browser-install step on top of that -- running it on every
  incremental branch push (this repo's own commit history runs
  frequent, small, incremental pushes) would burn through a private
  repo's free-minutes budget in a way that isn't really "free tier"
  shaped anymore. It sets up Bun (`oven-sh/setup-bun`), runs
  `bun install`/`bunx playwright install --with-deps chromium` in
  `editor/e2e`, resolves the installed Chromium's real path via a tiny
  inline `bun -e` script (`chromium.executablePath()`, since Playwright
  doesn't install to a fixed, predictable path) into `PLAYWRIGHT_CHROMIUM`,
  then runs plain `go test ./...` -- `editor_test.go`'s own
  `requirePlaywright`/`TestEditorEndToEnd` already builds `main.wasm`,
  stages `wasm_exec.js`, and drives every `e2e/*.ts` script through
  that resolved Chromium itself, so CI needed no separate e2e-runner
  script of its own.

  `.githooks/pre-push` is the local complement, not a replacement:
  catching a lint failure before it ever reaches CI saves the round
  trip and the minutes that CI run would have cost. Since `.git/hooks/`
  itself is never version-controlled, it's a checked-in, executable
  script that just `cd`s into `editor/` and runs `make lint`; a
  contributor opts in once per clone with
  `git config core.hooksPath .githooks` (documented in README.md's own
  new "Git hooks" section) -- no copying/symlinking into `.git/hooks/`
  needed. It runs on push, not on every commit: `make lint` itself
  takes real time (two full golangci-lint passes), the same reasoning
  behind gating CI's own `e2e` job above.

  Wiring CI up surfaced one real, pre-existing gap: `make lint` had
  never actually been run clean end to end, so getting it green as
  part of this task fixed a mix of small issues along the way --
  unchecked errors in `cmd/import/main.go`'s own new task #172 code
  (`fmt.Fprintln`, `resp.Body.Close()`), a handful of similar unchecked-
  error/ineffectual-assignment/if-else-chain findings elsewhere
  (`model/hyphenation.go`, `model/spell.go`, `model/signing_test.go`,
  `model/history_test.go`, `model/indexmarks_test.go`, `model/layout.go`,
  `storage/versions_test.go`), and one genuine cross-build-tag false
  positive: `grammarllm.generateResponse` is only referenced from
  `fetch.go`, which carries a `//go:build js && wasm` tag invisible to
  golangci-lint's native-only pass (see `../Makefile`'s own doc comment
  on why `make lint` runs two passes for exactly this reason) --
  golangci-lint's own wasm pass sees it used just fine, so this one got
  a targeted, explained `//nolint:unused` rather than a deletion that
  would've broken the wasm build.

  New tests: `ci_test.go`'s `TestPrePushHookIsExecutableAndRunsLint`
  (checks the hook's executable bit and that it actually invokes
  `make lint`) and `TestCIWorkflowIsValidYAMLWithExpectedJobs` (parses
  `ci.yml` and asserts both jobs exist, run on `ubuntu-latest`, and
  that `fast-checks`/`e2e` actually run `make lint`/`go test`
  respectively) -- config/infra coverage in place of a Playwright e2e
  script, since there's no UI surface here to drive.

  **Still open**: gojiberry likely wants its own equivalent CI workflow
  too (no sibling-checkout complexity there, since it's the dependency,
  not the dependent) -- a separate, simpler task in that repo, not
  attempted here. The workflow doesn't pin gojiberry's checkout to a
  specific ref, tracking its own `main` instead (matching what local
  dev already assumes -- `../gojiberry` is just "whatever's checked out
  there"); worth reconsidering if that ever causes a flaky/surprising
  CI break unrelated to this repo's own change.

  **Real bug found on the first actual CI run, not caught locally**:
  both jobs' own "Checkout gojiberry" step failed --
  `elaous/gojiberry` is a private repo, and the default
  `${{ github.token }}` a workflow run gets is scoped only to the
  repository it's running in (`OnDesign`), so it can't read a second,
  different private repo even inside the same org -- surfaced as
  `actions/checkout`'s own default-branch-lookup API call returning a
  plain 404 (`Not Found`), not an obviously-permissions-shaped error,
  since GitHub returns 404 rather than 403 for a repo the token can't
  see at all. Nothing in this repo's own local sandbox exercises real
  GitHub Actions auth, so this genuinely couldn't have been caught
  before a live run. Fixed with `ref: main` (skips the failing
  default-branch lookup entirely, since the ref is now already known)
  plus a **deploy key**, not a personal access token: `ssh-key:
  ${{ secrets.GOJIBERRY_DEPLOY_KEY }}` on both jobs' own gojiberry
  checkout step, `actions/checkout`'s own first-class mechanism for
  exactly this "let workflow A read repo B" case. A deploy key is
  inherently scoped to exactly the one repository it's added to
  (read-only here), unlike a PAT that's tied to a whole user account
  even when fine-grained -- the initial fix used a PAT-shaped
  `GOJIBERRY_CHECKOUT_TOKEN` secret; switched to a deploy key once a
  narrower option was actually available. Passing CI still needs a
  one-time setup only a repo admin can do (not something this session
  can do itself): generate an SSH keypair, add the public half as an
  `elaous/gojiberry` deploy key (Settings -> Deploy keys, write access
  unchecked), and add the private half as this repo's own
  `GOJIBERRY_DEPLOY_KEY` secret (Settings -> Secrets and variables ->
  Actions) -- see `ci.yml`'s own doc comment for the exact steps.

  **A second real bug, surfaced only once the checkout itself started
  working**: with the deploy key in place, `go build` (native and
  wasm both) then failed with `unknown field Timeout in struct
  literal of type browser.FetchOptions` and `undefined:
  browser.EstimateStorage` across half a dozen files. Not a code bug
  -- `ref: main` was checking out a real, but *stale*, gojiberry:
  `FetchOptions.Timeout` (task #169) and `EstimateStorage` (task
  #177) both exist only on the matching `claude/session-3mtmow`
  branch in gojiberry, never yet merged to its own `main`, since
  gojiberry and OnDesign are developed in lockstep on same-named
  session branches in this workflow, not merged to `main` after every
  change. Fixed by tracking `${{ github.head_ref || github.ref_name
  }}` instead of a hardcoded `main` -- the PR's own source branch for
  `pull_request` events, the pushed branch for `push` events -- so CI
  checks out whichever gojiberry state actually matches what's under
  test. This assumes a same-named branch exists in gojiberry too
  (true today by convention, not guaranteed forever); if it's ever
  not, the checkout step fails with a clear "couldn't find remote
  ref" error rather than silently building against a mismatched
  gojiberry and passing for the wrong reason.

  **A third real bug, surfaced only once the build itself started
  passing**: the `e2e` job's own `go test ./...` step failed inside
  `verify_export.ts`'s PDF-export check with `Executable not found in
  $PATH: "pdftotext"`. Not a code or test bug -- `verify_export.ts`
  deliberately shells out to `pdftotext` (from `poppler-utils`) to
  check the exported PDF's own text content with a real, font-aware
  extractor rather than hand-parsing `gopdf`'s own output byte layout.
  `poppler-utils` happens to be preinstalled in this sandbox's own dev
  image, which is exactly why this never showed up in any local run --
  a bare `ubuntu-latest` GitHub Actions runner doesn't ship it. Fixed
  by adding an explicit `sudo apt-get install -y poppler-utils` step to
  the `e2e` job, right before the existing "Install e2e dependencies"
  step.

- **Opt-in, command-only telemetry for debugging (task #178).** New
  `editor/telemetry` package, split the same way `grammarllm` already
  is: `telemetry.go` (pure, natively testable -- no js/wasm dependency
  at all) and `fetch.go` (`//go:build js && wasm`, the actual POST).
  `Commands` is a fixed, hand-curated allowlist -- every
  `model.CommandOrder` keybinding-dispatched command (bold, undo,
  selectAll, ...) plus a handful of toolbar-only actions the roadmap's
  own examples called out (`insertTable`, `export-txt`/`-html`/`-rtf`/
  `-epub`/`-pdf`/`-docx`/`-md`) -- and `Recorder.Record` silently drops
  anything not on it, a real structural constraint (verified by
  `telemetry_test.go`'s own `TestRecordIgnoresAnythingNotOnTheAllowlist`),
  not just caller discipline. `Recorder.Flush` returns the accumulated
  `Payload` (`intervalStart`/`intervalEnd`/`commands` -- a map of
  identifier to count, nothing else) and resets the window; `ok` is
  false when nothing fired, so a caller can skip an empty POST.

  `AppConfig` gained two new fields, deliberately kept separate rather
  than the "URL set means on" shape every other `*BackendURL` field
  here already takes: `TelemetryEnabled` (a person's own consent,
  false by default) and `TelemetryBackendURL` (where to send it, empty
  by default, no hardcoded vendor endpoint -- the same shape
  `TranslateBackendURL`/`GrammarBackendURL`/`VoiceBackendURL` already
  use). Both have to be true before anything sends: for a self-hosted,
  possibly multi-user deployment, an operator configuring a collector
  isn't the same thing as the person sitting at the keyboard
  consenting to it. The Settings panel (`ui/settingspanel.gox`) shows
  the exact payload shape in a visible `<p>` next to the checkbox, not
  only in a hover tooltip -- the roadmap entry called for this
  explicitly.

  `editor`'s own `telemetry_wiring.go` ties it together:
  `recordTelemetryCommand` (a no-op unless both config fields are set,
  so nothing accumulates in memory at all for a user who never opted
  in) is hooked at three dispatch points -- `keybindings.go`'s
  `runCommand` (every keyboard-shortcut-driven command),
  `export.go`'s `exportAs` (the format switch is already a hard
  allowlist of its own), and `table.go`'s `commitTablePanel`.
  `applyTelemetryConfig` starts or cancels a self-rescheduling
  `SetTimeout` (`scheduleTelemetryFlush`, `telemetryFlushIntervalMs` =
  20s, the same self-rescheduling shape `save()`'s own one-shot
  debounce uses, just recurring) -- called once at startup and again
  on every settings save, so toggling telemetry off actually cancels
  the pending timer rather than letting it fire once more against a
  now-unconfigured backend. `flushTelemetryNow` sends under a
  `tryBeginAsync`/`endAsync` guard (task #164) in its own goroutine,
  silently dropping a delivery failure -- telemetry is best-effort
  background reporting with no user-facing error state of its own.

  New tests: `telemetry_test.go`'s `Recorder`/allowlist coverage
  (ignoring off-list identifiers, accumulating counts, `Flush`
  resetting the window, `IsCommand`); `model/config_test.go` extended
  for the two new fields; and `e2e/verify_telemetry.ts`, which mocks
  the configured collector's own `/telemetry` endpoint via
  `page.route` (fulfilling every request including the CORS preflight
  a JSON POST triggers, the same shape
  `verify_canvascontextmenu.ts`'s own translate-backend mock already
  uses) and proves three things a UI-only test couldn't: configuring a
  backend URL alone sends nothing until the checkbox is actually
  checked; firing Ctrl+B twice and Ctrl+Z once produces exactly
  `commands: {bold: 2, undo: 1}` once the flush interval elapses; and
  the wire bytes never contain the document's own text or any field
  beyond `commands`/`intervalStart`/`intervalEnd`.

  **Still open**: the command allowlist is deliberately narrow --
  most toolbar-only actions (insert image, insert link, most panel
  opens) aren't instrumented, only the keybinding-dispatched set plus
  the two explicitly-named exceptions the roadmap called out. Widening
  it is a matter of adding more `recordTelemetryCommand` call sites and
  allowlist entries, not a design change.

- **Braille transcription/embossing export (task #180).** New
  `gojiberry/brailleserver`: the same environment-configured, CORS-
  open, single-binary shape as `voiceserver`, wrapping liblouis's own
  `lou_translate` CLI (`POST /translate` pipes text into its stdin and
  reads the ASCII-braille text it writes to stdout -- liblouis's own
  default output encoding, and already BRF's own on-the-wire
  representation, so no re-encoding is needed downstream).
  `LouTranslateBinary` left unset reports `503` rather than refusing
  to start; `Table` picks the default translation table
  (`en-us-g2.ctb`, contracted Grade 2 US English out of the box),
  overridable per request via the JSON body's own `table` field.
  `Server.translate` is a swappable func field, the same shape
  `voiceserver`'s own `speak`/`transcribe` fields establish, so tests
  cover the full HTTP surface without a real liblouis install.
  `cmd/brailleserver`/its own Dockerfile mirror `cmd/voiceserver`'s.

  On the OnDesign side: `editor/braille` (js&&wasm) is a thin fetch
  wrapper, the same shape `editor/translate`'s own `Fetch` takes for
  `translateserver`. `AppConfig` gained `BrailleBackendURL`, same
  footing as every other `*BackendURL` field -- empty by default, no
  hardcoded vendor endpoint. `editor/export` gained a `BRF` type.

  **Diverged from the original roadmap sketch in one honest way,
  found while actually building it**: the sketch said BRF would be
  "an Exporter implementation the same way DOCX/EPUB/etc. already plug
  in," but every existing `Exporter` is a pure, synchronous
  `Snapshot -> bytes` function -- real transcription needs a network
  round trip (liblouis has no Go binding, so correct Grade 1/Grade 2
  contraction can only run server-side), which doesn't fit that
  contract at all. Resolved by leaning on `Exporter`'s own doc comment,
  which already anticipated "a future format needing configuration...
  would carry it as its own struct fields, set before Export is
  called": `BRF{Braille string}.Export` just returns `Braille`'s own
  bytes verbatim, and the real work (the actual `braille.Fetch` round
  trip) happens one layer up, in a new `export_braille.go`. Braille
  export is consequently wired as its own async, guarded action
  (`exportBRF`, called directly from the File menu) rather than one
  more case in `exportAs`'s existing synchronous switch -- the same
  shape `toggleReadAloud`/`translateSelection` already take for a
  backend-required feature with no offline fallback. With no
  `BrailleBackendURL` configured, `exportBRF` shows an explanatory
  `Alert` (`voiceover.go`'s own established precedent) instead of
  attempting anything: unlike Translate's own Google Translate tab,
  there's no reasonable client-side fallback for real transcription.

  New tests: `gojiberry/brailleserver/server_test.go`'s HTTP-surface
  coverage (503 unconfigured, 400 empty text, per-request table
  override, 502 on a `lou_translate` failure, CORS headers, and
  `ConfigFromEnv`'s own Grade-2 default); `editor/export/brf_test.go`
  (`BRF.Export` returns its own `Braille` field verbatim regardless of
  `Snapshot` content); `model/config_test.go` extended for the new
  field; and `e2e/verify_braille.ts`, which confirms the "configure a
  backend first" alert with nothing set, then mocks the configured
  collector (fulfilling the CORS preflight a JSON POST triggers, the
  same shape `verify_canvascontextmenu.ts`'s own translate mock
  already uses) and confirms a real `document.brf` download comes back
  with the mocked backend's own translated content, and that the
  request sent to it carries the document's plain text, not
  canvas-rendered formatting.

  **Still open**: no client-side Grade 1/Grade 2 picker in the
  Settings panel -- the server's own configured default table is
  authoritative for now, matching this task's own v1 scope; "routed
  straight to a connected embosser" (the sketch's other output path,
  alongside downloadable `.brf`) wasn't attempted, since a `.brf`
  download is already what real embosser software consumes directly.

- **Snippets: dictionary/bibliography/reference/quote entries (task
  #102).** New `model/snippets.go`: `Snippet{ID, Name, Category,
  Description, Lines []SnippetLine}`, `BuiltinSnippets` (five entries
  -- Dictionary Entry, Bibliography Entry in both APA and MLA style,
  Reference/Footnote, Block Quote), `SnippetByID`, and
  `InsertSnippet(d, s)`, which inserts `s`'s own `Lines` at the
  document's current primary cursor. Same "ship a curated, fixed
  built-in list, not a whole authoring subsystem" cut the earlier
  document-templates entry above already took, for the same reason:
  no user-authored/saved snippets in v1, just this list. The one real
  design difference from `model/templates.go`'s own `ApplyTemplate`
  (task #94) is *where* the content lands -- a template populates a
  brand new, otherwise-empty document, while a snippet inserts into
  whatever document is already open, at wherever the cursor already
  is, which needed its own insertion logic rather than reusing
  `ApplyTemplate`'s.

  `InsertSnippet` mirrors `InsertTable`'s own two-branch shape
  (`blocks.go`) exactly, including its newline accounting: if the
  cursor sits in an empty paragraph, that line is reused in place
  (`len(s.Lines)` newlines -- one trailing beyond a plain join, so the
  empty line's own empty suffix becomes a fresh blank paragraph right
  after the snippet, ready to keep typing in); otherwise the current
  line is split, with one additional leading newline, so the
  cursor's own before/after text on both sides survives as its own
  unchanged block and the *original* suffix text -- not a separate
  blank paragraph -- is what follows the snippet, exactly like
  `InsertTable`'s own `TestInsertTableSplitsANonEmptyLine`. Multi-
  cursor selections collapse to the primary cursor first, the same
  "there's no sane multi-cursor reading of this" precedent
  `InsertTable`/`InsertFormula` both already set.

  On the browser side: `editor/snippets.go` (js&&wasm) mirrors
  `templates.go`'s own `wireTemplatesPanel`/`renderTemplatesList`
  shape -- `#snippets-panel` (`ui/snippetspanel.gox`, `SnippetsPanel`)
  is a static, render-once list, reached from the File menu's new
  "Insert Snippet…" item (`filemenu.go`/`ui/filemenu.gox`) the same
  way "New from Template…" already is. `renderSnippetsList` groups
  cards under a `.snippet-category` heading per `Snippet.Category`
  (Dictionary/Bibliography/Reference/Quote) rather than
  `renderTemplatesList`'s flat list, since grouping is what actually
  helps someone scanning for "a citation" versus "a definition" among
  five otherwise similarly-shaped cards. Each card reuses
  `TemplatesPanel`'s own `.template-item`/`-label`/`-meta`/`-actions`
  CSS, the same "same visual shape, don't duplicate the rules" call
  `templates.go`'s own doc comment already made for `VersionPanel`.
  Picking a card calls `insertSnippet`, which runs
  `model.InsertSnippet` against the document already open, closes the
  panel, and redraws/saves -- no cursor-position capture at open time
  the way the (non-modal, toolbar-anchored) Insert Table dialog needs
  (`table.go`'s own `tablePanelCursor`), since `#snippets-panel` is a
  full-viewport modal like every other Settings-style panel here,
  which already blocks the cursor from moving while it's open.

  New tests: `model/snippets_test.go` -- `TestInsertSnippetConverts
  AnEmptyParagraphInPlace`/`TestInsertSnippetSplitsANonEmptyLine`
  (mirroring `tables_test.go`'s own two `InsertTable` tests almost
  line for line, including re-checking `assertBlocksInvariant` after
  each), `TestInsertSnippetEveryBuiltinSnippetRoundTrips` (every
  built-in snippet, inserted mid-line, produces the expected block
  count and keeps `len(d.Blocks)` in sync with `len(d.LogicalLines())`),
  and `TestSnippetByIDUnknownReturnsFalse`. `e2e/verify_snippets.ts`
  drives the real panel: card/category-heading counts and labels,
  inserting Block Quote into the document's own single empty
  paragraph (reuse branch), then inserting Dictionary Entry mid-line
  into "hello world" (split branch) and confirming "hello" and
  "world" both survive as their own separate, unmerged text on either
  side of the inserted snippet.

  **A real bug caught before ever running, not after**: the first
  draft of `InsertSnippet`'s split branch didn't add the extra leading
  newline `InsertTable`'s own formula does, which would have silently
  merged any real text after the cursor into the snippet's own last
  line's block instead of preserving it as its own block -- exactly
  the kind of adjacent-content corruption a structural insert must
  never cause. Caught by re-deriving `InsertTable`'s own exact
  newline/segment-merging accounting from its source and its two
  existing tests before writing this function's own equivalent logic,
  rather than assuming a first draft that merely "looked right" was
  correct; `TestInsertSnippetSplitsANonEmptyLine` now pins the fixed
  behavior down directly.

- **Full app documentation with screenshots (task #103).** New
  `docs/USERGUIDE.md`: a user-facing tour of the app (getting
  started, writing & formatting, the File menu, structural content,
  styles, page layout, collaboration, document management, finding
  things, spelling & grammar, outline, accessibility, configuration),
  distinct from `ARCHITECTURE.md`'s own developer-oriented file-by
  -file walkthrough. Scoped as a v1 the same way several other large
  -surface tasks here have been: one real screenshot per major
  feature area (19 total) rather than one per every single toolbar
  button across this app's now ~180-item feature list.

  Screenshots are real, not mocked up: `editor/e2e/screenshots.ts`, a
  new one-off capture script (not a test -- deliberately not
  registered in `editorE2EScripts`, so `go test` never runs it) that
  drives the actual running app through Playwright the same way every
  `verify_*.ts` script does, just calling `page.screenshot()` instead
  of asserting on `#doc-state`. Hides `#doc-state` itself via an
  injected style tag before capturing (real page content, there for
  e2e scripts to assert against, not meant for a reader's eyes) --
  without touching the actual page every other script still relies on
  it being visible in.

  **Two real bugs found while writing this, neither by any existing
  test**: (1) a first draft's screenshot of the document outline
  applied a *named paragraph style* ("Heading 1" via `#toolbar-style`)
  to a line and expected it to show up in the Outline panel -- it
  didn't, because `model.Outline()` (`model/outline.go`) reads a
  block's own `Kind` (`BlockHeading1`/`2`/`3`), not its `StyleName`;
  `#toolbar-style`'s own `<select>` only ever sets the latter
  (`main.gox`). Not a bug in the app, just a wrong assumption in the
  capture script -- fixed by using the `"# "` Markdown shortcut
  instead, the same way a real person would actually create a
  heading. (2) A genuine app bug: the File menu's "Import Word
  Document…" item rendered as literal text
  ("upload_file") instead of its own icon glyph. Root cause: task
  #173's self-hosted Material Symbols icon font is a hand-curated
  subset (`assets/fonts/material-symbols-outlined.woff2`,
  `index.html`'s own doc comment already flagged "add a new icon here
  by re-running the same fetch-and-vendor step") that nothing
  enforces staying in sync -- `upload_file` (task #171) and roughly
  three dozen other icon names introduced across later features
  (`content_paste` for this session's own task #102 Insert Snippet…,
  several canvas-context-menu actions, the Read Aloud/Dictation
  toggle icons, and more) were never added back into the vendored
  subset after task #173 first generated it, so those specific menu
  items/buttons silently fell back to rendering the literal ligature
  text. Fixed by collecting every icon name actually passed to
  `iconSpan`/`iconBtn`/`iconBtnNode`/`fileMenuItem` across every
  `ui/*.gox` file, plus the two imperatively-built menus that bypass
  those helpers (`canvascontextmenu.go`, `documentmanager.go`'s own
  `menuIcon`) and any icon name toggled at runtime via
  `SetTextContent` (`voiceover.go`/`dictation.go`'s own mic/stop
  swap, `main.gox`'s own edit/visibility view-mode swap) -- 95 names
  in total, up from the original ~54 -- then re-running task #173's
  own fetch-and-vendor step against that full list. `index.html`'s
  own doc comment updated to record both what happened and that this
  list has to be kept current by hand going forward, since nothing
  here currently tests rendered glyph shape.

- **Build-time feature config for constrained deployments (task
  #181).** Two real Go build tags, each pairing a real implementation
  file with a matching stub under the negated tag -- `Main()` (and
  every caller generally) never branches on which build it's in, the
  same "one file compiles in, a matching stub compiles out" shape
  task #170's own `authgate.go` established for `-ldflags`, just via
  `-tags` here since the point is excluding code from `main.wasm`
  outright, not gating a linked-in runtime flag:

  - `ondesign_no_docx` excludes both DOCX import and export together
    (they share `github.com/gomutex/godocx`, and there's no real
    deployment reason to want one without the other):
    `model/exportsnapshot_docx.go`/`_stub.go` for
    `Document.ExportDOCX` (`export.go`'s own "docx" `exportAs` case
    needed no change at all -- it already treats an `ExportDOCX`
    error the same silent-no-op way EPUB/PDF do), and
    `docximport_wire.go`/`docximport_wire_stub.go` for the File
    menu's own Import Word Document… wiring, whose stub keeps the
    menu item clickable but explains why nothing happens via a plain
    `window.alert`, the same posture `voiceover.go`/`dictation.go`
    already take for a backend that isn't configured.
  - `ondesign_no_hyphenation` excludes just the pattern-loading half
    of task #97's hyphenation logic. `model/hyphenation.go` was split
    into the always-present, dependency-free geometry functions
    (`IsHyphenWordChar`, `HyphenationBreak`) and a new
    `model/hyphenation_patterns.go`/`_stub.go` pair for
    `HyphenatePositions` (`github.com/speedata/hyphenation` plus the
    embedded `hyph-en-us` pattern file) -- the stub always returns no
    candidates, which `HyphenationBreak`'s own existing "no candidate
    fits, fall back to plain character-level wrap" path already
    handles with zero further special-casing anywhere else.

  `make wasm-minimal` builds with both tags at once; either can also
  be passed alone via `-tags`. New `buildtags_test.go` compiles all
  three combinations for `GOOS=js GOARCH=wasm` on every `go test ./...`
  run -- a real regression guard against a future change to either
  real implementation's own signature silently breaking its stub,
  without the cost of a full browser-driven e2e pass for logic this
  simple (a pure `return nil`/`return error`).

  **Real, measured `main.wasm` size deltas** (`GOOS=js GOARCH=wasm go
  build -o main.wasm ./cmd/ondesign`, with vs. without each tag --
  written directly into each stub's own doc comment, not guessed):
  `ondesign_no_docx` alone saves 1,473,387 bytes (~1.41MB, ~10.3% of
  the 14,239,988-byte full build); `ondesign_no_hyphenation` alone
  saves 35,299 bytes (~34.5KB, ~0.25%); both together save 1,509,285
  bytes (~1.44MB, ~10.6%).

  **Diverged from this task's own original roadmap sketch in two
  honest ways, found while actually scoping it.** First, the sketch
  had explicitly sequenced this whole task after ROADMAP.md's own
  "Performance testing and memory-leak detection" entry landed with
  real numbers, reasoning that a feature-flag file's own comments
  claiming "this one's expensive" without a real measurement behind
  them would be exactly the kind of unverified assertion this
  project's own documentation culture (LIMITS.md, PRIVACY.md) avoids
  elsewhere. That larger entry is *still* not started -- runtime heap
  growth over a long session, `js.Func`/DOM-listener leak auditing,
  and the rest of its own scope remain exactly as open as before.
  What actually unblocked this task: realizing the specific
  measurement *this* task needs -- each optional subsystem's own
  static WASM binary-size contribution -- is a narrower, directly
  answerable question via a differential `go build` (with vs. without
  a candidate's own code), not something needing long-running
  scripted heap-sampling infrastructure at all; the sketch had
  conflated "needs real measurement, not a guess" (true, and honored
  here) with "needs *that specific* measurement effort" (not true).
  Second, the sketch's own list of likely-heavy candidates --
  voice/dictation, signing, storage backends, scripting, spellcheck --
  turned out mostly wrong once actually checked against this
  codebase's real dependency graph: storage backends are a thin HTTP
  client with no embedded database driver (the real Postgres/Mongo/S3
  drivers live server-side, in gojiberry's own docstore, never
  compiled into `main.wasm` at all), voice/dictation and signing lean
  entirely on browser/`crypto/ecdsa` stdlib APIs with no heavy
  third-party dependency, and scripting has no embedded JS engine
  (`syscall/js` calls out to the browser's own). Of everything
  checked, only two real third-party dependencies turned out to be
  worth a flag at all -- `godocx` and `speedata/hyphenation`. PDF
  export (`github.com/signintech/gopdf`, plus `golang.org/x/image` for
  its own image handling) was considered as a third candidate but left
  unflagged for v1: `print.go`'s own Print… (task #93) calls the exact
  same `Document.ExportPDF()`, so an isolated PDF-only exclusion would
  also silently break Print, an awkward coupling not worth taking on
  for one format's own binary-size savings.

- **Infra deploy options via go-cloud, first concrete slice: a
  `BlobAdapter` for gojiberry's own docstore (task #174).** New
  `gojiberry/docstore/blob.go`: `BlobAdapter` implements `Adapter`
  (`Save`/`Load`/`List`/`Delete`) directly on top of
  [go-cloud](https://gocloud.dev)'s `*blob.Bucket` -- a portable
  client library, not an infra-provisioning tool, opened by URL
  scheme (`blob.OpenBucket(ctx, "file:///...")` vs `"s3://..."` vs
  `"gs://..."` vs `"mem://"`, the driver picked at runtime by which
  `gocloud.dev/blob/*` package a given binary blank-imports, `fileblob`
  and `memblob` blank-imported here). Registered as `"blob"` under the
  same `RegisterAdapter` self-registration convention every other
  backend uses, config `BlobConfig{URL, Prefix}` -- `Prefix` plays the
  same role `S3Config.Prefix` already does. Deliberately additive, not
  a replacement: `S3Adapter`/`LocalFSAdapter` both stay exactly as
  they are, so no existing deployment's own `GOJIBERRY_DOCSTORE_BACKEND`
  config needs to change.

  This is the roadmap entry's own concretely-named deliverable ("fold
  `S3Adapter`/`LocalFSAdapter` into a single go-cloud-backed
  implementation") landed as a genuinely new, parallel option rather
  than a swap -- the AWS-SDK-vs-`os`-package split between the two
  existing adapters collapses into "which URL scheme was configured"
  for anyone opting into `"blob"`, and GCS support (previously absent
  entirely) comes along for free as a third scheme, no new adapter
  code needed for it at all.

  New `docstore/blob_test.go`, following the same
  `testAdapterConformance` shared-behavioral-contract pattern every
  other backend's own test file already uses (`s3_test.go`,
  `localfs_test.go`), plus its own prefix-handling and
  `BuildAdapter("blob", ...)` config-wiring tests -- all run against a
  real `*blob.Bucket` opened with `"mem://"` (memblob, go-cloud's own
  in-memory driver), not a hand-written fake, since go-cloud already
  ships one that needs no live cloud credential.

  **A real dependency-resolution snag, worth recording**: adding
  `gocloud.dev` and running a plain `go mod tidy` failed with an
  "ambiguous import" error for `cloud.google.com/go/compute/metadata`
  -- `go mod tidy` pulls in a directly-imported package's own *test*
  dependencies too (`gocloud.dev/blob`'s own tests exercise its GCS
  driver, `cloud.google.com/go/storage`, which wants a newer, split-out
  `cloud.google.com/go/compute/metadata` module), and gojiberry's
  existing (unrelated, pre-existing) dependency on
  `github.com/spf13/viper` pinned an old `cloud.google.com/go/compute
  v1.6.1` that still bundled its own `metadata` package internally --
  two different modules providing the same import path at once, which
  Go's module resolution correctly refuses to guess between. Fixed by
  explicitly bumping `cloud.google.com/go/compute` to a version past
  where that split happened (`v1.65.0`) before re-running `go mod
  tidy`, letting MVS's own "highest version wins" resolve the ambiguity
  cleanly rather than picking a side by hand. `go tool golangci-lint`
  and `go test ./...` both confirmed clean (the only lint findings are
  three pre-existing, unrelated `errcheck` issues in `auth_test.go`)
  after the fix. OnDesign's own `go.mod`/`go.sum` needed a matching
  `go mod tidy` too, since its `replace github.com/elaous/gojiberry =>
  ../gojiberry` directive picks up gojiberry's new transitive
  dependency graph directly.

  **Still open**, matching this entry's own roadmap pointer: the
  `deployment`/`platform` two-enum config switch and the
  `Deployer`/`ResourceProvisioner`-shaped Go interface this codebase
  would own are both not started. `BlobAdapter` demonstrates go-cloud's
  own value concretely but isn't yet wired into any config-driven
  deployment switch -- a deployer wanting it today configures
  `GOJIBERRY_DOCSTORE_BACKEND=blob` directly, the same way every other
  backend already works, not through a higher-level `deployment=aws`/
  `gcp` setting that doesn't exist yet.

- **Example plugins, including a just-for-fun Clippy-style helper
  (tasks #104/#109).** New `editor/examples/plugins/`: three real,
  working plugins for the scripting system (task #71, `plugin.go`),
  each a plain `.js` file with no build step -- paste into the
  Plugins panel and click Load, same as any other plugin.

  - `word-stats.js` exercises the read-only half of the `OnDesign.*`
    API: `getText()` alone, reporting word/character counts and an
    estimated reading time (200 words/minute).
  - `straighten-quotes.js` exercises the write half:
    `findReplace(oldText, newText)`, normalizing "smart"/curly quotes
    and en/em dashes back to plain ASCII throughout the document --
    useful before pasting into something that mishandles Unicode
    punctuation. Deliberately goes curly-to-straight, not the reverse:
    `findReplace` is a literal, whole-document substitution with no
    positional "opening vs. closing quote" logic, which the straight
    -to-curly direction would actually need and this doesn't.
  - `clippy.js` (task #109) is the just-for-fun one: a Clippy-style
    helper offering unsolicited (and entirely harmless -- it only
    calls `OnDesign.log`, never edits the document) writing tips from
    a fixed list, picked at random each time its own registered
    command runs.

  `editor/examples/plugins/README.md` documents how to load one and
  the full `OnDesign.*` surface for writing a new one.

  New `e2e/verify_pluginexamples.ts` drives all three through the
  real Plugins panel end to end -- reading each file's own actual
  shipped contents (not a copy pasted into the test script) via
  `fs.readFileSync`, so what's tested is exactly what a user would
  paste in themselves, running each plugin's own registered command,
  and asserting on its real effect (the reported word count, the
  document's own text after straightening, the tip appearing in the
  log). One real timing issue caught while writing it: the Plugins
  panel doesn't auto-close between loads, so a second `#toolbar-plugins`
  click (to load the next plugin) timed out -- the still-open modal's
  own overlay was intercepting the click meant for the toolbar button
  sitting behind it. Fixed by explicitly closing the panel
  (`#plugins-close`) at the end of each phase before starting the
  next.
- **Electron desktop port (task #175).** New top-level `electron/`:
  a real, installable desktop app packaging the existing
  `editor/main.wasm`/`index.html` bundle completely unmodified.

  `electron/main.js` is the whole main-process integration layer:
  it serves `../editor` over a real local HTTP server (127.0.0.1, an
  OS-assigned port), then points a `BrowserWindow` at it. Deliberately
  not a bare `file://` load -- Chromium refuses to `fetch()` a WASM
  module from a `file://` origin (no Content-Type, and `file://`
  fetches are opaque/CORS-blocked for anything but the top-level
  navigation itself), so `main.wasm` would never load. A plain local
  HTTP server sidesteps that the same way `editor_test.go`'s own
  `httptest.NewServer` already does for the browser-based e2e suite.

  `electron/e2e/verify_electron.ts` drives the real packaged app end
  to end via Playwright's own Electron-application support
  (`playwright._electron`): launches it, types into the real
  canvas-rendered editor running inside it, and asserts the typed text
  lands in `#doc-state` -- the same round trip `editor/e2e`'s own
  scripts assert against a plain browser tab, just through Electron's
  own app shell instead. `electron/electron_test.go`'s
  `TestElectronEndToEnd` wraps it in `go test`, skipping (not failing)
  when `node`, `xvfb-run`, or either directory's own `node_modules`
  install aren't available, mirroring every other e2e test's own
  posture in this repo.

  One real, non-obvious debugging finding along the way: unlike every
  other e2e script in this repo (which all run under bun -- see
  `editor/editor_test.go`'s own doc comment), `verify_electron.ts` has
  to run under plain `node`. Playwright's `_electron` support attaches
  to a launched Electron app by reading its stderr line by line,
  waiting for its own `Debugger listening on ws://...`/`DevTools
  listening on ws://...` startup announcements before it will do
  anything else -- confirmed by hand that the underlying Electron
  process really does print both lines correctly and really does open
  a real, working window (checked via a raw, no-Playwright launch with
  an explicit `--remote-debugging-port`, and separately by curling its
  DevTools `/json` endpoint) -- but `electron.launch()` itself hung
  past its own 30s timeout every single time it was tried under bun's
  own `child_process` stdio implementation, never printing so much as
  "electron launched." The exact same script, byte for byte, worked on
  the first try under `node`. Every other e2e script's own
  `chromium.launch()` call never hits this at all: it talks to
  Playwright's bundled browser over a dedicated pipe/websocket
  transport, not Node's `readline`-over-stderr, so bun's own stdio
  quirk (whatever it turns out to be) never gets exercised there.
  `node`'s own built-in TypeScript type-stripping runs
  `verify_electron.ts` directly with no separate build/transpile step,
  so the switch cost nothing beyond picking a different interpreter in
  `electron_test.go`.

  Also worth recording since it wasn't obvious going in:
  `electron.launch()` needs its own real app-path argument (`'.'`) in
  its own `args` even though `cwd` is already set to the app's own
  directory -- omitting it (tried once, on the theory that `cwd` alone
  should be enough) left Electron with no app to load at all, which
  hung `firstWindow()` for an entirely different reason than the
  bun/node divide above and cost real time to tell apart from it.

  **Still open** (deliberately out of v1's own scope -- see
  `electron/README.md`): real OS Open/Save dialogs in place of the
  editor's existing download/upload-file round trips, and local
  machine font enumeration for the font picker. Both are genuine wins
  Electron's main process could provide over a plain browser tab, but
  neither blocks a real installable desktop app from existing, which
  is v1's own bar.

  Deliberately not wired into `.github/workflows/ci.yml` yet: that
  workflow's own `e2e` job runs on bare `ubuntu-latest` and only
  installs the system libraries Playwright's own `--with-deps
  chromium` knows it needs, and this repo's own experience with
  `verify_export.ts`/`pdftotext` earlier is a direct warning that a
  bare runner is missing dependencies this sandbox's own dev image
  quietly already has -- Electron's bundled Chromium likely needs a
  similar (not necessarily identical) native-lib set, unverified from
  here. `TestElectronEndToEnd` skips cleanly, not fails, when its own
  infra (`node`, `xvfb-run`, either directory's `node_modules`) isn't
  present, so leaving CI untouched costs nothing today; wiring it in
  needs a real GitHub Actions run to confirm what `apt-get install`
  line (if any) Electron itself actually needs first, the same way
  poppler-utils got added for `pdftotext` only after a real failure
  showed it was missing, not guessed at in advance.
- **Electron: a real native Save dialog for File > Export (task
  #175 follow-on).** `electron/main.js`'s new `wireNativeSaveDialog`
  hooks `will-download` on the window's own session and calls
  `dialog.showSaveDialogSync` before letting a download proceed,
  upgrading every one of `export.go`'s seven formats -- text and
  binary alike, since they all flow through the same session-level
  event regardless of MIME type -- from a silent save into the
  Downloads folder to a real OS "Save As" dialog. Needed zero changes
  to the renderer or any IPC bridge: Electron intercepts the download
  at the session level no matter how the page triggered it, so the
  whole upgrade lives entirely in the main process.

  `showSaveDialogSync`, not the async form, is deliberate:
  `will-download` fires synchronously as part of navigation/download
  handling, and the synchronous dialog call blocks that handler until
  the user picks a path or cancels -- the async form would let the
  download proceed to its default path before the dialog's own
  promise resolved, defeating the point.

  New `electron/e2e/verify_electron_export.ts` drives the real File >
  Export menu (three real clicks, mirroring `editor/e2e/verify_export.ts`'s
  own `exportViaFileMenu`) with `dialog.showSaveDialogSync` mocked via
  Playwright's own `app.evaluate` -- monkey-patching the module
  function inside the running main process for the test's own
  lifetime, the officially documented way to test Electron native
  dialogs, since nothing in a headless sandbox can click through a
  real one. Asserts the exported file actually lands, with the right
  content, at the path the mock "chose," and separately that
  cancelling the dialog (`showSaveDialogSync` returning `undefined`,
  its own real "canceled" value) writes nothing and doesn't wedge the
  app for the next export. `electron_test.go`'s `TestElectronEndToEnd`
  now runs both e2e scripts as parallel subtests
  (`electronE2EScripts`), mirroring `editor_test.go`'s own
  `editorE2EScripts` shape.

  One assumption in the original task #175 ROADMAP sketch turned out
  to be wrong once actually checked: the sketch framed *both* halves
  of "Open/Save dialogs" (upload *and* download) as gaps Electron's
  `dialog` module would need to close. The upload half never was one
  -- `<input type="file">` (`images.go`'s own image-insert flow,
  `docximport_wire.go`'s DOCX import) already shows a real native OS
  file picker in any Chromium-based context, browser tab included,
  since that's just how the element behaves. Only the download half
  (no equivalent native "Save As" exists in a plain browser tab, just
  a silent save-to-Downloads or a browser-chrome download prompt) was
  a real gap, and it's the one this entry closes. Local machine font
  enumeration for the font picker remains open.
- **Electron: local machine font enumeration (task #175 follow-on).**
  Closes the last open item from task #175's own original ROADMAP
  sketch (and the Typography entry's own "local machine fonts once an
  Electron desktop build exists" note). `electron/main.js` registers
  an `ipcMain.handle('list-fonts', ...)` backed by the `font-list` npm
  package (shells out to each OS's own font-enumeration mechanism --
  `fc-list` on Linux, confirmed working in this sandbox), and new
  `electron/preload.js` exposes it to the page as
  `ondesignElectron.listFonts()` via `contextBridge` -- the sanctioned
  way to cross the `contextIsolation: true` boundary `main.js`'s
  `BrowserWindow` already sets, rather than turning that protection
  off.

  `editor/fontpicker.go` gained `systemFontsAvailable`/
  `loadSystemFonts`: a new `fontEntry` `Source` value, `"system"`,
  alongside the existing `"builtin"`/`"local"`/`"google"` -- and, like
  `"builtin"`, needs no `@font-face` or stylesheet `<link>` at all,
  since a font actually installed on the user's own machine is already
  resolvable by family name the same way `"serif"`/`"monospace"` are.
  `loadSystemFonts` runs unconditionally (not gated behind `?fonts=`
  the way the existing fontserver fetch is, since local font
  enumeration depends only on which shell this build is running
  inside, not on any deployer configuration), under its own
  `tryBeginAsync`/`endAsync` key (`"load-system-fonts"`, distinct from
  `"load-fonts"`) so it can run independently of, and concurrently
  with, the fontserver fetch with no ordering dependency between them.
  Degrades to "no system fonts offered" -- the same posture an
  unconfigured fontserver or a plain (non-Electron) browser tab
  already takes -- rather than surfacing an error the picker has no UI
  to show, both when `ondesignElectron` itself is absent and when
  `font-list`'s own enumeration command fails on an unsupported
  platform.

  New `electron/e2e/verify_electron_fonts.ts` opens the real font
  picker, confirms a font this sandbox actually has installed (DejaVu
  Sans) shows up in the list, picks it against a real selection, and
  asserts it actually applies -- no dialog-mocking needed here, unlike
  the Save-dialog e2e test: the real `font-list` package running
  against this sandbox's own real `fc-list` output is exactly what's
  under test. One real test bug caught while writing it: leaving the
  font picker panel open after the first assertion made the next
  `#toolbar-fontfamily-btn` click *close* it instead of reopening it
  (that button is a plain visibility toggle) -- fixed by pressing
  Escape to close the panel between phases.
- **Real Hunspell `.dic`/`.aff` dictionary parsing for the spell
  checker (task #135), English v1.** Task #135's own research
  concluded a from-scratch "Language Hub" repo would mostly duplicate
  existing open-source work (wooorm/dictionaries, hyph-utf8); the
  actionable path it identified instead was switching this spell
  checker itself from a flat word list to real Hunspell affix-
  compressed data. This is that switch, for English.

  New `editor/model/hunspell.go` parses a real `.aff` affix file and
  `.dic` word list and expands them into the exact
  `map[string]struct{}` shape `isKnownWord`/`SpellCheckRanges`/
  `SpellSuggestions`/`CompletionFor`/`DictFor` already consumed --
  meaning none of that already-tested logic needed to change at all,
  only where the word set comes from. Supports the subset of the
  Hunspell format needed for real inflection: single-level PFX/SFX
  rules (strip/affix/condition), all three flag-encoding modes real
  dictionaries actually use (default one-ASCII-byte-per-flag, `UTF-8`
  one-rune-per-flag, `long` two-ASCII-chars-per-flag), and the
  `NOSUGGEST`/`ONLYINCOMPOUND` flags. Deliberately does **not** support
  compounding (`COMPOUNDRULE`/`COMPOUNDFLAG` -- a narrow gap: English's
  own ordinal-number compounds like "11th"/"21st" aren't recognized,
  since they're formed by compounding two flagged fragments rather
  than simple inflection) or cross-product PFX+SFX combinations on the
  same stem (so a hypothetical word needing both a prefix *and* a
  suffix applied together wouldn't be generated) -- both real,
  intentional scope limits, not oversights, chosen to keep this a
  correct, well-tested slice rather than a from-scratch Hunspell
  reimplementation.

  Affix conditions are matched with a small hand-written per-position
  rune matcher, not `regexp` -- Hunspell conditions are always a flat
  concatenation of single-position matchers (`.`, `[abc]`, `[^abc]`,
  or a literal character), never quantifiers or groups, so a direct
  matcher is both simpler and measurably faster than compiling and
  running a full regexp engine for what's ultimately a fixed-length
  positional check.

  English's own embedded dictionary (`editor/model/dict/en_US.aff.gz`
  + `en_US.dic.gz`, replacing the previous `en.txt.gz`) now comes from
  the `hunspell-en-us` Debian package's own real Hunspell data
  (upstream: SCOWL, Kevin Atkinson's Spell Checker Oriented Word
  Lists) instead of dwyl/english-words' flat list -- see
  `editor/dict/README.md` for full provenance/license. Real, measured
  results, not estimates: the embedded pair is ~303KB gzip-compressed
  combined, versus the previous flat list's own ~1.1MB (~72% smaller),
  and expansion itself (parsing + generating every inflected form)
  takes ~75ms for the full ~79,000-stem English dictionary -- close
  enough to the previous flat-list decompression cost that this is not
  a page-load regression. One honest, non-improvement tradeoff: the
  expanded set has 159,821 words, fewer than the previous list's
  370,105 -- SCOWL's own curation deliberately excludes many rare/
  informal/archaic entries the dwyl list included; every word this
  repo's own existing `spell_test.go` suite (unchanged, still passing)
  and the real `verify_spellcheck.ts` e2e script check against is
  still present. One small, harmless behavior change the real e2e
  suite caught: Tab-autocompleting "hel" now completes to "hel's"
  (SCOWL's own dictionary includes the Norse mythological name "Hel"
  with a possessive flag) rather than the previous list's "helas" --
  both are real dictionary words and `verify_spellcheck.ts`'s own
  assertion was already generic ("a real word longer than the typed
  prefix"), not hardcoded to one specific completion, so no test
  needed to change.

  New `editor/model/hunspell_test.go`: unit tests against a small,
  hand-written `.aff`/`.dic` fixture covering every supported rule
  shape (suffix/prefix application, condition matching including
  negated character classes and multi-character conditions, all three
  flag-encoding modes, `ONLYINCOMPOUND` exclusion, malformed-input
  degradation), plus one integration test running the exact production
  pipeline (`GunzipToString` + `ExpandHunspellDictionary`) against the
  real embedded English data, asserting real inflected forms
  (`unhappy`, `cried`, `walked`, `cats`, `flies`, `hopefulness`) are
  present and a nonsense string is absent.

  **Still open** (explicitly deferred, not attempted here): migrating
  Spanish/French/German to their own real Hunspell data the same way.
  Real dictionaries exist for all three (confirmed installable via
  Debian's `hunspell-es`/`hunspell-fr`/`hunspell-de-de` packages,
  MPL-2.0/MPL-2.0/GPL-2+ respectively) and `hunspell.go`'s own parser
  already supports the `UTF-8`/`long` flag modes Spanish's and
  French's own affix files respectively use -- but wiring three more
  languages into `langpack.go`'s existing single-fetch-per-language
  pipeline and getting each one's own attribution right is real,
  separate work, left open rather than rushed alongside English's own
  slice. The from-scratch hosted "Language Hub" proxy/normalizer
  service task #135's own research also considered remains not
  started either.
- **UI internationalization (i18n) and localization (l10n): v1 for
  the toolbar and File menu, Spanish.** Closes the app-chrome half of
  ROADMAP.md's own long-standing i18n/l10n gap (the document-content
  half -- spell check, hyphenation, grammar, translate -- was already
  done).

  The single most important thing learned building this: `ui/*.gox`
  is rendered exactly once, host-side, into the checked-in
  `index.html` (`cmd/genindex`, at build/`go generate` time) -- never
  re-invoked once the wasm binary is actually running. Confirmed by
  grep, not assumed: no wasm-side `.go` file anywhere in `editor/`
  imports `github.com/elaous/OnDesign/editor/ui` at all; only
  `cmd/genindex` does. This ruled out the library ROADMAP.md's own
  existing sketch had already recommended (nicksnyder/go-i18n): that
  library's whole shape is a `Localizer` picking which locale bundle a
  *live* render pulls strings from, and there is no live render step
  here to plug one into. The real problem was "mutate already-rendered
  static HTML at runtime," solved the same way every other dynamic
  piece of this app's chrome already is -- direct DOM mutation by
  element id -- not a message-catalog library problem at all.

  New `model/i18n.go` (pure logic, no build tag): `UITranslations`, a
  `map[string]map[string]string` keyed by locale then by the *exact*
  English string `ui/*.gox` ships (not an invented key namespace), and
  `Tr(locale, s string) (string, bool)`, English-never-looked-up,
  unsupported-locale-or-string both `ok=false`. New wasm-only
  `editor/i18n.go`: `uiTextTargets`/`uiOptionTargets` list every
  covered element (id, which attribute, its own English text
  restated), and `applyUILanguage(locale)` sets each one explicitly
  (translated-or-English) on every call -- explicit, not "leave
  whatever's there," since switching back to English has to actively
  restore it, not just stop translating going forward. Called once at
  boot (`config.go`'s `applyConfig`) and again whenever the new
  Settings panel "UI language" picker saves.

  One small, genuinely necessary markup change, not scope creep:
  `fileMenuItem` (`ui/filemenu.gox`) and the File > Export submenu
  button now wrap their own visible label in its own
  `id="{id}-label"` `<span>`, rather than a bare text-node sibling of
  the icon `<span>` — calling `SetTextContent` on the *button* itself
  would silently wipe out the icon alongside it (a real DOM
  `textContent` setter always replaces every child). The button's own
  aggregate `textContent` (icon ligature name + label) is unchanged by
  the wrapping, so nothing reading it whole notices. `panelHeading`
  (`ui/common.gox`, shared by every panel: Shortcuts, Outline, Special
  Characters, Settings, and more) similarly gained an id on its own
  `<h3>` (`closeID`'s own `-close` suffix swapped for `-heading`) --
  a small generalization that gives every panel an addressable
  heading for free, even though this pass only actually translates
  Settings' own.

  New `AppConfig.UILanguage` (deliberately separate from
  `SpellCheckLanguage`: which language a document's own content is
  checked against and which language the app's own chrome renders in
  are independent choices, not a mismatch to reconcile), and a new
  "UI language" picker in the Settings panel (English/Español).

  Coverage: `ui/toolbar.gox` and `ui/filemenu.gox` in full (title
  attributes, visible button/menu labels, `<select>` titles and their
  own real, translatable `<option>` labels -- not the ones that are
  just numbers, percentages, or already-identical words in both
  languages), plus `ui/settingspanel.gox`'s own panel heading and Save
  button. Two small, explicitly tracked gaps from a lack of an
  addressable id in today's markup: the bare "Text color"/"Highlight
  color" `<label>` tooltips and the "Columns:" plain-text label
  (`toolbar.gox`) aren't wrapped in an id'd element, so this pass
  leaves them English-only rather than widening the markup-change
  scope further to reach them.

  New `model/i18n_test.go` covers `Tr`'s own English/unsupported-
  locale/unknown-string/known-string cases and a sanity check that no
  catalog entry was accidentally left blank; `model/config_test.go`
  gained the new field's own decode/fallback/default coverage, the
  same shape every other `AppConfig` field already has. New
  `e2e/verify_i18n_ui.ts` drives the real Settings panel end to end:
  switches to Spanish and confirms real, different, rendered text
  (a toolbar tooltip, a File menu label, a `<select>` option) changes
  immediately with no reload, confirms the file menu item's own icon
  survives the label swap, confirms the choice persists across a
  reload (`AppConfig`'s existing LocalStorage path), and confirms
  switching back to English restores the *exact* original strings,
  not just "stops showing Spanish."

  **Still open**: every other panel (comments, tables, styles,
  snippets, forms, signatures, the keyboard shortcut reference), every
  `Alert`/`Confirm` dialog string scattered through `editor/*.go`, and
  every language beyond Spanish.

- **Performance testing and memory-leak detection.** **Done, v1.**
  Added `editor/e2e/perf_memory.ts` + `editor/perf_test.go`
  (`BenchmarkMemoryGrowth`, run via `go test -run '^$'
  -bench=BenchmarkMemoryGrowth -benchtime=1x .` -- gated behind
  `-bench`, not part of `go test ./...`'s default run, the same
  posture task #128's own `gojiberry/examples/domrt-bench` benchmarks
  take): a real headless-Chromium script that runs 300 realistic
  clear/type/undo/clear cycles and samples
  `performance.memory.usedJSHeapSize` every 10 cycles (forcing
  `window.gc()` twice with a short pause between, via a
  `--js-flags=--expose-gc` Chromium launch flag -- a single pass still
  showed a few hundred KB of noise between otherwise-identical
  back-to-back samples under manual testing) to see the actual growth
  *curve*, not just a start/end delta. Deliberately its own standalone
  script rather than reusing `e2e/testkit.ts`'s shared `launchEditor`:
  it's the one script in the directory that needs that non-default
  launch flag, and adding it to the shared helper would affect every
  other `verify_*.ts` script for no reason. See that script's own doc
  comment, and `perf_test.go`'s, for why this has to drive a real
  browser rather than being computed natively -- the thing being
  measured (real WASM heap growth over a long-lived session) only
  exists once the module is actually running in one.

  **What running it found:** heap grows once, during the first ~10
  cycles (roughly 62MB → 77MB across the 31 logged samples), then
  stays flat -- oscillating within a ~530KB band with no trend -- for
  the remaining ~290 cycles. That matches ordinary WASM/Go runtime
  behavior (`WebAssembly.Memory` can only grow, never shrink, by spec,
  and Go's own allocator doesn't return memory to it either, so the
  heap grows once to whatever working-set size a workload needs, then
  gets reused in place by GC) rather than a per-iteration leak in this
  specific scenario. The naive whole-range `bytes/iter` metric
  `BenchmarkMemoryGrowth` reports via `b.ReportMetric`
  (`(lastSample-firstSample)/iterations`, ~52,847 bytes/iter measured)
  is dominated by that one-time warmup divided across a fixed 300
  iterations, and so overstates the true steady-state rate; the tail
  alone (sample 2 through sample 31, i.e. cycle 10 through cycle 300)
  works out to roughly 490 bytes/iter -- noise-level, given the
  ~530KB band every individual sample already bounces around in.
  Future regression comparisons against this benchmark should look at
  the *shape* of the logged sample array (`b.Logf`'s own output
  captures `perf_memory.ts`'s full stdout, samples included), not just
  the single reported metric, since a real slow leak would show up as
  a rising tail even if it were too gradual to move the naive
  whole-range number much.

  **An important, honestly-disclosed gap in this specific test
  scenario, found while tracing through why the curve was so flat:**
  because `clearDoc`→type→undo→`clearDoc` all land well within
  `undo.go`'s own `undoCoalesceWindow` (700ms), and `UndoState.Record`'s
  own guard (`if u.Current != "" { push... }`, inside the
  non-coalescing branch) means a transition *from* an empty document
  never pushes a checkpoint onto `Stack` at all, this specific cycle
  barely touches the undo stack -- tracing it by hand, the entire
  300-cycle run stays one continuously-coalescing group, `Stack` never
  growing past whatever it held before the benchmark started. That's a
  real, disclosed scope limitation of this particular script (it
  doesn't meaningfully stress-test undo-stack-depth growth despite
  being partly motivated by that risk), not a claim that the undo
  stack itself is problem-free -- it just means this specific measured
  "no leak" result doesn't cover that path. Reading `undo.go` directly
  while tracing this through turned up a correction to this entry's
  own earlier guess: `maxUndoDepth = 100` already exists and is
  already applied on every non-coalescing `Record` push (`Stack`/
  `History` both capped, oldest dropped), so the in-memory undo stack
  is already bounded, contrary to what this entry originally
  speculated ("no LRU cap seen in `undo.go`/`versions.go`"). The other
  half of that original guess held up on inspection though:
  `storage/versions.go`'s `VersionStore.SaveVersion` genuinely has no
  cap or eviction of any kind -- but that's unbounded *IndexedDB*
  storage growth over a session with many named versions saved (task
  #177's own per-backend remaining/quota reporting is the relevant
  existing mitigation to watch, not a heap fix), not resident JS heap
  growth, and `perf_memory.ts` doesn't exercise it at all (it never
  calls Save Version). Left as a separate, still-open follow-up: a
  dedicated test that saves many named versions and checks
  storage-quota reporting reflects it, rather than folding it into a
  heap-growth script that wouldn't measure the right thing anyway.

  **A real, confirmed leak this work found (via grepping for
  `js.FuncOf`/`jsFuncOf` across `editor/`: 43 call sites, versus a
  single `.Release()` call in the whole package, in `dictation.go`'s
  own `stopDictation`) and fixed:** `documentmanager.go`'s own card
  grid (`renderDocumentManagerCards`) and right-click context menu
  (`openDocManagerMenu`) are both rebuilt from scratch --
  `SetInnerHTML("")` on their container, then fresh `AddEventListener`
  calls per newly-created child -- on every re-render: every keystroke
  in the document manager's own search box, every sort/tag-filter
  change, every panel reopen, every right-click or long-press on a
  card. None of the *previous* render's `js.Func` values were ever
  released before their owning DOM nodes were discarded, so every
  single one of those rebuilds leaked that render's entire set of
  click/touch listeners (and everything their closures captured --
  including a copy of `ed`, the whole editor) forever. This is exactly
  the `patch`/detached-node leak shape this entry's own original
  sketch described (a `js.Func` that's never `.Release()`d keeps both
  the JS closure and the Go-side function alive forever, and keeps
  whatever DOM node it's attached to unreachable by the browser's own
  GC even after it's detached from the tree) -- just reached via
  `SetInnerHTML` instead of `domrt`'s own `patch`, since this whole
  package predates `domrt`-based rendering for its dynamic panels (see
  the i18n/l10n entry above for the parallel discovery that `ui/*.gox`
  is build-time-only and never re-rendered at runtime either).

  Fixed via two new `[]js.Func` fields on `editor`
  (`docManagerCardFuncs`/`docManagerMenuFuncs`, `main.gox.go`) that
  track every func the *current* render attached, released through a
  new shared `releaseJSFuncs` helper (`main.gox.go`, next to
  `jsFuncOf`). `renderDocumentManagerList`, `renderDocumentManagerMessage`,
  and `renderDocumentManagerCards` all release+reset
  `docManagerCardFuncs` before their own `grid.SetInnerHTML("")`
  (defensively, in all three -- whichever actually held the live cards
  at the time, cheap and safe to call redundantly since the slice is
  nil'd right after releasing). `wireDocManagerLongPress` now
  *returns* its three touchstart/touchmove/touchend funcs instead of
  discarding them (its own signature changed from no return value to
  `[]js.Func`), and `card.OnContextMenu(...)`'s own return value
  (previously discarded entirely, even though
  `gojiberry/domrt/html/contextmenu.go`'s `OnContextMenu` already
  returns the `js.Func` it creates specifically so callers *can*
  release it) is now captured and tracked too.

  `docManagerMenuFuncs` only gets released at the top of
  `openDocManagerMenu`, though -- **not** in `closeDocManagerMenu`, despite
  that also discarding the elements they're attached to via the exact
  same `SetInnerHTML("")` pattern. That asymmetry was the first version
  of this fix's own real bug, caught by the existing
  `e2e/verify_guard.ts` (not a new test -- the full suite's own
  pre-existing `go test ./...` run after this change): every menu
  button's own handler (`dupFn`/`tagFn`/`delFn`) calls
  `ed.closeDocManagerMenu()` as its *first* statement, while still
  executing as part of that very button's own click dispatch --
  releasing `docManagerMenuFuncs` there released that handler's own
  underlying `js.Func` mid-call. Harmless for the call already in
  flight, except a real `.click()` can dispatch a *second* time,
  synchronously, on the same by-then-detached-but-still-listening
  button before Go's event loop gets a turn -- exactly what
  `verify_guard.ts`'s own task #164 double-fire-guard test does
  (`dup.click(); dup.click();`, "fired again immediately, well before
  the first Save could land") -- and that second dispatch then calls
  an already-`Release()`d func: a hard `syscall/js` error ("call to
  released function"), not just a leak, failing
  `TestEditorEndToEnd/e2e/verify_guard.ts` outright. Fixed by leaving
  `docManagerMenuFuncs` alone in `closeDocManagerMenu` and releasing
  only in `openDocManagerMenu` instead, which is only ever reached from
  a fresh right-click or long-press timer -- a genuinely separate later
  user action, never synchronously nested inside one of the current
  menu's own still-executing button handlers. This bounds (rather than
  eliminates) the leak: a menu that's closed and never reopened again
  in the session leaks that one instance's three button funcs until the
  tab closes, instead of zero -- a deliberate, disclosed tradeoff for
  correctness over completeness, and a concrete illustration of why
  the "release before discarding" rule from this entry's own risk
  sketch isn't safe to apply mechanically at every `SetInnerHTML("")`
  site without checking whether the code being released might still be
  on the call stack.

  **Still open -- the same `SetInnerHTML`-rebuild-without-`Release`
  idiom, confirmed present (via the same grep) but not yet
  individually audited or fixed, in:** `fontpicker.go`, `signing.go`,
  `outline.go`, `styleeditor.go`, `plugin.go`, `identity.go`,
  `collaborators.go`, `canvascontextmenu.go`, `versions.go`,
  `templates.go`, `snippets.go`, `comment.go`, `specialchar.go`,
  `background.go`, `spellgrammarpanel.go`. Each needs the same
  case-by-case treatment documentmanager.go just got (working out
  which funcs belong to which render, tracking and releasing them),
  not one generic fix, since every file's own rebuild shape (what gets
  rebuilt, how often, from where) differs. Also found, one level
  deeper while looking at how `wireDocManagerLongPress`'s own
  `window.SetTimeout` fit into this: `gojiberry/domrt/html/window.go`'s
  own `SetTimeout`/`SetInterval` never release their internal
  `js.FuncOf` either -- not after the timer fires, and not after
  `ClearTimeout`/`ClearInterval` cancels it first. That's a
  framework-level leak surface affecting every caller in both repos
  (every `browser.Window().SetTimeout` call in OnDesign, plus whatever
  gojiberry's own examples use it for), and needs its own design
  decision -- return the `js.Func` for callers to release themselves
  (matching `OnContextMenu`'s own existing convention), versus having
  `Window` track and release it internally once the timer fires or is
  cleared -- rather than a one-off patch reached from this task.

  Verified: native `go build`/`go vet`/`gofmt -l` and `GOOS=js
  GOARCH=wasm` build/vet clean on both the new files and the
  `documentmanager.go` fix; the full existing `go test ./...` suite
  (including `e2e/verify_docmanager.ts`, which already exercises
  opening the panel, searching, sorting, and the right-click menu)
  still passes with the fix in place, confirming the release-before-
  rebuild change didn't change any user-visible document manager
  behavior.

- **The rest of the js.Func-leak audit: gojiberry's own
  `SetTimeout`/`SetInterval`/`RequestAnimationFrame`, and every other
  OnDesign panel file flagged by documentmanager.go's own fix above.**
  **Done.**

  **gojiberry** (`domrt/html/window.go`): none of these three ever
  released their internal `js.FuncOf`, even after firing or being
  cancelled -- the exact same bug, one level deeper in the framework
  every `browser.Window().SetTimeout` call in both repos goes through.
  Added a package-level `pendingTimers map[int]js.Func` registry (not a
  `*Window` field: `GetWindow()` returns a fresh wrapper on every call,
  so per-instance state would never see both the `Set` and `Clear` ends
  of the same timer -- there's only one real global `window` object
  underneath all of them). No mutex: `GOOS=js/GOARCH=wasm` without the
  still-unstable threads build tag runs every goroutine cooperatively
  on a single OS thread, so there's never genuine concurrent access to
  race over. `SetTimeout`/`RequestAnimationFrame` now self-release
  right after firing (a one-shot timer's own closure is never needed
  again once it fires); `ClearTimeout`/`ClearInterval`/
  `ClearAnimationFrame` release via the registry for a timer cancelled
  before it fires. Browsers draw all three kinds of id from the same
  counter (part of the spec, not an implementation detail), so one
  shared map keyed by plain `int` is safe across all three with no
  collision risk. Verified: native and `GOOS=js GOARCH=wasm`
  build/vet/`gofmt -l` clean, full `go test ./...` (including
  `examples/canvas-editor-app`, the one example that already exercises
  `SetInterval`) passes.

  **OnDesign**: went through every file the original audit's grep
  flagged, one at a time, applying the same "track this render's own
  `js.Func` values, release the previous render's before the next"
  treatment documentmanager.go's own fix established -- but *not*
  mechanically: each file's own call graph had to be traced by hand to
  find where release is actually safe, since several turned out to
  share documentmanager.go's own `closeDocManagerMenu` hazard (a
  handler that's part of the tracked set calling back into the render
  function *synchronously*, before returning -- releasing there would
  release that handler's own still-executing `js.Func`). Two files
  (`templates.go`, `snippets.go`) turned out to be false positives on
  inspection: both render their own static, `model.BuiltinTemplates`/
  `BuiltinSnippets`-backed list exactly once at startup and never
  again, the same page-lifetime-listener shape `ed.on`'s own permanent
  handlers already have -- nothing to leak, left untouched.

  Fixed, safe to release unconditionally inside the render function
  itself (nothing reaches it synchronously from one of its own tracked
  funcs): `fontpicker.go` (`fontPickerFuncs`, `renderFontPickerList`),
  `outline.go` (`outlineFuncs`, `renderOutline`), `plugin.go`
  (`pluginCommandFuncs`, `renderPluginCommands`), `collaborators.go`
  (`peopleListFuncs`, `renderPeopleList` -- safe because
  `inviteCollaborator`/`removeCollaborator` only ever kick off
  `saveACL`'s own goroutine and return, never re-render synchronously),
  `versions.go` (`versionListFuncs`, all three of
  `renderVersionList`/`renderVersionMessage`/`renderVersionItems` --
  same goroutine-decoupled reasoning), and `specialchar.go`
  (`specialCharGridFuncs`, both `renderFontSymbols` and
  `renderSpecialCharEntries` -- picking a character just inserts it and
  redraws, never re-triggering either render function).

  Fixed with the asymmetric documentmanager.go-style split (release at
  every *safe* caller, deliberately not inside the render function
  itself, since at least one of its own tracked funcs calls back into
  it synchronously): `canvascontextmenu.go` (`canvasContextMenuFuncs`
  -- every menu item's own handler calls `closeCanvasContextMenu` as
  its first statement before running its own action, but this file has
  only one entry point into the render (`openCanvasContextMenu`, a
  fresh right-click every time), so the release site is a single
  unconditional call there rather than split across several callers
  the way the rest of this group needs), `styleeditor.go`
  (`styleEditorListFuncs` --
  `loadStyleIntoEditor`, called directly by a list item's own click,
  re-renders the same list; `openStyleEditor`/`saveStyleEditorStyle`/
  `deleteStyleEditorStyle` release instead), `identity.go`
  (`accountPanelFuncs` -- `signOut`'s own Sign-out-button handler
  re-renders; `openAccountPanel` releases before both of its own calls,
  including the one inside its own goroutine, which *is* safe since the
  goroutine only resumes after an `Await` yields past any click's call
  stack), `comment.go` (`commentsListFuncs` -- Resolve/Edit(via
  `editComment`)/Delete all re-render from inside their own handler;
  `openCommentsPanel`/`setCommentsFilter` release instead),
  `background.go` (`backgroundListFuncs` -- Remove re-renders;
  `openBackgroundPanel` and `addBackgroundImageFile`'s own goroutine
  release instead), and `spellgrammarpanel.go`
  (`spellGrammarListFuncs` -- the Fix button re-renders;
  `openSpellGrammarPanel`/`setSpellGrammarFilter` release instead).
  `signing.go` (`signingFuncs`) got this same treatment in the previous
  entry above, before the rest of this audit even started -- included
  here only for the full picture of which files ended up in which
  bucket.

  `identity.go`'s own `appendSignInProviderButtons` is shared with
  `authgate.go`'s `renderSignInGateContent` (the sign-in-required
  build's own full-page gate) -- changed to *return* the `js.Func`
  values it attaches rather than discard them, so `identity.go` can
  track them into `accountPanelFuncs` while `authgate.go` explicitly
  (and correctly) discards its own copy: `showSignInGate` runs at most
  once per page load (a provider click navigates the whole page away;
  the OAuth redirect back lands on a fresh load that runs everything
  from scratch), so there's no repeated-render leak on that path to
  track against at all.

  Verified: native and `GOOS=js GOARCH=wasm` build/vet/`gofmt -l` clean
  after every file; the full `go test ./...` suite (editor + electron)
  passes. One regression caught and fixed mid-pass, not at the end: the
  first version of `specialchar.go`/`background.go`'s own field
  additions landed in `main.gox.go` slightly out of order with a
  checkpoint test run already in flight against the old field set,
  producing a transient "undefined field" compile failure across
  several build-tag-gated tests -- not a real bug, just files edited
  out of sequence with a concurrently-running verification pass; fixed
  by adding the missing field declarations and re-running clean.

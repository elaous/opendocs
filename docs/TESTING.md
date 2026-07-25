# Testing

How OnDesign's editor is verified — native `go test` coverage
plus real headless-Chromium Playwright end-to-end runs. See the
top-level [README](../README.md) for the project overview and
[quick start](../README.md#running-it), [ARCHITECTURE.md](ARCHITECTURE.md)
for the file-by-file breakdown, and [ROADMAP.md](ROADMAP.md) for
what's next.

## What's verified, and how

`editor/editor_test.go` + `editor/e2e/verify_editing.ts`/
`verify_layout.ts`/`verify_toolbar_state.ts`/`verify_export.ts`/
`verify_docmanager.ts` (skips gracefully without
bun/playwright/chromium): what one ~2000-line `verify.js` used to
cover in a single serial script is now independent files (core
editing/formatting, layout/pagination, toolbar-state/persistence,
Markdown export, and the document manager panel), each launching its
own headless Chromium instance and run as a `t.Parallel()` subtest of
`TestEditorEndToEnd` -- but `TestEditorEndToEnd` itself deliberately
stays non-parallel at its own top level (only its subtests are), so it
still runs to completion (its own five subtests running together)
before every other top-level e2e `Test...EndToEnd` function
(`TestFontPickerEndToEnd`, `TestSpecialCharPickerFontBrowseEndToEnd`,
`TestSyncEndToEnd`, each already `t.Parallel()`) starts its own
three-way-concurrent run. That two-phase shape looks like it leaves
speed on the table, but it was measured, not assumed: making
`TestEditorEndToEnd` parallel too (all eight scripts contending for
CPU at once) and adding a concurrency-limiting semaphore on top of
that were both tried and both measured *slower* end to end on this
package's own 4-core sandbox than the plain two-phase version -- see
`TestEditorEndToEnd`'s own doc comment in `editor_test.go` and
[ROADMAP.md](ROADMAP.md) for the actual numbers and why. The whole suite runs on [bun](https://bun.sh) rather than
Node -- native TypeScript execution with no separate compile step, so
`e2e/testkit.ts`/every `verify_*.ts` script gets real type checking on
`page.evaluate`/`docState`/`field`'s own return shapes (`bunx tsc
--noEmit`, strict mode) without adding a build step; `playwright` is a
local `e2e/node_modules` dependency (`bun install` in `editor/e2e/`,
tracked via `e2e/package.json`/`e2e/bun.lock`) rather than a global npm
install, so `requirePlaywright` in `editor_test.go` just checks bun is
on `PATH`, the Chromium executable exists, and that install is present
-- cached once via `sync.Once` for the whole test binary run rather
than re-shelling out on every one of the up to eight e2e tests that
call it. `e2e/testkit.ts` carries the helpers every one
of those files (plus `verify_fontpicker.ts`/`verify_specialchar.ts`/
`verify_sync.ts`) shares -- `assert`/`docState`/`field` (the last with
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
End to end (`editor/sync_e2e_test.go` + `e2e/verify_sync.ts`, also
skips gracefully without bun/playwright/chromium): two genuinely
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

`editor/cmd/genindex` (which renders `editor/ui`'s components into
`index.html`) has its own native tests: `TestSpliceGeneratedReplacesOnlyMarkedRegion`/
`TestSpliceGeneratedMissingMarkers` cover the marker-splicing logic in
isolation from the real filesystem, and `TestUIBodyRendersKnownElements`
is a fast sanity check that `ui.Body()` renders without error and
still contains an id from each panel it composes -- not a substitute
for the real e2e suite (every one of those ids is also exercised
through a real browser by the suites above), just a much cheaper first
failure signal for an obviously broken change (a typo'd id, a panel
dropped from `Body`'s own call list) than waiting on a full WASM build
plus Chromium launch to find out.

## Real multi-service integration tests (task #161)

Everything above either mocks a backend at the browser layer
(`page.route`) or starts one in-process alongside the test binary
(`sync_e2e_test.go`/`fontpicker_e2e_test.go`'s own `httptest.Server`s)
-- neither exercises task #143's own `docker-compose.yml` stack as a
whole: real images, real containers, real networking between them.
`integration/compose_test.go` does exactly that: builds every service
fresh, brings the stack up, drives a real headless-Chromium session
against the `nginx`-served client, and confirms a document actually
round-trips through the real `docstore` container's own HTTP API over
the compose network -- not a mock standing in for it. Run it
explicitly:

```
go test -tags=integration -timeout 10m ./integration/...
```

Deliberately gated behind its own `integration` build tag and excluded
from plain `go test ./...` -- a multi-container Compose build (image
builds included) takes tens of seconds to minutes, far too slow to pay
on every local run the rest of this suite stays fast enough for.
Needs Docker + Compose v2 with a running daemon, gojiberry checked out
as this repo's own sibling (the same layout `docker-compose.yml`'s own
build contexts already assume), and the same Playwright/Chromium infra
every other e2e test here already requires -- skips gracefully
(doesn't fail) when any of that isn't available, the same "skip when
infra is missing" posture every other e2e test here already takes.


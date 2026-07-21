# Feature panels

Part of [ARCHITECTURE.md](../ARCHITECTURE.md)'s file-by-file
walkthrough of `editor/`: every toolbar/panel feature built on
top of the [document model & layout](document-model.md) engine.
See [rendering-shell.md](rendering-shell.md) for how it all gets
wired to a real canvas.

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
- **`editor/storage`** (a real Go subpackage, not a `package main`
  file pair) — the storage-adapter abstraction the settings panel's
  "Storage backend" picker exposes. `adapter.go` (no js/wasm
  dependency) carries the `Adapter` interface (`Save`/`Load`/`Delete`/
  `List`, all keyed by document ID, and by plain `[]byte` payloads --
  no dependency on `editor`'s own document type at all, which is what
  let this move into a real subpackage with no DTO translation step,
  unlike `editor/export`), `Meta`, the three backend-name constants
  (`LocalStorage`/`IndexedDB`/`Remote`) plus `IsValidBackend`, the same
  "a corrupt or outdated saved value degrades to a safe default rather
  than erroring" posture `parseConfig` already has for the rest of
  `appConfig`. `configmodel.go`'s `appConfig` gained two fields for
  this -- `StorageBackend` (the "default adapter" a document manager's
  own config would otherwise carry, until task 81 exists to hold it)
  and `StorageRemoteURL` -- both surfaced in `#settings-panel` next to
  the existing theme/autosave/page-size fields. `browser.go`
  (wasm-only, inside `editor/storage`) implements the three concrete
  backends `storageadapter.go`'s `storageAdapterFor(cfg)` (back in
  `editor`, the app's own package -- see below) chooses between:
  - **LocalStorage** (`LocalStorageAdapter`, still the default --
    upgrading this editor never silently switches an existing user's
    storage) -- `DefaultDocID` (today's one and only document ID) maps
    onto `LegacyDefaultKey` (a constructor field `storageAdapterFor`
    sets to `storageKey`, the exact same unprefixed key this editor
    always saved under, so nothing needs migrating -- kept as a plain
    constructor parameter rather than a package-level constant since
    it's this app's own legacy key, not something a generic storage
    package should hardcode); any other ID gets its own
    `"ondesign-doc-"`-prefixed key instead, ready for a future
    document manager to use without a redesign.
  - **IndexedDB** (`IndexedDBAdapter`) -- built directly on
    `gojiberry/domrt/browser`'s existing `OpenDatabase`/`Database`/
    `Transaction`/`ObjectStore` wrapper (a single `documents` object
    store, keyed by `id`), opened lazily on first use so picking this
    backend in Settings without ever saving never prompts the browser
    for anything. `ObjectStore.GetAll` (added to `gojiberry` alongside
    this) backs `List`.
  - **Remote** (`RemoteAdapter`) -- a plain `fetch`-based HTTP client
    (`browser.Fetch`/`FetchOpts`, the same blocking-via-channel
    convention `awaitIDBRequest` already uses) for a
    `gojiberry/docstore` server's API (`PUT`/`GET`/`DELETE /docs/{id}`,
    `GET /docs`). Its `AuthHeaders func() map[string]string` field
    (set to `storageadapter.go`'s own `remoteAuthHeaders`, which reads
    `identity.go`'s bearer token) is the same pattern
    `LegacyDefaultKey` uses: the package stays free of any app-
    specific global, called back into instead. This is the adapter
    that makes Postgres/MongoDB/S3/local-filesystem storage reachable
    at all: a browser can't speak any of those wire protocols
    directly, so `docstore`'s own `Adapter` (Memory/LocalFS/Postgres/
    MongoDB/S3, see `gojiberry`'s own README) lives entirely
    server-side, chosen by the server operator's
    `GOJIBERRY_DOCSTORE_BACKEND`, completely independent of which
    client-side adapter (`LocalStorage`/`IndexedDB`/`Remote`) any
    given browser picks. Switching *either* side's backend is a config
    change, never a rebuild.
  `main.gox`'s `flushSave`/`loadDocument` now go through `ed.storage`
  (a `storage.Adapter` field, rebuilt by `saveSettingsPanel` the
  moment a backend switch is saved, so it takes effect on the very
  next autosave without a reload) instead of calling
  `browser.LocalStorage` directly -- the only change to either
  function beyond the interface indirection itself.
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
- **`editor/export/`**/**`exportsnapshot.go`**/**`export.go`** —
  exporting the document to an external file format (task #72, done --
  all seven formats). The actual per-format rendering logic lives in
  `editor/export`, a real, independently importable subpackage rather
  than a set of `document` methods -- see `docs/CHANGELOG.md`'s own
  Export entry for why and how that split happened (the short version:
  every `Exporter` operates only on `export.Snapshot`, a plain data
  structure built from `editor/export`'s own exported types, with zero
  dependency on `document`'s internal gap-buffer/per-character-
  formatting representation). `exportsnapshot.go` (staying in package
  `editor`, since it's the one place allowed to know both `document`'s
  internals and `Snapshot`'s shape) carries `document.exportSnapshot`,
  which walks `d.Blocks` paired with `d.logicalLines()` -- the same
  index-for-index pairing `outline()` already established -- exactly
  once into a `export.Snapshot`, plus the seven `ExportX` methods every
  call site already used, now one-line adapters
  (`export.Markdown{}.Export(d.exportSnapshot())` and so on).

  `editor/export/snapshot.go` defines the DTO itself (`Snapshot`/
  `Block`/`Segment`/`Format`/`BlockKind`); `editor/export/exporter.go`
  defines the `Exporter` interface (`Export(Snapshot) ([]byte, error)`)
  every format implements, one per file:
  `editor/export/markdown.go` (`Markdown`) emits each block's own
  Markdown prefix by `BlockKind` and delegates each block's own
  `Segments` (already split into maximal same-`Format` runs by
  `exportSnapshot`, rather than each format re-walking the document's
  characters to rediscover that split independently -- five formats
  used to each do this walk separately before `Snapshot` existed) to
  `markdownInline`/`wrapMarkdownRun`, wrapping each run in the matching
  Markdown syntax (bold/italic/strikethrough/underline/superscript/
  link) and escaping Markdown's own special characters in plain runs
  via `escapeMarkdownText`; `editor/export/text.go` (`PlainText`), the
  same block-walk with every block/inline formatting marker dropped
  outright rather than approximated (TXT has no concept of headings/
  lists/quotes/code/bold/links -- just each block's own characters and
  a blank line between them); `editor/export/html.go` (`HTML`), a
  standalone `<!doctype html>` document reusing the same
  already-split-`Segments` idea for inline content (`htmlInline`/
  `wrapHTMLRun`, HTML tags via `escapeHTMLText`/`escapeHTMLAttr`
  instead of Markdown's own syntax), but with real nested `<ul>`/`<ol>`
  markup for lists -- unlike Markdown's flat per-line indent, valid
  HTML needs a deeper list actually nested inside its parent `<li>`, so
  block emission walks a stack of currently-open list tags (one per
  nesting depth), opening/closing/swapping tags as each item's own
  `Level`/`Kind` changes; and `editor/export/rtf.go` (`RTF`), the last
  *plain-text* format hand-written from scratch with no new dependency
  (RTF is 7-bit ASCII text with backslash "control words," not a binary
  format) -- each block becomes its own `{\pard ... \par}` group, RTF's
  own `{}` scoping resetting formatting automatically once a block's
  group closes, with no real list nesting (a bullet item is a
  hanging-indent paragraph with a literal `\bullet`, a numbered item
  writes its own literal "N." the same way `Markdown` does) and
  non-ASCII text becoming RTF's own `\uN?` Unicode escape
  (`escapeRTFText`). `editor/export/codeblock.go`'s `rawCodeText`
  reconstructs a Code block's verbatim text from its one raw `Segment`
  (see `Segment`'s own doc comment for why code content is always
  exactly one unsplit segment), shared by markdown/html/rtf/docx alike.

  `editor/export/epub.go` (`EPUB`) is the first genuinely binary
  format -- a zip archive with a required internal structure (OCF's
  `META-INF/container.xml`, the OPF `OEBPS/content.opf` package
  document, EPUB3's required `OEBPS/nav.xhtml` table of contents) --
  but still no third-party library, since `archive/zip` plus a handful
  of small hand-written XML/XHTML files (`OEBPS/content.xhtml` reuses
  `renderHTMLDocument`, the same function `HTML` itself calls, just
  with XHTML's self-closing void elements instead of plain HTML's
  unclosed `<br>`/`<img>`) covers it. Returns raw `[]byte` rather than
  a string, unlike every other `Exporter`, since the zip content isn't
  valid UTF-8 text.

  `editor/export/pdf.go` (`PDF`) is the first format needing a real
  third-party library ([signintech/gopdf](https://github.com/signintech/gopdf),
  confirmed to build under both native and `GOOS=js GOARCH=wasm`) and
  the first `Exporter` that does its own word-wrapping and pagination
  from scratch, since PDF is a genuine fixed-layout format rather than
  text/zip content a reader lays out itself. Embeds the Go project's
  own "Go" font family directly as Go byte slices
  (`golang.org/x/image/font/gofont/...`) rather than pointing gopdf at
  a font file (none exists in this repo). Font sizes/indents
  deliberately mirror `RTF`'s own numbers so the two formats read as
  the same document. `pdfTokenize`/`wrapPDFTokens` measure each word
  with its own real run font (not one block-wide guess) before greedily
  packing lines; `drawPDFWrappedBlock` page-breaks per line via
  `SetNewY`. Bold/Italic/Underline/Strikethrough/Link are all supported
  inline (Underline/Strikethrough as manually drawn `Line()`s, since
  gopdf's own text calls carry no decoration; a Link is always drawn
  underlined even without an explicit Underline run, the one visual
  affordance a PDF reader has no built-in convention for, unlike
  HTML's `<a>`/RTF's `HYPERLINK`); Superscript renders as plain text
  rather than an inaccurate baseline-shift approximation, and
  Color/Highlight are dropped, matching every other `Exporter`. Images
  decode via the standard library (`image.Decode`) and embed as real
  pixels through gopdf's own `ImageFrom`; an undecodable image falls
  back to RTF/EPUB's own `"[Image]"` placeholder. `editor/export/
  pdf_test.go` carries `TestSplitOnSpaceRuns`, the one native test that
  had to move here from `editor`'s own `exportpdfmodel_test.go` when
  `splitOnSpaceRuns` became package-private to `editor/export`.

  `editor/export/docx.go` (`DOCX`) is the last format and the second
  needing a real third-party library
  ([gomutex/godocx](https://github.com/gomutex/godocx) v0.1.5,
  confirmed to build under both native and `GOOS=js GOARCH=wasm`).
  Unlike gopdf, godocx's own API is paragraph/run-oriented (a Word
  reader still does its own line-wrapping), so this needed no
  wrapping/pagination logic of its own -- one call per block
  (`renderDOCXBlock`), one per inline run (`docxInline`). Block kinds
  map onto godocx's bundled template's own built-in Word styles
  (`Heading1`-`3`, `IntenseQuote`, `ListBullet`/`ListNumber` --
  already wired to real `w:numPr`/`numId` numbering, so bullets/numbers
  are genuine Word auto-numbering, not literal text -- and `MacroText`,
  a built-in Courier-backed style, for code), confirmed by inspecting
  that template's own `word/styles.xml`/`word/numbering.xml` rather
  than assumed. Superscript has no public setter anywhere on godocx's
  own `Run` type, so (like `PDF`) it renders as plain text. Two
  features every other binary/zip `Exporter` supports have no
  *working* public API in this godocx version (confirmed by reading
  its own source, not assumed): `Paragraph.AddLink` is commented-out
  dead code, and `Paragraph.AddPicture` only reads from a real
  filesystem path this editor's own `wasm_exec.js` can never satisfy
  (every `fs.*` call is a stubbed `ENOSYS`) -- both degrade rather than
  drop content: a link becomes `"text (href)"` in Word's own hyperlink
  blue with an underline, an image becomes the same `"[Image]"`
  placeholder.

  `export.go` (wasm-only, staying in package `editor`) exposes
  `exportAs(format string)`, which picks the `document.ExportX` method
  to call and hands the result to `downloadFile` -- a `Blob` + object
  URL + a momentarily-created, immediately-clicked `<a download>`
  element, the same download idiom `plugin.go` already uses for its
  own Blob creation, revoking the object URL right after. EPUB's,
  PDF's, and DOCX's own binary results instead go through
  `downloadBinaryFile`, the same dance but copying bytes into a JS
  `Uint8Array` via `js.CopyBytesToJS` first -- `downloadFile`'s own
  string parameter would corrupt arbitrary bytes by round-tripping
  them through JS's UTF-16 string representation, fine for every other
  (all plain-text) format but not for a real zip archive or PDF file.
  `exportAs` is called from File > Export ▸ (`filemenu.go`, task #127)
  with each menu item's own fixed format string directly -- it used to
  be `exportCurrentDocument`, reading a live `#toolbar-export-format`
  `<select>` value from the toolbar's own now-removed format picker +
  Export button pair; the rename just reflects the format now always
  arriving as a plain parameter instead.

  `e2e/verify_export.ts` drives File > Export ▸ through a real browser
  (Playwright intercepts the actual `download` event) for all seven
  formats and reads each downloaded file's own content back off disk
  (shelling out to `unzip` for EPUB/DOCX, `pdftotext` for PDF -- gopdf's
  subset-embedded fonts mean the raw PDF bytes carry opaque per-font
  glyph IDs, not literal ASCII, so only a real font-aware text
  extractor can recover legible content -- rather than reading any of
  them as UTF-8 text the way the plain-text formats' own assertions
  do), rather than only checking that clicking the button didn't
  throw. `editor`'s own `exportpdfmodel_test.go` (still testing the
  public `document.ExportPDF()` surface, unchanged by the subpackage
  split) leans on the same never-stream-compressed-object-dictionary
  trick (`/MediaBox`, page count, `/BaseFont`, link `/URI`) for
  structural checks, plus one `pdftotext`-gated test (skipped when it
  isn't on `PATH`, the same way `editor_test.go`'s own Playwright/
  Chromium/node lookups already skip) for real content-text
  verification. `exportdocxmodel_test.go`'s own native tests unzip a
  real generated `.docx` and assert directly on `word/document.xml`'s
  own XML, the same approach `exportepubmodel_test.go`'s own EPUB
  tests already established for that format's zip container.
- **`documentmanagermodel.go`**/**`documentmanager.go`** — the document
  manager panel (`#docmanager-panel`, task #81): a Google-Drive-style
  card grid, split the same way `outlinemodel.go`/`outline.go` are.
  `documentmanagermodel.go` (no js/wasm dependency) carries
  `documentTitle`/`documentPreview` (a display title and a longer
  multi-line snippet, both derived from a document's own text --
  documents have no title field of their own; an image block's own
  empty line becomes a `"[Image]"` placeholder in the preview rather
  than a blank one), `summarizeDocument` (turning a `StorageAdapter.List`
  result plus each entry's own loaded bytes into a `documentSummary`),
  `filterDocumentSummaries` (case-insensitive title substring match,
  the search box), `sortDocumentSummariesByModified`/
  `sortDocumentSummariesByName` (the sort control's two modes),
  `newDocumentID`, and `formatByteSize`/`documentManagerMetaText` for
  each card's own caption. `documentmanager.go` (wasm-only) is the
  panel wiring: `renderDocumentManagerList` shows a loading placeholder
  synchronously then does the real `List`/`Load` round trip in its own
  goroutine (the same deadlock-avoidance flushSave's own doc comment
  describes for a blocking IndexedDB/Remote call reached directly from
  a JS-callback goroutine), caching the result as `ed.docManagerSummaries`
  so `applyDocumentManagerFilter` (wired to the search box's `input`
  event and the sort `<select>`'s `change` event) can re-filter/re-sort
  in memory on every keystroke with no further storage round trip;
  `renderDocumentManagerCards` paints one card per entry -- a preview,
  title, and meta caption -- and `openDocument`/`duplicateDocument`/
  `deleteDocument`/`newDocumentFromManager` are the actions themselves
  -- `openDocument` flushes whatever's currently open first, then
  loads and swaps in the other document wholesale, resetting undo
  history and persisting the switch via `saveCurrentDocID`;
  `duplicateDocument` marshals the live in-memory document directly
  instead of racing a re-`Load` when duplicating the document that's
  currently open (flushSave's own write is async and debounced, so a
  `Load` right after it could still pick up stale content);
  `deleteDocument` confirms first (`browser.Window().Confirm`) since
  it's unrecoverable. Task #126 moved Duplicate/Delete off an
  always-visible per-card button row into a context menu
  (`openDocManagerMenu`/`closeDocManagerMenu`, rebuilding the
  otherwise-empty `#docmanager-contextmenu` container from scratch
  each open, so at most one is ever showing) opened by a right-click
  (`html.Element.OnContextMenu`, an existing gojiberry primitive --
  suppresses the native menu and reports viewport coordinates) or a
  touch long-press (`wireDocManagerLongPress`, hand-rolled via raw
  `syscall/js` touchstart/touchmove/touchend handling plus
  `browser.Window().SetTimeout`/`ClearTimeout`, the same debounce-timer
  idiom `save()`'s own doc comment describes, since gojiberry has no
  typed touch-event wrapper); clicking a card (other than the
  currently-open document's own) now opens it directly, the same
  interaction Google Drive's own grid uses. gojiberry separately ships
  a declarative `components.ContextMenu` built on the same
  `OnContextMenu` primitive, but it's a `gox.Node`/reactive-render
  component -- a different rendering model than this file's own
  fully-imperative `CreateElement`/`AppendChild`/`AddEventListener`
  DOM manipulation throughout -- so the menu here is hand-built the
  same imperative way instead, with its own CSS
  (`.docmanager-contextmenu*`, `index.html`) rather than that
  component's own `contextmenu.css`. `docID` (`main.gox`'s own `editor` struct)
  replaced the old fixed `storageDefaultDocID` as *the* document a
  session has open, restored via `loadCurrentDocID` and persisted via
  `saveCurrentDocID` under `docManagerStorageKey` -- a dedicated
  LocalStorage key kept separate from the document's own configured
  storage backend, the same "outlives any one document" split
  `configStorageKey` already draws for settings.
- **`ui/filemenu.gox`**/**`filemenu.go`** — the toolbar's File menu
  (task #127): `#toolbar-file-btn` opens `#file-menu`, a
  button-anchored dropdown (`position: absolute; top: 100%; left: 0`
  under its own button, the same shape `.font-picker` already
  established under `#toolbar-fontfamily-btn`) with New Document/Open
  Documents…/Duplicate and a nested Export ▸ submenu
  (`#file-menu-export-submenu`, right-anchored off its own parent
  item). Every item calls a function that already existed before this
  file: New/Open/Duplicate reuse the document manager's own
  `newDocumentFromManager`/`openDocumentManager`/`duplicateDocument`
  unchanged (`documentmanager.go`), and Export ▸'s own items reuse
  `exportAs` (`export.go`) with a fixed format string per item, which
  this menu's own arrival replaced the toolbar's old
  `#toolbar-export-format` `<select>` + `#toolbar-export` button pair
  with entirely (`toolbar.gox` lost both). `#file-menu-backdrop`
  (`position: fixed; inset: 0`) closes the whole menu -- Export ▸
  along with it, since only the parent registers a backdrop click
  handler -- on an outside click, the same role
  `.docmanager-contextmenu-backdrop` plays for task #126's own
  per-card context menu; `toggleFileMenu`/`closeFileMenu`/
  `toggleFileExportSubmenu` just add/remove each element's own
  `hidden` class rather than rebuilding DOM on every open, since
  (unlike that context menu) this one's content is static, not
  per-document data. This was task #127's own first, concretely-scoped
  slice of "a File menu": Import (parsing TXT/Markdown/RTF/DOCX back
  into `Blocks`) and Print (task #93) are both still-unbuilt features
  in their own right and were left out rather than added as entries
  pointing at nothing -- see `docs/ROADMAP.md`'s own File-menu entry
  for the fuller toolbar/menu classification audit this task also did,
  and for why only File's own three reused actions physically moved
  off the toolbar in this pass. Every item here (and every toolbar
  control -- `ui/toolbar.gox`'s own `iconBtn`/`iconBtnNode`/`iconSpan`)
  carries a Material Symbols icon and a tooltip; see `docs/CHANGELOG.md`'s
  own "Toolbar/menu icons" entry for the icon-subsetting/validation
  approach and how the actual glyph rendering (not just each icon
  span's own DOM wiring) was screenshot-verified despite this sandbox's
  browser being unable to reach the Google Fonts CDN directly.
- **`canvascontextmenu.go`** (wasm-only) — the canvas/editor surface's
  own right-click context menu (task #112): `ed.canvasElem.OnContextMenu`
  (the same gojiberry primitive task #126's own document-manager
  context menu already established) hit-tests the click position the
  same way `OnMouseDown` does (`canvasLocal`/`hitTest`), keeps the
  current selection if the click landed inside it (rather than
  collapsing it out from under the menu the way a plain click
  would -- see `main.gox`'s `OnMouseDown`, below), and rebuilds
  `#canvas-contextmenu` fresh each open (`position: fixed`, its own
  CSS, not shared with `.docmanager-contextmenu*`) into either an
  image-only menu (Float: None/Left/Center/Right, Wrap: Box/Contour,
  Delete Image, once the click lands on an image line) or a text menu
  (Bold/Italic/Underline/Link…/Select All, plus Open Link when the
  click landed on one, via `linkAt`). Every action reuses an existing
  function (`SetImageFloat`, `SetImageWrapContour`,
  `toggleSelectionFormatAllCursors`, `openLinkPanel`, `selectAll`)
  except two new ones: `deleteImageBlock` (`blocks.go`) and
  `openLinkURL` (this file, a bare `js.Global().Call("open", ...)` --
  gojiberry has no `window.open` wrapper, the same reasoning
  `export.go`/`plugin.go` already reach `js.Global()` directly for
  `Blob`/`Uint8Array`).
  Two real bugs surfaced building this, both fixed and covered by
  tests rather than left as known issues: (1) `main.gox`'s own
  `OnMouseDown` was unconditionally resetting the cursor -- destroying
  any existing selection -- on *every* mousedown, including a
  right-click's own (mousedown fires for every button, not just the
  primary one, before the browser synthesizes `contextmenu`); fixed by
  giving gojiberry's `html.MouseEvent` a `Button` field
  (`domrt/html/mouseevent.go`) and returning immediately from
  `OnMouseDown` when it's non-zero, leaving a right-click's cursor
  placement entirely to this file's own selection-aware logic. (2)
  `deleteImageBlock` initially tried to reuse `deleteRange`
  (`model.go`), the same helper backspace/insert/Markdown-shortcut
  removal all share -- but `deleteRange` always keeps the `Blocks`
  entry containing its own `lo` argument and drops the entry(ies)
  *after* it (the shape line-merging wants, and structurally incapable
  of ever removing `Blocks[0]`, since its removal index is
  `lineContaining(lo)+1`), the opposite of what "Delete Image" needs
  (drop the block a deletion *starts on*, keep its neighbor); fixed by
  splicing `d.Blocks` directly instead of going through `deleteRange`
  at all. See `images_test.go`'s `TestDeleteImageBlock*` tests for the
  three shapes this covers (a following paragraph, a preceding one, or
  the document's only block) and `e2e/verify_canvascontextmenu.ts` for
  the full click-driven coverage, including both bugs' own regression
  cases. Cut/Copy/Paste and Edit/Remove Link were deliberately left
  out of this first pass -- see `docs/ROADMAP.md`'s own entry for why.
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

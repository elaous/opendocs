# Mobile backend (task #107)

A genuine native mobile/desktop backend for OnDesign -- "one Go/gox
codebase, ship everywhere" via [Gio](https://gioui.org), not a WebView
wrapper around the WASM build. This file tracks what's actually done,
what's left, and how it's tested. See `native/README.md` for
implementation detail on everything below, `docs/ROADMAP.md`'s own
task #107 entry for the full phase-by-phase history (Phase 0 through
Phase 67 as of this writing), and [`SANDBOX.md`](SANDBOX.md) for the
environment limitations (Android/iOS/macOS builds, voice/dictation,
interactive verification, touch input) referenced throughout the
entries below.

## Status: Tier A and Tier B are both fully done; Tier C (platform/packaging) is underway, starting with real disk persistence

Every real `editor/ui/*.gox` component renders through
[`gojiberry/goxgio`](https://github.com/elaous/gojiberry/tree/main/goxgio)
unmodified (31 panels), 119 real interactive ids across the eight
individually-wired ones fire real handlers, Undo/Redo is backed by a
real `editor/model.Document`/`UndoState`, and a real document now
paints as a real page through a real `gioui.org/text.Shaper`-backed
canvas, driven by the same `editor/model.LayoutDocument` measuring/
flowing algorithm the web build itself uses.

As of Phase 17, the canvas is no longer read-only: a real click places
a real cursor, the canvas grabs real keyboard focus, and real typed
text/Backspace/Delete/Left/Right/Enter all mutate a real
`editor/model.Document`. As of Phase 18, dragging and Shift+arrow both
extend a real selection, painted as a real highlight layer -- all four
Tier A items are now done. As of Phase 19, ~29 of Tier B's own 69
`Toolbar` ids (bold/italic/alignment/lists/indent/columns/font-size/
color/highlight and friends) call their real `editor/model` mutation
against that same selection, rather than only recording which id fired.
As of Phase 20, both real typing and those real toolbar edits record a
real undo point, so native's own Undo/Redo (real since Phase 15) now
covers more than the one seeded startup edit. As of Phase 21, Home/End
and Ctrl/Cmd+Left/Right word-boundary jumps work too, closing out the
last gap in Tier A item 2. As of Phase 22, a real `HistoryPanel` shows
that same real Undo/Redo history live -- the first Tier B panel with
genuine dynamic content, not just a static mount. As of Phase 23, a
real `FindPanel` searches, navigates, and replaces against the real
document -- search-as-you-type, Match Case/Whole Word/Regex/search-in-
selection toggles, next/prev, and replace-one/replace-all all drive the
identical `editor/model` find/replace methods the real web build calls,
reusing Phase 18's own selection-highlight paint layer to show the
current match with no new rendering code. As of Phase 24, a real
`MarginsPanel` shows a document's own current resolved margins fresh
every time it opens and writes Save back through
`model.Document.SetMargins` -- the panel that motivated a real gap fix
in `gojiberry/goxgio` itself (`Renderer.SetValue`), since re-showing a
live value on reopen needed a capability no earlier native panel here
had required. As of Phase 25, a real `SettingsPanel` opens with a real
`model.AppConfig`'s own current values across all ~19 fields (text,
checkbox, and select alike) and Save writes them back with the same
validation the real web build applies -- its four `<select>`s needed no
new capability at all (a goxgio `<select>` turned out to already be a
controlled component, reading its own selection fresh from the tree
every frame), but its checkboxes needed `SetValue`'s own missing
counterpart, so this phase added `Renderer.SetChecked` too. As of
Phase 26, `RenderDocumentWidget` is a real bounded viewport instead of
sizing to the document's own full content height: a real
`gesture.Scroll` (mouse-wheel today, the same gesture also supports
touch drag/fling internally though that path isn't yet exercised)
drives a real `scrollY` clamped to `[0, contentH-viewportH]` and nudged
to keep the cursor's own row in view on every frame, mirroring
`main.gox.go`'s own `ed.scrollY` exactly -- closing out the last item
in Tier B's own numbered list, and with it Tier B as a whole. As of
Phase 27, the document itself survives a restart: `native.LoadDocState`
reads a real JSON file back from disk (`os.UserConfigDir()`, no new
storage adapter -- `editor/storage`'s three concrete backends are
wasm-only anyway) if one exists and parses, falling back to
`NewDocState`'s own seeded edit otherwise; every real mutation this
package already tracks (`RecordUndoPoint`, and a successful Undo/Redo)
writes it fresh -- the first Tier C increment. As of Phase 29, the
document canvas also has real Ctrl/Cmd+C/X/V clipboard support, via
Gio's own real `io/clipboard`/`io/transfer` integration -- plain text
only, matching the real web build's own posture exactly. As of
Phase 30, non-floating image blocks paint for real too: a new
`GioCanvas.DrawImage` decodes and caches real `data:` URL images, drawn
at each `BlockImage` line's own real laid-out position -- floating
images, crop, and rotation remain open (MOBILE.md's own Tier D item
12). As of Phase 31, real page headers/footers/page numbers paint too
(`drawPageElements`, plus new `GioCanvas.SetTextAlign`/
`SetTextBaseline` to support them) -- this phase also found and fixed
a real pre-existing bug (`GioCanvas.params()` never set `MaxWidth`,
so any multi-character `FillText` call would have wrapped one glyph
per line; invisible until now since every earlier caller only ever
drew one rune at a time). As of Phase 32, floating images paint too
(`drawImageBlocks` no longer skips them, reusing the same real
exclusion position `textlayout.go`'s own float-registration code
already computes), and images can be cropped/rotated via a new
`GioCanvas.DrawImageTransformed` -- closing out the rest of Tier D
item 12's own rendering-pipeline gaps; only captions and backgrounds/
avatars remain open there, both needing a Design-mode UI surface
native doesn't have yet. As of Phase 33, block decorations paint too:
bullet/numbered list markers, blockquote accent bars, code/formula
background tints, table cell fill/border, and multi-column gutter
dividers (`drawBlockDecorations`, plus new `GioCanvas.SetStrokeStyle`/
`StrokeRect` to support the table borders) -- closing Tier D item 13's
own "table grids" gap and a previously-disclosed one
(`toolbar_formatting.go`'s own doc comment: toggling bullet/numbered
flipped a block's own `Kind`, but nothing painted the resulting
glyph). As of Phase 34, form field widgets paint too
(`drawFormFieldWidget` -- checkbox, text/number/select input box, and
a number-range slider approximated with filled rects since
`GioCanvas` has no arc/path-stroking primitive), closing the one
decoration Phase 33 deliberately left open. As of Phase 35, a
non-floating image's own caption paints too (`drawImageBlocks`, task
#158's `BlockMeta.ImageCaption`, in the strip
`ImageCaptionExtraHeight` already reserves below it) -- closing one of
Tier D item 12's two remaining gaps. As of Phase 36, page background
images paint too (`drawPageBackground`, plus a new
`GioCanvas.DrawImageCover` "cover fit" primitive genuinely separating
its scale target from its clip target -- something
`DrawImageTransformed` can't express) -- **Tier D item 12 (images) is
now fully done.** As of Phase 37, per-character `CharFormat.Color`/
`Highlight`/`Strikethrough` and effective `Style.Underline` paint too,
and Superscript/Subscript shift the glyph's own drawn baseline -- a
real, previously-silent gap present since Phase 19 first wired the
toolbar buttons that set these fields (bold/italic already worked;
these five decorations never painted at all). Found and deliberately
left unfixed along the way: a real pre-existing bug in `editor/`'s own
real web build, where the toolbar Underline button's own raw
`CharFormat.Underline` flag is never actually read by any drawing
code (only a *named-style*-driven Underline, like the Link style,
paints) -- out of scope for a native port, see this phase's own
ROADMAP.md writeup. As of Phase 38, a commented run's own light amber
anchor wash paints too (deferring to a user's own Highlight when both
are set), real rendering fidelity for a document that already carries
comments -- native still has no comments UI of its own (add/browse/
resolve/@mention, hover tooltip). As of Phase 39, native has a real
comments UI: `CommentPanel`/`CommentsPanel` (`commentspanel.go`) mount
a real Add Comment dialog and a real review-comments sidebar
(filter tabs, Resolve/Reopen/Delete, click-to-jump), a direct port of
`editor/comment.go`'s own wiring against the identical portable
`editor/model` methods -- closing the "real UI" half of the comments
gap Phase 38 left open. Getting there required closing two real
`gojiberry/goxgio` gaps, not working around them: `<textarea>` had no
Layout case at all (silently fell to the unrecognized-tag default, so
`comment-text` could never actually be typed into), and only `<button>`
ever registered a real click target (so `renderComments`' own
`#comment-item-<id>` text div, a real click-to-jump target with no
nested button, was never actually clickable) -- both fixed in
`gojiberry/goxgio/render.go` itself (`textarea` now shares `input`'s own
editor plumbing with `SingleLine` forced off; any div with a real click
handler now gets the same persisted `widget.Clickable` treatment button
already had). As of Phase 49, Edit comment is done too, using Phase
48's own new modal-prompt mechanism (`native/prompt.go`) -- the hover
tooltip (needs real pointer-move tracking `interact.go` doesn't have
at all) remains the one open gap within comments specifically.
Spellcheck squiggles, presence cursors, and Design-mode frame borders
remain open too. As of Phase 40, footnotes are a real feature on
*both* platforms: the web build's own `editor/model/footnote.go` (real
`LayoutDocument` page-height reservation, `editor/footnote.go`'s toolbar
wiring -- see `docs/ROADMAP.md`'s own task #84 entry) and native's own
port -- a real footnote reference mark (its own computed ordinal
number, substituted for the raw `model.FootnoteMark` private-use rune
at both measure and draw time) plus a real note-text area reserved and
drawn at the bottom of whichever page it lands on
(`native/render_document.go`'s own `footnotesByPage`/`drawFootnotes`),
and a new `FootnotePanel` (`native/footnotepanel.go`) mounting a real
Insert Footnote dialog. Getting the native panel right surfaced a real
design inconsistency in the web build itself, fixed as part of this
phase rather than carried forward: `editor/footnote.go` had used
`ed.promptText` (a lightweight single-field prompt) rather than a real
panel, inconsistent with the `Comment`/`Footnote` structural parallel
this very file's own Phase 39 entry draws -- a footnote's own note
text is prose, potentially long, the same reason Add Comment gets a
real panel. Native has no prompt mechanism at all, so a native-only
ad-hoc dialog would have broken the "every native panel wraps a real
`editor/ui` component" convention every other phase here has kept; a
new shared `editor/ui/footnotepanel.gox` (`FootnotePanel()`, mirroring
`CommentPanel()`) now backs both platforms' own wiring instead. No new
`gojiberry/goxgio` capability work was needed for the native panel --
Phase 39's own textarea and clickable-div fixes already covered
everything a second textarea-based panel needs.

## Remaining scope, by tier

### Tier A -- the core editing loop (blocks everything else mattering)

1. ~~**Cursor + click-to-place-caret.**~~ **Done (Phase 17).**
   `native/interact.go`'s `HandleDocumentInput` registers a
   `gesture.Drag` (Phase 18 switched this from `gesture.Click` -- see
   item 3's own entry for why) on the canvas's own painted extent; a
   real press resolves through `model.PageAt`/`model.HitTest` (the
   exact same hit-testing math `main.gox`'s own `OnMouseDown` uses) and
   calls `Document.ResetCursorTo`. `render_document.go`'s
   `RenderDocument` now draws a filled-rect caret (not yet blinking --
   no repaint timer yet) at the resulting `CharLayout` whenever there's
   no selection.
2. **Keyboard input -> real edits.** **Printable text, Backspace,
   Delete, Left/Right arrows (plain and Shift-extended), and Enter are
   done (Phase 17/18)** -- `HandleDocumentInput` dispatches
   `key.EditEvent` to `Document.Insert`, named `key.Event`s to
   `Document.Backspace`/`Delete`/`MoveCursors` (grapheme-aware via
   `model.PrevGraphemeBoundary`/`NextGraphemeBoundary`, matching
   `main.gox`'s own arrow-key convention, extending instead of
   collapsing when `key.ModShift` is held) and `\n` insert for
   Enter/Return. As of Phase 20, `HandleDocumentInput` takes an
   `onEdit func()` parameter fired once per real key event processed
   (both `key.EditEvent` and `key.Event`, matching `main.gox`'s own
   "input"/"keydown" handlers, each of which calls `ed.save()`
   unconditionally at the end -- even for a pure cursor move, since
   `model.UndoState.Record`'s own `next == Current` check already makes
   that a no-op) -- wired to a real `DocState.RecordUndoPoint` in
   `cmd/native/main.go`, so native's own Undo/Redo (real since Phase
   15) now covers real typing, not just the one seeded startup edit. As
   of Phase 21, Home/End (`model.LineStart`/`LineEnd`, promoted from
   what used to be `main.gox`'s own unexported `lineStart`/`lineEnd`)
   and Ctrl/Cmd+Left/Right word-boundary jumps
   (`model.WordBoundaryBackward`/`WordBoundaryForward`, already
   portable) are done too -- item 2 is now fully covered.
3. ~~**Selection.**~~ **Done (Phase 18).** Mouse-drag: `interact.go`
   switched its own persistent gesture from `gesture.Click` to
   `gesture.Drag` -- `Click.Update` only ever reports
   Press/Release/Enter/Leave/Cancel with no per-move position at all,
   which was enough for Phase 17's "place a cursor" scope but can't
   drive drag-selection, which needs a position on every intermediate
   `pointer.Drag` event between Press and Release too; `Drag.Update`
   reports that same Press/Release pair plus every Drag event between
   them, covering both phases' own needs through one gesture. A real
   Press calls `Document.ResetCursorTo` (unchanged from Phase 17); a
   real Drag calls `Document.MoveCursor(idx, true)`, extending the
   *primary* cursor's own selection (the single-primary-cursor rule
   that method's own doc comment describes -- native has no
   multi-cursor of its own yet, so this is the only cursor there is to
   extend). Shift+Left/Right extend the same way via
   `Document.MoveCursors(..., extend)` with `extend :=
   e.Modifiers.Contain(key.ModShift)`. `render_document.go`'s
   `RenderDocument` gained a selection-highlight paint layer mirroring
   `main.gox`'s own redrawImpl per-character selection loop (narrowed
   to the primary cursor -- no multi-cursor, and no image-block special
   case, since native has neither yet).
4. ~~**Focus.**~~ **Done (Phase 17).** A real click calls
   `gtx.Execute(key.FocusCmd{Tag: canvas})`, with `canvas` itself
   registered as a valid focus/key-routing target via an explicit
   `event.Op(gtx.Ops, canvas)` call (see `interact.go`'s own doc
   comment on why `gesture.Drag.Add`'s internal `event.Op` call alone
   doesn't cover this -- it registers the `gesture.Drag` value's own
   tag, not `canvas`).

Tier A is now fully done. Tier B (the 69 remaining `Toolbar` ids) is
the next natural target, since formatting/deleting/replacing a
selection needs exactly what Phase 18 just added.

### Tier B -- application logic behind controls already wired

5. **The 69 remaining `Toolbar` ids** (Phase 13's table-wiring --
   bold/italic/alignment/lists/zoom/etc.). **~29 of them are done
   (Phase 19):** `native/toolbar_formatting.go`'s `WireToolbarFormatting`
   calls the identical real `editor/model` counterpart
   (`ToggleSelectionFormatAllCursors`, `TransformSelectionCaseAllCursors`,
   `ToggleListKind`, `IncreaseBlockIndent`/`DecreaseBlockIndent`
   (both directions), `SetBlockAlignment`, `SetColumnCount`,
   `SetSelectionFontSizeAllCursors`, `SetBlockLineHeightMultiplier`,
   `SetBlockSpaceBefore`, `SetBlockFirstLineIndent`,
   `SetSelectionColorAllCursors`, `SetSelectionHighlightAllCursors`,
   `ClearSelectionFormatAllCursors`) against `DocState.Doc` -- no
   explicit repaint trigger needed, since `cmd/native/main.go`'s own
   frame loop already reads `doc.Doc` fresh every frame (the same
   reason `WireToolbarUndoRedo`'s own wiring needs none either). As of
   Phase 20, every wired case also calls `doc.RecordUndoPoint()`, so a
   real toolbar click's own edit is now covered by Undo/Redo too, not
   just typing. **As of Phase 56, the remaining gap list is closed
   except two bounded items:** `toolbar-style`/`toolbar-columns-2-1`/
   `toolbar-columns-1-2`/`toolbar-pagesize`/`toolbar-float`/
   `toolbar-wrap` turned out to be plain cursor/selection-scoped model
   calls no different in shape from the ~29 above (this doc comment's
   own earlier claim that mixed-ratio columns needed Design-mode frame
   rendering to be visible was stale -- the existing multi-column
   layout pipeline already renders them correctly); `toolbar-copyformat`
   (Format Painter, task #154) got its own real armed/drag-release
   state machine (new `native/copyformat.go`, a new `copiedFormat`
   field on `*GioCanvas`, a new `pointer.Release` case in
   `interact.go`). ~~`toolbar-zoom` (view-only canvas scaling, no
   portable `editor/model` concept behind it at all).~~ **Done (Phase
   63).** `model.ResolveZoom` (`editor/model/layout.go`) was already
   portable and already unit-tested; the real gap was making a
   resolved zoom factor actually scale native's own painted output,
   closed with a single `op.Affine` scale transform pushed around both
   `RenderDocument`'s paint and `HandleDocumentInput`'s input-area
   registration in `RenderDocumentWidget` -- `gioui.org/io/input`'s own
   `pointerQueue.invTransform` already inverts a pushed transform for
   any `pointer.Filter` registered inside it, so every pointer position
   `interact.go`/`hover.go`/`design.go` compute document coordinates
   from arrives pre-inverted, with zero changes needed in any of those
   three files (confirmed with a real click-through-a-zoomed-canvas
   test before committing to the design, not just assumed from reading
   Gio's own source). New `GioCanvas.zoom`/`zoomMode`/`SetZoom` mirror
   `ed.zoom`/`ed.zoomMode`/`SetDesignMode`'s own existing shape;
   `"toolbar-zoom"` is wired in `toolbar_formatting.go` (which gained a
   new `canvas *GioCanvas` parameter for this one case). ~~`toolbar-
   pagesize`'s own "custom" option (no chained-prompt flow yet for
   entering new custom width/height values).~~ **Done (Phase 64) --
   item 5 fully closed.** `native/prompt.go`'s own `PromptState`/
   `OpenPrompt` (real since Phase 48/49) was already the exact generic
   modal this needed; new `OpenCustomPageSizePrompt`
   (`toolbar_formatting.go`) chains two of them (width, then height,
   in inches) and calls `model.Document.SetCustomPageSize` once both
   real answers are in hand, mirroring `editor/viewport.go`'s own
   identical branch. One real, disclosed divergence: the web build
   also resets its `<select>`'s own displayed value on a bad/cancelled
   answer (`pageSizeSelect.SetValue(...)`); reading `goxgio`'s own
   `Renderer.SetValue` source directly (not assumed) confirmed it only
   ever affects a real text `<input>` (`layoutInput`), never a
   `<select>` (`layoutSelect`, which never reads `r.valueRequests` at
   all) -- and `ToolbarNode()` has no existing per-frame "what's
   actually selected" mechanism for any `<select>` to hook a real fix
   into, a materially larger, separate change left open. The real page
   dimensions are unaffected either way; only the picker's own
   displayed text can end up briefly stale after a bad answer.
   `WireToolbarFormatting` gained a `ps *PromptState` parameter for
   this case.
6. **The `panels.go` panels** (Phase 14) mostly have zero
   interactivity. Most don't matter for a minimal viable editor
   (Signing, Templates, Plugins, ...) and none plausibly need wiring
   next now that `HistoryPanel`/`FindPanel`/`MarginsPanel`/
   `SettingsPanel` are all done.
   **`HistoryPanel` (Phase 22), `FindPanel` (Phase 23), `MarginsPanel`
   (Phase 24), and `SettingsPanel` (Phase 25) are done:** unlike every
   other panel here (a static, unmodified mount proving goxgio's own
   tag coverage, nothing more), all four carry real, live state.
   `native/historypanel.go`'s
   `HistoryPanelNode` injects a real `*DocState`'s own command-history
   entries (`DocState.History()`, populated by the very
   `RecordUndoPoint` calls Phase 20 added) into `ui.HistoryPanel()`'s
   own `#history-list` div via a new `replaceChildByID` helper -- the
   closest native equivalent to `editor/history_ui.go`'s own
   DOM-mutation-based `renderHistory`, since `gox.Node` trees are plain
   immutable values, not a live DOM to mutate into.
   `native/findpanel.go`'s `FindPanelNode` goes further: a real
   `FindState` (a direct port of `editor/findreplace.go`'s own
   `recomputeFindMatches`/`gotoFindCurrent`/`findNext`/`findPrev`/
   `toggleFindScope`/`replaceCurrentMatch`/`replaceAll`, calling the
   identical portable `editor/model` find/replace methods) drives both
   `ui.FindPanel()`'s own `#find-count`/`#find-error` text (via
   `replaceChildByID`, reused unmodified from `historypanel.go`) and
   its four toggle buttons' own `"active"` class (via a new
   `setNodeClassActive` helper) every frame. Navigating to a match
   reuses Phase 18's own selection-highlight paint layer rather than
   adding a new one -- `Document.SelectMatch` just sets a real
   selection, and native has painted real selections since Phase 18.
   Task #107 Phase 57 closed all three gaps this paragraph used to
   name here: the query field's own keyboard shortcuts (Enter/
   Shift+Enter/Escape/Alt+C/Alt+W/Alt+R) now work via a new
   `HandleFindPanelKeys` and a new `goxgio.Renderer.EditorTag`
   accessor (`gojiberry`); focus-on-open now works via a new
   `TryFocusFindQuery`, retried every frame until `find-query` has
   actually been laid out once; and the multi-match amber/orange
   highlight layer now paints too, via a new `canvas.SetFindMatches`/
   `drawFindHighlights` pass on `render_document.go` mirroring
   `editor/findreplace.go`'s own `drawFindHighlights` exactly. See
   `docs/ROADMAP.md`'s own Phase 57 writeup for the full mechanism and
   the real ordering constraint `HandleFindPanelKeys` has to respect
   (it must run before `RenderFindPanel`'s own Layout call each frame).
   `native/marginspanel.go`'s `MarginsState`/`OpenMarginsPanel`/
   `WireMarginsPanel` are different again: unlike `HistoryPanel`/
   `FindPanel`, `MarginsPanel`'s own tree needs no rebuilding at
   all -- its dynamic behavior lives entirely in what a new
   `gojiberry/goxgio.Renderer.SetValue` (Phase 24) pushes into
   already-existing widgets on open, not in the `gox.Node` tree itself.
   `OpenMarginsPanel` reads a real `*DocState`'s own current resolved
   margins (`EffectiveMarginLeft/Top/Right/Bottom`) and pushes each,
   converted to inches, into the four real fields; Save parses them
   back (falling back to the current value on a blank/bad field, the
   same rule `editor/styleeditor.go`'s own `parseStyleNumberOr`
   already establishes) and calls the portable
   `model.Document.SetMargins`, recording a real undo point.
   `native/settingspanel.go`'s `SettingsForm`/`OpenSettingsPanel`/
   `WireSettingsPanel` mirror `editor/config.go`'s own
   `openSettingsPanel`/`saveSettingsPanel` field for field against a
   real `model.AppConfig` -- as of Phase 59, real disk persistence too
   (`native/configpersist.go`'s own `SaveConfig`/`LoadConfig`, called
   from `WireSettingsPanel`'s own `"settings-save"` handler and
   `cmd/native/main.go`'s own startup respectively), not just in-memory
   for the process's own lifetime the way this paragraph used to read.
   Its own four `<select>`s needed no
   new capability at all: `layoutSelect` turned out to already be a
   controlled component, reading which `<option>` is selected fresh
   from the tree's own `"selected"` attribute every frame rather than
   persisting it internally, so `SettingsPanelNode(form)` just rebuilds
   `ui.SettingsPanel()` with the right option marked each time (a new
   `setSelectedOption` helper, the same tree-rewrite shape
   `setNodeClassActive` already established). Its checkboxes did need
   something new, though: the exact seed-once-at-creation gap
   `SetValue` closes for text inputs, just for `widget.Bool.Value`
   instead -- so Phase 25 also added `goxgio.Renderer.SetChecked`,
   `SetValue`'s own checkbox counterpart. `settings-storage-quota`
   (task #177's own async per-backend usage check) is out of scope:
   none of `editor/storage`'s own three backends are wired up here, so
   there's nothing real to report a quota for -- unrelated to native's
   own real disk persistence for the document (Phase 27) and config
   (Phase 59), neither of which goes through an `editor/storage`
   adapter at all (persist.go's own doc comment explains why).

   All four panels wired open/close the same way `OutlinePanel`
   already is (`WireToolbarHistoryButton`/`WireHistoryPanelClose`,
   `WireToolbarFindButton`/`WireFindPanel`,
   `WireToolbarMarginsButton`/(`WireMarginsPanel`'s own close case),
   `WireToolbarSettingsButton`/(`WireSettingsPanel`'s own close case),
   mirroring `WireToolbarOutlineButton`/`WireOutlinePanelClose`
   exactly) and mounted in `cmd/native/main.go`.
   `"toolbar-history"`/`"toolbar-find"`/`"toolbar-margins"`/
   `"toolbar-settings"` were each removed from `render.go`'s own generic
   `toolbarButtonIDs` table once they gained real dedicated wiring --
   leaving any of them in both would have meant whichever `Renderer.On`
   call registered last each frame silently clobbered the other's
   handler (a plain map write, last one wins). Phase 23/24/25 all
   caught this proactively, before any wiring code existed, rather than
   the hard way Phase 22 found it for `"toolbar-history"`.
7. ~~**Scrolling.**~~ **Done (Phase 26).** `RenderDocumentWidget` now
   reports a real bounded viewport (`min(contentHeight,
   gtx.Constraints.Max.Y)`, not the document's own full height
   unconditionally) and a real `gesture.Scroll` (the same production
   gesture `gioui.org/layout.List` itself uses) drives `scrollY`,
   subtracted from every absolute Y at paint time and added back at
   hit-test time -- `native/scroll.go`'s own
   `clampScroll`/`scrollToCursor`/`updateScrollFromWheel`, direct ports
   of `main.gox.go`'s own `clampScroll`/`scrollToCursor` methods.
   ~~Touch-drag-to-scroll is present (the same `gesture.Scroll` handles
   both input kinds) but not yet exercised by a test in this
   environment (no touch input source to drive one).~~ **That claim
   turned out to be wrong, not just untested (Phase 62).** Writing the
   first real touch-drag test found that `canvas.input.drag` (the
   file's own separate `gesture.Drag`, used for mouse-drag text
   selection) always won the pointer's own `pointer.Grabbed` priority
   over `canvas.input.scroll`'s own `gesture.Scroll` on a touch drag,
   silently turning every touch-scroll attempt into a text-selection
   drag instead. Fixed by replacing `canvas.input.drag` with a small
   hand-rolled Press/Drag/Release state gated on `pointer.Source ==
   pointer.Mouse` before ever entering "dragging" -- a touch tap still
   places the cursor, but a touch drag is never claimed for selection
   at all, leaving `gesture.Scroll` free to grab it. Touch-drag-to-
   scroll is now both real and tested.

### Tier C -- platform/packaging (the part actually named "mobile")

8. ~~**Real persistence.**~~ **Done (Phase 27).** `native/persist.go`
   adds a plain JSON file (via `model.MarshalDocument`/
   `model.UnmarshalDocument`, `os.WriteFile`/`os.Rename` for an atomic
   write) under `os.UserConfigDir()` -- no new storage adapter needed
   (the Postgres/Mongo/S3 adapters from task #121 live server-side, and
   `editor/storage`'s three concrete backends are wasm-only anyway).
   `LoadDocState` reads it back on startup, falling back to
   `NewDocState`'s own seeded edit if no file exists yet or it won't
   parse; `Undo`/`Redo` persist fresh on every real mutation (they only
   ever fire from an infrequent, deliberate toolbar click, so there's no
   write-storm worth debouncing there). ~~Deliberately no debounce yet
   for `RecordUndoPoint`'s own write.~~ **Done (Phase 61).**
   `BenchmarkPersist` (Phase 60) measured the real cost this was paying
   on every single keystroke -- ~30ms/op for a realistic document,
   stalling the UI thread on every character typed -- so `RecordUndoPoint`
   now calls a new `schedulePersist()` instead of writing immediately,
   mirroring `grammar.go`'s own `GrammarLLMDebounceState` Touch/Ready/
   NextWake shape: `cmd/native/main.go`'s own frame loop polls the new
   `FlushPersistIfDue(gtx.Now)` every frame and schedules a real
   `gtx.Execute(op.InvalidateCmd{...})` wake via `NextPersistWake()`, and
   a new `FlushPersistNow`, called from the `app.DestroyEvent` case,
   makes sure a debounced-but-not-yet-written edit isn't lost if the
   user quits within the 500ms window. `model.AppConfig` persistence
   (this phase's own disclosed remaining gap) is done too as of Phase 59 --
   `native/configpersist.go` mirrors this exact mechanism (same
   `docDir`, same temp-file-plus-`os.Rename` atomic write) in a second,
   independent file, the same separate-LocalStorage-key split
   `editor/config.go`'s own `configStorageKey`/`storageKey` already
   draw between settings and document.
9. ~~**Font matching parity.**~~ **Done (Phase 47).** The real gap
   turned out narrower than this line originally read:
   `model.FontFor`'s own default body family is the generic CSS
   keyword `"sans-serif"`, which fontscan already resolves reasonably
   -- the actual self-hosting gap was `"Lora"` specifically, a real,
   named, user-choosable family (`editor/fontpicker.go`'s own
   always-available "builtin" choice) with no embedded native
   equivalent. New `native/fonts.go`/`native/assets/fonts/*.ttf`
   embed real Lora normal/bold/italic faces (sourced from Google
   Fonts' own WOFF1 delivery -- plain zlib, no new dependency needed
   to unpack it -- and converted to raw sfnt, since Gio's own
   `font/opentype.Parse` reads TTF/OTF, not the web build's own WOFF2
   files) via `text.NewShaper(text.WithCollection(...))` in
   `cmd/native/main.go`, layered on top of (not replacing) fontscan's
   own fallback for every other family. Material Symbols (the
   toolbar's own icon font) was a separate, newly-discovered gap in
   `gojiberry/goxgio` itself, not this module -- **done as of Phase
   67**. `goxgio` gained a generic `Renderer.IconFont` mechanism
   (`Class`/`Typeface`/`Translate`, `render.go`'s own `"span"`/`"p"`
   case) that translates a recognized icon span's own literal name
   (e.g. `"format_bold"`) into a single glyph from a caller-registered
   icon typeface instead of painting that name as literal text -- by
   codepoint, not GSUB ligature substitution (every Material Symbols
   icon has its own real Unicode codepoint, the same source the web
   build's own ligature convenience is built from), so it needs no
   shaper-level ligature support at all. `native/fonts.go` gained a
   fourth embedded file (Google's own Material Symbols Outlined,
   Apache-2.0, subset via `pyftsubset` to just the ~90 codepoints this
   app uses, 15KB), and new `native/iconfont.go`/
   `materialsymbols_codepoints.go` wire the real name-to-codepoint map
   into `cmd/native/main.go`'s own `renderer.IconFont`. Found and fixed
   a real pre-existing bug along the way, present on the *web* build
   too: `toolbar.gox`'s own `"toolbar-margins"` button passed the icon
   name `"margins"` (plural), which isn't a real Material Symbols name
   -- fixed to `"margin"`.
10. **Actual Android build.** Attempted (Phase 28) -- **hard-blocked in
    this sandbox**, same posture as item 11's own iOS/macOS entry.
    `gogio` itself is available in this environment's module cache and
    runs, but fails immediately with no `ANDROID_HOME` set (no Android
    SDK installed anywhere in this sandbox); going a layer deeper, a
    plain `GOOS=android GOARCH=arm64 go build` (skipping `gogio`'s own
    packaging step) also fails, both on missing Android NDK headers
    (`android/log.h`) and on the host's own x86_64 `gcc` choking on
    ARM64 assembly it was never meant to assemble -- no Android
    cross-compiler exists here either. Gio's own `app` package needs
    cgo on Android (real JNI bindings), so there's no `-tags`/
    `CGO_ENABLED=0` route around it. Needs a real environment with both
    the Android SDK (`ANDROID_HOME`) and NDK actually installed --
    multiple gigabytes, not something worth bootstrapping into this
    sandbox autonomously.
11. **iOS/macOS.** Hard-blocked in this sandbox -- no Xcode, unchanged
    since Phase 0's own note. Deferred to a real Mac.

### Tier D -- depth/parity (not blocking, real gaps)

12. ~~**Images.**~~ **Done (Phase 30, extended Phase 32, 35, 36).**
    `GioCanvas.DrawImage`/`DrawImageTransformed` paint a real, decoded
    (`image/png`/`jpeg`/`gif`) data: URL image, and
    `render_document.go`'s own `drawImageBlocks` draws every
    `BlockImage` line's own image at its real laid-out position --
    floating (`ImageFloat != FloatNone`, reusing the same real
    exclusion position `textlayout.go`'s own float-registration code
    already computes) and non-floating alike -- cropped
    (`ImageClipTop/Right/Bottom/Left`) and rotated (`ImageRotation`,
    empirically confirmed clockwise, matching the field's own
    documented semantic) the same way `model.ImageDisplaySize`/
    `RowBoxTop`/`ImageRowHeight` already size them. As of Phase 35, a
    non-floating image's own caption paints too (`ImageCaption`, in
    the strip `ImageCaptionExtraHeight` already reserves below it). As
    of Phase 36, a page's own background image paints too
    (`drawPageBackground`, `BackgroundImageForPage`/`BackgroundMode`,
    via a new `GioCanvas.DrawImageCover` "cover fit" primitive) --
    closing the last remaining gap.
13. `redrawImpl`'s other paint layers, partially done (Phase 31,
    extended Phase 33, 34, 37, and 38): headers/footers/page numbers
    render (`drawPageElements`, reusing
    `model.ResolveHeaderFooterText`/`ParsePageNumberPosition`/
    `FormatPageNumber` -- native has no UI to *set* them yet, only to
    show them). As of Phase 33, `drawBlockDecorations` also renders
    bullet/numbered list markers, blockquote accent bars, code/formula
    background tints, table cell fill/border, and multi-column gutter
    dividers -- table grids are done. As of Phase 34, form field
    widgets render too (`drawFormFieldWidget` -- checkbox, text/
    number/select input box, number-range slider, the last
    approximated with filled rects since `GioCanvas` has no arc/
    path-stroking primitive). As of Phase 37, per-character
    Color/Highlight/Strikethrough/Underline and Superscript/Subscript
    all paint (a real gap since Phase 19, not previously disclosed
    here as its own item). As of Phase 38, a comment's own anchor
    wash paints too (real rendering fidelity -- native still has no
    comments UI of its own). As of Phase 39, native has a real comments
    UI too (`commentspanel.go` -- Add Comment dialog, review-comments
    sidebar with filter tabs/Resolve/Delete/click-to-jump); Edit comment
    (done as of Phase 49, using Phase 48's own new prompt mechanism)
    and the hover tooltip (done as of Phase 50, `hover.go`'s own new
    real `pointer.Move`/`pointer.Leave` tracking -- the first real
    hover-based affordance on native at all) round out comments
    specifically. Link preview and the spellcheck/grammar inline
    tooltip -- named above as reusing the identical mechanism but not
    yet wired to it -- are done too as of Phase 58: `hover.go`'s own
    new `updateLinkHover`/`updateSpellGrammarHover`, and a new shared
    `drawHoverTooltip` (`render_document.go`, generalized from the
    Phase-50 `drawCommentPreview` it replaces) painting all three real
    tooltips off the identical `commentPreviewState` shape. As
    of Phase 40, footnotes render too -- a real ordinal reference mark
    plus a real reserved-and-drawn note-text area at the bottom of the
    page (`footnotesByPage`/`drawFootnotes`), and a new `FootnotePanel`
    for real Insert Footnote input -- footnotes are now done on both
    platforms. As of Phase 42, spellcheck squiggles render too --
    `GioCanvas.SetSpellCheck` pushes a real dictionary/custom-word-set
    in from `cmd/native/main.go`'s own `*model.AppConfig`, and
    `RenderDocument`'s per-character loop draws a real (if visually
    two-step-approximated, no path-stroking primitive) red squiggle
    under any real misspelled word -- English's own dictionary is
    embedded, so this needed no new backend of its own. As of Phase 46,
    grammar-check squiggles render too (task #115/#160's own
    checker) -- `GioCanvas.SetGrammarCheck` gates the offline
    `model.GrammarCheckRanges` rules (repeated word, doubled space,
    missing capitalization -- fully portable pure logic, no new backend
    needed there either) and separately carries any real LLM-sourced
    `[]model.GrammarIssue` (see item 16 below for how those get
    populated); a `grammarSquiggleColor` (`rgb(37, 99, 235)`) squiggle
    draws a few pixels below the spellcheck squiggle so both can show
    on the same flagged character at once. As of Phase 43, presence
    cursors render too -- `GioCanvas.SetPeers` pushes
    a real `[]model.PresencePeer` in (mirroring `SetSpellCheck`'s own
    shape), and `drawPeerCursors` paints each one's real caret/name
    label, resolved fresh every redraw via `model.ResolvePeerCursor`.
    `cmd/native/main.go` never calls `SetPeers` yet -- native has no
    live-sync wiring of its own at all (Tier D item 16), so this is
    rendering-readiness, not a working collab feature end to end. As of
    Phase 44, Design-mode's own frame border/corner-handle overlay
    renders too -- `GioCanvas.SetDesignMode`/`drawDesignOverlay` mirror
    `editor/design.go`'s own overlay exactly (border via `StrokeRect`,
    handles via `FillRect`), closing this item's own last remaining
    sub-gap. As of Phase 48, the interactive half is done too:
    `cmd/native/main.go` now wires a real `toolbar-design` toggle
    (`GioCanvas.SetDesignMode`) and `toolbar-explode` arm/disarm
    (`GioCanvas.SetExplodeMode`/`ExplodeMode`); new `native/design.go`
    ports `editor/design.go`'s own `designHitTest`/`dragFrameState`/
    `explodeColumn` nearly verbatim (already-portable pure geometry
    math), and `interact.go`'s own real pointer loop
    (`HandleDocumentInput`) branches to a new `handleDesignModeGesture`
    while Design mode is on, mirroring `editor/main.gox.go`'s own
    `OnMouseDown`/`OnMouseMove`/`OnMouseUp` designMode branches --
    press-drag-release genuinely moves/resizes a frame, with real
    Ctrl/Cmd-at-click-time scoping read from `pointer.Event.Modifiers`.
    The Explode tool needed a new generic building block native didn't
    have at all: a real modal prompt dialog (`native/prompt.go`,
    porting `editor/prompt.go`'s own in-app-modal fallback path --
    native has no `window.prompt()` to fall back *from*, so it always
    takes that path) -- reusable by any future feature built on
    `promptText` (Comments' own still-open "Edit comment" gap, item 16
    just below among them), not Explode-specific. **Item 13 is now
    fully done**, both the rendering and interactive halves.
14. ~~**Clipboard (copy/paste) via Gio's system clipboard
    integration.**~~ **Done (Phase 29).** Ctrl/Cmd+C/X/V on
    `native/interact.go`'s own document canvas drive real
    `gioui.org/io/clipboard`/`gioui.org/io/transfer` commands --
    plain text only, matching `editor/clipboard.go`'s own real
    web-build posture.
15. ~~**Accessibility.**~~ **Done (Phase 41).** Task #88's own native
    counterpart. Turned out narrower than this line originally read:
    every real `editor/ui` panel goxgio mounts already carried a real
    Gio `io/semantic` tree for free (`material.Button`/`material.Label`/
    `material.Editor`/`material.CheckBox` already call `semantic.*.Add`
    internally -- true before this phase touched anything, confirmed
    directly via `input.Router.AppendSemantics`, not just assumed). The
    real gap was the document canvas alone (raw `GioCanvas` painting,
    no widget tree, so zero semantic information of its own):
    `RenderDocumentWidget`'s own viewport `clip.Rect` is now also a real
    `semantic.Editor` node carrying a live `semantic.LabelOp` of
    `d.DescribeCursorContext()`, the same portable summary
    `editor/a11y.go`'s own `updateA11yLive` already pushes into the web
    build's `#a11y-live` region. Investigating what actually consumes
    this tree surfaced a real, disclosed platform limitation: in this
    Gio version, only the Android backend forwards the semantic tree to
    a real OS accessibility API at all -- desktop backends compute it
    but hand it to nothing, so a real screen reader on desktop hears
    nothing from this app specifically, independent of whether the tree
    itself is correct. A second, real, previously undisclosed gap was
    found and fixed in `gojiberry/goxgio/render.go` along the way: icon
    buttons (`iconBtn`, most of the toolbar) silently painted no icon
    and exposed no accessible name at all, both symptoms of the same
    `layoutButton` bug (`textOf(n)`-only content, the same problem the
    "span"/"p" cases already guard against but "button" never did) --
    fixed with the same shape, plus a real `semantic.DescriptionOp`
    sourced from the button's own `title`/`aria-label` attribute.
16. Sync/live-collab, voice/dictation, LLM-backed spellcheck triggers
    on native's own UI. As of Phase 45, sync/live-collab is done: a new
    `native/sync.go` (`SyncClient`, `DocState.EnableSync`/
    `SyncEnabled`/`SyncTick`) reaches a real `gojiberry/syncserver`
    relay over plain `net/http`, opt-in via `ONDESIGN_SYNC_URL`
    (native has no page URL to carry the web build's own `?sync=`),
    with a real periodic tick driven by `gtx.Execute(op.InvalidateCmd{...})`
    in `cmd/native/main.go` -- `editor/model/sync.go`'s own `DocSync`
    needed no changes at all, already fully portable. Originally
    deliberately synchronous (blocking the tick's own frame rather than
    a background goroutine): the web build's own `go ed.syncTick()` is
    only safe under WASM's single-threaded runtime, a property that
    doesn't carry over to real native OS threads, so a naive background
    goroutine mutating `ds.Doc`/`ds.Peers` while the render loop
    concurrently read them would have been a genuine data race. As of
    Phase 52, this is resolved without giving up that safety property:
    a new `AsyncSyncState` (`native/sync.go`) splits `SyncTick`'s own
    real work into a genuinely safe-to-background half (all four real
    HTTP round trips, touching no `*DocState` field, running on a real
    goroutine) and a must-stay-on-the-caller's-own-thread half (the
    real CRDT merge and the `Peers` assignment, both applied inside a
    new `Poll` method, called every frame back on the render loop's own
    thread) -- handed off through a channel, no mutex needed. `SyncTick`
    itself is untouched and still fully real/tested, just no longer
    `cmd/native/main.go`'s own per-frame driver. Verified with
    `go test -race`, not just the plain suite: no race detected. As of
    Phase 46, LLM-backed grammar checking is done too: a new `native/grammar.go`
    (`GrammarClient`, `DocState.EnableGrammarLLM`/`GrammarLLMEnabled`/
    `GrammarLLMCheck`) reaches a local Ollama server over plain
    `net/http`, reusing `editor/grammarllm`'s own (now-exported)
    `BuildRequestBody`/`ParseIssues` request/response shaping rather
    than duplicating Ollama's own wire protocol -- opt-in via Settings'
    own existing Grammar Backend URL field (`cfg.GrammarBackendURL`,
    checked fresh every frame so turning it on mid-session works, unlike
    sync's env-var-only gate). As of Phase 51, the real trigger UI
    closes the "when to call `GrammarLLMCheck`" gap Phase 46 left open:
    a new `GrammarLLMDebounceState` (`native/grammar.go`) ports
    `editor/grammarcheck.go`'s own restart condition directly --
    comparing `doc.Doc.String()` against the last observed text every
    frame, the same "text changed" comparison `scheduleGrammarLLMCheck`
    uses, not a keystroke count -- so it also correctly restarts on a
    real Undo/Redo, not just typed edits. `cmd/native/main.go`'s own
    earlier unconditional periodic 5s tick is gone, replaced by a real
    2s debounce (`GrammarLLMDebounceInterval`, matching the web build's
    own `grammarLLMDebounceMs` exactly) that only fires once text
    actually stops changing, using the same `op.InvalidateCmd`
    scheduling pattern the sync tick established to wake the frame loop
    at the right moment. As of Phase 55, `GrammarLLMCheck` is async too:
    a new `AsyncGrammarState` (`native/grammar.go`) applies `SyncTick`'s
    own Phase-52 channel-based handoff design to its second real case --
    the real network round trip runs on a background goroutine that
    never touches `*DocState`, and the one real mutation
    (`ds.GrammarLLMIssues = ...`) happens only inside `Poll`, back on
    the render loop's own thread. A local LLM's own `fetchTimeout`
    (90s) no longer stalls the render thread at all.
    **Voice/dictation was investigated, not implemented:**
    this sandbox has no ALSA headers, no audio devices, and no way to
    verify a real capture/playback path even if code were written
    against one (confirmed via `pkg-config --exists alsa` failing, no
    `/usr/include/alsa`, no `arecord`/`aplay`, no `/proc/asound/cards`)
    -- the same class of genuine environment limitation Phase 28's own
    Android-build investigation hit, disclosed the same way rather than
    shipping untestable code. **With this, Tier D item 16 -- and Tier D
    as a whole -- is closed out** to the extent this sandbox allows: two
    of its three sub-parts are done and tested, the third is honestly
    blocked, not silently skipped.

## Testing: what exists, what's missing

**What exists today** (all real, no shortcuts):

- Pure-Go unit tests (`native/doc_test.go`,
  `editor/model/textlayout_test.go`) -- no Gio/GPU dependency, fast.
- Headless-GPU pixel-diff tests (`native/render_test.go`,
  `native/render_document_test.go`) via `gioui.org/gpu/headless`: a
  blank baseline frame vs. a real render, diffed byte-for-byte. This is
  genuine proof something painted and differs by content, not a guess
  at expected pixels.
- **New in Phase 17**: `native/interact_test.go` drives real
  `pointer.Event`/`key.Event` injection through a real
  `gioui.org/io/input.Router` (not a direct call into
  `HandleDocumentInput`) against a real headless-GPU window, proving
  the actual Gio hit-testing/focus-routing path, not just the handler
  function's own logic in isolation: a click at a specific character's
  own layout position lands `Document.Cursor` exactly there
  (`TestClickPlacesCursorAtTheRealHitTestPosition`), a click followed by
  a `key.EditEvent` inserts real text at that position through real
  focus (`TestTypingAfterClickInsertsRealTextAtTheCursor`), and a
  click-then-arrow-then-Backspace sequence edits through real named
  `key.Event`s (`TestBackspaceAndArrowKeysEditThroughRealKeyEvents`).
  This environment (no `/dev/dri`, no `DISPLAY`) needs
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./...` for any
  headless-GPU test (old or new) to run at all -- confirmed this is an
  environment/invocation detail, not a code defect, since even the
  pre-existing Phase 16 pixel-diff tests fail the same way without it.
  Also confirmed `.github/workflows/ci.yml` never ran `native/`'s own
  `go test` at all (`fast-checks` only builds/vets/lints
  `OnDesign/editor`; `e2e` only runs Playwright against
  `OnDesign/editor`) -- a real gap closed as of Phase 54: a new
  `native-tests` job now builds/vets/gofmt-checks/tests
  `OnDesign/native` on every push, mirroring `fast-checks`' own
  sibling-checkout dance for `gojiberry` and running `go test` under
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`
  (a bare `ubuntu-latest` runner has no `/dev/dri` either, the same
  environment shape this session's own sandbox hit repeatedly).
- **New in Phase 18**: two more tests in the same file, same rigor.
  `TestDragSelectsARealRange` queues a real synthetic Press followed by
  a real synthetic `pointer.Move` (not `pointer.Drag` directly -- see
  that test's own `dragTo` helper doc comment for why a raw
  `pointer.Drag` event panics `input.Router.Queue` with "unsupported
  pointer event type": real backends only ever report
  Press/Move/Release/Scroll, and the router itself rewrites a `Move`
  into a `Drag` internally whenever that pointer is already pressed,
  which is what `gesture.Drag.Update` then actually observes) and
  confirms `Anchor`/`Cursor`/`Selection()` land exactly where the press
  and drag positions resolve. `TestShiftArrowExtendsSelection` confirms
  two Shift+Right presses extend the selection while a plain Right
  afterward collapses it -- and, in writing it, surfaced a real gap in
  Phase 17's own key filters: none of them set `Optional: key.ModShift`,
  so `gioui.org/io/input`'s own `keyFilterMatch` (`e.Modifiers&^(f.
  Required|f.Optional) != 0` rejects the event) would have silently
  dropped every Shift-held key event entirely, arrow keys included --
  unnoticed in Phase 17 only because none of its own tests ever held
  Shift while pressing a named key. Fixed by adding `Optional:
  key.ModShift` to every named-key filter in `interact.go`.
- **New in Phase 19**: `native/toolbar_formatting_test.go`, three
  tests, same "drive it through the real, unmodified `Toolbar` tree via
  `goxgio.Renderer`, not a direct method call" rigor as every earlier
  Toolbar test in `render_test.go`.
  `TestToolbarFormattingTogglesRealCharacterFormat` selects a real
  range, clicks the real "toolbar-bold" button twice (via
  `goxgio.Renderer.Click`), and confirms `FmtAt(0).Bold` flips true
  then false -- proving a real toggle, not a one-way set.
  `TestToolbarFormattingSetsRealBlockAlignmentAndColumnCount` clicks
  "toolbar-align-center" and "toolbar-columns-3" and confirms
  `Blocks[0].Alignment`/`Blocks[0].ColumnCount` land on the real values.
  `TestToolbarFormattingAppliesRealFontSizeFromAPick` opens the real
  "Font size" `<select>` and picks its real "12" option (the same
  open-trigger-then-click-a-row mechanism
  `TestToolbarSelectsAllFireThroughRealPicks` already established for
  this same control) and confirms the selection's own `FontSize`
  updates through `SetSelectionFontSizeAllCursors`.
- **New in Phase 20**: three more tests proving Undo/Redo now actually
  covers real edits, not just the wiring that produces them.
  `TestOnEditFiresForKeyEventsNotForPointerEvents`
  (`interact_test.go`) confirms `onEdit` fires once per key event
  (typed character or named key) and not at all for a bare click --
  matching `main.gox`'s own posture exactly (`OnMouseDown` never calls
  `ed.save()`, every keydown/input handler always does).
  `TestUndoRevertsARealKeystroke` wires a real `DocState.RecordUndoPoint`
  as `onEdit`, types a real character through the real `input.Router`
  path, and confirms a real `DocState.Undo()` call reverts it back to
  the pre-typing text.
  `TestToolbarFormattingRecordsARealUndoPoint`
  (`toolbar_formatting_test.go`) does the same for a real
  "toolbar-bold" click. All three sleep past `model.UndoState`'s own
  700ms `undoCoalesceWindow` between the seeded startup edit and the
  edit under test, the same real coalescing property
  `doc_test.go`'s own `TestDocStateUndoRedoRevertsRealContent`
  documents -- not a workaround for a bug.
- **New in Phase 21**: `TestHomeEndAndWordBoundaryJumps`
  (`interact_test.go`) drives a real click, Ctrl+Right, Home, End, and
  Ctrl+Left in sequence through the real `input.Router`/`key.Event`
  path and confirms each one lands exactly where
  `model.WordBoundaryForward`/`Backward` and `model.LineStart`/`LineEnd`
  say it should -- including that Ctrl+Left from the document's own end
  stops at the start of the second word, not all the way back to 0 (one
  word at a time, not "jump to start"). A new portable (no
  headless-GPU) test,
  `TestLineStartLineEndFindTheWrappedLineBoundary`
  (`editor/model/textlayout_test.go`), covers the promoted
  `LineStart`/`LineEnd` functions themselves against a real *wrapped*
  layout -- derives the expected line boundary independently by
  scanning `lay.Chars` for the target's own `Line`, rather than
  hardcoding indices that would silently drift if the wrap-width
  arithmetic ever changed, and also checks both functions are
  idempotent when already called at the boundary itself.
- **New in Phase 22**: three tests for `native/historypanel.go`.
  `TestHistoryPanelNodeShowsRealEntries` proves `HistoryPanelNode`
  paints genuinely different pixels for one real history entry versus
  two (not just "something non-blank renders," every other panel
  test's own bar) -- the direct consequence of `replaceChildByID`
  actually injecting `doc.History()`'s own real entries.
  `TestHistoryPanelCloseButtonFiresThroughRealClick` and
  `TestToolbarHistoryButtonOpensHistoryPanel` prove the real
  open/close wiring end to end, mirroring
  `TestToolbarOutlineButtonReopensOutlinePanel`'s own real-click rigor
  exactly. Also confirmed `TestToolbarButtonsAllFireThroughRealClicks`/
  `TestAllRemainingPanelsRenderThroughGoxgio` still pass unchanged
  after `"toolbar-history"`/`HistoryPanelNode`'s own generic-table
  entries were removed (both tests derive their expected counts from
  the tables themselves, not a hardcoded number).
- **New in Phase 23**: 17 tests for `native/findpanel.go`. Plain
  `*model.Document`-level unit tests cover `FindState`'s own
  `Recompute`/`GotoCurrent`/`Next`/`Prev`/`ToggleScope`/
  `ReplaceCurrent`/`ReplaceAll` directly (no GPU needed) --
  case-insensitive-by-default matching, `MatchCase`/`WholeWord`/`Regex`
  each provably changing results (including a bad pattern surfacing as
  `RegexErr` with zero matches), landing `Current` on the first match
  at or after the cursor, wrapping Next/Prev, scoping to a captured
  selection, and Replace(All) both mutating real text and reporting
  whether anything actually changed.
  `TestFindPanelNodeReflectsToggleState`/
  `TestFindPanelNodeShowsCountAndError` check `FindPanelNode`'s own
  output tree directly (a class attribute or text node) rather than a
  pixel diff -- exact where Phase 22's own approach could only be
  suggestive. Headless-GPU real-click/real-keystroke tests cover the
  rest: open/close mirror Phase 22's own rigor,
  `TestFindQueryTypingFindsRealMatches` types a real `key.EditEvent`
  into the real query field (reusing one `gtx`/`ops` across frames via
  `gtx.Reset()`, the same continuity
  `TestToolbarColorInputsFireThroughRealTyping` established for real
  widget-editor input routing) and confirms both `fs.Query` and the
  real document selection update, and
  `TestFindReplaceButtonsMutateDocumentAndRecordUndo` clicks
  Replace/Replace All for real and confirms both the document text and
  `doc.History()`'s own length change.
- **New in Phase 24**: two tests in `gojiberry/goxgio/render_test.go`
  (`TestSetValueSeedsBeforeFirstLayout`/
  `TestSetValueReseedsAnExistingEditor`) proving the new
  `Renderer.SetValue` both works before the target has ever been laid
  out (the gap `Focus`/`Toggle` can't cover) and correctly overwrites
  real prior text without getting re-applied on a later frame with no
  new call. Plus 7 tests for `native/marginspanel.go`:
  `formatMargin`/`parseMarginOr` unit tests, `OpenMarginsPanel` reading
  a real document's own custom margins into `MarginsState` correctly
  formatted, and (the phase's actual point)
  `TestOpenMarginsPanelSeedsTheRealWidgetBeforeFirstLayout` -- calls
  `OpenMarginsPanel` with the panel never yet laid out, types `"x"`
  into the real field, and confirms the result is `"x0.5"` rather than
  just `"x"`, proving the seed reached the real widget before any
  pointer/keyboard event did. Close/toolbar-open real-click tests
  mirror Phase 22/23's own rigor (the open test also confirms
  `MarginsState` was populated from the real document, not just that
  the panel became visible), and
  `TestMarginsSaveAppliesRealMarginsAndRecordsUndo` clicks Save for
  real and confirms both the document's resolved margins changed and
  `doc.History()`'s own length grew.
- **New in Phase 25**: two more tests in
  `gojiberry/goxgio/render_test.go`
  (`TestSetCheckedSeedsBeforeFirstLayoutAndDoesNotFireOnChange`/
  `TestSetCheckedReseedsAnExistingCheckbox`) proving the new
  `Renderer.SetChecked` the same two things `SetValue`'s own tests
  proved for text -- works before the target has ever been laid out,
  and correctly overwrites a real prior value without getting
  re-applied on a later frame -- plus that it does *not* fire
  `onChange` (setting a value programmatically isn't a user
  interaction). Plus 7 tests for `native/settingspanel.go`:
  `OpenSettingsPanel` reading a real custom config into `SettingsForm`
  correctly, including both empty-string fallbacks;
  `TestSettingsPanelNodeReflectsSelectedOptions` checks all four real
  `<select>`s mark exactly the right option "selected" via pure tree
  inspection, no GPU needed (the controlled-component reasoning
  above); `TestOpenSettingsPanelSeedsRealCheckboxBeforeFirstLayout`
  seeds a checkbox true from config, `Toggle`s it, and confirms the
  resulting `onChange` reports false -- proof the seed reached the real
  `widget.Bool`, not just `SettingsForm`;
  `TestOpenSettingsPanelSeedsRealTextFieldBeforeFirstLayout` mirrors
  the identical proof for a text field via real typing; close/
  toolbar-open real-click tests mirror Phase 22-24's own rigor; and
  `TestSettingsSaveAppliesRealConfigValuesAndValidates` clicks Save
  with a form deliberately mixing valid and invalid fields (an unknown
  UI language, an unknown storage backend, a blank autosave value) and
  confirms the valid ones land in the real config while every invalid
  one leaves it untouched.
- **New in Phase 26**: 6 tests in `native/scroll_test.go`.
  `TestClampScrollKeepsWithinBounds` is pure and table-driven (4 cases,
  no GPU). `TestScrollToCursorKeepsCursorRowVisible` is also pure --
  builds a real tall document and a real `model.LayoutDocument` result
  with no headless-GPU window at all (confirmed `gioui.org/text.Shaper`
  can measure/shape text with no GPU dependency, since only the later
  `Fill*`/`FillText` *paint* calls touch a GPU surface, a new pattern in
  this codebase's own tests) and confirms a below-viewport cursor
  scrolls down, an already-visible cursor leaves `scrollY` unchanged,
  and an above-viewport cursor scrolls back up, in each case to exactly
  the row's own `model.RowBoxTop`/`RowHeightAt`-derived value.
  `TestRenderDocumentWidgetReportsBoundedViewport` confirms a
  shorter-than-content window reports its own height as `Dimensions.Size.Y`
  while a taller-than-content window reports the content's own real
  height instead (not stretched to fill). `TestScrollWheelMovesTheRealViewportAndClampsAtEdges`
  queues a real `pointer.Event{Kind: pointer.Scroll}` through a real
  `input.Router` and confirms `scrollY` moves by exactly the wheel delta
  and clamps at both `0` and `contentH-viewportH` for extreme deltas.
  `TestClickAccountsForScrollWhenHitTesting` confirms a real click at a
  scrolled position resolves to the exact document index independent
  `model.HitTest` math predicts against the same absolute coordinates --
  proof `HandleDocumentInput`'s own `y+scrollY` conversion is correct
  end to end through the real router/gesture path, not just plausible in
  isolation. `TestRenderDocumentPaintsScrolledContentDifferently` is a
  pixel-diff proof (mirroring `TestRenderDocumentPaintsMoreForLongerText`'s
  own rigor) that `scrollY=0` and `scrollY=400` genuinely paint different
  frames.
- **New in Phase 27**: 7 tests in `native/persist_test.go`, plus a new
  package-level `TestMain` overriding `$XDG_CONFIG_HOME` for the whole
  `native` test binary so none of them (or any pre-existing test that
  already exercises `RecordUndoPoint`/`Undo`/`Redo`, all of which now
  persist unconditionally) write real files under the actual
  test-running machine's real `os.UserConfigDir()`.
  `TestDocPathCreatesAndReturnsAConsistentPath`,
  `TestPersistWritesARealFileUnmarshalDocumentCanReadBack`, and
  `TestRecordUndoPointPersistsToDisk` confirm real, round-trippable
  content reaches disk, not just a nil error.
  `TestLoadDocStateReadsBackPersistedContent` proves the real success
  path end to end: persist under one `*DocState`, load via a wholly
  separate `LoadDocState` call, confirm identical content and a fresh
  `History()`. `TestLoadDocStateFallsBackWhenNoFileExistsYet`/
  `TestLoadDocStateFallsBackOnCorruptFile` (each with their own
  isolated `t.Setenv` override) confirm both fallback paths land on
  `NewDocState`'s own seeded text.
  `TestUndoRedoPersistTheRestoredStateNotTheStale` confirms disk holds
  the actually-restored state after a real `Undo`, not whatever was
  there before it.
- **New in Phase 29**: 6 tests in `native/clipboard_test.go`, using
  `input.Router.WriteClipboard()` (the same accessor
  `gioui.org/io/input`'s own `clipboard_test.go` uses) to check
  Copy/Cut's real output and a real synthetic `transfer.DataEvent`
  (that same upstream test file's own technique for simulating the OS
  clipboard responding) to drive Paste's completion.
  `TestCopyWritesSelectionToRealClipboard`/
  `TestCutCopiesThenDeletesSelection` confirm the real written MIME
  type and content, plus (Cut only) that the document loses the cut
  range; `TestCopyWithNoSelectionIsANoOp` confirms Ctrl+C queues no
  write with nothing selected; `TestPasteInsertsRealClipboardContentAtCursor`
  drives the full Ctrl+V -> `ReadCmd` -> `DataEvent` round trip end to
  end; `TestPasteReplacesActiveSelection` confirms a paste over a
  selection replaces it; `TestPasteFiresOnEditWhenContentArrives`
  confirms `onEdit` fires once the pasted content actually lands, not
  merely when Ctrl+V itself is pressed.
- **New in Phase 30**: 7 tests. `native/canvas_test.go` (6 tests)
  covers `GioCanvas`'s new image pieces directly:
  `TestDecodeDataURLImageDecodesRealPNGBytes`/
  `TestDecodeDataURLImageRejectsMalformedInput` cover the decode
  function's success and failure shapes;
  `TestImageOpForCachesEvenAFailedDecode`/
  `TestImageOpForCachesARealDecodedImage` confirm both cache paths
  hold exactly one entry across repeated calls with the same `src`;
  `TestDrawImagePaintsRealPixelsIntoTheGivenRect` is a real
  headless-GPU pixel test proving a real solid-red PNG paints a real
  red pixel at the drawn rect's own center;
  `TestDrawImageIsANoOpForNonPositiveSize` confirms the same guard
  `FillRect` already has. `native/render_document_test.go` adds
  `TestRenderDocumentPaintsANonFloatingImageBlock`, proving
  `drawImageBlocks` is genuinely wired into `RenderDocument`'s own real
  pipeline: a document with a real `BlockImage` line paints a
  different frame than one with none, and a real pixel at the image's
  own real laid-out center is genuinely the solid test color its
  `InsertImage` src was built from. A new `testPNGDataURL` test helper
  (`canvas_test.go`) builds a real, decodable PNG data URL via
  `image.NewNRGBA`/`png.Encode`, since (unlike `editor/model`'s own
  test fixtures) these tests genuinely decode their image payloads.
- **New in Phase 31**: 3 tests, checking real painted pixel bounds
  rather than re-asserting the production code's own internal math.
  `TestFillTextAlignmentPositionsTheRealGlyphBounds`
  (`canvas_test.go`) draws the same word under all three
  `SetTextAlign` values at the same x and confirms each real
  screenshot's own non-white ink bounds start/end/straddle x
  correctly -- this is the test that caught the `MaxWidth` bug (see
  above): it failed with a real, large positional discrepancy before
  the fix, not an off-by-one.
  `TestFillTextBaselineMiddleShiftsInkBelowTheDefaultAlphabeticBaseline`
  confirms the default (alphabetic) baseline puts a descender-free
  word's own ink bottom edge at y, and that `SetTextBaseline("middle")`
  measurably shifts the ink's own vertical center below that.
  `TestRenderDocumentPaintsPageHeaderFooterAndPageNumber`
  (`render_document_test.go`) proves `drawPageElements` is genuinely
  wired into `RenderDocument`'s own real pipeline, and doubles as this
  package's first test exercising a real multi-character `FillText`
  call through the full real rendering pipeline end to end.
- **New in Phase 32**: 3 tests, plus a regression fix to an existing
  one. `native/canvas_test.go` adds a `testSplitPNGDataURL` helper (a
  real two-color, half-and-half PNG) and
  `TestDrawImageTransformedCropsToTheGivenSourceRect` (crops a
  red/blue split image to only its red half; three real screenshot
  pixels across the destination must all read opaque red, proving the
  crop genuinely excludes the source's other half) and
  `TestDrawImageTransformedRotatesClockwiseAboutTheDestinationCenter`
  (empirically checks *which side* a rotated split image's colors land
  on, not just that rotation does something -- confirming the real
  painted result matches `BlockMeta.ImageRotation`'s documented
  clockwise semantic, not just the theoretical derivation in
  `drawImageOp`'s own doc comment). `native/render_document_test.go`
  adds `TestRenderDocumentPaintsAFloatingImageBlock`, proving
  `drawImageBlocks` no longer skips a floated image and that its real
  ink lands at the position the float-registration shortcut predicts.
  `TestRenderDocumentPaintsANonFloatingImageBlock` (Phase 30) had a
  real bug in its own test data (an `InsertImage` display size that
  didn't match its test PNG's real decoded pixels -- harmless before
  Phase 32, a real failure once `DrawImageTransformed` started using
  that size as its crop math's own source-rect basis) fixed as part of
  this phase.
- **New in Phase 33**: 4 tests in `native/render_document_test.go`.
  `TestRenderDocumentPaintsBulletAndNumberedListMarkers` toggles a
  plain paragraph to a bullet item via the real `Document.ToggleListKind`
  and confirms real ink appears strictly left of that same document's
  own real, gutter-indented text start (`lay.Chars`'s own `cl.X`) --
  its own first draft instead compared against a *separate* unindented
  document's own text start and failed, since a plain paragraph
  reserves no gutter and so starts at the identical column-left edge
  the bullet symbol itself draws at, making the two positions coincide
  rather than differ.
  `TestRenderDocumentPaintsBlockQuoteAndCodeBackground` builds a
  blockquote and a code block via the real
  `Document.TryMarkdownShortcut` ("> "/"``` ") and confirms each paints
  a genuinely different frame than an equivalent plain paragraph.
  `TestRenderDocumentPaintsTableCellFillAndBorder` builds a real table
  via `Document.InsertTable` and confirms the same.
- **New in Phase 34**: 1 test in `native/render_document_test.go`.
  `TestRenderDocumentPaintsFormFieldWidgets` builds a checked
  checkbox, a text field, and a number-range field via the real
  `Document.InsertFormField`/`ToggleFormFieldChecked`/
  `SetFormFieldValue` (the same real methods the Insert Form Field
  panel and Form Fill mode call), confirms each paints a genuinely
  different frame than an equivalent plain paragraph, and additionally
  confirms the checked checkbox's own real ink lands at the position
  `drawFormFieldWidget`'s own real geometry constants
  (`FormFieldCheckboxSize`/`FormFieldRowHeight`) predict.
- **New in Phase 35**: 1 test in `native/render_document_test.go`.
  `TestRenderDocumentPaintsAnImageCaption` builds a captioned and an
  uncaptioned image via the real `Document.SetImageCaption` (the same
  real method the canvas context menu's own "Edit Caption..." action
  calls), confirms the two paint genuinely different frames, and
  additionally confirms real ink appears within a generous band
  strictly below the image's own real laid-out bottom edge.
- **New in Phase 36**: 2 tests. `native/canvas_test.go` adds
  `TestDrawImageCoverClipsOverflowToTheGivenBox`, a direct unit test of
  `DrawImageCover`'s own core distinction from `DrawImageTransformed`:
  a 100x50 source "covering" a 60x60 box scales to 120x60 (overflowing
  the box on both sides), and real screenshot pixels strictly outside
  the box must not show that overflow, while the box's own center must
  be the source's real color. `native/render_document_test.go` adds
  `TestRenderDocumentPaintsAPageBackgroundImage`, proving
  `drawPageBackground` is genuinely wired into `RenderDocument`'s own
  real pipeline via the real `Document.SetBackgroundMode`/
  `AddBackgroundImage`.
- **New in Phase 37**: 4 tests in `native/render_document_test.go`, all
  real headless-GPU pixel tests.
  `TestRenderDocumentPaintsCustomTextColorAndHighlight` applies real
  Color/Highlight via `Document.SetSelectionColorAllCursors`/
  `SetSelectionHighlightAllCursors` and scans the run's own real row
  box for both a strongly-red glyph pixel and a strongly-green
  background one -- its own first two drafts caught two real
  test-geometry mistakes: scanning from the baseline downward missed a
  capital letter's own ink (which sits *above* the baseline), and
  leaving the selection uncollapsed let the selection-highlight rect's
  own translucent blue blend over the whole region, masking the real
  signal. `TestRenderDocumentPaintsStrikethrough` and
  `TestRenderDocumentPaintsUnderlineViaLinkStyle` confirm real dark ink
  at each decoration line's own predicted Y (the latter via
  `Document.InsertLink`, deliberately not the raw toolbar Underline
  toggle -- see this phase's own found-but-unfixed `editor/` bug,
  above). `TestRenderDocumentShiftsSuperscriptAndSubscriptGlyphs`
  confirms a superscript run's own ink sits above an unshifted
  baseline's, and a subscript run's below it -- its own first draft
  caught two more real measurement mistakes: an unshifted whole-frame
  scan picked up the page's own gray backdrop as ink, and a caret
  collapsed right after the one-character run dominated the exact
  region being measured; fixed by cropping around the real
  (unshifted) layout position and padding the document so the
  collapsed cursor lands far outside it.
- **New in Phase 38**: 1 test in `native/render_document_test.go`.
  `TestRenderDocumentPaintsCommentHighlightWash` builds a commented run
  via the real `Document.AddComment` and confirms the frame differs
  from an uncommented baseline, with a real amber-ish pixel somewhere
  in the run's own row -- its own first draft's guessed color range
  missed the wash's own real rendered color (after Gio's alpha
  compositing) entirely, caught and fixed by dumping the row's own
  actual distinct pixel colors rather than continuing to guess. A
  second, separately highlighted-and-commented run confirms the real
  Highlight-wins precedence: a strongly-blue pixel is present, no
  amber-ish one is.
- **New in Phase 39**: 9 tests in `native/commentspanel_test.go`
  covering `CommentsPanelNode`'s own filter-tab active state and
  real/empty comment list rendering, mention-highlighting in
  `commentItemNode`, and real end-to-end click/type flows through
  `goxgio.Renderer`: `TestCommentTextTypingThenInsertAddsRealCommentAndRecordsUndo`
  types a real `key.EditEvent` into the real `comment-text` textarea
  (now editable at all thanks to this phase's own `goxgio` textarea
  fix) and clicks Insert, asserting a real `model.Document.Comments`
  entry and a real recorded undo point;
  `TestWireCommentsPanelResolveAndDeleteFireThroughRealClick` and
  `TestWireCommentsPanelClickToJumpSelectsCommentRangeAndCloses` drive
  real clicks against real per-comment ids (the latter needing this
  phase's own `goxgio` clickable-div fix to register at all -- its
  first draft failed with "no clickable registered for that id" against
  the unmodified `div`, caught and fixed in `gojiberry/goxgio` itself
  rather than restructured around). Plus 4 new tests in
  `gojiberry/goxgio/render_test.go`:
  `TestTextareaHandlesRealClickFocusAndTyping`/
  `TestTextareaPreservesNewlinesUnlikeSingleLineInput` (the newline
  test is the one that actually proves `SingleLine: false` does
  something, not just that the new tag dispatches) and
  `TestDivWithClickHandlerFiresThroughRealClick`/
  `TestDivWithNoClickHandlerStaysPlain` (the latter confirming the
  change adds no `Clickable` -- and so no cost -- to a plain div with no
  click handler, i.e. the overwhelming majority of divs in any real
  tree).
- **New in Phase 40**: 2 tests in `native/render_document_test.go` --
  `TestFootnotesByPageGroupsByPageAndOrdinal` (plain unit test over the
  grouping function, no headless window) and
  `TestRenderDocumentPaintsFootnoteArea` (a real headless-GPU frame-diff
  plus a targeted ink scan of the bottom-margin band, confirming a real
  footnote's own note text actually paints where `drawFootnotes`
  reserves room for it). Plus 3 tests in
  `native/footnotepanel_test.go`:
  `TestWireToolbarInsertFootnoteButtonOpensAndResetsText`,
  `TestWireFootnotePanelInsertNoOpWhenTextEmpty`, and
  `TestFootnoteTextTypingThenInsertAddsRealFootnoteAndRecordsUndo` (a
  real `key.EditEvent` typed into the real `footnote-text` textarea,
  then a real click on Insert, asserting a real
  `model.Document.Footnotes` entry and a real recorded undo point --
  the same Focus-then-type mechanics Phase 39's own comment-insert test
  established). The full `native` suite
  (`LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`) passed
  in full, including these five; the full `editor` suite was
  re-verified too, with `editor/model` passing cleanly and the one
  failure (`fontpicker_e2e_test.go`, a Playwright fill-timeout on
  `#font-picker-search`) confirmed as a pre-existing, unrelated flake --
  nothing in this phase touched font-picker code.
- **New in Phase 41**: 2 tests in `native/accessibility_test.go` --
  `TestRenderDocumentWidgetExposesRealSemanticEditorLabel` (drives a
  real `RenderDocumentWidget` frame through a real `input.Router`,
  confirms a real `semantic.Editor` node whose `Label` matches
  `d.DescribeCursorContext()`, then moves the cursor into a real
  selection and confirms the label changes to match) and
  `TestGoxgioPanelsAlreadyExposeRealSemanticsForFree` (renders the real
  `Toolbar()` component through the real `goxgio.Renderer.Layout` path
  and confirms a real `semantic.Button` node carries a non-empty
  `Label` or `Description` -- its own first draft checked only `Label`
  and failed, since Toolbar's own buttons are almost entirely icon
  buttons whose real accessible name is a `Description`, caught and
  fixed by checking what the real semantic tree actually contained).
  Plus 2 tests in `gojiberry/goxgio/render_test.go`:
  `TestIconButtonRendersRealIconContentAndClicks` (a real headless-GPU
  frame-diff against a same-id blank button, proving an icon button's
  own icon content genuinely paints now, plus a real `Renderer.Click`
  proving the click handler still fires) and
  `TestIconButtonExposesAccessibleNameViaSemanticDescription` (a real
  `input.Router.AppendSemantics` tree containing a `semantic.Button`
  node whose `Description` matches the button's own `title`
  attribute). Full `gofmt -l .`/`go build ./...`/`go vet ./...` clean in
  `gojiberry/goxgio` (its own module) and in `native`; the full
  `goxgio` suite and the full `native` suite (every earlier phase's own
  tests plus these 4) both pass under
  `LIBGL_ALWAYS_SOFTWARE=1 xvfb-run -a go test ./... -count=1`.
- **New in Phase 42**: 4 tests in `native/spellcheck_test.go` (plain
  unit tests, no headless window --
  `TestSpellDictForRespectsEnabledFlag`,
  `TestSpellDictForEnglishReturnsARealDictionary` confirming the
  embedded dictionary is real, `TestSpellDictForLowercasesCustomWords`,
  `TestSpellDictForUnavailableLanguageReturnsNil`) and 1 in
  `native/render_document_test.go`,
  `TestRenderDocumentPaintsSpellcheckSquiggle` (a real headless-GPU
  frame-diff between `SetSpellCheck` never called versus given the
  real embedded English dictionary against a document with a
  genuinely misspelled word, plus a targeted scan confirming real red
  squiggle-colored ink in the misspelled word's own row -- and,
  symmetrically, that same red is never present in the "off" frame).
  `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the full `native`
  suite (every earlier phase's own tests plus these 5) passes in
  25.4s.
- **New in Phase 43**: 1 test in `native/render_document_test.go`,
  `TestRenderDocumentPaintsPeerCursor` -- a real `model.PresencePeer`
  built via `model.LocalPresence` resolves through
  `model.ResolvePeerCursor` and paints real ink in the peer's own
  color, absent from a no-peers baseline. Its own first draft built the
  peer against a document with a different `Replica` string than the
  one actually rendered, so `Document.nextBlockID`'s own per-replica
  block IDs never matched and every peer silently resolved `ok=false`
  -- caught by the test's own frame-diff assertion failing on first
  run, fixed by sharing one replica string between both documents.
  `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the full `native`
  suite (every earlier phase's own tests plus this one) passes in
  21.0s.
- **New in Phase 44**: 1 test in `native/render_document_test.go`,
  `TestRenderDocumentPaintsDesignOverlay` -- a document with no
  explicit `Frame` overrides (its own synthesized default column
  geometry) paints a real `rgb(37, 99, 235)` border/handle pixel once
  `SetDesignMode(true)` is set, absent from a baseline with Design mode
  off, and -- symmetrically -- that same blue is never present in the
  "off" frame either. `gofmt -l .`/`go build ./...`/`go vet ./...`
  clean in `native` and in `editor` (both plain and
  `GOOS=js GOARCH=wasm`, since `editor/model/frames.go`'s own
  `FrameInstance` doc comment/lint directive changed too -- no longer
  needed once native also referenced it from a normal, non-wasm build);
  the full `native` suite (every earlier phase's own tests plus this
  one) passes in 23.2s.
- **New in Phase 45**: 6 tests in `native/sync_test.go` --
  `TestSyncTickIsANoOpWhenNeverEnabled`, `TestEnableSyncIsIdempotent`,
  `TestSyncClientReturnsErrorOnServerFailure` (a real 500 response
  from an `httptest.Server`, caught a real pre-existing bug: none of
  `SyncClient`'s four methods checked `resp.StatusCode` in their own
  first draft), and this phase's own centerpiece,
  `TestSyncTickConvergesTwoRealReplicasOverRealHTTP` -- two real,
  independent `*DocState`s synced through a real
  `gojiberry/syncserver` instance over real `net/http`
  (`httptest.NewServer`), the native counterpart to task #14's own
  two-browser-tab Playwright e2e test (native has no browser to
  automate) -- plus `TestSyncTickExchangesRealPresenceOverRealHTTP`
  proving presence round-trips the same real way. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite
  (every earlier phase's own tests plus these 6) passes in 21.0s (one
  run hit a pre-existing, unrelated headless-GPU `eglInitialize`
  flake this thread has seen before; a clean retry passed).
- **New in Phase 46**: 2 new tests in `render_document_test.go`
  (`TestRenderDocumentPaintsGrammarSquiggle`, mirroring the spellcheck
  squiggle test's own shape against a real repeated-word document) and
  5 new tests in the new `native/grammar_test.go`
  (`TestGrammarClientFetchParsesRealHTTPResponse`/
  `TestGrammarClientFetchReturnsErrorOnServerFailure` against a real
  `httptest.Server` mimicking Ollama's own `/api/generate` response
  envelope, `TestGrammarLLMCheckIsANoOpWhenNeverEnabled`,
  `TestEnableGrammarLLMIsIdempotent`,
  `TestGrammarLLMCheckStoresRealIssuesFromRealHTTP`). `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean in `native` and `editor`
  (plain + `GOOS=js GOARCH=wasm`); the full `native` suite (every
  earlier phase's own tests plus these 7) passes in 20.9s (one run hit
  the same pre-existing headless-GPU flake; a clean retry passed);
  `editor/grammarllm` (8 tests) and `editor/model` pass clean.
- **New in Phase 47**: 2 new tests in the new `native/fonts_test.go`
  (`TestEmbeddedFontCollectionReturnsAllThreeLoraFaces`,
  `TestEmbeddedLoraCollectionProducesDifferentGlyphsThanFontscanFallback`
  -- a real headless-GPU pixel-diff proving `EmbeddedFontCollection()`
  is reachable end to end through a real shaper, not just parseable in
  isolation). `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the
  full `native` suite (every earlier phase's own tests plus these 2)
  passes clean in 24.9s, no flake this run.
- **New in Phase 48**: 9 new tests. `native/design_test.go` (pure
  logic): `TestDesignHitTestFindsBodyEdgeAndCorner`,
  `TestExplodeColumnPartitionsIntoNEqualStackedFrames`,
  `TestExplodeColumnClampsToExplodeMaxBoxes`,
  `TestExplodeColumnIsANoOpForLessThanOneBox`,
  `TestOpenExplodePromptCallsExplodeColumnAndRecordsUndoOnValidAnswer`,
  `TestOpenExplodePromptCancelledAnswerDoesNotMutateOrRecordUndo`.
  `native/interact_design_test.go` (real headless-GPU + `input.Router`
  event injection): `TestDesignModeDragResizesAFrame`,
  `TestDesignModeClickDoesNotPlaceACursor`,
  `TestExplodeModeClickInvokesOnExplodeCallback`. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite
  (every earlier phase's own tests plus these 9) passes clean in
  22.2s (two consecutive runs hit this thread's own pre-existing
  `eglInitialize` flake on unrelated tests first; a third retry
  passed).
- **New in Phase 49**: 1 new test,
  `TestWireCommentsPanelEditOpensPromptFiresThroughRealClick`
  (`commentspanel_test.go`) -- a real click on `comment-edit-<id>`
  opens the real prompt, and answering it updates the comment's real
  text and records a real undo point. `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean; the full `native` suite (every earlier phase's
  own tests plus this one) passes clean in 24.4s (one run hit this
  thread's own pre-existing `eglInitialize` flake on four unrelated
  tests; a clean retry passed).
- **New in Phase 50**: 3 new tests in the new `native/hover_test.go` --
  `TestUpdateCommentHoverShowsRealCommentTextNearCommentedChar`,
  `TestPointerNearCharRejectsFarAwayPositions` (both pure logic), and
  `TestCommentHoverTooltipShowsThroughRealPointerMoveAndHidesOnLeave`
  (a real `pointer.Move`/`pointer.Leave` through a real `input.Router`,
  with a real before/after screenshot diff). `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite
  (every earlier phase's own tests plus these 3) passes clean in
  27.1s (one run hit this thread's own pre-existing `eglInitialize`
  flake on two unrelated tests; a clean retry passed).
- **New in Phase 51**: 5 new pure unit tests (no GPU/router needed) in
  `native/grammar_test.go` --
  `TestGrammarLLMDebounceStateNotReadyBeforeIntervalElapses`,
  `TestGrammarLLMDebounceStateReadyOnceAfterIntervalElapses`,
  `TestGrammarLLMDebounceStateTouchWithUnchangedTextIsANoOp`,
  `TestGrammarLLMDebounceStateTouchWithChangedTextRestarts`,
  `TestGrammarLLMDebounceStateNextWake`. `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean; the full `native` suite (every earlier phase's
  own tests plus these 5) passes clean in 22.8s. This session's own
  container came up with no `/dev/dri` device at all (not the usual
  intermittent per-test `eglInitialize` flake this thread has hit
  before) -- `LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless` alone
  (Phase 50's own fix) failed every headless-GPU test outright this
  time; wrapping the same command in `xvfb-run -a` (already installed)
  gave Mesa's software rasterizer a real display platform to attach to,
  and the suite then passed clean with no flake at all:
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless go
  test ./... -count=1`.
- **New in Phase 52**: 10 new tests in `native/sync_test.go` -- 5 pure/
  fast (`TestAsyncSyncStateStartTickIsANoOpWhenSyncNeverEnabled`,
  `TestAsyncSyncStatePollIsANoOpWithNothingPending`,
  `TestAsyncSyncStateNextWakeReturnsNextTickWhenNotInFlight`,
  `TestAsyncSyncStateNextWakePollsSoonerWhileInFlight`,
  `TestAsyncSyncStateNextWakeNeverExceedsNextTick`), plus 5 backed by a
  new `newDelayedSyncServer` helper (a real relay wrapped with an
  artificial response delay) proving the real concurrency guarantees:
  `TestAsyncSyncStateStartTickIsANoOpWhileAlreadyInFlight` (counts real
  HTTP requests to prove a second overlapping tick was actually
  refused, not just that `InFlight()` read true),
  `TestAsyncSyncStateGoroutineNeverTouchesDocStateConcurrently` (mutates
  `ds.Doc` from the test's own thread while a real tick is genuinely in
  flight), `TestAsyncSyncStateConvergesTwoRealReplicasOverRealHTTP`.
  `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the full `native`
  suite (every earlier phase's own tests plus these 10) passes clean
  both plainly (22.4s) and under `go test -race` (44.5s, no race
  detected -- the real proof this phase's own core safety claim
  holds), both via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`
  (still needed this phase, same as Phase 51 -- unrelated, still no
  `/dev/dri` in this container).
- **New in Phase 53**: 1 new test, but a real chained-flow one -- new
  `native/e2e_test.go`,
  `TestFullEditingFlowChainsCanvasToolbarUndoHistoryFindAndComments`
  (see this file's own testing-gap bullet above, and
  `docs/ROADMAP.md`'s own Phase 53 writeup, for the full six-step flow
  and the two real mechanics it needed that no earlier isolated test
  had to deal with). `gofmt -l .`/`go build ./...`/`go vet ./...`
  clean; the full `native` suite (every earlier phase's own tests plus
  this one) passes clean in 25.7s via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`
  (no flake).
- **New in Phase 54**: no new tests, but native/'s own real test suite
  now runs in CI on every push (`.github/workflows/ci.yml`'s own new
  `native-tests` job) -- see this file's own testing section note
  above and `docs/ROADMAP.md`'s own Phase 54 writeup for the real
  build-dependency gap the first live run of that job caught (Gio's
  own cgo code needs `xkbcommon`/`wayland-client` headers a bare
  `ubuntu-latest` runner doesn't ship) and how it was fixed.
- **New in Phase 55**: 11 new tests in `native/grammar_test.go`,
  alongside the existing `GrammarClient`/`GrammarLLMCheck`/
  `GrammarLLMDebounceState` tests -- the same shape Phase 52's own
  `sync_test.go` suite already established for `AsyncSyncState`,
  applied to the new `AsyncGrammarState`: pure `NextWake` tests, a new
  `newDelayedGrammarServer` helper backing real concurrency proofs
  (counting real HTTP requests to prove the in-flight guard, mutating
  `ds.Doc` from the test's own thread while a real check is genuinely
  in flight), and a new async-specific staleness proof
  (`TestAsyncGrammarStatePollDropsStaleResult`). `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests plus these 11) passes clean under
  `go test -race` (38.2s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
- **New in Phase 56**: 10 new tests -- 4 in
  `native/toolbar_formatting_test.go` for the five trivial toolbar-id
  additions (mixed-ratio columns, named styles, page size, image
  float/wrap), and 2 in the new `native/copyformat_test.go` for Format
  Painter: a pure tree-rewriting test that caught a real,
  previously-latent bug in `classActiveAttrs` (it only ever rewrote an
  *existing* `class` attribute, so any node without one -- like
  `toolbar-copyformat`'s own `iconBtn`, unlike every one of FindPanel's
  own toggle buttons -- silently never showed "active"; fixed with a
  post-loop fallback that appends a fresh `class` attribute when none
  exists), and a real end-to-end proof chaining a real click on the
  real Toolbar's own "toolbar-copyformat" button to a real
  Press/Drag/Release sequence through the real canvas router (the same
  mechanics `interact_test.go`'s own drag-select tests already
  establish), confirming the copied format actually paints onto the
  new selection on Release and the armed state clears afterward.
  `native/findpanel_test.go`'s own existing suite was re-run clean to
  confirm the `classActiveAttrs` fix didn't regress FindPanel's own
  already-correct behavior. `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean; the full `native` suite (every earlier phase's
  own tests plus these 10) passes clean under `go test -race` (40.0s,
  no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`;
  `editor/` re-confirmed clean and unaffected (plain and
  `GOOS=js GOARCH=wasm` builds both clean).
- **New in Phase 57**: 8 new tests closing the three real FindPanel
  gaps this file's own Phase-14 paragraph used to name (keyboard
  shortcuts, focus-on-open, multi-match highlighting) --
  `TestRenderDocumentPaintsFindHighlight` in
  `native/render_document_test.go` (real-pixel-diff, mirroring
  `TestRenderDocumentPaintsSpellcheckSquiggle`'s own shape), and 4 in
  `native/findpanel_test.go`:
  `TestTryFocusFindQueryFocusesQueryOnceLaidOut` (a real click plus
  zero explicit `renderer.Focus` calls anywhere in the test still
  lands a real typed `key.EditEvent` in `fs.Query`),
  `TestHandleFindPanelKeysEnterAndShiftEnterNavigateMatches`,
  `TestHandleFindPanelKeysEscapeClosesPanel`, and
  `TestHandleFindPanelKeysAltShortcutsToggleOptions` (each a real
  focused `key.Event` through the real router). A real lesson from
  writing these: a synthetic `router.Queue(key.Event{...})` only gets
  delivered if a matching filter was already registered on an *earlier*
  frame before `Queue` runs -- true automatically in real production
  frames (`HandleFindPanelKeys` runs every frame the panel's visible),
  but the Escape/Alt+C/W/R tests needed one explicit warm-up frame
  first since nothing else pre-registers a filter for those (unlike
  Enter/Shift+Enter, which `gioui.org/widget.Editor`'s own internal key
  handling happens to pre-register regardless). `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean (both `native` and
  `gojiberry`/`goxgio`, the latter gaining a new
  `Renderer.EditorTag` accessor this phase); the full `native` suite
  (every earlier phase's own tests plus these 8) passes clean under
  `go test -race` (40.2s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`;
  `gojiberry`'s own `goxgio` suite re-run clean too. `editor/`
  re-confirmed clean and unaffected (plain and
  `GOOS=js GOARCH=wasm` builds both clean).
- **New in Phase 58**: 7 new tests in `native/hover_test.go` closing
  the link-preview/spell-grammar-tooltip gap this file's own Phase-39
  paragraph named as future work:
  `TestUpdateLinkHoverShowsRealHrefNearLinkedChar` and
  `TestLinkHoverTooltipShowsThroughRealPointerMove` (direct-call and
  real-router-driven proofs, mirroring the existing Comments-tooltip
  tests' own two-tier shape), `TestSpellGrammarPreviewAtReturnsMisspelledSuggestion`/
  `TestSpellGrammarPreviewAtReturnsGrammarIssueMessage` (real
  misspelled-word and real repeated-word-issue cases, confirming the
  tooltip text omits "(Tab to fix)" -- native has no Tab-to-fix action,
  see `spellGrammarPreviewAt`'s own doc comment for why advertising one
  would be actively misleading, not a harmless simplification), and
  `TestUpdateSpellGrammarHoverShowsPreviewNearFlaggedSpan`. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests plus these 7) passes clean under
  `go test -race` (40.9s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor/` re-confirmed clean and unaffected (plain and
  `GOOS=js GOARCH=wasm` builds both clean) -- no `editor/*` files
  touched this phase, nor `gojiberry`.
- **New in Phase 59**: 6 new tests -- 4 in the new
  `native/configpersist_test.go`
  (`TestCfgPathCreatesAndReturnsAConsistentPath`,
  `TestSaveConfigWritesARealFileParseConfigCanReadBack`,
  `TestLoadConfigReadsBackPersistedContent`,
  `TestLoadConfigFallsBackWhenNoFileExistsYet`,
  `TestLoadConfigFallsBackOnCorruptFile` -- mirroring
  `persist_test.go`'s own shape exactly for the document, just for
  `model.AppConfig`), and `TestSettingsSavePersistsToRealDisk` in
  `settingspanel_test.go` (a real click on `"settings-save"` reaches
  disk, confirmed by a wholly separate `LoadConfig()` call, mirroring
  `TestRecordUndoPointPersistsToDisk`'s own "a real edit reaches disk
  without the persist function being called directly" shape).
  `gofmt -l .`/`go build ./...`/`go vet ./...` clean; the full `native`
  suite (every earlier phase's own tests plus these) passes clean under
  `go test -race` (44.6s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor/` re-confirmed clean and unaffected (plain and
  `GOOS=js GOARCH=wasm` builds both clean) -- no `editor/*` files
  touched this phase, nor `gojiberry`.
- **New in Phase 60**: no new `Test` functions, but this package's
  first real `go test -bench` coverage -- new `native/perf_test.go`,
  `BenchmarkLayoutDocument`/`BenchmarkRenderDocumentWithSpellGrammarCheck`/
  `BenchmarkRenderDocumentWithoutSpellGrammarCheck`/`BenchmarkPersist`
  against a realistic 60-paragraph synthetic document, no GPU/
  `headless.Window` involved (see that file's own package doc comment
  for why none is needed). Run via
  `go test -run '^$' -bench=. -benchmem .`, not part of the default
  `go test ./...` run (Go's own `-bench` opt-in, same as
  `editor/perf_test.go`'s own `BenchmarkMemoryGrowth`). The real
  numbers this first run found -- and what they mean -- are written up
  in this file's own testing-gap paragraph above ("No perf/benchmark
  coverage") and in `docs/ROADMAP.md`'s own Phase 60 writeup. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests, benchmarks excluded by default) passes
  clean under `go test -race` (41.7s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor/` re-confirmed clean and unaffected (plain and
  `GOOS=js GOARCH=wasm` builds both clean) -- no `editor/*` files
  touched this phase, nor `gojiberry`.
- **New in Phase 61**: 6 new tests in `persist_test.go`
  (`TestRecordUndoPointDoesNotPersistImmediately`,
  `TestFlushPersistIfDueWritesOnceIntervalElapses`,
  `TestFlushPersistNowWritesRegardlessOfInterval`,
  `TestFlushPersistNowIsANoOpWithNothingPending`,
  `TestNextPersistWakeReturnsZeroWhenNothingPending`,
  `TestNextPersistWakeReturnsSincePlusIntervalWhenPending`) covering the
  new debounce mechanism (`PersistDebounceInterval`, `schedulePersist`,
  `FlushPersistIfDue`, `FlushPersistNow`, `NextPersistWake`), plus two
  pre-existing tests (`TestRecordUndoPointPersistsToDisk`,
  `TestLoadDocStateReadsBackPersistedContent`) updated with an explicit
  `FlushPersistNow()` call after `RecordUndoPoint()` now that its own
  write is debounced rather than synchronous. `gofmt -l .`/
  `go build ./...`/`go vet ./...` clean; the full `native` suite (every
  earlier phase's own tests plus these 6) passes clean under
  `go test -race` (41.0s, no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`;
  `BenchmarkPersist` (Phase 60) re-run afterward to confirm it's still
  functional post-change (~21.5ms/op). `editor/` re-confirmed clean and
  unaffected (plain and `GOOS=js GOARCH=wasm` builds both clean) -- no
  `editor/*` files touched this phase, nor `gojiberry`.
- **New in Phase 62**: 5 new tests --
  `native/scroll_test.go`'s `TestTouchDragScrollsTheRealViewport` (a
  real synthetic touch Press-then-Drag sequence through a real
  `input.Router`, the test that found Tier B item 7's own touch-scroll
  claim was wrong, not just untested -- see that item's own updated
  paragraph above), and 4 in `native/render_document_test.go`:
  `TestTruncateWithEllipsisLeavesShortTextUnchanged`,
  `TestTruncateWithEllipsisClipsLongTextToFitMaxWidth`,
  `TestTruncateWithEllipsisHandlesMultiByteRunesWithoutCorruption`
  (pure, no GPU), and `TestDrawHoverTooltipTruncatesALongCommentToMaxWidth`
  (a real long comment, shown through the real
  `updateCommentHover`/`drawHoverTooltip` pair, painting a box whose
  own real left/right border pixels are measured directly off a
  screenshot and confirmed narrower than `commentPreviewMaxWidth`
  would otherwise allow). Every pre-existing drag/click/design-mode/
  format-painter test in `interact_test.go` and `design_test.go`
  continued to pass unmodified against `interact.go`'s own refactored
  event-handling path (`canvas.input.drag gesture.Drag` replaced with a
  hand-rolled `dragging`/`dragPID` pair -- see this file's own updated
  Tier B item 7 paragraph above for why), confirming mouse-driven
  cursor placement, drag-to-select, and Design-mode dragging all still
  behave identically. `gofmt -l .`/`go build ./...`/`go vet ./...`
  clean; the full `native` suite (every earlier phase's own tests plus
  these 5) passes clean under `go test -race` (44.5s, no race
  detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor/` re-confirmed clean and unaffected (plain and
  `GOOS=js GOARCH=wasm` builds both clean) -- no `editor/*` files
  touched this phase, nor `gojiberry`.
- **New in Phase 63**: 7 new tests in `native/zoom_test.go` --
  `TestSetZoomFixedSetsExactFactor`/`TestSetZoomFitModeIgnoresFactor`
  (pure, no GPU), `TestRenderDocumentWidgetReportsZoomedDimensions`
  (Dimensions doubles at zoom=2),
  `TestRenderDocumentWidgetPaintsScaledContentAtDifferentZoom` (a real
  screenshot pixel diff, the same rigor
  `TestRenderDocumentPaintsScrolledContentDifferently` already
  established for `scrollY`), `TestClickAtZoomHitsTheCorrectDocumentPosition`
  (a real click at `(docX*2, docY*2)` screen coordinates against a real
  zoom=2 canvas lands the cursor at exactly `docX`/`docY`'s own
  document index -- proof that `gioui.org/io/input`'s own transform-
  inversion really does make every existing pointer-to-document-
  coordinate call site in `interact.go`/`hover.go`/`design.go` correct
  under zoom with no changes of their own),
  `TestRenderDocumentWidgetRecomputesFitWidthZoomEveryFrame` (two
  frames at two different window widths produce two different real
  `canvas.zoom` values, proving `ZoomFitWidth` isn't resolved once and
  cached), and `TestToolbarZoomWiringSetsRealZoomFactor` (a real click
  through the real Toolbar's own `"toolbar-zoom"` select). Every
  pre-existing test in the package continued to pass unmodified,
  including every scroll/click/design-mode/hover test whose own
  pointer-to-document-coordinate math this phase's affine-transform
  design deliberately left untouched. `gofmt -l .`/`go build ./...`/
  `go vet ./...` clean; the full `native` suite (every earlier phase's
  own tests plus these 7) passes clean under `go test -race` (51.8s,
  no race detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor/` re-confirmed clean and unaffected (plain and
  `GOOS=js GOARCH=wasm` builds both clean) -- no `editor/*` files
  touched this phase, nor `gojiberry`.
- **New in Phase 64**: 6 new tests in `toolbar_formatting_test.go` --
  `TestToolbarPageSizeCustomOptionOpensChainedPrompt` (a real click
  through the real Toolbar's own `"toolbar-pagesize"` select),
  `TestOpenCustomPageSizePromptSetsCustomSizeOnBothValidAnswers` (the
  real two-prompt chain, both answered, real `PageDimensions()`/
  `Undo()` proof), and three real bad/cancelled-input cases
  (`TestOpenCustomPageSizePromptCancelledWidthNeverOpensHeightOrMutates`,
  `TestOpenCustomPageSizePromptBadWidthNeverOpensHeight`,
  `TestOpenCustomPageSizePromptCancelledHeightNeverMutates`), each
  confirming `doc.Doc.PageSize` stays completely untouched and no undo
  point is recorded. `gofmt -l .`/`go build ./...`/`go vet ./...`
  clean; the full `native` suite (every earlier phase's own tests plus
  these 6) passes clean under `go test -race` (44.3s, no race
  detected) via
  `xvfb-run -a env LIBGL_ALWAYS_SOFTWARE=1 EGL_PLATFORM=surfaceless`.
  `editor/` re-confirmed clean and unaffected (plain and
  `GOOS=js GOARCH=wasm` builds both clean) -- no `editor/*` files
  touched this phase, nor `gojiberry`.

**What's still missing, and why it matters:**

- ~~No cross-component integration flow.~~ **Done as of Phase 53.** New
  `native/e2e_test.go`,
  `TestFullEditingFlowChainsCanvasToolbarUndoHistoryFindAndComments`,
  mounts the real Toolbar, canvas, and three real panels (History,
  Find, Add Comment) together in one `layout.Flex` (the same tree shape
  `cmd/native/main.go`'s own `run()` builds) and chains six real,
  dependent steps against one shared `*DocState`: click+type into the
  canvas, select+bold via the Toolbar, undo via the Toolbar, confirm
  the real History panel reflects it, find the canvas-typed word via
  the real Find panel, and comment on that found match via the real Add
  Comment panel -- the native counterpart to the web build's own
  `e2e/verify_editing.ts`-style continuous flow, not five separate
  isolated harnesses. See `docs/ROADMAP.md`'s own Phase 53 writeup for
  the two real mechanics this test needed that no earlier isolated test
  in this package had to deal with (a real click's window-root
  coordinate space once the canvas sits inside a shared layout with the
  Toolbar above it, and `model.UndoState.Undo`'s own real History/
  RedoHistory interaction).
- **No state-introspection surface.** The web e2e suite reads
  `#doc-state` (`main.gox`'s `updateDebugState`) to assert on document
  content/cursor/selection after each step. Native has nothing
  analogous -- `DocState.Doc` is directly readable in-process today
  (tests already do this, e.g. `doc.Doc.String()`), which is actually
  *simpler* than the web build's DOM-scraping approach, not harder;
  worth keeping that direct-struct-read pattern rather than inventing
  a debug-string protocol to mirror the web build's own workaround for
  not having one.
- **No on-device/emulator testing.** Every test so far runs headless
  on the same host that built the binary. Once Tier C's Android build
  exists, real confidence needs at least one test run against a real
  emulator (or a real device) -- Gio's own touch/gesture handling,
  font rendering, and window-sizing behavior can differ from the
  desktop headless path in ways a same-host pixel diff can't catch.
  Re-checked directly (task #107, Phase 66), not merely assumed
  unchanged from when this bullet was first written: no `adb`/
  `emulator`/`sdkmanager` on `PATH`, no `ANDROID_HOME`/
  `ANDROID_SDK_ROOT` set, no SDK installation found under any
  conventional path in this sandbox -- there is no device or emulator
  reachable from here at all, so this gap stays open until the sandbox
  itself changes, not something more work in-session can close.
- ~~**No perf/benchmark coverage.**~~ **Done (task #107, Phase 60).**
  New `native/perf_test.go` adds real `go test -bench` coverage --
  `BenchmarkLayoutDocument`, `BenchmarkRenderDocumentWithSpellGrammarCheck`/
  `BenchmarkRenderDocumentWithoutSpellGrammarCheck`, and `BenchmarkPersist`
  -- against a realistic 60-paragraph/~5,900-character synthetic
  document, exactly the "before Tier A's keyboard-input work ships"
  ask this paragraph used to make (moot now that Tier A/B are both
  fully done, but the coverage itself was still genuinely missing).
  The real numbers this first run found, on this sandbox's own CPU:
  `LayoutDocument` ~18ms/op; `RenderDocument` ~520-530ms/op regardless
  of whether spellcheck/grammar are on (canvas.spell/canvas.grammar's
  own per-character range lookups turn out cheap, not the bottleneck
  their own doc comments might suggest); `persist()` ~30ms/op. The real
  finding: `RenderDocument` is ~30x `LayoutDocument`'s own cost for the
  identical document, and the reason is `canvas.go`'s own `FillText` --
  it re-shapes text via `c.shaper.LayoutString` on every single call,
  and `RenderDocument` calls it once per *character*, not once per
  same-format run, so a ~5,900-character document pays ~5,900
  individual real text-shaping calls every frame. A real, now-provable
  future optimization (batching same-format runs into one `FillText`
  call) is left as a disclosed follow-up, not attempted this phase --
  see `perf_test.go`'s own package doc comment for the full numbers and
  reasoning.

  **Investigated in task #107, Phase 65, and found unsafe as originally
  conceived.** Before writing the batching code, the load-bearing
  assumption -- that shaping N characters together produces identical
  per-glyph advances/positions as shaping them individually, so a
  batched `FillText` call would stay pixel-consistent with
  `model.LayoutDocument`'s own already-computed `cl.X` positions -- was
  checked empirically first. It's false: Gio's real shaper applies real
  kerning and (for Arabic) real contextual letter-joining when shaping
  a multi-character string as one call, differing from the sum of
  individually-measured single-character widths by ~1.5px for plain
  Latin prose, ~11px for kerning-pair-heavy strings, and ~35px for real
  Arabic text (task #134's own supported script) -- CJK and Cyrillic
  showed exactly 0px difference, so this is script- and
  kerning-pair-specific, not a blanket "shaping is unreliable" finding.
  Batching runs naively would paint glyphs whose real shapes/positions
  silently drift from where cursor placement, selection highlighting,
  and click hit-testing all still believe the text is -- a real
  correctness bug, not a cosmetic one. A closer read of `FillText`'s
  own implementation suggests a more promising, still-unimplemented
  angle: `gioui.org/text.Shaper.Shape` (the call that actually produces
  a paintable outline) already caches shaped glyph outlines internally,
  so the real ~30x gap is more likely `FillText`'s own per-call
  `op.Affine`/`clip.Outline`/`paint.ColorOp`/`paint.PaintOp`
  push-and-pop overhead than repeated shaping work -- a genuinely safe
  version would keep shaping/measuring every character individually
  (zero risk to `cl.X` fidelity) but batch only the paint-side call
  across several already-individually-positioned glyphs, which needs
  confirming `text.Glyph` values from separate `LayoutString` calls can
  be concatenated into one `Shape()` call and still paint correctly.
  Left as a real, more precisely scoped follow-up, not attempted here.

**Bottom line: yes, new tests are needed for the mobile work, but not
a wholesale new framework.** The existing headless-GPU pixel-diff
approach (already proven across 16 phases) extends naturally to
Tier A's interaction work -- real `pointer.Event`/`key.Event` dispatch
through a real `input.Router`, same as `render_test.go`'s existing
click/focus/typing tests already do for panels. What was missing at
the time this section was written is now down to one real item: a
chained multi-step flow test (done, Phase 53's own `e2e_test.go`) and
a benchmark (done, Phase 60's own `perf_test.go`) have both since
landed; eventually, one real on-device/emulator run once there's an
actual package to install remains open.

## Verified web-build parity

Every phase through 16 has been checked, at each step, for regressions
to the real web/WASM build -- not assumed clean because native's own
build/vet passed. As of Phase 16: `GOOS=js GOARCH=wasm go build`/
`go vet` clean, the full `editor`/`editor/model` test suite (`go test
./...`, ~280s) passes unchanged, a fresh `main.wasm` builds and boots,
and `e2e/verify_editing.ts` passes end to end against it in a real
headless Chromium (typing, formatting, indent, bullet lists, special
characters, links, font pickers, pagination). Tagged as `wasm-v0.0.1`.

// Command native mounts ToolbarNode() and OutlinePanelNode() -- the
// exact nodes render_test.go's own headless GPU tests already prove
// paint correctly -- into a real native Gio window, the way
// gio-counter-demo's own main.go mounts shared.Counter. Run it on a
// machine with a display:
//
//	go run ./cmd/native
//
// The toolbar's "Document outline" button (id "toolbar-outline") and
// the panel's own close button (id "outline-close") are wired via
// native.WireToolbarOutlineButton/WireOutlinePanelClose to actually
// open and hide the panel -- Phase 11's proof that OutlinePanel can be
// reopened using the toolbar's own real trigger, not a synthetic
// native-only button, closing the gap every earlier phase's own "not
// yet done" section flagged. The vertical stacking of toolbar-above-
// panel below is native's own layout choice (there's no .gox source
// for "how do these two panels relate on screen" to mirror -- the web
// build positions #outline-panel via CSS, which native has no
// equivalent of).
//
// Undo/Redo (native.WireToolbarUndoRedo) are wired to native.DocState's
// own real Undo/Redo methods -- a real *model.Document with a real
// *model.UndoState behind it (doc.go), seeded with one real edit at
// startup so there's something genuine to revert on the very first
// click. This is native's first real application behavior, not just
// proof a click's own plumbing fires -- see doc.go's own doc comment
// for how closely it mirrors editor/undo.go's real browser-side glue.
// A native-only status line (not part of any real .gox component)
// renders the document's own live text below the two real panels, so
// the effect of a real Undo/Redo is actually visible on screen.
//
// Below that, native.RenderDocumentWidget paints the same DocState's
// document as a real page (gray backdrop, white page rect, every real
// character's own real glyph) through native.GioCanvas -- a real
// gioui.org/text.Shaper-backed canvas satisfying model.TextMeasurer,
// driving the exact same model.LayoutDocument/model.FontFor math the
// real web build's own redrawImpl uses. As of Phase 17/18
// (native/interact.go), that same canvas is a real editing surface,
// not read-only: a real click places a real cursor and grabs real
// keyboard focus, typed text/Backspace/Delete/Enter mutate DocState's
// own document, and dragging or Shift+Left/Right extend a real
// selection, painted as a real highlight layer alongside the caret
// (see canvas.go/interact.go/render_document.go's own doc comments for
// the fuller design and what redrawImpl-only extras -- spellcheck
// squiggles, comments, images -- stay explicitly out of scope here).
//
// native.WireToolbarFormatting (Phase 19) wires ~29 of Toolbar's own
// formatting controls -- bold/italic/underline/strikethrough/
// superscript/subscript/clearformat, title/sentence case, bullet/
// numbered, both indent directions, alignment, column count, and the
// font-size/line-height/space-before/first-line-indent/color/
// highlight value controls -- to the identical real model.Document
// methods editor/formatting.go's own real web wiring calls, against
// the selection Phase 18 made real, and (Phase 20) records a real
// undo point after each one via doc.RecordUndoPoint, the same as real
// typing does now too -- see toolbar_formatting.go's own doc comment
// for exactly which ids still aren't covered (Format Painter, named
// styles, mixed-ratio columns, zoom/pagesize/float/wrap). Home/End and
// Ctrl/Cmd+Left/Right word-boundary jumps (Phase 21) round out
// keyboard movement.
//
// A third real panel, HistoryPanel (Phase 22, historypanel.go), is
// wired the same open/close way OutlinePanel already is
// (native.WireToolbarHistoryButton/WireHistoryPanelClose) -- but
// unlike every panel in panels.go's own generic sweep, it's not a
// static, unmodified mount: HistoryPanelNode rebuilds ui.HistoryPanel()
// 's own real tree with doc's own real command-history entries
// (populated by the very RecordUndoPoint calls above) injected into
// its #history-list div, the closest native equivalent to
// editor/history_ui.go's own DOM-mutation-based renderHistory.
//
// A fourth real panel, FindPanel (Phase 23, findpanel.go), is wired
// the same open/close way HistoryPanel already is
// (native.WireToolbarFindButton/WireFindPanel) -- search-as-you-type,
// Match Case/Whole Word/Regex/search-in-selection toggles, next/prev
// navigation, and replace-one/replace-all all drive the identical real
// model.Document methods editor/findreplace.go's own real web wiring
// calls, against a real *native.FindState. Navigating to a match reuses
// Phase 18's own selection-highlight paint layer rather than adding a
// new one -- see findpanel.go's own doc comment for exactly what's
// still out of scope (keyboard shortcuts, focus-on-open, the
// multi-match highlight layer).
//
// A fifth real panel, MarginsPanel (Phase 24, marginspanel.go), is
// wired the same open/close way HistoryPanel/FindPanel already are
// (native.WireToolbarMarginsButton/WireMarginsPanel) -- opening it
// shows doc's own current resolved margins, in inches, and Save writes
// typed values back via model.Document.SetMargins, recording a real
// undo point the same way every other real mutation here does. Its own
// four <input type=number> fields needed a capability no earlier panel
// here did: pushing a fresh value into an already-existing text widget
// from outside, not just seeding one once at first creation -- see
// marginspanel.go's own doc comment for why, and the new
// goxgio.Renderer.SetValue (gojiberry) this phase added to make it
// possible.
//
// A sixth real panel, SettingsPanel (Phase 25, settingspanel.go), is
// wired the same way (native.WireToolbarSettingsButton/
// WireSettingsPanel) against a real, in-memory model.AppConfig -- no
// LocalStorage on native yet, so it starts from model.DefaultConfig()
// each run rather than persisting, the same footing DocState's own
// lack of persistence already stands on. Its own four <select>s needed
// no SetValue-equivalent capability at all: unlike a text input,
// goxgio's own <select> is a controlled component whose selected option
// is read fresh from the tree every frame, so SettingsPanelNode just
// rebuilds ui.SettingsPanel() with the right option marked each time;
// its checkboxes did need one, though, so this phase also added
// goxgio.Renderer.SetChecked, SetValue's own checkbox counterpart.
//
// The document itself now survives a restart (Phase 27,
// native/persist.go): native.LoadDocState reads back whatever the
// previous run last wrote to disk (a plain JSON file under
// os.UserConfigDir()), falling back to NewDocState's own seeded edit
// only when no such file exists yet or it fails to parse. Every real
// mutation this package already tracks (RecordUndoPoint, and a
// successful Undo/Redo) writes that file fresh, synchronously -- no
// debounce timer yet, see persist.go's own doc comment for why that's
// a deliberate, disclosed gap rather than an oversight.
//
// A seventh and eighth real panel, CommentPanel/CommentsPanel (Phase
// 39, commentspanel.go), are wired the same open/close way every panel
// above already is (native.WireToolbarAddCommentButton/
// WireCommentPanel opens/closes the Add Comment dialog;
// native.WireToolbarCommentsButton/WireCommentsPanel opens/closes the
// sidebar) -- Insert calls the identical real model.Document.AddComment
// editor/comment.go's own commitCommentPanel calls, against the real
// selection Phase 18 made real, and the sidebar's own filter tabs/
// Resolve/Delete/click-to-jump drive the identical real
// model.Document/model methods the real web build's own renderComments
// does. See commentspanel.go's own doc comment for what's still out of
// scope (Edit comment, the hover tooltip, @mention autocomplete).
//
// A ninth real panel, FootnotePanel (footnotepanel.go), is wired the
// same way (native.WireToolbarInsertFootnoteButton/WireFootnotePanel)
// -- Insert calls the identical real model.Document.AddFootnote
// editor/footnote.go's own commitFootnotePanel calls, inserting a real
// FootnoteMark character at the cursor. RenderDocument
// (render_document.go) already draws the result: the mark's own
// current ordinal (not the raw private-use rune), and each page's own
// footnote area at its bottom, in the exact room
// model.LayoutDocument's own footnoteReserved reserved for it.
//
// Real CRDT sync/live-collab (Phase 45, sync.go) is wired here too,
// opt-in via the ONDESIGN_SYNC_URL environment variable (native has no
// page URL to carry editor/main.gox.go's own ?sync= param) -- a
// periodic doc.SyncTick call against a real gojiberry/syncserver relay
// over plain net/http, driven by op.InvalidateCmd rather than a
// background goroutine (see sync.go's own doc comment for the real
// data-race reasoning behind that choice, not just a style
// preference). doc.Peers feeds canvas.SetPeers (Phase 43) every tick,
// so a real remote collaborator's own cursor actually appears once
// this is enabled -- both halves of task #107's own "comments UI, then
// footnotes both web and mobile, then accessibility" successor work
// (the rendering-fidelity phases, 41-44) plus this transport phase
// together close out MOBILE.md's own Tier D entirely.
//
// Beyond that, this is still narrow: nine mounted real editor/ui
// components (Toolbar, OutlinePanel, HistoryPanel, FindPanel,
// MarginsPanel, SettingsPanel, CommentPanel, CommentsPanel,
// FootnotePanel), no other panels mounted, no multi-cursor, no
// blinking caret. It exists so the module has a real entry point to
// grow from, not because this window
// is a usable app yet (see OnDesign/docs/ROADMAP.md, task #107).
package main

import (
	"context"
	"log"
	"os"
	"time"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/text"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/native"
)

// syncTickInterval mirrors editor/main.gox.go's own wireSync 1.2s
// SetInterval exactly -- a demo-scale polling relay, not a push-based
// WebSocket, so every tick is a real round trip regardless of whether
// anything actually changed.
const syncTickInterval = 1200 * time.Millisecond

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("OnDesign native (preview)"))
		if err := run(w); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := material.NewTheme()
	// Embedded Lora (task #107, Phase 47 -- MOBILE.md's own Tier C item
	// 9, "font matching parity") replaces th.Shaper's own bare zero-value
	// Shaper: text.WithCollection layers the real self-hosted Lora faces
	// on top of Gio's own system-font fallback (still active alongside
	// it, not disabled -- gioui.org/text.NewShaper's own doc comment),
	// so every other family (sans-serif/serif/monospace, or a name
	// fontscan happens to resolve) keeps its exact pre-Phase-47 behavior
	// while "Lora" specifically now renders from a real embedded font
	// file instead of whatever serif-ish system font fontscan finds.
	th.Shaper = text.NewShaper(text.WithCollection(native.EmbeddedFontCollection()))
	renderer := goxgio.New()
	// IconFont (task #107, closing MOBILE.md's own "Material Symbols
	// (the toolbar's own icon font) is not embedded on native at all"
	// gap Phase 47 flagged but left open): translates every real
	// toolbar/menu icon span's own literal name (e.g. "format_bold")
	// into a real glyph from the embedded Material Symbols face above,
	// instead of goxgio.Renderer painting that name as literal text --
	// see native/iconfont.go's own doc comment for the full mechanism.
	renderer.IconFont = native.NewMaterialSymbolsIconFont()
	outlineVisible := true
	historyVisible := false
	findVisible := false
	marginsVisible := false
	settingsVisible := false
	commentVisible := false
	commentsVisible := false
	footnoteVisible := false
	doc := native.LoadDocState("native")
	fs := &native.FindState{}
	ms := &native.MarginsState{}
	// LoadConfig (task #107, Phase 59), not a bare model.DefaultConfig():
	// restores whatever Settings a prior run last saved
	// (native.SaveConfig, called from WireSettingsPanel's own
	// "settings-save" handler) via configpersist.go's own real disk
	// mechanism, falling back to model.DefaultConfig() itself on a
	// fresh install or a corrupt/missing file -- the same "no file yet
	// or unreadable both land on the same safe default" contract
	// LoadDocState just above already establishes for the document.
	cfg := native.LoadConfig()
	sf := &native.SettingsForm{}
	commentText := ""
	cs := &native.CommentsState{Filter: model.DefaultCommentFilter}
	footnoteText := ""
	designMode := false
	ps := &native.PromptState{}
	canvas := native.NewGioCanvas(th.Shaper)

	// Sync (task #107, Phase 45) is opt-in only, the native counterpart
	// to editor/main.gox.go's own ?sync=-URL-param gate -- native has
	// no page URL to carry one, so ONDESIGN_SYNC_URL fills the
	// identical role: unset (the common case), doc.SyncEnabled() stays
	// false and every SyncTick call below is a real no-op, the same
	// "no extra cost for a solo user" contract wireSync's own doc
	// comment describes.
	if syncURL := os.Getenv("ONDESIGN_SYNC_URL"); syncURL != "" {
		doc.EnableSync(syncURL)
	}
	syncDisplayName := os.Getenv("ONDESIGN_SYNC_NAME")
	if syncDisplayName == "" {
		syncDisplayName = "Anonymous" // mirrors presenceDisplayName's own fallback
	}
	var lastSyncTick time.Time
	// asyncSync (task #107, Phase 52) replaces the earlier Phase-45
	// synchronous-per-tick call below with the real channel-based
	// handoff sync.go's own doc comment used to flag as future work --
	// StartTick's own real network I/O now runs on a background
	// goroutine (touching no *DocState field at all), Poll applies the
	// real merge/Peers assignment back here every frame. See
	// native.AsyncSyncState's own doc comment (sync.go) for the full
	// design; this loop only wires StartTick/Poll/NextWake against it,
	// the same "main.go only wires a testable *State" split
	// grammarDebounce below already follows.
	var asyncSync native.AsyncSyncState

	// Grammar LLM (task #107, Phase 46) is opt-in via cfg's own
	// GrammarBackendURL rather than a fresh env var -- unlike sync's
	// ONDESIGN_SYNC_URL (native has no page URL to carry sync's own
	// ?sync= param), a real Grammar Backend URL field already exists on
	// Settings (native.SettingsForm, wired by Phase 25's own
	// WireSettingsPanel), so this is checked fresh every frame below
	// rather than once here, letting a user turn LLM grammar checking on
	// mid-session through Settings the same way the real web build's own
	// Settings panel already allows.
	//
	// grammarDebounce (task #107, Phase 51) replaces this phase's own
	// earlier Phase-46 placeholder -- an unconditional periodic 5s
	// tick, fired regardless of whether the text had actually changed
	// -- with a real per-edit-restarted debounce, the "Grammar LLM
	// trigger UI" gap GrammarLLMCheck's own doc comment used to
	// disclose as open. See native.GrammarLLMDebounceState's own doc
	// comment (grammar.go) for the decision logic; this loop only
	// calls Touch/Ready against it every frame, the same "main.go only
	// wires a testable *State" split every other real panel/feature
	// here already follows.
	var grammarDebounce native.GrammarLLMDebounceState
	// asyncGrammar (task #107, Phase 55) is StartCheck/Poll/NextWake's
	// own real channel-based handoff -- the identical split
	// asyncSync above already established for SyncTick's own identical
	// shape, closing the "still synchronous" gap Phase 53's own writeup
	// flagged as this pattern's own next real application. See
	// native.AsyncGrammarState's own doc comment (grammar.go) for the
	// full design.
	var asyncGrammar native.AsyncGrammarState

	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			// FlushPersistNow (task #107, Phase 61): a debounced write
			// RecordUndoPoint scheduled but FlushPersistIfDue hasn't
			// gotten to yet (still inside PersistDebounceInterval of
			// the most recent keystroke) must land before the process
			// actually exits, or it's silently lost.
			doc.FlushPersistNow()
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			// A real tick every syncTickInterval, driven by
			// op.InvalidateCmd rather than a fixed-rate background
			// goroutine timer. StartTick launches the real network I/O
			// on its own goroutine (a no-op if one's already in flight);
			// Poll drains whatever's landed and applies it, every frame,
			// regardless of whether this exact frame is the one that
			// called StartTick -- a fast round trip's own result can
			// land, and get applied, well before the next scheduled
			// tick. gtx.Now, not time.Now(): Gio's own recommended
			// source for frame-relative timing, the same clock scroll.go's
			// own gesture.Scroll.Update already reads.
			if doc.SyncEnabled() {
				if gtx.Now.Sub(lastSyncTick) >= syncTickInterval {
					lastSyncTick = gtx.Now
					asyncSync.StartTick(context.Background(), doc, syncDisplayName)
				}
				if err := asyncSync.Poll(doc); err != nil {
					log.Printf("sync tick failed: %v", err)
				}
				canvas.SetPeers(doc.Peers)
				gtx.Execute(op.InvalidateCmd{At: asyncSync.NextWake(gtx.Now, lastSyncTick.Add(syncTickInterval))})
			}
			// Grammar LLM (task #107, Phase 46) mirrors the sync tick
			// block just above: EnableGrammarLLM is a no-op once already
			// enabled (see its own doc comment), so checking
			// cfg.GrammarBackendURL fresh every frame costs nothing extra
			// once it's set and correctly picks up a value a user just
			// saved through Settings, unlike sync's own env-var gate which
			// can only ever be set once at process start.
			if cfg.GrammarBackendURL != "" {
				doc.EnableGrammarLLM(cfg.GrammarBackendURL, model.EffectiveGrammarBackendModel(cfg))
			}
			// The real trigger UI (task #107, Phase 51): Touch restarts
			// grammarDebounce's own 2s window every frame doc.Doc's text
			// has actually changed since the last Touch (edits, but also
			// a real Undo/Redo -- both are genuine text changes
			// GrammarLLMDebounceState's own doc comment explains this
			// mirrors identically to editor/grammarcheck.go's own
			// grammarCacheText comparison), closing the earlier Phase-46
			// placeholder's own disclosed gap (an unconditional periodic
			// tick that fired regardless of whether anything changed).
			if doc.GrammarLLMEnabled() {
				grammarDebounce.Touch(doc.Doc.String(), gtx.Now)
				if grammarDebounce.Ready(gtx.Now) {
					asyncGrammar.StartCheck(context.Background(), doc)
				}
				if err := asyncGrammar.Poll(doc); err != nil {
					log.Printf("grammar LLM check failed: %v", err)
				}
				if at := asyncGrammar.NextWake(gtx.Now, grammarDebounce.NextWake()); !at.IsZero() {
					gtx.Execute(op.InvalidateCmd{At: at})
				}
			}
			// RecordUndoPoint's own debounced disk write (task #107,
			// Phase 61) -- FlushPersistIfDue is cheap on every frame
			// this isn't due (persist.go's own doc comment), and
			// NextPersistWake schedules a real wake so the write still
			// lands even if the user stops touching the app right
			// after the last keystroke, the same "poll every frame,
			// wake exactly when needed" shape asyncGrammar/asyncSync
			// just above already establish.
			doc.FlushPersistIfDue(gtx.Now)
			if at := doc.NextPersistWake(); !at.IsZero() {
				gtx.Execute(op.InvalidateCmd{At: at})
			}
			native.WireToolbarOutlineButton(renderer, func() { outlineVisible = true })
			native.WireOutlinePanelClose(renderer, func() { outlineVisible = false })
			native.WireToolbarHistoryButton(renderer, func() { historyVisible = true })
			native.WireHistoryPanelClose(renderer, func() { historyVisible = false })
			native.WireToolbarFindButton(renderer, doc, fs, func() { findVisible = true })
			native.WireFindPanel(renderer, doc, fs, func() { findVisible = false })
			if findVisible {
				// TryFocusFindQuery/HandleFindPanelKeys (task #107,
				// Phase 57) both need to run every frame FindPanel
				// might be visible, from right here in this pre-layout
				// Wire* block -- HandleFindPanelKeys' own doc comment
				// explains why it specifically must run before this
				// frame's own RenderFindPanel call below claims
				// Enter/Escape/Alt+C/W/R ahead of gioui.org/
				// widget.Editor's own internal key handling.
				native.TryFocusFindQuery(renderer, fs)
				native.HandleFindPanelKeys(gtx, renderer, doc, fs, func() { findVisible = false })
			}
			native.WireToolbarMarginsButton(renderer, doc, ms, func() { marginsVisible = true })
			native.WireMarginsPanel(renderer, doc, ms, func() { marginsVisible = false })
			native.WireToolbarSettingsButton(renderer, &cfg, sf, func() { settingsVisible = true })
			native.WireSettingsPanel(renderer, &cfg, sf, func() { settingsVisible = false })
			native.WireToolbarAddCommentButton(renderer, doc, &commentText, func() { commentVisible = true })
			native.WireCommentPanel(renderer, doc, &commentText, func() { commentVisible = false })
			native.WireToolbarCommentsButton(renderer, func() { commentsVisible = true })
			native.WireCommentsPanel(renderer, doc, cs, ps, func() { commentsVisible = false })
			native.WireToolbarInsertFootnoteButton(renderer, &footnoteText, func() { footnoteVisible = true })
			native.WireFootnotePanel(renderer, doc, &footnoteText, func() { footnoteVisible = false })
			native.WireToolbarUndoRedo(renderer,
				func() {
					if !doc.Undo() {
						log.Print("toolbar-undo clicked (nothing to undo)")
					}
				},
				func() {
					if !doc.Redo() {
						log.Print("toolbar-redo clicked (nothing to redo)")
					}
				},
			)
			native.WireToolbarFormatting(renderer, doc, canvas, ps)
			native.WireToolbarCopyFormat(renderer, doc, canvas)

			// Design mode (task #107, Phase 48) mirrors
			// editor/main.gox.go's own wireDesignMode: toggling it off also
			// clears explodeMode, the same "leaving Design mode leaves every
			// sub-tool with it" rule that file's own doc comment describes.
			// Pageless is checked the same way that file's own
			// "toolbar-design" handler does -- frames are page geometry,
			// nothing to design against in the continuous view.
			renderer.On("toolbar-design", "click", func(gox.Event) {
				if doc.Doc.Pageless {
					return
				}
				designMode = !designMode
				if !designMode {
					canvas.SetExplodeMode(false)
				}
				canvas.SetDesignMode(designMode)
			})
			renderer.On("toolbar-explode", "click", func(gox.Event) {
				if !designMode {
					return // the Explode tool only makes sense once frames are visible
				}
				canvas.SetExplodeMode(!canvas.ExplodeMode())
			})
			native.WirePromptPanel(renderer, ps)

			layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					// ToolbarNodeWithCopyFormatActive, not the bare
					// RenderToolbar (task #107, Phase 56): Format
					// Painter's own real "active" class needs to reach
					// the actual mounted tree for the toolbar button to
					// visibly reflect its own real armed state.
					return renderer.Layout(gtx, th, native.ToolbarNodeWithCopyFormatActive(canvas))
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !outlineVisible {
						return layout.Dimensions{}
					}
					return native.RenderOutlinePanel(gtx, th, renderer)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !historyVisible {
						return layout.Dimensions{}
					}
					return native.RenderHistoryPanel(gtx, th, renderer, doc)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !findVisible {
						return layout.Dimensions{}
					}
					return native.RenderFindPanel(gtx, th, renderer, fs)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !marginsVisible {
						return layout.Dimensions{}
					}
					return native.RenderMarginsPanel(gtx, th, renderer)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !settingsVisible {
						return layout.Dimensions{}
					}
					return native.RenderSettingsPanel(gtx, th, renderer, sf)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !commentVisible {
						return layout.Dimensions{}
					}
					return native.RenderCommentPanel(gtx, th, renderer)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !commentsVisible {
						return layout.Dimensions{}
					}
					return native.RenderCommentsPanel(gtx, th, renderer, doc, cs)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !footnoteVisible {
						return layout.Dimensions{}
					}
					return native.RenderFootnotePanel(gtx, th, renderer)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return doc.RenderStatusLine(gtx, th, renderer)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					// SetSpellCheck every frame, not just when Settings
					// changes: cheap (DictFor("en") is a memoized
					// package-level lookup after its first call, and cfg
					// itself is a plain struct read, no I/O) and
					// guarantees canvas.spell can never go stale after a
					// real Settings edit the way a change-triggered
					// version would need its own extra invalidation path
					// for.
					dict, custom := native.SpellDictFor(&cfg)
					canvas.SetSpellCheck(dict, custom)
					// SetGrammarCheck every frame too (task #107, Phase
					// 46), the identical "cheap, avoids a second
					// invalidation path" reasoning SetSpellCheck's own
					// comment just gave -- cfg.GrammarCheckEnabled gates
					// only the offline model.GrammarCheckRanges pass;
					// doc.GrammarLLMIssues (nil until a real
					// GrammarLLMCheck above succeeds) renders regardless,
					// same as canvas.grammar's own doc comment describes.
					canvas.SetGrammarCheck(cfg.GrammarCheckEnabled, doc.GrammarLLMIssues)
					// SetFindMatches every frame too (task #107, Phase
					// 57), the identical "cheap, avoids a second
					// invalidation path" reasoning just above -- a plain
					// slice/int read off fs, harmless even while
					// !findVisible (fs.Matches is only ever non-nil while
					// the panel's own Recompute has actually run).
					canvas.SetFindMatches(fs.Matches, fs.Current)
					// doc.Doc is read fresh every frame, not captured
					// once outside this loop: DocState.Undo/Redo replace
					// it wholesale with a new *model.Document (see
					// doc.go's own restoreSnapshot), so a stale captured
					// pointer would keep painting whatever document
					// existed before the most recent Undo/Redo.
					return native.RenderDocumentWidget(canvas, doc.Doc, doc.RecordUndoPoint, func(fi model.FrameInstance, scopeToPage bool) {
						native.OpenExplodePrompt(renderer, ps, doc, fi, scopeToPage)
					})(gtx)
				}),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					if !ps.Visible() {
						return layout.Dimensions{}
					}
					return native.RenderPromptPanel(gtx, th, renderer, ps)
				}),
			)
			e.Frame(gtx.Ops)
		}
	}
}

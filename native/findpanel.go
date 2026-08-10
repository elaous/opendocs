// findpanel.go mounts ui.FindPanel() (task #76/#123/#124) with real
// search/navigate/replace behavior: unlike every panel in panels.go (a
// static NodeFunc proving goxgio's own tag coverage, nothing more),
// this one carries real state (FindState) and rebuilds the real,
// unmodified ui.FindPanel() tree's own toggle-button classes and
// #find-count/#find-error text every frame from it -- the closest
// native equivalent to editor/findreplace.go's own DOM-mutation-based
// ClassListToggle/SetTextContent calls, expressed as a tree rebuild
// since native has no persistent DOM to mutate into (goxgio re-renders
// a fresh gox.Node tree every frame instead, see historypanel.go's own
// doc comment for the identical posture there).
//
// FindState's own methods are a direct port of editor/findreplace.go's
// own recomputeFindMatches/gotoFindCurrent/findNext/findPrev/
// toggleFindScope/replaceCurrentMatch/replaceAll -- same steps, same
// order -- against the identical portable editor/model methods
// (Document.FindAll/FindAllRegex/ScopeMatches/SelectMatch/ReplaceMatch/
// ReplaceAllMatches) that real wasm-only glue calls, so there's no new
// find/replace logic here, only a new caller of logic that already
// existed and was already fully portable.
//
// One real scope-reducing discovery drove this phase's shape:
// Document.SelectMatch just sets a real selection (Anchor/Cursor), and
// native has had a real selection-highlight paint layer since Phase 18
// (interact.go/render_document.go) -- so navigating to a find match
// paints correctly with zero new canvas code.
//
// task #107 Phase 57 closed the three real gaps this file's own doc
// comment used to disclose here:
//
//   - The multi-match highlight layer (editor/findreplace.go's own
//     drawFindHighlights, every live match washed amber/orange, not
//     just the current one) now paints on native too --
//     render_document.go's own drawFindHighlights, fed by
//     canvas.SetFindMatches (canvas.go), cmd/native/main.go's own call
//     site pushing fs.Matches/fs.Current in every frame.
//   - Focus-on-open (openFindPanel's own ed.element("find-query").
//     Focus()) now has a real cross-frame deferred mechanism:
//     WireToolbarFindButton arms FindState's own unexported
//     focusPending on open, TryFocusFindQuery (called every frame from
//     cmd/native/main.go, same as HandleFindPanelKeys below) retries
//     goxgio.Renderer.Focus("find-query") until it succeeds --
//     Focus still requires the target widget to already exist in
//     r.editors, which it doesn't on the very same frame a panel first
//     becomes visible, so this still takes one extra frame to land,
//     same as it would on the real web the very first time a page ever
//     opens FindPanel before find-query has rendered once; just never
//     visible in practice there since the DOM element always already
//     exists.
//   - The query field's own keyboard shortcuts (Enter/Shift+Enter/
//     Escape/Alt+C/Alt+W/Alt+R, wired via query.OnKeyDown on the real
//     web) are now real too, via HandleFindPanelKeys below and the new
//     goxgio.Renderer.EditorTag accessor -- see that function's own
//     doc comment for why it must run *before* this frame's own
//     RenderFindPanel/r.Layout call, not after.
//
// Unlike the real toggleFindRegex, this still doesn't disable the
// Whole Word button while Regex is active -- it still forces WholeWord
// off when Regex turns on (so a stale true doesn't leak into the next
// FindAll call), it just doesn't stop a user from clicking Whole Word
// back on while Regex stays active; goxgio has no established
// "disabled control" rendering yet to hang that on.
package native

import (
	"strconv"
	"strings"

	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/ui"
)

// FindState is native's own real find/replace state -- editor/
// findreplace.go's ed.findMatches/findCurrent/findScoped/findScopeLo/
// findScopeHi/findRegexErr plus the four toggle bools that live as
// ClassListContains("active") reads against real DOM elements on the
// real web build, gathered into one struct here since native has no
// live DOM to read them back from.
type FindState struct {
	Query, Replacement                          string
	MatchCase, WholeWord, Regex, ScopeSelection bool
	scopeLo, scopeHi                            int
	Matches                                     []model.FindMatch
	Current                                     int
	RegexErr                                    error
	// focusPending is task #107 Phase 57's own deferred focus-on-open
	// request (see this file's own package doc comment): armed by
	// WireToolbarFindButton, consumed by TryFocusFindQuery once
	// find-query has actually been laid out. Unexported: only this
	// file's own functions ever need to see it, the same reasoning
	// scopeLo/scopeHi's own unexported fields already follow.
	focusPending bool
}

// Recompute mirrors recomputeFindMatches exactly: a fresh FindAll (or
// FindAllRegex in regex mode) against d's current text and fs's
// current options, scoped to the selection captured by ToggleScope if
// ScopeSelection is on, then lands Current on whichever match is at or
// after d.Cursor (0 if none is).
func (fs *FindState) Recompute(d *model.Document) {
	var matches []model.FindMatch
	if fs.Regex {
		m, err := d.FindAllRegex(fs.Query, fs.MatchCase)
		fs.RegexErr = err
		matches = m
	} else {
		fs.RegexErr = nil
		matches = d.FindAll(fs.Query, fs.MatchCase, fs.WholeWord)
	}
	if fs.ScopeSelection {
		matches = model.ScopeMatches(matches, fs.scopeLo, fs.scopeHi)
	}

	fs.Matches = matches
	fs.Current = -1
	if len(fs.Matches) > 0 {
		fs.Current = 0
		for i, m := range fs.Matches {
			if m.Start >= d.Cursor {
				fs.Current = i
				break
			}
		}
	}
}

// GotoCurrent mirrors gotoFindCurrent: selects fs.Matches[fs.Current]
// via d.SelectMatch, a no-op if Current isn't a valid index (mirrors
// gotoFindCurrent's own early return, minus the redraw() call every
// caller here already gets for free from cmd/native/main.go's own
// every-frame repaint).
func (fs *FindState) GotoCurrent(d *model.Document) {
	if fs.Current < 0 || fs.Current >= len(fs.Matches) {
		return
	}
	d.SelectMatch(fs.Matches[fs.Current])
}

// Next/Prev mirror findNext/findPrev: step Current, wrapping at either
// end, then goto it -- a no-op with no matches.
func (fs *FindState) Next(d *model.Document) {
	if len(fs.Matches) == 0 {
		return
	}
	fs.Current = (fs.Current + 1) % len(fs.Matches)
	fs.GotoCurrent(d)
}

func (fs *FindState) Prev(d *model.Document) {
	if len(fs.Matches) == 0 {
		return
	}
	fs.Current = (fs.Current - 1 + len(fs.Matches)) % len(fs.Matches)
	fs.GotoCurrent(d)
}

// ToggleScope mirrors toggleFindScope: turning scope off just clears
// it; turning it on captures d's current selection bounds once (not
// re-read live later, same reasoning toggleFindScope's own doc comment
// gives) and only takes effect if d actually has a selection to
// capture. Always recomputes+gotos afterward, same as every other
// toggle here.
func (fs *FindState) ToggleScope(d *model.Document) {
	if fs.ScopeSelection {
		fs.ScopeSelection = false
	} else if d.HasSelection() {
		fs.scopeLo, fs.scopeHi = d.Selection()
		fs.ScopeSelection = true
	}
	fs.Recompute(d)
	fs.GotoCurrent(d)
}

// ReplaceCurrent mirrors replaceCurrentMatch: replaces just
// fs.Matches[fs.Current], lands the cursor right after the
// replacement, then recomputes fresh (the replacement text may itself
// introduce or remove matches elsewhere, same reasoning
// replaceCurrentMatch's own doc comment gives). Returns whether it
// actually replaced anything, so the caller only records a real undo
// point on a real edit -- mirrors replaceCurrentMatch's own early
// return (no save()) when Current isn't valid.
func (fs *FindState) ReplaceCurrent(d *model.Document) bool {
	if fs.Current < 0 || fs.Current >= len(fs.Matches) {
		return false
	}
	m := fs.Matches[fs.Current]
	d.ReplaceMatch(m, fs.Replacement)
	d.Cursor = m.Start + len([]rune(fs.Replacement))
	d.Anchor = d.Cursor
	fs.Recompute(d)
	return true
}

// ReplaceAll mirrors replaceAll: replaces every current match, then
// recomputes rather than assuming zero remain (same non-idempotent-
// replacement reasoning replaceAll's own doc comment gives). Returns
// whether there was anything to replace, same "only record undo on a
// real edit" reasoning ReplaceCurrent's own doc comment gives.
func (fs *FindState) ReplaceAll(d *model.Document) bool {
	if len(fs.Matches) == 0 {
		return false
	}
	d.ReplaceAllMatches(fs.Matches, fs.Replacement)
	fs.Recompute(d)
	return true
}

// Close mirrors closeFindPanel's own findMatches/findCurrent/
// findScoped reset (minus its own hidden.Focus()/ClassListAdd("hidden")
// calls -- native has no hidden input to refocus and the caller
// controls FindPanel's own visibility itself, the same split
// WireHistoryPanelClose already establishes). Shared by both
// WireFindPanel's own "find-close" click handler and
// HandleFindPanelKeys' own Escape case below, so closing by mouse or
// by keyboard behave identically.
func (fs *FindState) Close() {
	fs.Matches = nil
	fs.Current = -1
	fs.ScopeSelection = false
}

// findCountText mirrors updateFindCount's own #find-count text: "--"
// with a regex compile error live (no meaningful count exists), else
// "current/total" 1-based ("0/0" with nothing to search for).
func findCountText(fs *FindState) string {
	if fs.RegexErr != nil {
		return "--"
	}
	current := 0
	if fs.Current >= 0 {
		current = fs.Current + 1
	}
	return strconv.Itoa(current) + "/" + strconv.Itoa(len(fs.Matches))
}

// findErrorText mirrors updateFindCount's own #find-error text: the
// regex compile error's own message, or "" with no error live.
func findErrorText(fs *FindState) string {
	if fs.RegexErr != nil {
		return fs.RegexErr.Error()
	}
	return ""
}

// idOf/replaceChildByID are declared in historypanel.go (same
// package) and reused here unmodified.

// setNodeClassActive returns a copy of n with the descendant whose own
// "id" attribute equals id given "active" added to (active true) or
// removed from (active false) its own "class" attribute -- the closest
// native equivalent to ClassListToggle/ClassListAdd/ClassListRemove
// against a live DOM element, expressed the same tree-rebuild way
// replaceChildByID's own doc comment describes for #history-list's
// children, just rewriting an Attr instead of Children.
func setNodeClassActive(n gox.Node, id string, active bool) gox.Node {
	if idOf(n) == id {
		n.Attrs = classActiveAttrs(n.Attrs, active)
		return n
	}
	if len(n.Children) == 0 {
		return n
	}
	children := make([]gox.Node, len(n.Children))
	for i, c := range n.Children {
		children[i] = setNodeClassActive(c, id, active)
	}
	n.Children = children
	return n
}

// classActiveAttrs returns a copy of attrs with its own "class" entry
// rewritten to include "active" (active true) or exclude it (active
// false), leaving every other class token and every other attribute
// untouched. Every real caller so far (FindPanel's own four toggle
// buttons) already has a baseline "class" attribute of its own to
// rewrite, so this loop finding one and stopping was never actually
// exercised for a node with none at all -- a real gap task #107 Phase
// 56 found: iconBtn (toolbar.gox) never sets a "class" attribute in
// the first place, so "toolbar-copyformat" (Format Painter's own real
// armed-state indicator) reached this function with none, and the
// loop below silently did nothing, active=true included. Fixed by
// appending a fresh "class" attribute when the loop never finds an
// existing one to rewrite, rather than assuming one always exists.
func classActiveAttrs(attrs []gox.Attr, active bool) []gox.Attr {
	out := make([]gox.Attr, len(attrs))
	copy(out, attrs)
	for i, a := range out {
		if a.Name != "class" {
			continue
		}
		var classes []string
		for _, c := range strings.Fields(a.Value) {
			if c != "active" {
				classes = append(classes, c)
			}
		}
		if active {
			classes = append(classes, "active")
		}
		out[i] = gox.A("class", strings.Join(classes, " "))
		return out
	}
	if active {
		out = append(out, gox.A("class", "active"))
	}
	return out
}

// FindPanelNode returns ui.FindPanel()'s own real tree with its four
// toggle buttons' "active" class state and its #find-count/#find-error
// text content driven by fs -- the same "real, unmodified authored
// shell, one part rebuilt with real state" shape HistoryPanelNode's own
// doc comment describes.
func FindPanelNode(fs *FindState) gox.Node {
	n := ui.FindPanel()
	n = setNodeClassActive(n, "find-match-case", fs.MatchCase)
	n = setNodeClassActive(n, "find-whole-word", fs.WholeWord)
	n = setNodeClassActive(n, "find-regex", fs.Regex)
	n = setNodeClassActive(n, "find-scope-selection", fs.ScopeSelection)
	n = replaceChildByID(n, "find-count", []gox.Node{gox.Text(findCountText(fs))})
	n = replaceChildByID(n, "find-error", []gox.Node{gox.Text(findErrorText(fs))})
	return n
}

// RenderFindPanel lays out FindPanelNode(fs) via r.
func RenderFindPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer, fs *FindState) layout.Dimensions {
	return r.Layout(gtx, th, FindPanelNode(fs))
}

// WireFindPanel wires every control inside FindPanelNode -- mirrors
// wireFindReplace's own #find-panel half exactly (the toolbar-find
// button itself is WireToolbarFindButton, below, mirroring
// wireFindReplace's own separate "toolbar-find" registration).
// onClose fires after fs's own matches/current/scope are cleared,
// mirroring closeFindPanel's own findMatches/findCurrent/findScoped
// reset -- the caller (cmd/native/main.go) uses it to flip visibility,
// the same split WireHistoryPanelClose already establishes.
func WireFindPanel(r *goxgio.Renderer, doc *DocState, fs *FindState, onClose func()) {
	r.On("find-close", "click", func(gox.Event) {
		fs.Close()
		onClose()
	})

	r.On("find-query", "change", func(e gox.Event) {
		fs.Query = gox.EventValue[string](e)
		fs.Recompute(doc.Doc)
		fs.GotoCurrent(doc.Doc)
	})
	r.On("find-replacement", "change", func(e gox.Event) {
		fs.Replacement = gox.EventValue[string](e)
	})

	r.On("find-match-case", "click", func(gox.Event) {
		fs.MatchCase = !fs.MatchCase
		fs.Recompute(doc.Doc)
		fs.GotoCurrent(doc.Doc)
	})
	r.On("find-whole-word", "click", func(gox.Event) {
		fs.WholeWord = !fs.WholeWord
		fs.Recompute(doc.Doc)
		fs.GotoCurrent(doc.Doc)
	})
	r.On("find-regex", "click", func(gox.Event) {
		fs.Regex = !fs.Regex
		if fs.Regex {
			fs.WholeWord = false
		}
		fs.Recompute(doc.Doc)
		fs.GotoCurrent(doc.Doc)
	})
	r.On("find-scope-selection", "click", func(gox.Event) {
		fs.ToggleScope(doc.Doc)
	})

	r.On("find-next", "click", func(gox.Event) { fs.Next(doc.Doc) })
	r.On("find-prev", "click", func(gox.Event) { fs.Prev(doc.Doc) })

	r.On("find-replace-one", "click", func(gox.Event) {
		if fs.ReplaceCurrent(doc.Doc) {
			doc.RecordUndoPoint()
		}
	})
	r.On("find-replace-all", "click", func(gox.Event) {
		if fs.ReplaceAll(doc.Doc) {
			doc.RecordUndoPoint()
		}
	})
}

// WireToolbarFindButton registers onOpen to fire when Toolbar's own
// "toolbar-find" button is clicked, after a fresh Recompute+GotoCurrent
// against doc -- mirrors openFindPanel's own real "recompute fresh in
// case the document changed since it was last open, then goto" order.
// Also arms fs.focusPending (task #107 Phase 57), mirroring
// openFindPanel's own trailing Focus() call, just deferred: see
// TryFocusFindQuery below for why it can't happen synchronously here.
func WireToolbarFindButton(r *goxgio.Renderer, doc *DocState, fs *FindState, onOpen func()) {
	r.On("toolbar-find", "click", func(gox.Event) {
		fs.Recompute(doc.Doc)
		fs.GotoCurrent(doc.Doc)
		fs.focusPending = true
		onOpen()
	})
}

// TryFocusFindQuery delivers WireToolbarFindButton's own deferred
// focus-on-open request (fs.focusPending) the moment it can: a no-op
// unless one is pending, and a no-op that leaves the request armed for
// a later frame until find-query has been laid out at least once --
// the same "must already be in r.editors" constraint
// goxgio.Renderer.Focus's own doc comment describes. Call this every
// frame FindPanel might be visible, from cmd/native/main.go's own
// pre-layout Wire* block (same reasoning HandleFindPanelKeys' own doc
// comment gives for its placement) -- though unlike that function,
// ordering relative to this frame's own RenderFindPanel call doesn't
// matter here: Focus only arms goxgio's own internal focusRequests,
// consumed on a later Layout call regardless of which frame arms it.
func TryFocusFindQuery(r *goxgio.Renderer, fs *FindState) {
	if !fs.focusPending {
		return
	}
	if r.Focus("find-query") {
		fs.focusPending = false
	}
}

// HandleFindPanelKeys processes find-query's own real keyboard
// shortcuts (task #107 Phase 57) -- Enter/Shift+Enter (next/prev
// match), Escape (close), and Alt+C/Alt+W/Alt+R (toggle Match Case/
// Whole Word/Regex) -- mirroring wireFindReplace's own query.OnKeyDown
// switch (editor/findreplace.go) exactly.
//
// Must be called *before* this frame's own RenderFindPanel/r.Layout
// call for find-query (cmd/native/main.go's own pre-layout Wire*
// block, same as every other Wire* call there): gioui.org/
// widget.Editor's own internal Update registers its own overlapping
// key.Filters for Enter/Shift+Enter over the identical focus tag (see
// gioui.org/widget/editor.go's own processEvents), and Gio's event
// queue is destructively consumed -- whichever caller's own gtx.Event
// call reads a given queued key.Event first in a frame gets it, and no
// other caller's later call in that same frame ever sees it again.
// Calling this first claims Enter/Escape/Alt+C/W/R before Editor's own
// Update ever gets a chance to (and silently drop the raw key.Event on
// the floor, since this editor never sets Submit -- SubmitEvent also
// carries no Shift-modifier information, which Shift+Enter needs to
// distinguish "next" from "prev", so Submit wouldn't have been enough
// on its own even ignoring ordering). Ordinary typing (key.EditEvent)
// is a completely different event type these filters never match, so
// normal text entry into find-query is unaffected.
//
// A no-op until find-query has been laid out at least once -- the same
// "must already be in r.editors" constraint TryFocusFindQuery's own
// doc comment describes -- so, like focus-on-open, real keyboard
// shortcuts take effect starting the frame after FindPanel first
// becomes visible, not the very same one.
func HandleFindPanelKeys(gtx layout.Context, r *goxgio.Renderer, doc *DocState, fs *FindState, onClose func()) {
	tag, ok := r.EditorTag("find-query")
	if !ok {
		return
	}
	filters := []event.Filter{
		key.Filter{Focus: tag, Name: key.NameReturn, Optional: key.ModShift},
		key.Filter{Focus: tag, Name: key.NameEnter, Optional: key.ModShift},
		key.Filter{Focus: tag, Name: key.NameEscape},
		key.Filter{Focus: tag, Name: "C", Required: key.ModAlt},
		key.Filter{Focus: tag, Name: "W", Required: key.ModAlt},
		key.Filter{Focus: tag, Name: "R", Required: key.ModAlt},
	}
	for {
		e, ok := gtx.Event(filters...)
		if !ok {
			break
		}
		ke, ok := e.(key.Event)
		if !ok || ke.State != key.Press {
			continue
		}
		switch ke.Name {
		case key.NameReturn, key.NameEnter:
			if ke.Modifiers.Contain(key.ModShift) {
				fs.Prev(doc.Doc)
			} else {
				fs.Next(doc.Doc)
			}
		case key.NameEscape:
			fs.Close()
			onClose()
		case "C":
			fs.MatchCase = !fs.MatchCase
			fs.Recompute(doc.Doc)
			fs.GotoCurrent(doc.Doc)
		case "W":
			fs.WholeWord = !fs.WholeWord
			fs.Recompute(doc.Doc)
			fs.GotoCurrent(doc.Doc)
		case "R":
			fs.Regex = !fs.Regex
			if fs.Regex {
				fs.WholeWord = false
			}
			fs.Recompute(doc.Doc)
			fs.GotoCurrent(doc.Doc)
		}
	}
}

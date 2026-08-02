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
// paints correctly with zero new canvas code. What's deliberately out
// of scope instead: editor/findreplace.go's own drawFindHighlights (the
// amber/orange multi-match highlight layer painting every match at
// once, not just the current one -- native shows only the current
// match, via the ordinary selection highlight); the query field's own
// keyboard shortcuts (Enter/Shift+Enter/Escape/Alt+C/Alt+W/Alt+R, wired
// via query.OnKeyDown on the real web -- native has no established
// per-widget OnKeyDown equivalent yet, so navigation/close/toggling
// here is button-click-only); and focus-on-open (openFindPanel's own
// ed.element("find-query").Focus() -- goxgio.Renderer.Focus requires
// the target widget to already exist in r.editors, which it doesn't on
// the very same frame a panel first becomes visible, so this would
// need a new cross-frame deferred-focus mechanism this phase doesn't
// build). Also unlike the real toggleFindRegex, this doesn't disable
// the Whole Word button while Regex is active -- it still forces
// WholeWord off when Regex turns on (so a stale true doesn't leak into
// the next FindAll call), it just doesn't stop a user from clicking
// Whole Word back on while Regex stays active; goxgio has no
// established "disabled control" rendering yet to hang that on.
package native

import (
	"strconv"
	"strings"

	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/OnDesign/editor/ui"
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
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
		fs.Matches = nil
		fs.Current = -1
		fs.ScopeSelection = false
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
// case the document changed since it was last open, then goto" order,
// minus the Focus() call openFindPanel also makes (see this file's own
// package doc comment for why that's out of scope here).
func WireToolbarFindButton(r *goxgio.Renderer, doc *DocState, fs *FindState, onOpen func()) {
	r.On("toolbar-find", "click", func(gox.Event) {
		fs.Recompute(doc.Doc)
		fs.GotoCurrent(doc.Doc)
		onOpen()
	})
}

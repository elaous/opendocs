// prompt.go is native's own counterpart to editor/prompt.go's real
// in-app modal fallback (#prompt-modal, ui/promptpanel.gox) -- the
// single generic text-prompt dialog several real features share
// (design.go's own Explode tool, comment.go's own Edit comment,
// documentmanager.go's own tag editor, and others; native currently
// only wires the first two, see design.go/commentspanel.go's own
// callers). editor/prompt.go's own tryNativePrompt half (a real
// window.prompt() call) has no native equivalent at all -- there's no
// browser here -- so every native caller always takes the modal path,
// unconditionally, the same way editor/prompt.go's own modal path
// behaves once tryNativePrompt already failed (e.g. under Electron,
// task #237).
//
// Unlike every other real panel this package mounts, ui.PromptPanel()
// itself carries no dynamic content of its own to inject via
// SetValue/replaceChildByID at open time except its own heading text
// (its single <input id="prompt-input"> already gets a fresh default
// value the same way MarginsPanel's own four fields do) -- so
// PromptPanelNode below follows HistoryPanelNode's own
// replaceChildByID pattern for exactly one node, the heading's own
// text, rather than SetValue (which only ever pushes into an
// already-existing widget.Editor, not a plain material.Label/h3).
package native

import (
	"gioui.org/layout"
	"gioui.org/widget/material"

	"github.com/elaous/OnDesign/editor/ui"
	"github.com/elaous/gojiberry/gox"
	"github.com/elaous/gojiberry/goxgio"
)

// PromptState is the one real prompt modal's own current session --
// there is only ever one open at a time (OpenPrompt's own guard below
// mirrors promptText's own "second call while one is already showing
// is a silent no-op" rule exactly), so a single *PromptState (owned by
// cmd/native/main.go's own run(), the same way FindState/MarginsState
// already are) is enough.
type PromptState struct {
	Title    string
	Value    string
	visible  bool
	onSubmit func(value string, ok bool)
}

// Visible reports whether the prompt modal should be shown this frame.
func (ps *PromptState) Visible() bool {
	return ps.visible
}

// OpenPrompt mirrors promptText's own real shape: shows title as the
// modal's own heading, seeds its input with defaultValue (via
// goxgio.Renderer.SetValue, the same "push a fresh value into an
// already-or-not-yet-laid-out widget" mechanism OpenMarginsPanel
// already establishes), and arranges for onSubmit to be called exactly
// once -- with (typed value, true) on OK/Enter, or ("", false) on
// Cancel/Escape/the panel's own close button -- once the user responds.
// A no-op while a prompt is already open, the same "don't steal the
// modal out from under whichever caller opened it first" reasoning
// promptText's own doc comment gives.
func OpenPrompt(r *goxgio.Renderer, ps *PromptState, title, defaultValue string, onSubmit func(value string, ok bool)) {
	if ps.visible {
		return
	}
	ps.Title = title
	ps.Value = defaultValue
	ps.visible = true
	ps.onSubmit = onSubmit
	r.SetValue("prompt-input", defaultValue)
}

// PromptPanelNode returns ui.PromptPanel()'s own real tree with its
// "prompt-heading" node's own text replaced by ps.Title -- everything
// else (the close button, the input, the Cancel/OK buttons) untouched.
func PromptPanelNode(ps *PromptState) gox.Node {
	return replaceChildByID(ui.PromptPanel(), "prompt-heading", []gox.Node{gox.Text(ps.Title)})
}

// RenderPromptPanel lays out PromptPanelNode(ps) via r.
func RenderPromptPanel(gtx layout.Context, th *material.Theme, r *goxgio.Renderer, ps *PromptState) layout.Dimensions {
	return r.Layout(gtx, th, PromptPanelNode(ps))
}

// WirePromptPanel wires the real prompt-input/prompt-cancel/prompt-ok/
// prompt-close ids -- Escape isn't handled here (this package has no
// existing global-key-while-a-panel-is-open dispatch to hang it off of
// yet; every other native panel's own real Close button already covers
// the equivalent "back out without committing" affordance).
func WirePromptPanel(r *goxgio.Renderer, ps *PromptState) {
	r.On("prompt-input", "change", func(e gox.Event) {
		ps.Value = gox.EventValue[string](e)
	})
	r.On("prompt-cancel", "click", func(gox.Event) { promptRespond(ps, "", false) })
	r.On("prompt-close", "click", func(gox.Event) { promptRespond(ps, "", false) })
	r.On("prompt-ok", "click", func(gox.Event) { promptRespond(ps, ps.Value, true) })
}

// promptRespond delivers exactly one (value, ok) to ps's own current
// onSubmit, then resets ps -- called from at most one of
// WirePromptPanel's own three handlers per real prompt session, since
// ps.visible is false (and every id below is unmounted, per
// cmd/native/main.go's own "only render the prompt panel while
// ps.Visible()" gate) the moment the first one fires.
func promptRespond(ps *PromptState, value string, ok bool) {
	if !ps.visible {
		return
	}
	cb := ps.onSubmit
	ps.visible = false
	ps.onSubmit = nil
	ps.Title = ""
	ps.Value = ""
	if cb != nil {
		cb(value, ok)
	}
}

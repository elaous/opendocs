//go:build js && wasm

package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
)

// confirmAction replaces every browser.Window().Confirm(message) call
// site directly, the same way promptText (prompt.go, task #237)
// already replaced every browser.Window().Prompt() call site:
// window.confirm() isn't implemented under Electron's Chromium either
// (task #175's desktop build), so this tries the real thing first
// (tryNativeConfirm, below) and only falls back to an in-app modal
// (#confirm-modal, ui/confirmpanel.gox) when that call itself panics.
// Callers never see the difference: onConfirm is called at most once,
// only if the user actually confirmed -- a Cancel/×/Escape/backdrop
// dismissal (native or modal alike) simply never calls it, the same
// "no callback at all on cancel" shape every existing
// browser.Window().Confirm() call site's own `if !...Confirm(...) {
// return }` guard already assumed.
//
// confirmLabel is the confirm button's own label (e.g. "Delete",
// "Restore") -- there's no one-size-fits-all "OK" here, since a
// confirm dialog this app shows is always for one specific action,
// never a generic yes/no. danger tags that action as destructive
// (Delete a document/version/signature): the confirm button renders
// with app.css's own --danger styling instead of --accent, the same
// visual cue style-editor-delete's own id-suffix-matched styling
// already gives the Style Editor's own Delete button.
func (ed *editor) confirmAction(title, message, confirmLabel string, danger bool, onConfirm func()) {
	if ed.tryNativeConfirm(message, onConfirm) {
		return
	}
	// Only one confirm dialog open at a time, mirroring promptText's
	// own guard and for the same reason: a second call while one is
	// already showing would otherwise silently steal
	// ed.confirmOnConfirm out from under the first caller.
	if ed.confirmOnConfirm != nil {
		return
	}
	ed.confirmOnConfirm = onConfirm
	ed.element("confirm-heading").SetTextContent(title)
	ed.element("confirm-message").SetTextContent(message)
	okBtn := ed.element("confirm-ok")
	okBtn.SetTextContent(confirmLabel)
	if danger {
		okBtn.ClassListAdd("danger")
	} else {
		okBtn.ClassListRemove("danger")
	}
	ed.element("confirm-modal").ClassListRemove("hidden")
	okBtn.Focus()
}

// tryNativeConfirm calls the real window.confirm() and, on a
// confirmed (true) result, calls onConfirm and reports true -- an
// unconfirmed (false) result also reports true (handled, nothing more
// to do) but never calls onConfirm, matching every original
// browser.Window().Confirm() call site's own early-return-on-false
// shape. Reports false -- without calling onConfirm either way --
// only when the call itself panics, leaving confirmAction's in-app-
// modal fallback to handle it; see tryNativePrompt's own doc comment
// (prompt.go) for why a thrown JS exception surfaces as a Go panic
// here at all.
func (ed *editor) tryNativeConfirm(message string, onConfirm func()) (handled bool) {
	defer func() {
		if recover() != nil {
			handled = false
		}
	}()
	if browser.Window().Confirm(message) {
		onConfirm()
	}
	return true
}

// wireConfirmModal wires #confirm-modal's own Confirm/Cancel/×/Enter/
// Escape controls -- called once from wire(), the same as every other
// panel's wireX method.
func (ed *editor) wireConfirmModal() {
	ed.on("confirm-ok", "click", ed.submitConfirmModal)
	ed.on("confirm-cancel", "click", ed.cancelConfirmModal)
	ed.on("confirm-close", "click", ed.cancelConfirmModal)
	ed.element("confirm-modal").OnKeyDown(func(e html.KeyEvent) {
		switch e.Key {
		case "Enter":
			e.PreventDefault()
			ed.submitConfirmModal()
		case "Escape":
			e.PreventDefault()
			ed.cancelConfirmModal()
		}
	})
}

func (ed *editor) submitConfirmModal() {
	ed.closeConfirmModal(true)
}

func (ed *editor) cancelConfirmModal() {
	ed.closeConfirmModal(false)
}

func (ed *editor) closeConfirmModal(confirmed bool) {
	ed.element("confirm-modal").ClassListAdd("hidden")
	onConfirm := ed.confirmOnConfirm
	ed.confirmOnConfirm = nil
	if confirmed && onConfirm != nil {
		onConfirm()
	}
}

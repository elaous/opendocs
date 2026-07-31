//go:build js && wasm

package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
)

// promptText replaces every browser.Window().Prompt(title,
// defaultValue) call site directly (task #237): window.prompt() isn't
// implemented under Electron's Chromium (task #175's desktop build
// throws "JavaScript error: prompt() is not supported" the instant any
// of them ran there, a fatal, uncaught panic that crashed the whole
// wasm program), but it works completely normally in every real
// browser, including under Playwright -- whose own e2e tests answer
// several of these very prompts via page.on('dialog', ...), which only
// ever fires for a *real* window.prompt() call. So this tries the real
// thing first (tryNativePrompt, below); only when that call itself
// panics -- Electron, specifically -- does it fall back to an in-app
// modal (#prompt-modal, ui/promptpanel.gox) instead. Callers never see
// the difference: onSubmit is always called with (value, true) once an
// answer exists (native or modal), or ("", false) only for the modal
// path's own Cancel/×/Escape -- native prompt()'s Cancel and an
// explicitly-blanked OK are indistinguishable from each other (always
// ""), the same ambiguity every caller here already treats as "no
// change" via its own `value == ""` check, regardless of ok.
func (ed *editor) promptText(title, defaultValue string, onSubmit func(value string, ok bool)) {
	if ed.tryNativePrompt(title, defaultValue, onSubmit) {
		return
	}
	// Only one prompt can be open at a time: a second call while one is
	// already showing is a silent no-op rather than stealing the modal
	// out from under whichever caller opened it first (ed.promptOnSubmit
	// would otherwise get overwritten, so the first prompt's own
	// OK/Enter would fire the second caller's callback instead of its
	// own). This matters now in a way the old, always-blocking
	// browser.Window().Prompt() never had to worry about: that call
	// blocked its own goroutine until dismissed, so a second click
	// genuinely couldn't land while one was showing -- the modal path
	// returns immediately after opening it, so callers reachable while
	// another prompt is already up (e.g. documentmanager.go's
	// editDocumentTags, on a background goroutine) need this guard
	// instead.
	if ed.promptOnSubmit != nil {
		return
	}
	ed.promptOnSubmit = onSubmit
	ed.element("prompt-heading").SetTextContent(title)
	ed.element("prompt-input").SetValue(defaultValue)
	ed.element("prompt-modal").ClassListRemove("hidden")
	ed.element("prompt-input").Focus()
}

// tryNativePrompt calls the real window.prompt() and, on success, hands
// its result straight to onSubmit and reports true -- promptText's own
// fast, common-case path, indistinguishable from every call site's old
// direct browser.Window().Prompt() call (down to Playwright's own
// dialog interception still working unmodified). Reports false --
// without ever calling onSubmit -- only when the call itself panics,
// leaving promptText's in-app-modal fallback to handle it: syscall/js
// turns a thrown JS exception from a Value.Call into a plain Go panic
// (documented behavior, not gojiberry-specific), so a deferred
// recover() here catches Electron's own "prompt() is not supported"
// before it reaches jsFuncOf's own event-handler call frame and takes
// down the whole program the way task #237's own report described.
func (ed *editor) tryNativePrompt(title, defaultValue string, onSubmit func(value string, ok bool)) (handled bool) {
	defer func() {
		if recover() != nil {
			handled = false
		}
	}()
	answer := browser.Window().Prompt(title, defaultValue)
	onSubmit(answer, true)
	return true
}

// wirePromptModal wires #prompt-modal's own OK/Cancel/×/Enter/Escape
// controls -- called once from wire(), the same as every other panel's
// wireX method.
func (ed *editor) wirePromptModal() {
	ed.on("prompt-ok", "click", ed.submitPromptModal)
	ed.on("prompt-cancel", "click", ed.cancelPromptModal)
	ed.on("prompt-close", "click", ed.cancelPromptModal)
	ed.element("prompt-input").OnKeyDown(func(e html.KeyEvent) {
		switch e.Key {
		case "Enter":
			e.PreventDefault()
			ed.submitPromptModal()
		case "Escape":
			e.PreventDefault()
			ed.cancelPromptModal()
		}
	})
}

func (ed *editor) submitPromptModal() {
	value := ed.element("prompt-input").GetValue()
	ed.closePromptModal(value, true)
}

func (ed *editor) cancelPromptModal() {
	ed.closePromptModal("", false)
}

func (ed *editor) closePromptModal(value string, ok bool) {
	ed.element("prompt-modal").ClassListAdd("hidden")
	onSubmit := ed.promptOnSubmit
	ed.promptOnSubmit = nil
	if onSubmit != nil {
		onSubmit(value, ok)
	}
}

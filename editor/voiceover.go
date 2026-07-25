//go:build js && wasm

// voiceover.go is task #116's own Read Aloud: a single toolbar toggle
// (#toolbar-readaloud) that speaks the current selection, or the whole
// document when nothing is selected, through a configured
// ed.config.VoiceBackendURL (gojiberry/voiceserver, task #116/#117's
// own shared backend infrastructure -- see editor/voice's doc comment
// for why a server is needed here at all). Reuses print.go's own
// Blob-then-object-URL shape for handing voice.Speak's WAV bytes to a
// real <audio> element (#voiceover-audio, ui/shell.gox) rather than
// anything fancier -- native playback already gives correct timing/
// buffering for free.
package editor

import (
	"syscall/js"

	"github.com/elaous/OnDesign/editor/voice"
	"github.com/elaous/gojiberry/domrt/browser"
)

// wireVoiceOver hooks up the toolbar toggle and the audio element's
// own "ended" event -- wired once here, not per-play, so repeated
// reads don't pile up duplicate listeners.
func (ed *editor) wireVoiceOver() {
	ed.on("toolbar-readaloud", "click", ed.toggleReadAloud)
	audio := ed.element("voiceover-audio")
	audio.AddEventListener("ended", jsFuncOf(func() {
		ed.voicePlaying = false
		ed.refreshVoiceOverUI()
	}))
}

// toggleReadAloud stops a playing utterance, or starts a new one:
// speaks the current selection if there is one, else the whole
// document from the top. A no-op (after an explanatory Alert) with no
// backend configured, or on an empty document -- there's nothing
// useful to read aloud either way.
func (ed *editor) toggleReadAloud() {
	if ed.voicePlaying {
		audio := ed.element("voiceover-audio")
		audio.Call("pause")
		ed.voicePlaying = false
		ed.refreshVoiceOverUI()
		return
	}

	if ed.config.VoiceBackendURL == "" {
		browser.Window().Alert("Configure a Voice backend URL in Settings first.")
		return
	}
	text := ed.doc.String()
	if lo, hi := ed.doc.Selection(); ed.doc.HasSelection() {
		text = ed.doc.TextRange(lo, hi)
	}
	if text == "" {
		return
	}

	if !ed.tryBeginAsync("voice-speak") {
		return
	}
	backend := ed.config.VoiceBackendURL
	go func() {
		defer ed.endAsync("voice-speak")
		wav, err := voice.Speak(backend, text)
		if err != nil {
			return
		}
		array := js.Global().Get("Uint8Array").New(len(wav))
		js.CopyBytesToJS(array, wav)
		blob := js.Global().Get("Blob").New([]any{array}, map[string]any{"type": "audio/wav"})
		url := browser.CreateObjectURL(browser.WrapFile(blob))

		audio := ed.element("voiceover-audio")
		audio.Set("src", url)
		// HTMLMediaElement.play() returns a Promise that rejects
		// (AbortError) if paused before it resolves -- a real
		// possibility here, since toggleReadAloud's own Stop path can
		// fire within the same event loop turn a fast click-click
		// produces. Attaching a no-op .catch keeps that expected,
		// already-handled case from surfacing as an unhandled promise
		// rejection (a real console error, not just test noise).
		audio.Call("play").Call("catch", jsFuncOf(func() {}))
		ed.voicePlaying = true
		ed.refreshVoiceOverUI()
	}()
}

// refreshVoiceOverUI swaps the toolbar button's own icon/tooltip/
// active state off ed.voicePlaying -- the same shape
// refreshViewModeUI (main.gox, task #133) uses for its own icon swap.
func (ed *editor) refreshVoiceOverUI() {
	btn := ed.element("toolbar-readaloud")
	icon := ed.element("toolbar-readaloud-icon")
	if ed.voicePlaying {
		btn.ClassListAdd("active")
		btn.SetAttribute("title", "Stop reading aloud")
		icon.SetTextContent("stop")
	} else {
		btn.ClassListRemove("active")
		btn.SetAttribute("title", "Read the document (or selection) aloud -- needs a configured Voice backend")
		icon.SetTextContent("record_voice_over")
	}
}

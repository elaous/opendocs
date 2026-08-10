//go:build js && wasm

// dictation.go is task #117's own Dictation: a single toolbar toggle
// (#toolbar-dictate) that records the microphone via a
// ScriptProcessorNode (not the newer AudioWorkletNode -- deliberately
// the simpler choice despite the deprecation, since it needs no
// separate JS module file to load, just an onaudioprocess callback
// bridged straight into Go the same way every other DOM event handler
// in this app already is), accumulates the raw PCM, and on Stop
// resamples/encodes it into a 16kHz WAV (model.ResamplePCM/
// model.EncodeWAV16, both pure and natively tested) for
// voice.Transcribe -- inserting whatever text comes back at the
// cursor, the same editor.doc.Insert every other text-insertion path
// in this app already uses. Shares its ed.config.VoiceBackendURL with
// voiceover.go (task #116); see gojiberry/voiceserver's own doc
// comment for why a server is needed here at all.
package editor

import (
	"syscall/js"

	"github.com/elaous/gojiberry/domrt"
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
	"github.com/elaous/opendocs/editor/voice"
)

// dictationBufferSize is the ScriptProcessorNode's own buffer size
// (in samples): a standard, widely-supported power of two, large
// enough that a fresh callback firing doesn't dominate the WASM
// runtime's own event-loop budget.
const dictationBufferSize = 4096

// wireDictation hooks up the toolbar toggle.
func (ed *editor) wireDictation() {
	ed.on("toolbar-dictate", "click", ed.toggleDictation)
}

// toggleDictation stops an in-progress recording (transcribing
// whatever was captured), or starts a new one. A no-op (after an
// explanatory Alert) with no backend configured.
func (ed *editor) toggleDictation() {
	if ed.dictating {
		ed.stopDictation()
		return
	}
	if ed.config.VoiceBackendURL == "" {
		browser.Window().Alert("Configure a Voice backend URL in Settings first.")
		return
	}
	ed.startDictation()
}

// startDictation asks for microphone access and, once granted, wires
// up the capture graph: source -> ScriptProcessorNode -> a muted
// GainNode -> destination. The GainNode (value 0) exists only so the
// processor node counts as part of a live audio graph reaching the
// destination -- a browser requirement for onaudioprocess to actually
// fire at all -- without also routing the raw microphone input back
// out to the speakers.
func (ed *editor) startDictation() {
	promise := js.Global().Get("navigator").Get("mediaDevices").Call("getUserMedia", map[string]any{"audio": true})
	go func() {
		stream, err := domrt.Await(promise)
		if err != nil {
			browser.Window().Alert("Couldn't access the microphone: " + err.Error())
			return
		}

		audioCtx := js.Global().Get("AudioContext").New()
		source := audioCtx.Call("createMediaStreamSource", stream)
		processor := audioCtx.Call("createScriptProcessor", dictationBufferSize, 1, 1)
		gain := audioCtx.Call("createGain")
		gain.Get("gain").Set("value", 0)

		ed.dictationSamples = nil
		ed.dictationSampleRate = audioCtx.Get("sampleRate").Int()
		ed.dictationStream = stream
		ed.dictationAudioCtx = audioCtx
		ed.dictationProcessor = processor
		ed.dictationOnAudioProcess = js.FuncOf(func(this js.Value, args []js.Value) any {
			channelData := args[0].Get("inputBuffer").Call("getChannelData", 0)
			n := channelData.Length()
			chunk := make([]float32, n)
			for i := 0; i < n; i++ {
				chunk[i] = float32(channelData.Index(i).Float())
			}
			ed.dictationSamples = append(ed.dictationSamples, chunk...)
			return nil
		})
		processor.Set("onaudioprocess", ed.dictationOnAudioProcess)
		source.Call("connect", processor)
		processor.Call("connect", gain)
		gain.Call("connect", audioCtx.Get("destination"))

		ed.dictating = true
		ed.refreshDictationUI()
	}()
}

// stopDictation tears the capture graph down, then (if anything was
// actually captured) resamples/encodes/transcribes it in the
// background, inserting the recognized text at the cursor on success.
func (ed *editor) stopDictation() {
	ed.dictating = false
	ed.dictationProcessor.Set("onaudioprocess", js.Null())
	if !ed.dictationOnAudioProcess.IsUndefined() {
		ed.dictationOnAudioProcess.Release()
		ed.dictationOnAudioProcess = js.Func{}
	}
	ed.dictationAudioCtx.Call("close")
	tracks := ed.dictationStream.Call("getTracks")
	for i := 0; i < tracks.Length(); i++ {
		tracks.Index(i).Call("stop")
	}

	samples := ed.dictationSamples
	sampleRate := ed.dictationSampleRate
	ed.dictationSamples = nil
	ed.refreshDictationUI()

	if len(samples) == 0 {
		return
	}
	if !ed.tryBeginAsync("dictation-transcribe") {
		return
	}
	backend := ed.config.VoiceBackendURL
	go func() {
		defer ed.endAsync("dictation-transcribe")
		wav := model.EncodeWAV16(model.ResamplePCM(samples, sampleRate, 16000), 16000)
		text, err := voice.Transcribe(backend, wav)
		if err != nil || text == "" {
			return
		}
		ed.doc.Insert(text)
		ed.redraw()
		ed.save()
	}()
}

// refreshDictationUI swaps the toolbar button's own icon/tooltip/
// active state off ed.dictating -- the same shape refreshVoiceOverUI
// (voiceover.go)/refreshViewModeUI (main.gox) use for their own icon
// swaps.
func (ed *editor) refreshDictationUI() {
	btn := ed.element("toolbar-dictate")
	icon := ed.element("toolbar-dictate-icon")
	if ed.dictating {
		btn.ClassListAdd("active")
		btn.SetAttribute("title", "Stop dictation")
		icon.SetTextContent("stop")
	} else {
		btn.ClassListRemove("active")
		btn.SetAttribute("title", "Dictate -- speech to text (needs a configured Voice backend)")
		icon.SetTextContent("mic")
	}
}

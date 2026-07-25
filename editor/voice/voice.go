//go:build js && wasm

// Package voice is task #116/#117's own thin fetch wrapper around a
// gojiberry/voiceserver deployment -- the same "OnDesign defines its
// own simple contract, a small standalone gojiberry server hides the
// real tool behind it" shape editor/translate takes for DeepL, kept as
// a single flat wasm-only file (like translate, not split into a pure
// half the way editor/grammarllm is) since there's no meaningfully
// complex parsing here to unit test independent of the network call --
// just a JSON request and a couple of response shapes. See
// gojiberry/voiceserver's own doc comment for why a server is needed
// here at all (unlike task #160's Ollama, which speaks HTTP itself,
// neither Piper nor whisper.cpp does).
package voice

import (
	"encoding/json"
	"fmt"
	"strings"
	"syscall/js"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
)

// fetchTimeout bounds the wait on the voiceserver backend -- generous,
// like grammarllm's own, since Speak/Transcribe each exec a real local
// subprocess (Piper/whisper.cpp) whose own runtime scales with the
// text/audio length, not a typical API round trip. See docs/ROADMAP.md's
// own "Timeout/cancellation for third-party backend fetches" entry for
// why an unbounded wait here can wedge the caller's own
// tryBeginAsync-guarded goroutine forever against a backend that hangs
// rather than erroring.
const fetchTimeout = 90 * time.Second

type speakRequest struct {
	Text string `json:"text"`
}

// Speak POSTs text to backend's own /speak endpoint and returns the
// spoken result as WAV bytes -- ready to hand straight to
// voiceover.go's own <audio> playback via a Blob/object URL, the same
// pattern print.go already uses for a generated PDF. Blocks on a real
// JS Promise (browser.FetchOpts) -- callers must run this from its own
// goroutine, never directly inside a DOM event callback, the same
// deadlock rule every other blocking network call in this app follows.
func Speak(backend, text string) ([]byte, error) {
	body, err := json.Marshal(speakRequest{Text: text})
	if err != nil {
		return nil, err
	}
	resp, err := browser.FetchOpts(strings.TrimSuffix(backend, "/")+"/speak", browser.FetchOptions{
		Method:  "POST",
		Body:    string(body),
		Headers: map[string]string{"Content-Type": "application/json"},
		Timeout: fetchTimeout,
	})
	if err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, fmt.Errorf("voice backend returned status %d from /speak", resp.Status)
	}
	return resp.Bytes()
}

type transcribeResponse struct {
	Text string `json:"text"`
}

// Transcribe POSTs a 16kHz mono WAV clip (dictation.go's own
// model.ResamplePCM + model.EncodeWAV16 output) to backend's own
// /transcribe endpoint as a multipart "audio" file field, and returns
// the recognized text.
func Transcribe(backend string, wav []byte) (string, error) {
	array := jsUint8ArrayFrom(wav)
	blob := jsNewBlob(array, "audio/wav")
	form := browser.NewFormData()
	form.AppendFile("audio", browser.WrapFile(blob), "clip.wav")

	resp, err := browser.FetchOpts(strings.TrimSuffix(backend, "/")+"/transcribe", browser.FetchOptions{
		Method:    "POST",
		BodyValue: form.Value,
		Timeout:   fetchTimeout,
	})
	if err != nil {
		return "", err
	}
	if !resp.OK {
		return "", fmt.Errorf("voice backend returned status %d from /transcribe", resp.Status)
	}
	var out transcribeResponse
	if err := resp.JSON(&out); err != nil {
		return "", err
	}
	return out.Text, nil
}

// jsUint8ArrayFrom/jsNewBlob build the JS Uint8Array/Blob Transcribe
// needs to upload wav as a multipart file field -- the same
// CopyBytesToJS-then-Blob.New shape print.go's own printDocument
// already uses to open a generated PDF as a blob: URL.
func jsUint8ArrayFrom(data []byte) js.Value {
	array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(array, data)
	return array
}

func jsNewBlob(array js.Value, mimeType string) js.Value {
	return js.Global().Get("Blob").New([]any{array}, map[string]any{"type": mimeType})
}

//go:build js && wasm

// jsblob.go is the one shared spot for a shape that used to be
// duplicated byte-for-byte across export.go (downloadFile/
// downloadBinaryFile), print.go (printDocument), plugin.go (loading a
// plugin's own Worker script), and voiceover.go (toggleReadAloud's
// own Speak flow): copy raw bytes into a JS Uint8Array, then wrap
// that (or a plain string) in a Blob of some MIME type -- found via a
// real inventory of every raw js.Global()/syscall-js call site in
// this package, not just a hunch (see docs/ROADMAP.md's own entry).
// editor/voice's own jsUint8ArrayFrom/jsNewBlob mirror this same
// shape too, but stay local there -- a separate package can't reach
// this file's own unexported funcs, and the two are small/self-
// contained enough that a third shared location wasn't worth the
// extra indirection just to dedupe two lines across a package
// boundary.
package editor

import "syscall/js"

// jsUint8ArrayFromBytes copies data into a fresh JS Uint8Array --
// js.CopyBytesToJS's own two-step dance (allocate a right-sized typed
// array, then copy into it), needed anywhere this app hands raw bytes
// to a browser API that wants one (a download Blob, an upload's own
// multipart body, ...).
func jsUint8ArrayFromBytes(data []byte) js.Value {
	array := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(array, data)
	return array
}

// jsNewBlob wraps content -- a jsUint8ArrayFromBytes result, or a
// plain Go string for already-valid-UTF-8 content -- in a JS Blob of
// the given MIME type. The browser-only Blob constructor has no
// domrt/html typed wrapper (see export.go's own downloadFile doc
// comment), so this stays a raw js.Global() call.
func jsNewBlob(content any, mimeType string) js.Value {
	return js.Global().Get("Blob").New([]any{content}, map[string]any{"type": mimeType})
}

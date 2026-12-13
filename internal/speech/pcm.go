// Package speech is the Speech tab: phrases to record for a personal collection of one's own speech, and
// dictation through a recogniser the person names or the whisper add-on. The browser parts are built for
// js/wasm only; this file holds what runs anywhere.
package speech

import "math"

func putFloat32(b []byte, f float32) {
	u := math.Float32bits(f)
	b[0], b[1], b[2], b[3] = byte(u), byte(u>>8), byte(u>>16), byte(u>>24)
}

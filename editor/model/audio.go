package model

import (
	"encoding/binary"
	"math"
)

// ResamplePCM linearly resamples mono float32 PCM from fromRate to
// toRate -- task #117's own dictation capture records at whatever
// sample rate the browser's AudioContext happens to pick (commonly
// 44100/48000Hz, not configurable across every browser), but the
// voiceserver's own whisper.cpp-backed /transcribe expects a 16kHz
// WAV, so this runs client-side, once, on the full recorded clip
// right before EncodeWAV16 below -- pure enough (no browser API
// involved) to unit test the resampling math on its own, independent
// of a real microphone or WASM runtime.
//
// Linear interpolation, not a proper sinc/windowed-sum resampler:
// dictation audio only needs to stay intelligible to a speech
// recognizer, not audiophile-faithful, and the simpler math is easy to
// verify by hand. fromRate/toRate <= 0 or an empty samples slice
// returns samples unchanged.
func ResamplePCM(samples []float32, fromRate, toRate int) []float32 {
	if fromRate <= 0 || toRate <= 0 || fromRate == toRate || len(samples) == 0 {
		return samples
	}
	ratio := float64(fromRate) / float64(toRate)
	outLen := int(float64(len(samples)) / ratio)
	if outLen < 1 {
		outLen = 1
	}
	out := make([]float32, outLen)
	for i := range out {
		srcPos := float64(i) * ratio
		i0 := int(srcPos)
		if i0 >= len(samples)-1 {
			out[i] = samples[len(samples)-1]
			continue
		}
		frac := srcPos - float64(i0)
		out[i] = samples[i0] + float32(frac)*(samples[i0+1]-samples[i0])
	}
	return out
}

// EncodeWAV16 encodes mono float32 PCM (each sample expected in
// [-1, 1], the range Web Audio's own AudioBuffer/onaudioprocess
// already delivers) as a standard 16-bit PCM WAV file -- the format
// voiceserver's own execWhisper (gojiberry/voiceserver/server.go)
// feeds straight to whisper.cpp's CLI, and the format
// SpeechSynthesisUtterance-adjacent tools generally expect. Out-of-
// range samples are clamped rather than wrapped, so a hot input
// doesn't produce audible aliasing artifacts.
func EncodeWAV16(samples []float32, sampleRate int) []byte {
	const bitsPerSample = 16
	const numChannels = 1
	byteRate := sampleRate * numChannels * bitsPerSample / 8
	blockAlign := numChannels * bitsPerSample / 8
	dataSize := len(samples) * 2

	buf := make([]byte, 44+dataSize)
	copy(buf[0:4], "RIFF")
	binary.LittleEndian.PutUint32(buf[4:8], uint32(36+dataSize))
	copy(buf[8:12], "WAVE")
	copy(buf[12:16], "fmt ")
	binary.LittleEndian.PutUint32(buf[16:20], 16) // fmt chunk size
	binary.LittleEndian.PutUint16(buf[20:22], 1)  // PCM
	binary.LittleEndian.PutUint16(buf[22:24], numChannels)
	binary.LittleEndian.PutUint32(buf[24:28], uint32(sampleRate))
	binary.LittleEndian.PutUint32(buf[28:32], uint32(byteRate))
	binary.LittleEndian.PutUint16(buf[32:34], uint16(blockAlign))
	binary.LittleEndian.PutUint16(buf[34:36], bitsPerSample)
	copy(buf[36:40], "data")
	binary.LittleEndian.PutUint32(buf[40:44], uint32(dataSize))

	for i, s := range samples {
		s = float32(math.Max(-1, math.Min(1, float64(s))))
		v := int16(s * 32767)
		binary.LittleEndian.PutUint16(buf[44+i*2:46+i*2], uint16(v))
	}
	return buf
}

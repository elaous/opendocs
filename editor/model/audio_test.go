package model

import (
	"encoding/binary"
	"testing"
)

func TestResamplePCMSameRateReturnsUnchanged(t *testing.T) {
	in := []float32{0.1, 0.2, 0.3}
	out := ResamplePCM(in, 16000, 16000)
	if len(out) != len(in) {
		t.Fatalf("expected same-rate resample to be a no-op, got len %d", len(out))
	}
	for i := range in {
		if out[i] != in[i] {
			t.Errorf("index %d: expected %v, got %v", i, in[i], out[i])
		}
	}
}

func TestResamplePCMDownsamplesToExpectedLength(t *testing.T) {
	in := make([]float32, 48000) // 1 second at 48kHz
	out := ResamplePCM(in, 48000, 16000)
	if out == nil || len(out) != 16000 {
		t.Fatalf("expected 1 second at 16kHz (16000 samples), got %d", len(out))
	}
}

func TestResamplePCMInterpolatesBetweenSamples(t *testing.T) {
	// 4 samples at 8kHz -> 2 samples at 4kHz: halving the rate should
	// land squarely on the input's own even-indexed samples.
	in := []float32{0, 1, 0, -1}
	out := ResamplePCM(in, 8000, 4000)
	if len(out) != 2 {
		t.Fatalf("expected 2 output samples, got %d", len(out))
	}
	if out[0] != 0 {
		t.Errorf("expected out[0] == in[0] == 0, got %v", out[0])
	}
	if out[1] != 0 {
		t.Errorf("expected out[1] == in[2] == 0, got %v", out[1])
	}
}

func TestResamplePCMHandlesEmptyAndInvalidRates(t *testing.T) {
	if out := ResamplePCM(nil, 48000, 16000); out != nil {
		t.Errorf("expected nil in, nil out, got %v", out)
	}
	in := []float32{0.1, 0.2}
	if out := ResamplePCM(in, 0, 16000); len(out) != len(in) {
		t.Errorf("expected a zero fromRate to be a no-op, got %v", out)
	}
	if out := ResamplePCM(in, 48000, 0); len(out) != len(in) {
		t.Errorf("expected a zero toRate to be a no-op, got %v", out)
	}
}

func TestEncodeWAV16WritesAValidRIFFHeader(t *testing.T) {
	samples := []float32{0, 0.5, -0.5, 1, -1}
	wav := EncodeWAV16(samples, 16000)

	if len(wav) != 44+len(samples)*2 {
		t.Fatalf("expected a 44-byte header plus 2 bytes/sample, got %d bytes for %d samples", len(wav), len(samples))
	}
	if string(wav[0:4]) != "RIFF" {
		t.Errorf(`expected "RIFF" magic, got %q`, wav[0:4])
	}
	if string(wav[8:12]) != "WAVE" {
		t.Errorf(`expected "WAVE" magic, got %q`, wav[8:12])
	}
	if string(wav[12:16]) != "fmt " {
		t.Errorf(`expected "fmt " chunk id, got %q`, wav[12:16])
	}
	if string(wav[36:40]) != "data" {
		t.Errorf(`expected "data" chunk id, got %q`, wav[36:40])
	}
	if got := binary.LittleEndian.Uint16(wav[22:24]); got != 1 {
		t.Errorf("expected 1 channel (mono), got %d", got)
	}
	if got := binary.LittleEndian.Uint32(wav[24:28]); got != 16000 {
		t.Errorf("expected sample rate 16000, got %d", got)
	}
	if got := binary.LittleEndian.Uint16(wav[34:36]); got != 16 {
		t.Errorf("expected 16 bits per sample, got %d", got)
	}
	if got := binary.LittleEndian.Uint32(wav[40:44]); got != uint32(len(samples)*2) {
		t.Errorf("expected data chunk size %d, got %d", len(samples)*2, got)
	}
}

func TestEncodeWAV16RoundTripsSampleValues(t *testing.T) {
	samples := []float32{0, 0.5, -0.5}
	wav := EncodeWAV16(samples, 16000)
	decoded := decodeWAV16PCM(t, wav)
	if len(decoded) != len(samples) {
		t.Fatalf("expected %d decoded samples, got %d", len(samples), len(decoded))
	}
	for i, want := range samples {
		got := decoded[i]
		diff := got - want
		if diff < 0 {
			diff = -diff
		}
		if diff > 0.001 {
			t.Errorf("index %d: expected ~%v, got %v (16-bit quantization tolerance exceeded)", i, want, got)
		}
	}
}

func TestEncodeWAV16ClampsOutOfRangeSamples(t *testing.T) {
	wav := EncodeWAV16([]float32{2.0, -2.0}, 16000)
	decoded := decodeWAV16PCM(t, wav)
	if decoded[0] < 0.99 {
		t.Errorf("expected an over-range +2.0 sample clamped to ~1.0, got %v", decoded[0])
	}
	if decoded[1] > -0.99 {
		t.Errorf("expected an under-range -2.0 sample clamped to ~-1.0, got %v", decoded[1])
	}
}

// decodeWAV16PCM reads a WAV file EncodeWAV16 produced back into
// float32 samples in [-1, 1] -- a private test-only inverse, since
// nothing outside this test file needs to decode a WAV OpenDocs itself
// only ever writes, never reads.
func decodeWAV16PCM(t *testing.T, wav []byte) []float32 {
	t.Helper()
	if len(wav) < 44 {
		t.Fatalf("WAV too short to have a header: %d bytes", len(wav))
	}
	dataSize := binary.LittleEndian.Uint32(wav[40:44])
	data := wav[44 : 44+int(dataSize)]
	out := make([]float32, len(data)/2)
	for i := range out {
		v := int16(binary.LittleEndian.Uint16(data[i*2 : i*2+2]))
		out[i] = float32(v) / 32767
	}
	return out
}

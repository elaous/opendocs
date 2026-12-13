package speech

import (
	"encoding/binary"
	"math"
	"testing"
)

func TestPutFloat32IsLittleEndian(t *testing.T) {
	for _, f := range []float32{0, 1, -1, 0.5, -0.25, math.MaxFloat32, math.SmallestNonzeroFloat32} {
		b := make([]byte, 4)
		putFloat32(b, f)
		if got := math.Float32frombits(binary.LittleEndian.Uint32(b)); got != f {
			t.Errorf("putFloat32(%v) read back %v", f, got)
		}
	}
}

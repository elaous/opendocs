package readaloud

import (
	"slices"
	"testing"
)

func TestUTF16IndexCountsSurrogatePairs(t *testing.T) {
	got := utf16Index("a😀b")
	if want := []int{0, 1, 3}; !slices.Equal(got, want) {
		t.Fatalf("utf16Index = %v, want %v", got, want)
	}
}

func TestRuneIndexAtFindsTheRuneHoldingAUnit(t *testing.T) {
	units := utf16Index("a😀b")
	for unit, want := range map[int]int{0: 0, 1: 1, 2: 1, 3: 2, 99: 2} {
		if got := runeIndexAt(units, unit); got != want {
			t.Errorf("runeIndexAt(%d) = %d, want %d", unit, got, want)
		}
	}
	if runeIndexAt(nil, 5) != 0 {
		t.Error("no runes must give 0")
	}
}

func TestOnOff(t *testing.T) {
	if onOff(true, "net") != "net" || onOff(false, "net") != "" {
		t.Fatal("onOff must give the value only when on")
	}
}

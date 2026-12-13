// Package readaloud is the reader: reading the document aloud with the voices of the device, downloaded voices
// or a hosted reader, and the Reader voices tab. The browser parts are built for js/wasm only; this file holds
// what runs anywhere.
package readaloud

// utf16Index lists, for each rune of s, the index of its first UTF-16 unit: the engine counts characters that way.
func utf16Index(s string) []int {
	var at []int
	n := 0
	for _, r := range s {
		at = append(at, n)
		if r >= 0x10000 {
			n += 2
		} else {
			n++
		}
	}
	return at
}

// runeIndexAt is the index of the rune that holds UTF-16 unit u (the last rune if u is past the text).
func runeIndexAt(units []int, u int) int {
	for i := len(units) - 1; i >= 0; i-- {
		if units[i] <= u {
			return i
		}
	}
	return 0
}

func onOff(on bool, v string) string {
	if on {
		return v
	}
	return ""
}

//go:build !(js && wasm)

package localstore

import "testing"

func TestSetThenGet(t *testing.T) {
	Set("k", "v")
	if got := Get("k"); got != "v" {
		t.Fatalf("Get = %q", got)
	}
}

func TestMissingKeyIsEmpty(t *testing.T) {
	if got := Get("never-set"); got != "" {
		t.Fatalf("Get = %q", got)
	}
}

func TestSetEmptyRemovesTheKey(t *testing.T) {
	Set("gone", "x")
	Set("gone", "")
	if got := Get("gone"); got != "" {
		t.Fatalf("Get after removal = %q", got)
	}
}

func TestSetOverwrites(t *testing.T) {
	Set("o", "a")
	Set("o", "b")
	if got := Get("o"); got != "b" {
		t.Fatalf("Get = %q", got)
	}
}

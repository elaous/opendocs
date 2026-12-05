//go:build !(js && wasm)

package filesworker

import "testing"

func TestCallFilesRefusesOutsideTheBrowser(t *testing.T) {
	out, err := CallFiles("export", "pdf", []byte("x"))
	if err == nil {
		t.Fatal("CallFiles returned no error outside the browser")
	}
	if out != nil {
		t.Fatalf("out = %q, want nil", out)
	}
}

//go:build !(js && wasm)

package filesworker

import "errors"

// CallFiles is the request to the file worker, which only exists in the browser.
func CallFiles(op, format string, in []byte) ([]byte, error) {
	return nil, errors.New("the file worker runs in the browser")
}

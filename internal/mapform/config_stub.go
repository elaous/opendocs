//go:build !(js && wasm)

package mapform

// Config is the geocoder and tile addresses; natively it is always the public servers.
func Config() (string, string) { return "", "" }

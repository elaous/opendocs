//go:build !(js && wasm)

// Package localstore reads and writes the browser's localStorage; natively it is an in-memory map.
package localstore

import "sync"

var (
	mu   sync.Mutex
	data = map[string]string{}
)

// Get is the value kept under key, or "" when there is none.
func Get(key string) string {
	mu.Lock()
	defer mu.Unlock()
	return data[key]
}

// Set keeps val under key; an empty val removes the key.
func Set(key, val string) {
	mu.Lock()
	defer mu.Unlock()
	if val == "" {
		delete(data, key)
		return
	}
	data[key] = val
}

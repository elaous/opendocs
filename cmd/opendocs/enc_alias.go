//go:build js && wasm

package main

import "github.com/elaous/opendocs/internal/enc"

type shownError = enc.ShownError

var (
	errHandled = enc.ErrHandled
	tErr       = enc.Explain
)

//go:build js && wasm

package main

import "github.com/elaous/opendocs/internal/uikit"

var (
	T         = uikit.T
	Tn        = uikit.Tn
	btn       = uikit.Button
	textarea  = uikit.Textarea
	para      = uikit.Para
	lineInput = uikit.LineInput
	selectOf  = uikit.SelectOf
	when      = uikit.When
)

//go:build js && wasm

package main

type addonsUI struct{ deps addonsDeps }

type addonsDeps struct {
	Announce func(string)
	SetTab   func(string)
}

func newAddonsUI(deps addonsDeps) *addonsUI { return &addonsUI{deps: deps} }

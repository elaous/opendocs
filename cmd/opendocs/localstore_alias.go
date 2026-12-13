//go:build js && wasm

package main

import "github.com/elaous/opendocs/internal/localstore"

var (
	lsGet = localstore.Get
	lsSet = localstore.Set
)

type idbVault = localstore.IDBVault

var deviceSecret = localstore.DeviceSecret

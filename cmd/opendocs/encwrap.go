//go:build js && wasm

package main

import "github.com/elaous/xango"

func (u *ui) encPanel() xango.Node { return u.enc.Panel() }

func (u *ui) watchEncConfig() { u.enc.WatchConfig() }

func (u *ui) encPeopleOrNone() xango.Node { return u.enc.PeopleOrNone() }

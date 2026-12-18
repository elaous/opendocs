//go:build js && wasm

package main

import "github.com/elaous/xango"

func (eu *encUI) encPanel() xango.Node { return eu.enc.Panel() }

func (eu *encUI) watchEncConfig() { eu.enc.WatchConfig() }

func (eu *encUI) encPeopleOrNone() xango.Node { return eu.enc.PeopleOrNone() }

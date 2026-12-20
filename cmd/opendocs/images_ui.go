//go:build js && wasm

package main

import (
	"time"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/opendocs/internal/canvasdoc"
	"github.com/elaous/xango"
)

type imagesUI struct {
	deps imagesDeps

	legend  bool // a numbered legend is started on each picture inserted
	msg     string
	focus   bool // the first undescribed picture takes the focus
	focusAt time.Time
	draftBy map[int]string // who made a draft: "describe" for the add-on, absent for the colours and shape
	draft   map[int]string // the draft descriptions made on this device, by picture (imagehint)
	find    imageFind      // the "find a picture online" form of the Pictures tab
	media   mediaForm      // the clip being typed in the Pictures tab and the caption drafts
	closed  int            // bumped by reset: a result that started earlier is dropped
	mapHolder
}

func (iu *imagesUI) reset() {
	iu.closed++
	iu.msg, iu.draft, iu.draftBy = "", nil, nil
	iu.find, iu.media = imageFind{}, mediaForm{}
	diagramReset()
}

type imagesSectionsFunc func(state *canvasdoc.State, flow func() *canvas.TextFlow, redraw, renderUI func()) []xango.Node

type imagesDeps struct {
	Announce         func(string)
	Claim            func(key, what string, renderUI func()) bool
	SetTab           func(string)
	ElementsSections imagesSectionsFunc
	DiagramSection   imagesSectionsFunc
}

func newImagesUI(deps imagesDeps) *imagesUI { return &imagesUI{deps: deps} }

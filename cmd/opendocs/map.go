//go:build js && wasm && (experimental || exp_map)

package main

import (
	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/opendocs/internal/canvasdoc"
	"github.com/elaous/opendocs/internal/mapform"
	"github.com/elaous/xango"
)

// The map part of the Pictures tab is the internal/mapform package; it is built in only with exp_map or experimental.

type mapHolder struct{ mapUI mapform.Form }

func (iu *imagesUI) mapSection(state *canvasdoc.State, flow func() *canvas.TextFlow, redraw, renderUI func()) []xango.Node {
	return iu.mapUI.Section(mapform.Host{State: state, Flow: flow, Redraw: redraw, RenderUI: renderUI, InsertBytes: iu.insertBytes})
}

//go:build js && wasm

package editor

import (
	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/domrt/html"
)

// layoutDocument is a thin wrapper over model.LayoutDocument (task
// #107, Phase 16) -- the real measuring/flowing algorithm moved there
// so it's portable (no js/wasm build tag), since it never actually
// depended on anything wasm-only beyond SetFont/MeasureTextWidth,
// model.TextMeasurer's own two methods. ctx's static type here is
// still html.Canvas2D (gojiberry's real, wasm-only Context2D
// interface, needed everywhere else ed.ctx is used) but it satisfies
// TextMeasurer structurally, so this line is the only change every
// existing call site (indexmarks.go, main.gox, toc.go) needed -- none
// of them, since they still call this same unexported name with the
// same signature.
func layoutDocument(ctx html.Canvas2D, d *model.Document) *model.Layout {
	return model.LayoutDocument(ctx, d)
}

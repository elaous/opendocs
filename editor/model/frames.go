// frames.go implements multi-column layout's phase 2: breaking a
// column into multiple stacked-but-linked text frames a layout
// designer can independently move/resize/reshape (InDesign's linked-
// text-frame model), rather than every column's geometry always being
// purely computed from page/column-count math. See layout.go's
// layoutDocument for how a frame chain replaces a column's single
// computed rect once one exists, and main.gox's Design-mode handlers
// for the actual drag/resize/explode interactions that create one.
//
// Known scope limitation: a frame override is keyed by (page, column
// index), not by which specific multi-column *region* on that page it
// belongs to (see blocks.go's BlockMeta.ColumnCount doc comment for
// what a "region" is). A page mixing two regions that each have their
// own "column 0" -- an advanced, rare combination of both phase-1 and
// phase-2 features on the same page -- would have both regions share
// one override. Phase 1's own per-block column count has no such
// caveat; this is specific to layering explicit frame overrides on
// top of it.
package model

import "sort"

// Frame is one rectangular region of a text-flow chain, in the same
// absolute document coordinate space charLayout.Y already uses (not
// page-relative) -- what a column becomes once explicitly
// repositioned/resized/split in Design mode, replacing the purely
// page-geometry-computed rect (columnLeft/columnContentWidth/pageTop/
// pageContentBottom) for that column.
type Frame struct {
	X, Y, W, H float64
}

// FrameKey identifies one page's occurrence of a column -- the
// granularity a Ctrl-held Design-mode edit scopes an override to (see
// document.PageFrames's own doc comment).
type FrameKey struct {
	Page, Column int
}

// framesForColumn returns the explicit frame chain in effect for
// column col on page page, or nil if neither a page-specific override
// (PageFrames) nor a column-wide template (ColumnFrames) has ever been
// set -- callers fall back to defaultFrame/effectiveFrames for the
// synthesized single-rect geometry every column starts out with.
// PageFrames takes precedence: a one-off per-page exception should
// win over the column's own general template.
func (d *Document) framesForColumn(page, col int) []Frame {
	if fr, ok := d.PageFrames[FrameKey{Page: page, Column: col}]; ok {
		return fr
	}
	if fr, ok := d.ColumnFrames[col]; ok {
		return fr
	}
	return nil
}

// SetFramesForColumn writes chain as col's frame chain: to PageFrames,
// scoped to just page, when scopeToPage is true (a Ctrl-held Design-
// mode edit), or to ColumnFrames -- applying to every page using this
// column index -- otherwise (the default: dragging/resizing/exploding
// a column without Ctrl reshapes it consistently everywhere it
// appears, the same way editing a paragraph style changes every
// paragraph using it, not just one). Lazily allocates whichever map is
// needed, since a document that's never used Design mode has neither.
func (d *Document) SetFramesForColumn(page, col int, chain []Frame, scopeToPage bool) {
	if scopeToPage {
		if d.PageFrames == nil {
			d.PageFrames = make(map[FrameKey][]Frame)
		}
		d.PageFrames[FrameKey{Page: page, Column: col}] = chain
		return
	}
	if d.ColumnFrames == nil {
		d.ColumnFrames = make(map[int][]Frame)
	}
	d.ColumnFrames[col] = chain
}

// defaultFrame returns the single computed rect column col on page
// occupies before Design mode ever touches it, given cols columns
// (with gap of whitespace between each -- task #136's own
// EffectiveColumnGap/ColumnGapsByLine resolved value, not a bare
// constant) are currently in effect there -- the same geometry
// columnLeft/columnContentWidth/pageTop/pageContentBottom already
// described separately, packaged as one Frame so layoutDocument/
// rendering/hit-testing can treat "no override yet" and "an explicit
// chain" identically once effectiveFrames wraps it. weights is task
// #136's own asymmetric-column resolved value (EffectiveColumnWidths/
// ColumnWidthsByLine); nil (or a length mismatch with cols) falls back
// to ColumnWidthAt/ColumnLeftAt's own plain even split.
func (d *Document) defaultFrame(page, col, cols int, gap float64, weights []float64) Frame {
	top := d.PageTop(page) + d.EffectiveMarginTop()
	return Frame{
		X: d.ColumnLeftAt(cols, col, gap, weights),
		Y: top,
		W: d.ColumnWidthAt(cols, col, gap, weights),
		H: d.PageContentBottom(page) - top,
	}
}

// EffectiveFrames returns col's frame chain on page (an explicit
// override if Design mode has ever set one, else a single synthesized
// default spanning the whole column) -- always at least one Frame,
// never nil, so callers never need their own separate "no override
// yet" fallback branch.
func (d *Document) EffectiveFrames(page, col, cols int, gap float64, weights []float64) []Frame {
	if fr := d.framesForColumn(page, col); fr != nil {
		return fr
	}
	return []Frame{d.defaultFrame(page, col, cols, gap, weights)}
}

// ClampFrameChainTop clips every frame in frames to start no higher
// than top, dropping any frame that lies entirely above it. This is
// how a column-count region that begins partway down a page (see
// layout.go's region-transition handling) keeps its *later* columns
// from starting at the page's own top: a column's frame chain spans
// the full page by default, but on the specific page a region starts
// on, everything above the region's own first row still belongs to the
// *previous* region's rows -- without this clip, a two-column region
// following a one-column intro would lay its second column's text
// right on top of the intro's full-width lines. Always returns at
// least one frame (a degenerate 1px-tall one at top if the whole chain
// was above it), matching effectiveFrames' own ">= 1 Frame" guarantee
// so layout's advanceRow never has to handle an empty chain.
func ClampFrameChainTop(frames []Frame, top float64) []Frame {
	out := make([]Frame, 0, len(frames))
	for _, f := range frames {
		bottom := f.Y + f.H
		if bottom <= top {
			continue // entirely above the region -- unusable for its text
		}
		if f.Y < top {
			f.H = bottom - top
			f.Y = top
		}
		out = append(out, f)
	}
	if len(out) == 0 {
		last := frames[len(frames)-1]
		out = append(out, Frame{X: last.X, Y: top, W: last.W, H: 1})
	}
	return out
}

// FrameHandle is which part of a frame the pointer is over in Design
// mode -- what determines both the hover cursor style and what a drag
// starting there actually does (see main.gox's designHitTest, the
// wasm-only counterpart to this pure enum: hit-testing itself needs
// live mouse/canvas state, but the handle type and the resize math
// that consumes it -- applyHandleDelta -- don't, so both stay
// natively testable here rather than living in main.gox).
type FrameHandle int

const (
	FrameHandleBody FrameHandle = iota
	FrameHandleEdgeTop
	FrameHandleEdgeBottom
	FrameHandleEdgeLeft
	FrameHandleEdgeRight
	FrameHandleCornerTL
	FrameHandleCornerTR
	FrameHandleCornerBL
	FrameHandleCornerBR
)

// minFrameSize is the smallest width/height a Design-mode resize/
// reshape drag will produce. Degenerate (zero, negative, or tiny)
// frames would break layoutDocument's own row-fitting math (a row can
// never fit within a non-positive height, and would immediately
// overflow into the next linked frame even at a few pixels) and
// aren't a meaningful text container anyway.
const minFrameSize = 24.0

// ApplyHandleDelta returns orig resized/moved by (dx, dy) according to
// which part of it a Design-mode drag grabbed: the whole frame
// (frameHandleBody, position only), one edge (the opposite edge stays
// fixed), or one corner (both adjoining edges move at once, the same
// as dragging them separately). Width/height are clamped to
// minFrameSize -- when a resize would shrink past it, the far edge
// that's supposed to stay fixed is honored (the near edge simply stops
// retreating) rather than the frame silently collapsing or inverting.
func ApplyHandleDelta(orig Frame, handle FrameHandle, dx, dy float64) Frame {
	f := orig
	if handle == FrameHandleBody {
		f.X += dx
		f.Y += dy
		return f
	}

	left := handle == FrameHandleEdgeLeft || handle == FrameHandleCornerTL || handle == FrameHandleCornerBL
	right := handle == FrameHandleEdgeRight || handle == FrameHandleCornerTR || handle == FrameHandleCornerBR
	top := handle == FrameHandleEdgeTop || handle == FrameHandleCornerTL || handle == FrameHandleCornerTR
	bottom := handle == FrameHandleEdgeBottom || handle == FrameHandleCornerBL || handle == FrameHandleCornerBR

	if left {
		origRight := orig.X + orig.W
		f.X = orig.X + dx
		f.W = origRight - f.X
		if f.W < minFrameSize {
			f.W = minFrameSize
			f.X = origRight - minFrameSize
		}
	}
	if right {
		f.W = orig.W + dx
		if f.W < minFrameSize {
			f.W = minFrameSize
		}
	}
	if top {
		origBottom := orig.Y + orig.H
		f.Y = orig.Y + dy
		f.H = origBottom - f.Y
		if f.H < minFrameSize {
			f.H = minFrameSize
			f.Y = origBottom - minFrameSize
		}
	}
	if bottom {
		f.H = orig.H + dy
		if f.H < minFrameSize {
			f.H = minFrameSize
		}
	}
	return f
}

// FrameInstance is one column's occurrence on one page, discovered by
// walking the document's actual laid-out content (see (*editor).
// visibleFrameInstances in main.gox, js/wasm-only, and native's own
// plain-build frameInstances in native/render_document.go, task #107
// Phase 44) -- Cols is however many columns were in effect for
// whatever block(s) landed in this column, needed to synthesize a
// default Frame (via defaultFrame) when Frames has never been
// explicitly overridden. No longer needs its own //nolint:unused (see
// ../.golangci.yml's own doc comment on why one was needed at all):
// native's own reference to this type is visible to a standard,
// non-wasm lint pass, unlike main.gox's own wasm-only one.
type FrameInstance struct {
	Page, Column, Cols int
	Frames             []Frame
}

// serializedColumnFrame/serializedPageFrame are marshalDocument/
// unmarshalDocument's wire format for document.ColumnFrames/PageFrames
// -- a struct map key (frameKey) isn't valid JSON, so each map's
// entries round-trip as a plain slice of (key fields, chain) records
// instead of the map itself.
type serializedColumnFrame struct {
	Column int     `json:"column"`
	Frames []Frame `json:"frames"`
}

type serializedPageFrame struct {
	Page   int     `json:"page"`
	Column int     `json:"column"`
	Frames []Frame `json:"frames"`
}

// serializeColumnFrames/serializePageFrames convert document's maps to
// their wire-format slices, sorted by key so marshalDocument's output
// is deterministic (map iteration order isn't) -- nil in, nil out, so
// a document that's never used Design mode doesn't grow an empty
// "columnFrames":[] in every save.
func serializeColumnFrames(m map[int][]Frame) []serializedColumnFrame {
	if len(m) == 0 {
		return nil
	}
	out := make([]serializedColumnFrame, 0, len(m))
	for col, frames := range m {
		out = append(out, serializedColumnFrame{Column: col, Frames: frames})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Column < out[j].Column })
	return out
}

func serializePageFrames(m map[FrameKey][]Frame) []serializedPageFrame {
	if len(m) == 0 {
		return nil
	}
	out := make([]serializedPageFrame, 0, len(m))
	for key, frames := range m {
		out = append(out, serializedPageFrame{Page: key.Page, Column: key.Column, Frames: frames})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Page != out[j].Page {
			return out[i].Page < out[j].Page
		}
		return out[i].Column < out[j].Column
	})
	return out
}

// deserializeColumnFrames/deserializePageFrames are
// serializeColumnFrames/serializePageFrames's inverse, rebuilding
// document's maps from unmarshalDocument's decoded slices. Both return
// nil for an empty slice (rather than an allocated-but-empty map),
// matching a document that's never used Design mode.
func deserializeColumnFrames(s []serializedColumnFrame) map[int][]Frame {
	if len(s) == 0 {
		return nil
	}
	m := make(map[int][]Frame, len(s))
	for _, e := range s {
		m[e.Column] = e.Frames
	}
	return m
}

func deserializePageFrames(s []serializedPageFrame) map[FrameKey][]Frame {
	if len(s) == 0 {
		return nil
	}
	m := make(map[FrameKey][]Frame, len(s))
	for _, e := range s {
		m[FrameKey{Page: e.Page, Column: e.Column}] = e.Frames
	}
	return m
}

// tagmodel.go is task #83's own pure logic -- a general tag system on
// both documents and blocks, with no js/wasm build tag, the same
// "pure logic gets a plain native unit test" split commentmodel.go/
// backgroundmodel.go already establish. A document carries a *set* of
// free-text tags (document.Tags, AddDocumentTag/RemoveDocumentTag/
// SetDocumentTags below) -- consumed by the document manager's own
// tag filter (documentmanagermodel.go's filterDocumentSummariesByTag),
// the concrete "future document manager filter" docs/ROADMAP.md's own
// Page/document structure entry named this feature would build. A
// block carries at most one tag (BlockMeta.Tag, SetBlockTag/
// clearBlockTag/blockTagAt below), the same singular-per-block footing
// StyleName/Alignment already take, not a set the way a document's
// own tags are -- there's no UI need here for a paragraph to carry
// several tags at once.
//
// Deliberately not attempted here: resolving a *page's* own tag from
// its blocks' tags, the piece task #82's own "background image by
// page tag" mode is still waiting on (see backgroundmodel.go's own
// doc comment) -- pages are a derived, layout-computed concept with
// no natural "this page's tag" query yet, and building that
// resolution logic without a real consumer (the by-tag background
// mode itself) would be speculative infrastructure, not this task's
// own job. See docs/ROADMAP.md's own Tag system entry.
package editor

import "strings"

// NormalizeTag trims a tag's own leading/trailing whitespace -- the
// one normalization step every tag (document- or block-level) gets;
// tags are otherwise stored exactly as typed, case and all, so every
// match/filter in this file is a plain exact-string comparison.
func NormalizeTag(tag string) string {
	return strings.TrimSpace(tag)
}

// AddDocumentTag appends tag to d.Tags, deduplicated (exact match
// after normalizeTag) and skipped entirely for an empty/whitespace-
// only tag.
func (d *document) AddDocumentTag(tag string) {
	tag = NormalizeTag(tag)
	if tag == "" {
		return
	}
	for _, t := range d.Tags {
		if t == tag {
			return
		}
	}
	d.Tags = append(d.Tags, tag)
}

// RemoveDocumentTag removes tag from d.Tags if present -- a no-op for
// a tag that isn't there.
func (d *document) RemoveDocumentTag(tag string) {
	tag = NormalizeTag(tag)
	for i, t := range d.Tags {
		if t == tag {
			d.Tags = append(d.Tags[:i], d.Tags[i+1:]...)
			return
		}
	}
}

// SetDocumentTags replaces d.Tags wholesale, parsed from a comma-
// separated string -- the document manager's own "Edit Tags…" prompt
// (documentmanager.go) reads a single text field, not a list widget,
// so this is what turns "Work, 2026, Draft" into
// ["Work", "2026", "Draft"]: each part trimmed (normalizeTag), empty
// parts dropped, and duplicates (after trimming) collapsed to their
// first occurrence.
func (d *document) SetDocumentTags(commaSeparated string) {
	var tags []string
	for _, part := range strings.Split(commaSeparated, ",") {
		t := NormalizeTag(part)
		if t == "" {
			continue
		}
		dup := false
		for _, existing := range tags {
			if existing == t {
				dup = true
				break
			}
		}
		if !dup {
			tags = append(tags, t)
		}
	}
	d.Tags = tags
}

// SetBlockTag tags every block the current selection spans
// (spannedBlocks -- the same block-set SetBlockStyle/SetBlockAlignment
// resolve) with tag, trimmed; an empty tag clears it across that same
// span.
func (d *document) SetBlockTag(tag string) {
	tag = NormalizeTag(tag)
	first, last := d.spannedBlocks()
	for li := first; li <= last; li++ {
		d.Blocks[li].Tag = tag
	}
}

// ClearBlockTag clears block index li's own tag directly, independent
// of the current selection -- the canvas context menu's own "Clear
// Tag" item (canvascontextmenu.go) targets whichever block the
// right-click actually landed on, which may not be the block(s)
// SetBlockTag's selection-driven span would resolve to. A no-op for
// li out of range.
func (d *document) ClearBlockTag(li int) {
	if li < 0 || li >= len(d.Blocks) {
		return
	}
	d.Blocks[li].Tag = ""
}

// BlockTagAt returns block index li's own tag ("" if none, or li is
// out of range) -- the toolbar Tag button's own "what's already
// there" prefill, and the canvas context menu's own "does this block
// have a tag to clear" check.
func (d *document) BlockTagAt(li int) string {
	if li < 0 || li >= len(d.Blocks) {
		return ""
	}
	return d.Blocks[li].Tag
}

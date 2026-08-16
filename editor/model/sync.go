// sync.go bridges document's line-oriented buffer (document.go/
// blocks.go) to gojiberry/crdt's block-registry CRDT: each logical
// line becomes one crdt.Block, keyed by its own stable BlockMeta.ID,
// merged with the MergeCharCRDT strategy so concurrent edits to
// different parts of the same line's text both survive instead of one
// clobbering the other. main.gox drives this on a timer, opt-in via
// the page's own ?sync= URL query param -- see its own doc comment
// for the transport half (POST/GET against gojiberry/syncserver).
//
// Known, deliberate limitation: crdt.Block.Content is a plain string
// with no concept of per-character formatting, so Bold/Italic survive
// a sync round-trip only for lines a remote edit never touches --
// pushLocalChanges/pullRemoteChanges below only rebuild a line's chars
// from plain Content when that line's merged Content or Kind actually
// changed, precisely to keep this loss as narrow as possible (every
// untouched line keeps its exact formatted chars). Extending
// crdt.Block itself to carry formatting would fix this properly, but
// is out of scope for wiring up the engine that already exists.
package model

import (
	"github.com/elaous/gojiberry/buffer"
	"github.com/elaous/gojiberry/crdt"
)

// DocSync is one document's link to a shared crdt.Doc. Not
// concurrency-safe on its own -- same expectation as document itself,
// single-goroutine access (main.gox's WASM event loop).
type DocSync struct {
	crdtDoc *crdt.Doc
	// lastSeen tracks what was last Put for each block ID, so
	// pushLocalChanges only calls Put for lines that actually changed
	// since the previous call instead of resending every line's
	// content on every tick.
	lastSeen map[string]blockSnapshot
}

// blockSnapshot is the part of a line's state pushLocalChanges diffs
// against to decide whether it changed. Order is the line's current
// index -- see pushLocalChanges's doc comment for why recomputing it
// every push (rather than a real gap-preserving fractional index) is
// an accepted simplification here, not an oversight.
type blockSnapshot struct {
	Content string
	Kind    BlockKind
	Order   float64
}

// NewDocSync creates a docSync for replica -- pass the same replica
// identity the document itself uses (document.replica), so a synced
// document's block IDs and its crdt.Doc's Lamport-clock identity agree
// on who's who.
func NewDocSync(replica string) *DocSync {
	return &DocSync{
		crdtDoc:  crdt.NewDocWithStrategy(replica, crdt.MergeCharCRDT),
		lastSeen: make(map[string]blockSnapshot),
	}
}

// PushLocalChanges diffs d's current logical lines against what was
// last pushed, calling crdtDoc.Put for any line whose Content or Kind
// changed and crdt.Doc.Delete for any line that no longer exists,
// then returns the resulting Ops (already drained from crdtDoc's
// outbox) ready to send over the network -- nil if nothing changed
// since the last call.
//
// Order is simply each line's current position index, recomputed on
// every push rather than preserved via crdt.OrderBetween: correct
// (every replica still converges), but means inserting or removing a
// line renumbers every line after it, which looks like an Order change
// -- and therefore a Put -- for all of them, not just the one that
// actually moved. A real deployment editing very large documents over
// a metered connection would want gap-preserving fractional reordering
// instead; accepted as out of scope for this integration, the same way
// diffRunes' O(n*m) cost is accepted for gojiberry's Doc.Put itself.
func (s *DocSync) PushLocalChanges(d *Document) []crdt.Op {
	lines := d.LogicalLines()
	seenIDs := make(map[string]bool, len(lines))
	for i, l := range lines {
		meta := d.Blocks[i]
		content := d.TextRange(l.Start, l.End)
		_, alreadyKnown := s.lastSeen[meta.ID]
		if len(lines) == 1 && content == "" && meta.Kind == BlockParagraph && !alreadyKnown {
			// A brand-new (or freshly-onboarded) document's sole
			// placeholder line carries no real content worth
			// registering yet -- if it were, two independently-created
			// blank documents merging for the first time would each
			// contribute their own permanently-blank line instead of
			// cleanly converging on whichever side actually has
			// content. Once this line has been registered at least
			// once (alreadyKnown), clearing it back to empty pushes
			// normally like any other change, correctly relaying the
			// deletion -- this only suppresses a placeholder that was
			// never real to begin with.
			continue
		}
		seenIDs[meta.ID] = true
		snap := blockSnapshot{Content: content, Kind: meta.Kind, Order: float64(i)}
		if prev, ok := s.lastSeen[meta.ID]; ok && prev == snap {
			continue
		}
		s.crdtDoc.Put(crdt.Block{ID: meta.ID, Kind: meta.Kind.String(), Content: snap.Content, Order: snap.Order})
		s.lastSeen[meta.ID] = snap
	}
	for id := range s.lastSeen {
		if !seenIDs[id] {
			s.crdtDoc.Delete(id)
			delete(s.lastSeen, id)
		}
	}
	return s.crdtDoc.Drain()
}

// cursorAnchor is a live cursor's position expressed as "this line,
// this column" rather than a raw absolute character offset -- the
// form pullRemoteChanges rebases from, since a remote edit can insert,
// delete, or reorder whole lines, which would silently invalidate a
// stale absolute offset even for a cursor on a line nothing actually
// touched.
type cursorAnchor struct {
	id        string // the line's BlockMeta.ID at snapshot time
	col       int    // offset within that line
	lineIndex int    // that line's index at snapshot time, for the deleted-line fallback
}

// PullRemoteChanges applies ops received from a peer/relay into
// crdtDoc, then rewrites d's buffer and Blocks to match crdtDoc's own
// merged, ordered state -- but only for lines whose merged Content or
// Kind actually differs from what d already shows, preserving every
// untouched line's exact (possibly Bold/Italic-formatted) characters
// rather than flattening the whole document to plain text on every
// pull (see this file's own doc comment on the formatting trade-off).
// Every block ID this replica already knew about also keeps its own
// prior BlockMeta fields beyond Kind (StyleName, ColumnCount, a table
// cell's own TableRow/TableCol/etc., ImageSrc, ...) rather than being
// reset to a bare zero value, for the same reason: crdt.Block never
// carried them to begin with, so there's nothing to overwrite them
// *with* except what was already there. A genuinely new block ID
// (never seen locally, arriving fresh from a peer) has no local
// metadata to fall back on and starts from a bare {ID,Kind} value --
// onboarding a brand-new replica is still lossy for these fields, only
// a later merge of an already-shared block is fixed. A no-op if ops is
// empty.
func (s *DocSync) PullRemoteChanges(d *Document, ops []crdt.Op) {
	if len(ops) == 0 {
		return
	}
	s.crdtDoc.Apply(ops...)
	merged := s.crdtDoc.Blocks() // ordered, non-deleted
	if len(merged) == 0 {
		return
	}

	// Snapshot every live cursor's (line ID, column, line index)
	// before rebuilding -- the position to rebase back from once the
	// new line layout is known.
	curLines := d.LogicalLines()
	anchorFor := func(pos int) cursorAnchor {
		li := LineContaining(curLines, pos)
		return cursorAnchor{id: d.Blocks[li].ID, col: pos - curLines[li].Start, lineIndex: li}
	}
	cursors := d.Cursors()
	posAnchors := make([]cursorAnchor, len(cursors))
	anchorAnchors := make([]cursorAnchor, len(cursors))
	for i, c := range cursors {
		posAnchors[i] = anchorFor(c.Pos)
		anchorAnchors[i] = anchorFor(c.Anchor)
	}

	curByID := make(map[string]int, len(curLines)) // ID -> index into d.Blocks/curLines
	for i := range curLines {
		curByID[d.Blocks[i].ID] = i
	}

	newBlocks := make([]BlockMeta, len(merged))
	lineStarts := make(map[string]int, len(merged))
	lineLens := make(map[string]int, len(merged))
	var newChars []Char
	for i, b := range merged {
		kind := parseBlockKind(b.Kind)

		// Every BlockMeta field beyond ID/Kind/Content/Order -- StyleName,
		// ColumnCount, a table cell's own TableRow/TableCol/TableRows/
		// TableCols/TableColWidths, ImageSrc, a comment's own CommentID,
		// ... -- has no representation in crdt.Block at all (this file's
		// own package doc comment), so there's no merged value to take
		// them from. A block whose ID already existed locally keeps its
		// own prior metadata verbatim rather than being reset to a bare
		// {ID,Kind} zero value: an untouched table, styled paragraph, or
		// image elsewhere in the document must not lose its own structure
		// just because *some* block anywhere in the document merged. Only
		// Kind is taken from the merged crdt.Block, since that field
		// genuinely is tracked and can legitimately have changed
		// remotely. A block ID that never existed locally arrived fresh
		// from a remote peer with no local metadata to preserve -- and
		// the peer's own extra fields were never transmitted either, the
		// same crdt.Block limitation -- so it still starts from a bare
		// zero value; propagating a table's/image's/styled block's own
		// metadata *to* other peers remains the pre-existing, documented
		// gap docs/ROADMAP.md's Tables/Images/Comments entries already
		// disclose.
		var meta BlockMeta
		if ci, ok := curByID[b.ID]; ok {
			meta = d.Blocks[ci]
			meta.Kind = kind
		} else {
			meta = BlockMeta{ID: b.ID, Kind: kind}
		}
		newBlocks[i] = meta

		var chars []Char
		if ci, ok := curByID[b.ID]; ok {
			l := curLines[ci]
			if d.TextRange(l.Start, l.End) == b.Content && d.Blocks[ci].Kind == kind {
				// Unchanged -- keep the existing chars (formatting
				// included) verbatim instead of flattening them.
				chars = d.buf.Slice(l.Start, l.End)
			}
		}
		if chars == nil {
			chars = make([]Char, 0, len(b.Content))
			for _, r := range b.Content {
				chars = append(chars, Char{Rune: r})
			}
		}

		lineStarts[b.ID] = len(newChars)
		lineLens[b.ID] = len(chars)
		newChars = append(newChars, chars...)
		if i < len(merged)-1 {
			newChars = append(newChars, Char{Rune: '\n'})
		}
	}

	d.buf = buffer.GapBuffer[Char]{}
	d.buf.InsertAt(0, newChars...)
	d.Blocks = newBlocks

	// Rebuild lastSeen from the merged state, not just what this
	// docSync itself has ever Put: otherwise a later pushLocalChanges
	// can't tell a line that arrived (or was deleted) purely via this
	// pull apart from a genuinely new local change, and would either
	// resend it needlessly or -- worse -- never notice it was deleted
	// and so never relay that deletion onward (see
	// TestPullRemoteChangesFallsBackWhenCursorsLineWasDeletedRemotely,
	// which caught exactly this before this map was rebuilt here).
	s.lastSeen = make(map[string]blockSnapshot, len(merged))
	for i, b := range merged {
		s.lastSeen[b.ID] = blockSnapshot{Content: b.Content, Kind: newBlocks[i].Kind, Order: b.Order}
	}

	resolve := func(a cursorAnchor) int {
		if start, ok := lineStarts[a.id]; ok {
			col := a.col
			if ln := lineLens[a.id]; col > ln {
				col = ln
			}
			if col < 0 {
				col = 0
			}
			return start + col
		}
		// This cursor's line was deleted by the remote edit -- fall
		// back to the start of whichever line now sits at the same
		// index (clamped), a "landed near where it was" default
		// rather than snapping to the very start of the document.
		li := a.lineIndex
		if li >= len(newBlocks) {
			li = len(newBlocks) - 1
		}
		if li < 0 {
			li = 0
		}
		return lineStarts[newBlocks[li].ID]
	}

	newCursors := make([]Cursor, len(cursors))
	for i := range cursors {
		newCursors[i] = Cursor{Pos: resolve(posAnchors[i]), Anchor: resolve(anchorAnchors[i])}
	}
	d.setCursors(newCursors)
}

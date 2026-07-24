// presence.go is task #92's own data-model half: a peer's live cursor
// position and display identity, broadcast/received through
// gojiberry/syncserver's ephemeral /presence relay (see that
// package's own doc comment for the transport) alongside the real
// document Ops sync.go already drives. Pure logic, no js/wasm
// dependency, wired into the actual sync tick by main.gox the same
// way sync.go's own DocSync is.
//
// A peer's position is a stable block ID plus an offset within it --
// the same "line ID, column" shape sync.go's own cursorAnchor already
// uses to survive a remote edit reordering/splitting lines -- rather
// than a raw absolute buffer offset, which a concurrent edit anywhere
// before that position would silently invalidate.
package model

import "hash/fnv"

// PresencePeer is one other replica's last-known cursor position and
// display identity. JSON field names match gojiberry/syncserver's own
// Presence type exactly, since this is marshaled straight into that
// relay's POST /presence body and unmarshaled straight from its own
// GET /presence response with no translation layer in between.
type PresencePeer struct {
	Replica string `json:"replica"`
	Name    string `json:"name"`
	Color   string `json:"color"`
	BlockID string `json:"blockId"`
	Col     int    `json:"col"`
}

// LocalPresence builds this replica's own PresencePeer from d's
// current primary cursor position -- the payload a sync tick POSTs to
// /presence every time it also pushes real document changes. name is
// the signed-in user's own display name (or a fallback like "You"/
// "Anonymous" -- this package has no opinion on which); color is
// normally PeerColorFor(replica) so every peer sees the same replica
// drawn in the same color on first sight, with no server-side
// coordination needed.
func LocalPresence(d *Document, replica, name, color string) PresencePeer {
	lines := d.LogicalLines()
	li := LineContaining(lines, d.Cursor)
	return PresencePeer{
		Replica: replica,
		Name:    name,
		Color:   color,
		BlockID: d.Blocks[li].ID,
		Col:     d.Cursor - lines[li].Start,
	}
}

// ResolvePeerCursor locates p's own last-broadcast position within d's
// *current* buffer, for drawing. The block it names may since have
// been edited (Col is clamped to the line's new length, the same
// graceful-degradation resolve in sync.go's own PullRemoteChanges
// gives a rebased cursor) or deleted entirely by a concurrent local or
// remote edit -- in which case ok is false and the caller should just
// skip drawing that peer this redraw rather than guess at a stale
// position.
func ResolvePeerCursor(d *Document, p PresencePeer) (pos int, ok bool) {
	lines := d.LogicalLines()
	for i, b := range d.Blocks {
		if b.ID != p.BlockID {
			continue
		}
		col := p.Col
		if ln := lines[i].End - lines[i].Start; col > ln {
			col = ln
		}
		if col < 0 {
			col = 0
		}
		return lines[i].Start + col, true
	}
	return 0, false
}

// peerColorPalette is every color PeerColorFor can hand out --
// deliberately a small, hand-picked, visually-distinct set (each a
// saturated, mid-lightness hue with good contrast against the
// canvas's own white background and black text) rather than hashing a
// replica string straight into an arbitrary hue, which can land two
// different replicas on two near-identical shades of the same color.
var peerColorPalette = []string{
	"#e11d48", // rose
	"#2563eb", // blue
	"#16a34a", // green
	"#d97706", // amber
	"#9333ea", // purple
	"#0891b2", // cyan
	"#db2777", // pink
	"#65a30d", // lime
}

// PeerColorFor deterministically derives one of peerColorPalette's own
// colors from replica -- the same replica always lands on the same
// color, on every peer's own browser, with no coordination through
// the sync relay at all, simply because every browser runs the same
// hash over the same string.
func PeerColorFor(replica string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(replica))
	return peerColorPalette[h.Sum32()%uint32(len(peerColorPalette))]
}

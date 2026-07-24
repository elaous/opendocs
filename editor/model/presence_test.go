package model

import "testing"

func TestLocalPresenceNamesTheCursorsOwnBlockAndColumn(t *testing.T) {
	d := NewDocumentWithReplica("a")
	d.Insert("hello\nworld")
	d.Cursor, d.Anchor = 8, 8 // "wo|rld" -- column 2 of the second block

	p := LocalPresence(d, "a", "Alice", "#e11d48")
	if p.Replica != "a" || p.Name != "Alice" || p.Color != "#e11d48" {
		t.Fatalf("LocalPresence() = %+v, want Replica/Name/Color passed through verbatim", p)
	}
	if p.BlockID != d.Blocks[1].ID {
		t.Fatalf("LocalPresence().BlockID = %q, want the second block's own ID %q", p.BlockID, d.Blocks[1].ID)
	}
	if p.Col != 2 {
		t.Fatalf("LocalPresence().Col = %d, want 2 ('wo|rld')", p.Col)
	}
}

func TestResolvePeerCursorFindsTheNamedBlock(t *testing.T) {
	d := NewDocumentWithReplica("a")
	d.Insert("hello\nworld")

	p := PresencePeer{Replica: "b", BlockID: d.Blocks[1].ID, Col: 3}
	pos, ok := ResolvePeerCursor(d, p)
	if !ok {
		t.Fatalf("ResolvePeerCursor() ok = false, want true for a block that still exists")
	}
	lines := d.LogicalLines()
	if want := lines[1].Start + 3; pos != want {
		t.Fatalf("ResolvePeerCursor() = %d, want %d (second block's own start + 3)", pos, want)
	}
}

func TestResolvePeerCursorClampsAnOutOfRangeColumn(t *testing.T) {
	d := NewDocumentWithReplica("a")
	d.Insert("hi\nworld")

	// The peer's own broadcast column (10) is now past "hi"'s own
	// 2-character length -- e.g. the local side deleted text after the
	// peer's snapshot but before this redraw -- clamp rather than
	// resolve to a position outside the line.
	p := PresencePeer{Replica: "b", BlockID: d.Blocks[0].ID, Col: 10}
	pos, ok := ResolvePeerCursor(d, p)
	if !ok {
		t.Fatalf("ResolvePeerCursor() ok = false, want true")
	}
	lines := d.LogicalLines()
	if pos != lines[0].End {
		t.Fatalf("ResolvePeerCursor() = %d, want %d (clamped to the line's own end)", pos, lines[0].End)
	}
}

func TestResolvePeerCursorReportsNotOKForADeletedBlock(t *testing.T) {
	d := NewDocumentWithReplica("a")
	d.Insert("hello")

	p := PresencePeer{Replica: "b", BlockID: "no-such-block", Col: 0}
	if _, ok := ResolvePeerCursor(d, p); ok {
		t.Fatalf("ResolvePeerCursor() ok = true for a block ID that isn't in the document, want false")
	}
}

func TestPeerColorForIsStableAndWithinThePalette(t *testing.T) {
	c1 := PeerColorFor("replica-a")
	c2 := PeerColorFor("replica-a")
	if c1 != c2 {
		t.Fatalf("PeerColorFor(%q) = %q then %q, want the same color both times", "replica-a", c1, c2)
	}

	found := false
	for _, c := range peerColorPalette {
		if c == c1 {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("PeerColorFor(%q) = %q, want a color from peerColorPalette", "replica-a", c1)
	}
}

func TestPeerColorForDiffersAcrossAtLeastSomeReplicas(t *testing.T) {
	// Not every pair of replica strings can differ (the palette is
	// finite, pigeonhole guarantees collisions eventually), but a
	// handful of very different replica IDs landing on the exact same
	// color every single time would indicate the hash isn't actually
	// being used.
	colors := map[string]bool{}
	for _, replica := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		colors[PeerColorFor(replica)] = true
	}
	if len(colors) < 2 {
		t.Fatalf("PeerColorFor across 8 distinct replicas produced only %d distinct color(s), want more than 1", len(colors))
	}
}

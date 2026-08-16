package model

import "testing"

// syncOnce exchanges each side's pending delta with the other,
// mirroring gojiberry/crdt's own doc_test.go helper of the same name:
// only what changed since the last call crosses the "wire".
func syncOnce(t *testing.T, aDoc *Document, aSync *DocSync, bDoc *Document, bSync *DocSync) {
	t.Helper()
	aOps := aSync.PushLocalChanges(aDoc)
	bOps := bSync.PushLocalChanges(bDoc)
	aSync.PullRemoteChanges(aDoc, bOps)
	bSync.PullRemoteChanges(bDoc, aOps)
}

func TestSyncConvergesDisjointEdits(t *testing.T) {
	a := NewDocumentWithReplica("a")
	aSync := NewDocSync("a")
	b := NewDocumentWithReplica("b")
	bSync := NewDocSync("b")

	a.Insert("hello from a")
	b.Insert("hello from b")

	syncOnce(t, a, aSync, b, bSync)

	if a.String() != b.String() {
		t.Fatalf("replicas diverged: a=%q b=%q", a.String(), b.String())
	}
	// Both lines should have survived -- disjoint edits to genuinely
	// different lines both persist, same as gojiberry/crdt's own
	// TestDisjointEditsConverge.
	if len(a.Blocks) != 2 || len(b.Blocks) != 2 {
		t.Fatalf("expected 2 surviving lines on both sides, got a=%d b=%d", len(a.Blocks), len(b.Blocks))
	}
}

func TestSyncConvergesConcurrentEditsToSameLine(t *testing.T) {
	// Seed a's document with one line and sync it to b first, so both
	// sides genuinely share the same BlockMeta.ID for that line --
	// exactly what two tabs opening the same document would do before
	// ever editing concurrently.
	a := NewDocumentWithReplica("a")
	aSync := NewDocSync("a")
	a.Insert("hello")

	b := NewDocumentWithReplica("b")
	bSync := NewDocSync("b")
	bSync.PullRemoteChanges(b, aSync.PushLocalChanges(a))

	if b.String() != "hello" {
		t.Fatalf("expected b to onboard %q, got %q", "hello", b.String())
	}
	if b.Blocks[0].ID != a.Blocks[0].ID {
		t.Fatalf("expected b's line to share a's block ID after onboarding, got a=%q b=%q", a.Blocks[0].ID, b.Blocks[0].ID)
	}

	// Now both sides edit the *same* line, concurrently, before ever
	// syncing again -- a real conflict, resolved by MergeCharCRDT
	// merging both edits rather than one clobbering the other (see
	// gojiberry/crdt's TestConcurrentEditSameBlockConvergesRegardlessOfOrder).
	a.Cursor, a.Anchor = a.Len(), a.Len()
	a.Insert(" there")
	b.Cursor, b.Anchor = 0, 0
	b.Insert("well ")

	syncOnce(t, a, aSync, b, bSync)

	if a.String() != b.String() {
		t.Fatalf("replicas diverged after concurrent same-line edits: a=%q b=%q", a.String(), b.String())
	}
	for _, want := range []string{"well", "hello", "there"} {
		if !containsSubstring(a.String(), want) {
			t.Errorf("merged text %q lost fragment %q", a.String(), want)
		}
	}
}

func containsSubstring(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// TestPullRemoteChangesPreservesFormattingOnUntouchedLines is the
// formatting-loss trade-off's own regression test: a remote edit to
// one line must never flatten a *different*, untouched line's
// Bold/Italic back to plain -- only a line whose merged Content/Kind
// actually changed gets rebuilt from crdt's plain-text Content.
func TestPullRemoteChangesPreservesFormattingOnUntouchedLines(t *testing.T) {
	a := NewDocumentWithReplica("a")
	aSync := NewDocSync("a")
	a.Insert("bold line")
	a.Cursor, a.Anchor = 0, a.Len()
	a.ToggleSelectionFormatAllCursors(FormatBold)
	a.Cursor, a.Anchor = a.Len(), a.Len()
	a.NewlineSmart()
	a.Insert("plain line")

	b := NewDocumentWithReplica("b")
	bSync := NewDocSync("b")
	bSync.PullRemoteChanges(b, aSync.PushLocalChanges(a))

	// b now edits only the second line; a pulls that single-line change.
	b.Cursor, b.Anchor = b.Len(), b.Len()
	b.Insert(" edited")
	aSync.PullRemoteChanges(a, bSync.PushLocalChanges(b))

	if got, want := a.String(), "bold line\nplain line edited"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	for i := 0; i < len("bold line"); i++ {
		if !a.FmtAt(i).Bold {
			t.Errorf("index %d: expected the untouched first line to keep its Bold formatting, got %+v", i, a.FmtAt(i))
		}
	}
}

// TestPullRemoteChangesPreservesBlockMetaOnUntouchedLines mirrors
// TestPullRemoteChangesPreservesFormattingOnUntouchedLines one level
// up the stack: a remote edit to one line must never reset a
// *different*, untouched line's own BlockMeta fields beyond what
// crdt.Block actually carries over the wire (StyleName here, standing
// in for TableRow/TableCol/ColumnCount/ImageSrc/CommentID/... -- see
// PullRemoteChanges's own doc comment) back to a bare zero value.
// Onboarding a brand-new peer for the first time is a genuinely
// different case -- there's no prior local metadata on that side to
// preserve, and the source peer's own extra fields were never
// transmitted either, so this test only exercises the case this fix
// actually covers: a's own already-established metadata surviving a
// later merge of an unrelated block, the same shape the Bold test above
// already covers for character formatting.
func TestPullRemoteChangesPreservesBlockMetaOnUntouchedLines(t *testing.T) {
	a := NewDocumentWithReplica("a")
	aSync := NewDocSync("a")
	a.Insert("styled line")
	a.Blocks[0].StyleName = "Heading 1"
	a.Cursor, a.Anchor = a.Len(), a.Len()
	a.NewlineSmart()
	a.Insert("plain line")

	b := NewDocumentWithReplica("b")
	bSync := NewDocSync("b")
	bSync.PullRemoteChanges(b, aSync.PushLocalChanges(a))

	// b now edits only the second line; a pulls that single-line change.
	b.Cursor, b.Anchor = b.Len(), b.Len()
	b.Insert(" edited")
	aSync.PullRemoteChanges(a, bSync.PushLocalChanges(b))

	if got, want := a.String(), "styled line\nplain line edited"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if got, want := a.Blocks[0].StyleName, "Heading 1"; got != want {
		t.Fatalf("expected the untouched first line to keep its own StyleName %q, got %q", want, got)
	}
}

// TestPullRemoteChangesRebasesCursorOnUnaffectedLine checks the (line
// ID, column) rebasing scheme: a's cursor sits on its second line;
// after pulling a remote edit that inserts a brand new line *between*
// a's two existing lines, the cursor must still point into the same
// line's same column, even though that line's numeric index shifted.
func TestPullRemoteChangesRebasesCursorOnUnaffectedLine(t *testing.T) {
	a := NewDocumentWithReplica("a")
	aSync := NewDocSync("a")
	a.Insert("line one")
	a.NewlineSmart()
	a.Insert("line two")
	secondLineID := a.Blocks[1].ID

	b := NewDocumentWithReplica("b")
	bSync := NewDocSync("b")
	bSync.PullRemoteChanges(b, aSync.PushLocalChanges(a))

	// a's cursor sits 3 characters into "line two".
	a.Cursor, a.Anchor = 8+1+3, 8+1+3 // len("line one")+1(\n)+3

	// b inserts a brand new line between the two (splitting after
	// "line one" using newlineSmart, the same as pressing Enter at the
	// end of that line -- never at a line's exact start, since that's
	// the established, intentional "the segment before the split keeps
	// the original ID" rule, not what this test means to exercise).
	b.Cursor, b.Anchor = len("line one"), len("line one")
	b.NewlineSmart()
	b.Insert("inserted line")

	aSync.PullRemoteChanges(a, bSync.PushLocalChanges(b))

	if got, want := a.String(), "line one\ninserted line\nline two"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	li := a.LineOf(a.Cursor)
	if a.Blocks[li].ID != secondLineID {
		t.Fatalf("expected cursor to still be on the original second line (ID %q), got line index %d (ID %q)", secondLineID, li, a.Blocks[li].ID)
	}
	lines := a.LogicalLines()
	if col := a.Cursor - lines[li].Start; col != 3 {
		t.Fatalf("expected cursor to stay at column 3 within its line, got column %d", col)
	}
}

// TestPullRemoteChangesFallsBackWhenCursorsLineWasDeletedRemotely
// checks the deleted-line fallback: a's cursor sits on a line that a
// remote peer deletes entirely -- the cursor must land somewhere
// sane (a valid index within the surviving document), not panic or
// point past the end of the buffer.
func TestPullRemoteChangesFallsBackWhenCursorsLineWasDeletedRemotely(t *testing.T) {
	a := NewDocumentWithReplica("a")
	aSync := NewDocSync("a")
	a.Insert("keep me")
	a.NewlineSmart()
	a.Insert("delete me")

	b := NewDocumentWithReplica("b")
	bSync := NewDocSync("b")
	bSync.PullRemoteChanges(b, aSync.PushLocalChanges(a))

	// a's cursor sits on the line that's about to be deleted remotely.
	a.Cursor, a.Anchor = a.Len(), a.Len()

	// b deletes its second line entirely (backspace across the whole
	// line plus the separating '\n').
	b.Cursor, b.Anchor = len("keep me"), b.Len()
	b.Backspace()

	aSync.PullRemoteChanges(a, bSync.PushLocalChanges(b))

	if got, want := a.String(), "keep me"; got != want {
		t.Fatalf("text: got %q, want %q", got, want)
	}
	if a.Cursor < 0 || a.Cursor > a.Len() {
		t.Fatalf("cursor %d out of bounds [0, %d] after its line was deleted remotely", a.Cursor, a.Len())
	}
	if a.Anchor < 0 || a.Anchor > a.Len() {
		t.Fatalf("anchor %d out of bounds [0, %d] after its line was deleted remotely", a.Anchor, a.Len())
	}
}

// TestPushLocalChangesOnlyPushesChangedLines mirrors gojiberry/crdt's
// own TestOutboxOnlyCarriesTheDelta: a second push with nothing new
// locally returns no ops, and a push after touching only one of
// several lines returns ops for just that line.
func TestPushLocalChangesOnlyPushesChangedLines(t *testing.T) {
	d := NewDocumentWithReplica("solo")
	s := NewDocSync("solo")
	d.Insert("line one")
	d.NewlineSmart()
	d.Insert("line two")

	if ops := s.PushLocalChanges(d); len(ops) != 2 {
		t.Fatalf("expected 2 ops for 2 brand-new lines, got %d", len(ops))
	}
	if ops := s.PushLocalChanges(d); len(ops) != 0 {
		t.Fatalf("expected no ops when nothing changed since the last push, got %d", len(ops))
	}

	d.Cursor, d.Anchor = d.Len(), d.Len()
	d.Insert("!")
	ops := s.PushLocalChanges(d)
	if len(ops) != 1 {
		t.Fatalf("expected exactly 1 op for the single changed line, got %d", len(ops))
	}
	if ops[0].Block.ID != d.Blocks[1].ID {
		t.Fatalf("expected the op for the changed (second) line, got block %q", ops[0].Block.ID)
	}
}

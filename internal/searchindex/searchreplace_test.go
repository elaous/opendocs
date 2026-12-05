//go:build !(js && wasm)

package searchindex

import (
	"context"
	"testing"
)

func TestApplyReplaceLeavesUnplannedAndUnknownKeysAsConflicts(t *testing.T) {
	r := newSearchRig(t)
	r.save("alpha", "Acme one")
	p, ids := plan(t, r, "acme", "Globex")
	only := append(keysOf(p), "not-in-the-plan")
	done, conflicts, err := ApplyReplace(context.Background(), r.saver, r.target, "", "Before replace", p, ids, only)
	if err != nil || len(done) != 1 || len(conflicts) != 1 || conflicts[0] != "not-in-the-plan" {
		t.Fatalf("%v %d %v", err, len(done), conflicts)
	}
}

func TestApplyReplaceTreatsAMissingIDAsAConflict(t *testing.T) {
	r := newSearchRig(t)
	r.save("alpha", "Acme one")
	p, _ := plan(t, r, "acme", "Globex")
	done, conflicts, err := ApplyReplace(context.Background(), r.saver, r.target, "", "Before replace", p, map[string]string{}, keysOf(p))
	if err != nil || len(done) != 0 || len(conflicts) != 1 {
		t.Fatalf("%v %d %v", err, len(done), conflicts)
	}
}

func TestApplyReplaceTreatsADeletedDocumentAsAConflict(t *testing.T) {
	ctx := context.Background()
	r := newSearchRig(t)
	a := r.save("alpha", "Acme one")
	p, ids := plan(t, r, "acme", "Globex")
	if err := r.saver.Delete(ctx, r.target, a.ID); err != nil {
		t.Fatal(err)
	}
	done, conflicts, err := ApplyReplace(ctx, r.saver, r.target, "", "Before replace", p, ids, keysOf(p))
	if err != nil || len(done) != 0 || len(conflicts) != 1 {
		t.Fatalf("%v %d %v", err, len(done), conflicts)
	}
}

func TestApplyReplaceStopsWhenCancelled(t *testing.T) {
	r := newSearchRig(t)
	r.save("alpha", "Acme one")
	p, ids := plan(t, r, "acme", "Globex")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done, _, err := ApplyReplace(ctx, r.saver, r.target, "", "Before replace", p, ids, keysOf(p))
	if err != context.Canceled || len(done) != 0 {
		t.Fatalf("%v %d", err, len(done))
	}
}

func TestUndoReplaceKeepsADeletedDocument(t *testing.T) {
	ctx := context.Background()
	r := newSearchRig(t)
	a := r.save("alpha", "Acme one")
	p, ids := plan(t, r, "acme", "Globex")
	done, _, err := ApplyReplace(ctx, r.saver, r.target, "", "Before replace", p, ids, keysOf(p))
	if err != nil || len(done) != 1 {
		t.Fatalf("%v %d", err, len(done))
	}
	if err := r.saver.Delete(ctx, r.target, a.ID); err != nil {
		t.Fatal(err)
	}
	restored, kept, err := UndoReplace(ctx, r.saver, r.target, done)
	if err != nil || restored != 0 || kept != 1 {
		t.Fatalf("%v %d %d", err, restored, kept)
	}
}

func TestUndoReplaceStopsWhenCancelled(t *testing.T) {
	ctx := context.Background()
	r := newSearchRig(t)
	r.save("alpha", "Acme one")
	p, ids := plan(t, r, "acme", "Globex")
	done, _, err := ApplyReplace(ctx, r.saver, r.target, "", "Before replace", p, ids, keysOf(p))
	if err != nil {
		t.Fatal(err)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	restored, kept, err := UndoReplace(cancelled, r.saver, r.target, done)
	if err != context.Canceled || restored != 0 || kept != 0 {
		t.Fatalf("%v %d %d", err, restored, kept)
	}
}

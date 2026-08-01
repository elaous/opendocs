package native

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/crdt"
	"github.com/elaous/gojiberry/syncserver"
)

// newTestSyncServer starts a real gojiberry/syncserver instance
// in-process via httptest -- MergeCharCRDT, matching
// editor/model/sync.go's own NewDocSync (that package's own doc
// comment: "Every client syncing through this server must use the
// *same* strategy the server does" -- a MergeCharCRDT client against
// this package's own default MergeLWW config would lose data
// outright, not just merge coarsely). Closed automatically via
// t.Cleanup.
func newTestSyncServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := syncserver.NewServer(syncserver.Config{Strategy: crdt.MergeCharCRDT})
	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts
}

// TestSyncTickIsANoOpWhenNeverEnabled proves SyncTick's own "no extra
// cost for a solo user" contract: no network call at all (this test's
// own use of a real, unstarted-server-adjacent DocState with no
// EnableSync call would hang/error against a real address if SyncTick
// tried to reach one), no error, and Peers stays nil.
func TestSyncTickIsANoOpWhenNeverEnabled(t *testing.T) {
	ds := NewDocState("sync-disabled-test")
	if ds.SyncEnabled() {
		t.Fatal("SyncEnabled() = true before EnableSync was ever called")
	}
	if err := ds.SyncTick(context.Background(), "Tester"); err != nil {
		t.Fatalf("SyncTick with sync never enabled: %v", err)
	}
	if ds.Peers != nil {
		t.Fatalf("Peers = %v, want nil (never enabled)", ds.Peers)
	}
}

// TestEnableSyncIsIdempotent proves a second EnableSync call keeps the
// original *model.DocSync (and its own lastSeen cache with it) rather
// than silently resetting sync state.
func TestEnableSyncIsIdempotent(t *testing.T) {
	ds := NewDocState("sync-idempotent-test")
	ds.EnableSync("http://first.invalid")
	first := ds.sync
	ds.EnableSync("http://second.invalid")
	if ds.sync != first {
		t.Fatal("EnableSync replaced an already-enabled *model.DocSync -- want the original kept")
	}
	if !ds.SyncEnabled() {
		t.Fatal("SyncEnabled() = false after EnableSync")
	}
}

// TestSyncTickConvergesTwoRealReplicasOverRealHTTP is this phase's own
// centerpiece: two independent *DocState instances (the same real
// NewDocState/EnableSync/SyncTick a real native app would use, not a
// synthetic shortcut), a real gojiberry/syncserver relay reached over
// real net/http (not an in-process function call the way
// editor/model/sync_test.go's own syncOnce helper connects two sides
// directly) -- proves the whole path (JSON marshal, real HTTP POST/
// GET, JSON unmarshal, CRDT merge) actually works end to end, the
// native counterpart to task #14's own two-browser-tab Playwright e2e
// test for the web build (native has no browser to automate, but a
// real httptest.Server plus two real DocSync-backed replicas is the
// equivalent rigor at this layer).
func TestSyncTickConvergesTwoRealReplicasOverRealHTTP(t *testing.T) {
	ts := newTestSyncServer(t)

	a := NewDocState("sync-native-a")
	a.EnableSync(ts.URL)
	b := NewDocState("sync-native-b")
	b.EnableSync(ts.URL)

	ctx := context.Background()
	if err := a.SyncTick(ctx, "Ada"); err != nil {
		t.Fatalf("a.SyncTick: %v", err)
	}
	if err := b.SyncTick(ctx, "Bea"); err != nil {
		t.Fatalf("b.SyncTick: %v", err)
	}
	// b's own first tick above already pulled a's own pushed line
	// (posted before b's own tick ran); a's own document doesn't yet
	// have b's, since a's own single tick already happened -- one more
	// real tick on a's side is what actually pulls it in, mirroring
	// gojiberry/crdt's own doc_test.go two-tick convergence shape for
	// a relay that only reflects what's already been pushed by the
	// time each side asks.
	if err := a.SyncTick(ctx, "Ada"); err != nil {
		t.Fatalf("a.SyncTick (2nd): %v", err)
	}

	if a.Doc.String() != b.Doc.String() {
		t.Fatalf("replicas diverged after real HTTP sync: a=%q b=%q", a.Doc.String(), b.Doc.String())
	}
	if len(a.Doc.Blocks) != 2 || len(b.Doc.Blocks) != 2 {
		t.Fatalf("expected 2 surviving lines on both real replicas (a's own seeded line + b's own), got a=%d b=%d", len(a.Doc.Blocks), len(b.Doc.Blocks))
	}
}

// TestSyncTickExchangesRealPresenceOverRealHTTP proves the presence
// half of SyncTick (task #92's own real-time-collaborator half, not
// just document content) round-trips through the same real relay: a's
// own broadcast position is what b's own next tick actually receives
// back as a real model.PresencePeer, not an empty/stale list.
func TestSyncTickExchangesRealPresenceOverRealHTTP(t *testing.T) {
	ts := newTestSyncServer(t)

	a := NewDocState("sync-presence-a")
	a.EnableSync(ts.URL)
	b := NewDocState("sync-presence-b")
	b.EnableSync(ts.URL)

	ctx := context.Background()
	if err := a.SyncTick(ctx, "Ada"); err != nil {
		t.Fatalf("a.SyncTick: %v", err)
	}
	if err := b.SyncTick(ctx, "Bea"); err != nil {
		t.Fatalf("b.SyncTick: %v", err)
	}

	if len(b.Peers) != 1 {
		t.Fatalf("b.Peers = %+v, want exactly 1 (a's own real broadcast presence)", b.Peers)
	}
	if b.Peers[0].Replica != "sync-presence-a" || b.Peers[0].Name != "Ada" {
		t.Fatalf("b.Peers[0] = %+v, want Replica=%q Name=%q", b.Peers[0], "sync-presence-a", "Ada")
	}
}

// TestSyncClientReturnsErrorOnServerFailure proves checkStatus's own
// fix: a real 500 response from the relay is a real error from every
// one of SyncClient's four methods, not silently treated as success
// the way this file's own first draft (checking only network-level
// errors, never resp.StatusCode) would have -- caught while writing
// this exact test, not a hypothetical.
func TestSyncClientReturnsErrorOnServerFailure(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer ts.Close()

	c := &SyncClient{URL: ts.URL}
	ctx := context.Background()

	if err := c.PushOps(ctx, []crdt.Op{{Block: crdt.Block{ID: "x"}}}); err == nil {
		t.Error("PushOps returned nil error for a real 500 response")
	}
	if _, err := c.PullOps(ctx); err == nil {
		t.Error("PullOps returned nil error for a real 500 response")
	}
	if err := c.PushPresence(ctx, model.PresencePeer{Replica: "x"}); err == nil {
		t.Error("PushPresence returned nil error for a real 500 response")
	}
	if _, err := c.PullPresence(ctx, "x"); err == nil {
		t.Error("PullPresence returned nil error for a real 500 response")
	}
}

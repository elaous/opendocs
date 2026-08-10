package native

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/elaous/gojiberry/crdt"
	"github.com/elaous/gojiberry/syncserver"
	"github.com/elaous/opendocs/editor/model"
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

// newDelayedSyncServer wraps a real syncserver.Handler with a fixed
// delay before every response -- task #107 Phase 52's own tests need a
// real, observable "still in flight" window to prove AsyncSyncState's
// own guard/concurrency guarantees; a real (if artificially slow) relay
// gives one without resorting to a channel-gated handler for every
// individual real network call syncserver itself makes internally.
func newDelayedSyncServer(t *testing.T, delay time.Duration) (*httptest.Server, *atomic.Int64) {
	t.Helper()
	srv := syncserver.NewServer(syncserver.Config{Strategy: crdt.MergeCharCRDT})
	inner := srv.Handler()
	var count atomic.Int64
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		time.Sleep(delay)
		inner.ServeHTTP(w, r)
	}))
	t.Cleanup(ts.Close)
	return ts, &count
}

// waitForAsyncSync polls as.Poll(ds) in a bounded retry loop until the
// real background goroutine's own result has actually landed and been
// applied (InFlight() flips back to false) -- Poll itself never
// blocks, so a test observing a genuinely concurrent background
// operation needs its own real wait loop around it. Bounded generously
// (2s) so a slow CI run doesn't flake, but still fails loudly rather
// than silently passing if the real goroutine somehow never resolves.
func waitForAsyncSync(t *testing.T, as *AsyncSyncState, ds *DocState) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if err := as.Poll(ds); err != nil {
			t.Fatalf("Poll: %v", err)
		}
		if !as.InFlight() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("async sync tick never resolved within 2s")
}

// TestAsyncSyncStateStartTickIsANoOpWhenSyncNeverEnabled mirrors
// TestSyncTickIsANoOpWhenNeverEnabled for the async path: no goroutine
// launched at all (InFlight stays false) when sync was never enabled.
func TestAsyncSyncStateStartTickIsANoOpWhenSyncNeverEnabled(t *testing.T) {
	ds := NewDocState("async-sync-disabled-test")
	var as AsyncSyncState
	as.StartTick(context.Background(), ds, "Tester")
	if as.InFlight() {
		t.Fatal("InFlight() = true after StartTick with sync never enabled, want false (no-op)")
	}
}

// TestAsyncSyncStatePollIsANoOpWithNothingPending proves Poll never
// blocks and never errors when StartTick was never called (the zero
// value's own real "nothing pending yet" case, distinct from "a tick
// finished and was already drained").
func TestAsyncSyncStatePollIsANoOpWithNothingPending(t *testing.T) {
	ds := NewDocState("async-sync-poll-noop-test")
	var as AsyncSyncState
	if err := as.Poll(ds); err != nil {
		t.Fatalf("Poll with nothing pending: %v", err)
	}
	if as.InFlight() {
		t.Fatal("InFlight() = true with StartTick never called, want false")
	}
}

// TestAsyncSyncStateStartTickIsANoOpWhileAlreadyInFlight is the real
// guard proof: a second StartTick call while the first real round trip
// is still outstanding (the delayed server's own real 150ms delay
// guarantees this) must not launch a second overlapping goroutine.
// Counting real HTTP requests hitting the relay is what actually
// proves this, not just InFlight()'s own state: a real second
// overlapping tick would double the request count (up to 8, not 4) --
// InFlight() alone can't distinguish "the guard worked" from "a second
// goroutine's own channel send is just blocked behind the buffered
// slot the first one already filled."
func TestAsyncSyncStateStartTickIsANoOpWhileAlreadyInFlight(t *testing.T) {
	ts, count := newDelayedSyncServer(t, 150*time.Millisecond)
	ds := NewDocState("async-sync-inflight-test")
	ds.EnableSync(ts.URL)

	var as AsyncSyncState
	ctx := context.Background()
	as.StartTick(ctx, ds, "Ada")
	if !as.InFlight() {
		t.Fatal("InFlight() = false immediately after StartTick, want true")
	}
	as.StartTick(ctx, ds, "Ada") // must be a real no-op -- the first tick is still in flight

	waitForAsyncSync(t, &as, ds)

	if got := count.Load(); got != 4 {
		t.Fatalf("real HTTP request count = %d, want exactly 4 (one tick's own PushOps+PushPresence+PullOps+PullPresence) -- a second overlapping goroutine would have doubled this", got)
	}
}

// TestAsyncSyncStateGoroutineNeverTouchesDocStateConcurrently is the
// real proof of this phase's own core safety claim: while a real
// background tick is genuinely in flight (the delayed server's own
// real 100ms delay guarantees this), mutating ds.Doc from this
// goroutine -- the exact concurrent-access pattern the render loop's
// own real thread exercises every frame -- must be safe. This test's
// own assertions are minimal on purpose; the real proof is
// `go test -race` catching nothing here (a caught race would fail the
// run outright, not silently pass), documented as part of this phase's
// own verification rather than asserted in-process.
func TestAsyncSyncStateGoroutineNeverTouchesDocStateConcurrently(t *testing.T) {
	ts, _ := newDelayedSyncServer(t, 100*time.Millisecond)
	ds := NewDocState("async-sync-race-test")
	ds.EnableSync(ts.URL)

	var as AsyncSyncState
	as.StartTick(context.Background(), ds, "Ada")
	if !as.InFlight() {
		t.Fatal("InFlight() = false immediately after StartTick, want true")
	}

	ds.Doc.Insert(" more text")
	if got := ds.Doc.String(); got == "" {
		t.Fatal("Doc.String() empty right after a concurrent real Insert")
	}

	waitForAsyncSync(t, &as, ds)
}

// TestAsyncSyncStateConvergesTwoRealReplicasOverRealHTTP mirrors
// TestSyncTickConvergesTwoRealReplicasOverRealHTTP for the async path
// -- the same real two-replica convergence proof, driven through
// StartTick/Poll instead of a direct synchronous SyncTick call.
func TestAsyncSyncStateConvergesTwoRealReplicasOverRealHTTP(t *testing.T) {
	ts := newTestSyncServer(t)

	a := NewDocState("async-sync-native-a")
	a.EnableSync(ts.URL)
	b := NewDocState("async-sync-native-b")
	b.EnableSync(ts.URL)

	ctx := context.Background()
	var asA, asB AsyncSyncState

	asA.StartTick(ctx, a, "Ada")
	waitForAsyncSync(t, &asA, a)
	asB.StartTick(ctx, b, "Bea")
	waitForAsyncSync(t, &asB, b)
	// mirrors TestSyncTickConvergesTwoRealReplicasOverRealHTTP's own
	// second real tick on a's side -- b's own first tick above already
	// pulled a's own pushed line, but a doesn't yet have b's until one
	// more real tick.
	asA.StartTick(ctx, a, "Ada")
	waitForAsyncSync(t, &asA, a)

	if a.Doc.String() != b.Doc.String() {
		t.Fatalf("replicas diverged after real async HTTP sync: a=%q b=%q", a.Doc.String(), b.Doc.String())
	}
	if len(a.Doc.Blocks) != 2 || len(b.Doc.Blocks) != 2 {
		t.Fatalf("expected 2 surviving lines on both real replicas (a's own seeded line + b's own), got a=%d b=%d", len(a.Doc.Blocks), len(b.Doc.Blocks))
	}
}

// TestAsyncSyncStateNextWakeReturnsNextTickWhenNotInFlight proves
// NextWake doesn't schedule an extra poll-driven wake when nothing is
// actually in flight -- just the caller's own next scheduled tick.
func TestAsyncSyncStateNextWakeReturnsNextTickWhenNotInFlight(t *testing.T) {
	var as AsyncSyncState
	now := time.Now()
	nextTick := now.Add(1200 * time.Millisecond)
	if got := as.NextWake(now, nextTick); !got.Equal(nextTick) {
		t.Fatalf("NextWake() = %v, want %v (not in flight, no reason to poll sooner)", got, nextTick)
	}
}

// TestAsyncSyncStateNextWakePollsSoonerWhileInFlight proves the real
// "wake up sooner to check Poll" shape while a tick is outstanding.
func TestAsyncSyncStateNextWakePollsSoonerWhileInFlight(t *testing.T) {
	as := AsyncSyncState{}
	as.inFlight = true
	now := time.Now()
	nextTick := now.Add(1200 * time.Millisecond)
	want := now.Add(AsyncSyncPollInterval)
	if got := as.NextWake(now, nextTick); !got.Equal(want) {
		t.Fatalf("NextWake() = %v, want %v (in flight, should poll again soon)", got, want)
	}
}

// TestAsyncSyncStateNextWakeNeverExceedsNextTick proves NextWake never
// pushes a scheduled tick further out than it already was, even while
// in flight -- if the real next tick is already sooner than one more
// poll interval away, that's what wins.
func TestAsyncSyncStateNextWakeNeverExceedsNextTick(t *testing.T) {
	as := AsyncSyncState{}
	as.inFlight = true
	now := time.Now()
	nextTick := now.Add(AsyncSyncPollInterval / 2)
	if got := as.NextWake(now, nextTick); !got.Equal(nextTick) {
		t.Fatalf("NextWake() = %v, want %v (nextTick is sooner than the poll interval)", got, nextTick)
	}
}

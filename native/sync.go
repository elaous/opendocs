// sync.go is native's own counterpart to editor/main.gox.go's own
// wireSync/syncTick/syncPresence (task #92/#107, Phase 45): real,
// opt-in CRDT collaboration against a real gojiberry/syncserver relay,
// the last item on MOBILE.md's own Tier D list (item 16) --
// "Sync/live-collab ... on native's own UI."
//
// editor/model/sync.go's own DocSync (PushLocalChanges/
// PullRemoteChanges) is already fully portable pure logic, no js/wasm
// dependency at all -- the same "logic already exists and is
// portable, only a new transport" posture every other native
// rendering-fidelity phase in this thread has taken, except here the
// missing half is a network client rather than a renderer.
// editor/main.gox.go's own transport is gojiberry/domrt/browser's
// wasm-only Fetch/FetchOpts (a thin wrapper over the browser's own
// fetch()); this file's own SyncClient reaches the identical
// gojiberry/syncserver HTTP protocol (POST/GET /ops, POST/GET
// /presence) through Go's ordinary net/http instead -- the same
// capability, no browser required.
//
// Concurrency, deliberately simple: SyncTick runs synchronously on
// whatever goroutine calls it (cmd/native/main.go's own event loop,
// see that file's own doc comment for the periodic-invalidation
// wiring), blocking that one frame for the duration of the round trip
// rather than handing the network I/O to a background goroutine.
// editor/main.gox.go's own syncTick *does* run in a background
// goroutine (`go ed.syncTick()`) guarded by ed.syncing -- safe there
// only because WASM's own single-threaded JS runtime means a Go
// goroutine under GOARCH=wasm never actually executes concurrently
// with the main event loop no matter how many are spawned. That
// safety property does not carry over to a real native binary, where
// goroutines run on real OS threads: a background goroutine mutating
// ds.Doc/ds.sync while the render loop concurrently reads them would
// be a genuine data race, not a hypothetical one. Blocking avoids
// that entirely, at the disclosed cost of a brief UI stall each tick
// -- acceptable against a same-network demo relay (sub-100ms in
// practice), the same "correctness over cleverness, disclosed not
// hidden" trade-off this codebase already makes elsewhere (e.g.
// canvas.go's own two-step spellcheck-squiggle approximation,
// render_document.go's own no-cache SpellCheckRanges recompute).
//
// AsyncSyncState (task #107, Phase 52) is the real channel-based
// handoff this doc comment used to flag as future work -- SyncTick
// itself is untouched (still a fully real, fully tested synchronous
// one-shot round trip, and cmd/native/main.go could still call it
// directly for a hypothetical future "sync now" button), but the
// per-frame driver now goes through AsyncSyncState instead: the real
// network I/O (all four HTTP round trips) runs on a background
// goroutine that touches no *DocState field at all, only local
// values/copies captured before it starts; the real merge
// (DocSync.PullRemoteChanges) and the Peers assignment -- the only two
// things that actually mutate shared state -- happen back on the
// caller's own thread, inside Poll, once the goroutine's result lands
// on a channel. See AsyncSyncState's own doc comment below for the
// full design and exactly which half runs where.
package native

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/elaous/gojiberry/crdt"
	"github.com/elaous/opendocs/editor/model"
)

// SyncClient talks to one gojiberry/syncserver relay instance over
// plain net/http -- URL is the relay's own base address (no trailing
// slash, e.g. "http://localhost:8080"), matching editor/main.gox.go's
// own ed.syncURL. HTTP defaults to http.DefaultClient when nil (the
// zero value), so `SyncClient{URL: url}` alone is already usable.
type SyncClient struct {
	URL  string
	HTTP *http.Client
}

func (c *SyncClient) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// checkStatus returns a real error for any non-2xx response --
// callers close resp.Body themselves (a Pull* method still needs it
// open to decode JSON out of afterward; a Push* method with nothing
// left to read closes it right after calling this). Every one of this
// file's own four HTTP methods calls this before treating a response
// as successful. editor/main.gox.go's own syncTick only ever checks
// this for its GET calls (`!resp.OK`), never for its POSTs
// (browser.FetchOpts's own result isn't even captured there) -- but
// SyncTick below, unlike syncTick, actually propagates PushOps' own
// returned error up to its own caller, so a silently-swallowed server
// failure there would corrupt sync semantics (a caller believing a
// push succeeded when the relay actually rejected it) rather than
// just being a missed diagnostic. Checking status on every method, not
// just the GETs the web build happens to check, is the correct
// behavior this discrepancy exposed while writing this file's own
// tests -- a real bug found and fixed here, not a deliberate
// deviation.
func checkStatus(resp *http.Response) error {
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: %s", resp.Request.Method, resp.Request.URL, resp.Status)
	}
	return nil
}

// PushOps POSTs ops to the relay's own /ops endpoint -- mirrors
// syncTick's own POST exactly (json.Marshal, Content-Type:
// application/json). Callers skip this entirely when ops is empty,
// the same "if ops := ...; len(ops) > 0" guard syncTick's own doc
// comment already establishes -- PushOps itself doesn't special-case
// an empty slice, since a caller with nothing to push shouldn't pay
// even a request round trip to say so.
func (c *SyncClient) PushOps(ctx context.Context, ops []crdt.Op) error {
	body, err := json.Marshal(ops)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/ops", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkStatus(resp)
}

// PullOps GETs the relay's own /ops endpoint -- syncserver's own
// handleOps GET returns a full crdt.Doc.Snapshot (every block's own
// current state as one Op each), not an incremental delta since the
// last pull, so this always returns the relay's own complete current
// state. DocSync.PullRemoteChanges is itself safe to call with the
// same ops repeatedly (each Op's own Lamport timestamp lets the CRDT
// merge decide whether it's actually newer than what's already
// applied), the same reason editor/main.gox.go's own syncTick calls
// this every tick rather than tracking "since when" itself.
func (c *SyncClient) PullOps(ctx context.Context) ([]crdt.Op, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/ops", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if err := checkStatus(resp); err != nil {
		return nil, err
	}
	var ops []crdt.Op
	if err := json.NewDecoder(resp.Body).Decode(&ops); err != nil {
		return nil, err
	}
	return ops, nil
}

// PushPresence POSTs peer to the relay's own /presence endpoint --
// mirrors syncPresence's own POST exactly.
func (c *SyncClient) PushPresence(ctx context.Context, peer model.PresencePeer) error {
	body, err := json.Marshal(peer)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/presence", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return checkStatus(resp)
}

// PullPresence GETs the relay's own /presence?replica= endpoint --
// every *other* replica's own last-broadcast position, excluding
// replica's own (the relay's own handlePresence already filters that
// server-side, the same way editor/main.gox.go's own syncPresence
// relies on it to).
func (c *SyncClient) PullPresence(ctx context.Context, replica string) ([]model.PresencePeer, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"/presence?replica="+url.QueryEscape(replica), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if err := checkStatus(resp); err != nil {
		return nil, err
	}
	var peers []model.PresencePeer
	if err := json.NewDecoder(resp.Body).Decode(&peers); err != nil {
		return nil, err
	}
	return peers, nil
}

// EnableSync turns on real CRDT collaboration against the relay at
// syncURL for ds -- mirrors editor/main.gox.go's own ?sync=-gated
// ed.docSync/ed.syncURL assignment, just called explicitly rather than
// read from a URL query param (native has no page URL to carry one).
// A no-op if already enabled -- calling this twice keeps the original
// *model.DocSync (and its own lastSeen cache) rather than silently
// resetting sync state and re-pushing every line as if it were new.
func (ds *DocState) EnableSync(syncURL string) {
	if ds.sync != nil {
		return
	}
	ds.sync = model.NewDocSync(ds.Doc.Replica)
	ds.syncClient = &SyncClient{URL: syncURL}
}

// SyncEnabled reports whether EnableSync has been called -- lets
// cmd/native/main.go decide whether a tick is even worth scheduling
// without reaching into DocState's own unexported fields.
func (ds *DocState) SyncEnabled() bool {
	return ds.sync != nil
}

// SyncTick pushes this replica's own changes since the last tick, then
// pulls and merges in whatever every other replica has pushed to the
// relay since -- mirrors editor/main.gox.go's own syncTick/
// syncPresence combined into one call. A complete no-op (nil error,
// no network call at all) when sync was never enabled, the same "no
// extra cost for a solo user" contract wireSync's own doc comment
// describes. Every step is best-effort past the first real failure:
// mirrors syncTick's own posture of leaving ds.Doc/ds.Peers at
// whatever they last successfully held rather than surfacing a
// transient network error to the user -- a dropped tick corrects
// itself on the next one 1.2s later.
func (ds *DocState) SyncTick(ctx context.Context, displayName string) error {
	if ds.sync == nil {
		return nil
	}

	if ops := ds.sync.PushLocalChanges(ds.Doc); len(ops) > 0 {
		if err := ds.syncClient.PushOps(ctx, ops); err != nil {
			return err
		}
	}

	local := model.LocalPresence(ds.Doc, ds.Doc.Replica, displayName, model.PeerColorFor(ds.Doc.Replica))
	_ = ds.syncClient.PushPresence(ctx, local) // best-effort, mirrors syncPresence's own posture

	remoteOps, err := ds.syncClient.PullOps(ctx)
	if err != nil {
		return err
	}
	ds.sync.PullRemoteChanges(ds.Doc, remoteOps)

	peers, err := ds.syncClient.PullPresence(ctx, ds.Doc.Replica)
	if err != nil {
		return err
	}
	ds.Peers = peers
	return nil
}

// SyncTickResult is what one real background async round trip hands
// back to the caller's own thread via AsyncSyncState's own channel --
// RemoteOps/Peers still need real application
// (DocSync.PullRemoteChanges/ds.Peers assignment) by that caller, since
// neither is safe to do from the goroutine that fetched them (see
// AsyncSyncState's own doc comment for why).
type SyncTickResult struct {
	RemoteOps []crdt.Op
	Peers     []model.PresencePeer
	Err       error
}

// AsyncSyncPollInterval is how often cmd/native/main.go's own
// gtx.Execute(op.InvalidateCmd{...}) should re-wake the frame loop
// while a real tick is in flight, so a fast round trip's own result
// gets applied promptly rather than waiting for the next scheduled
// tick up to syncTickInterval away -- deliberately short: the extra
// cost is one more redraw, not a network call, the same "cheap, just a
// wakeup" posture GrammarLLMDebounceState's own NextWake already takes
// for the identical reason.
const AsyncSyncPollInterval = 50 * time.Millisecond

// AsyncSyncState tracks one at-a-time background sync round trip --
// the real channel-based handoff sync.go's own package doc comment
// above (and, before this phase, SyncTick's own doc comment) flagged
// as future work. Zero value is ready to use.
//
// The core safety argument: StartTick's own real network I/O (all four
// real HTTP round trips PushOps/PushPresence/PullOps/PullPresence)
// runs on a background goroutine that touches no *DocState field at
// all -- only local values (ops, local presence, the replica string,
// a snapshot of ds.syncClient) captured on the caller's own thread
// *before* the goroutine starts, since those two reads
// (DocSync.PushLocalChanges(ds.Doc), model.LocalPresence(ds.Doc, ...))
// must happen before control leaves the calling goroutine to avoid
// racing with a later frame's own real edits to ds.Doc. The two
// operations that actually mutate shared state --
// DocSync.PullRemoteChanges(ds.Doc, ...) and the ds.Peers assignment --
// happen only inside Poll, back on the caller's own thread, once the
// goroutine's own result has landed on the results channel. No mutex
// is needed: the channel itself is the only handoff point, and
// inFlight/results are themselves only ever touched from the caller's
// own thread (StartTick and Poll), never from the background goroutine
// (which only ever sends once, at the very end, and never reads either
// field).
type AsyncSyncState struct {
	inFlight bool
	results  chan SyncTickResult
}

// InFlight reports whether a real background tick is currently
// outstanding (StartTick called, Poll not yet drained its result).
func (as *AsyncSyncState) InFlight() bool {
	return as.inFlight
}

// StartTick launches one real sync round trip on a new goroutine, the
// same real PushOps/PushPresence/PullOps/PullPresence sequence
// SyncTick's own doc comment already describes -- a no-op if sync was
// never enabled, or if a previous tick is still in flight, so a caller
// can call this unconditionally every frame (mirrors
// GrammarLLMDebounceState's own "safe to call every frame" shape)
// without ever launching two overlapping round trips against the same
// relay.
func (as *AsyncSyncState) StartTick(ctx context.Context, ds *DocState, displayName string) {
	if as.inFlight || ds.sync == nil {
		return
	}

	// The read half of SyncTick -- computing this replica's own
	// pending ops and current presence -- happens here, synchronously,
	// on the caller's own thread, not inside the goroutine below: both
	// calls read ds.Doc, and reading it from two different goroutines
	// at once (this call's own thread, a later frame's own real edit)
	// would be exactly the same kind of race writing it concurrently
	// would be. Snapshotting ds.syncClient too, rather than reading it
	// from the goroutine, is defensive rather than strictly required
	// today (nothing ever replaces it after EnableSync's own
	// already-enabled no-op guard), but keeps the "the goroutine below
	// touches no *DocState field, only local copies" claim literally
	// true rather than true-in-practice.
	ops := ds.sync.PushLocalChanges(ds.Doc)
	local := model.LocalPresence(ds.Doc, ds.Doc.Replica, displayName, model.PeerColorFor(ds.Doc.Replica))
	replica := ds.Doc.Replica
	client := ds.syncClient

	as.inFlight = true
	if as.results == nil {
		as.results = make(chan SyncTickResult, 1)
	}
	go func() {
		var res SyncTickResult
		if len(ops) > 0 {
			if err := client.PushOps(ctx, ops); err != nil {
				res.Err = err
				as.results <- res
				return
			}
		}
		_ = client.PushPresence(ctx, local) // best-effort, mirrors SyncTick's own posture

		remoteOps, err := client.PullOps(ctx)
		if err != nil {
			res.Err = err
			as.results <- res
			return
		}
		res.RemoteOps = remoteOps

		peers, err := client.PullPresence(ctx, replica)
		if err != nil {
			res.Err = err
			as.results <- res
			return
		}
		res.Peers = peers
		as.results <- res
	}()
}

// Poll drains one pending result, if any, without ever blocking -- a
// caller should call this every frame regardless of whether StartTick
// was just called in that same frame (a previous frame's own tick may
// only now have finished). Applies the real merge
// (DocSync.PullRemoteChanges) and the real ds.Peers assignment itself,
// here, on the caller's own thread -- the one and only place either is
// touched, which is what makes the whole design race-free with no lock
// needed despite the background goroutine having fetched the data that
// feeds them. Returns the real error a failed round trip returned, if
// any (nil on success or when nothing was pending) -- mirrors
// SyncTick's own "best-effort past the first real failure" posture: a
// dropped tick corrects itself on the next one.
func (as *AsyncSyncState) Poll(ds *DocState) error {
	select {
	case res := <-as.results:
		as.inFlight = false
		if res.Err != nil {
			return res.Err
		}
		ds.sync.PullRemoteChanges(ds.Doc, res.RemoteOps)
		ds.Peers = res.Peers
		return nil
	default:
		return nil
	}
}

// NextWake reports when cmd/native/main.go's own
// gtx.Execute(op.InvalidateCmd{...}) should next wake the frame loop:
// AsyncSyncPollInterval away while a real tick is in flight (so Poll
// gets re-checked promptly rather than waiting up to a full
// syncTickInterval for the next scheduled tick), or nextTick
// (the caller's own lastTick+syncTickInterval) otherwise -- whichever
// is sooner, so a scheduled tick that's already due sooner than one
// more poll interval away is never pushed out.
func (as *AsyncSyncState) NextWake(now, nextTick time.Time) time.Time {
	if as.inFlight {
		if soon := now.Add(AsyncSyncPollInterval); soon.Before(nextTick) {
			return soon
		}
	}
	return nextTick
}

//go:build js && wasm

// syncwire.go is the browser-side half of live CRDT collaboration (task: real-time sync): starting/ticking the periodic push/pull against ed.syncURL when the page's own URL carried ?sync=, and presence (peer name/count) bookkeeping. Split out of main.gox (task: reduce main.gox's own size) -- no behavior change, same package, just its own file.
package editor

import (
	"encoding/json"
	"net/url"

	"github.com/elaous/gojiberry/crdt"
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
)

// wireSync starts the periodic push/pull tick against ed.syncURL when
// CRDT collaboration is enabled (ed.docSync != nil, i.e. the page's
// own URL carried ?sync=) -- a complete no-op otherwise, so a solo
// user pays no extra timer, network call, or crdt.Doc allocation at
// all. 1.2s is arbitrary but deliberately not too aggressive: this is
// a demo-scale polling relay (gojiberry/syncserver), not a push-based
// WebSocket, so every tick is a real round trip regardless of whether
// anything actually changed.
func (ed *editor) wireSync() {
	if ed.docSync == nil {
		return
	}
	window := browser.Window()
	window.SetInterval(func() {
		if ed.syncing {
			return // previous tick's network round trip hasn't finished yet
		}
		ed.syncing = true
		go ed.syncTick()
	}, 1200)
}

// syncTick pushes this replica's changes since the last tick, then
// pulls and merges in whatever every other replica has pushed to the
// relay since -- see gojiberry/syncserver's own doc comment for the
// POST-delta/GET-snapshot protocol this drives. Runs in its own
// goroutine (browser.FetchOpts/Fetch block on domrt.Await, which needs
// one) each time the interval in wireSync fires, guarded by
// ed.syncing so a slow round trip can't overlap the next tick.
func (ed *editor) syncTick() {
	defer func() { ed.syncing = false }()

	if ops := ed.docSync.PushLocalChanges(ed.doc); len(ops) > 0 {
		body, err := json.Marshal(ops)
		if err == nil {
			_, _ = browser.FetchOpts(ed.syncURL+"/ops", browser.FetchOptions{
				Method:  "POST",
				Body:    string(body),
				Headers: map[string]string{"Content-Type": "application/json"},
			})
		}
	}
	ed.syncPresence()

	resp, err := browser.Fetch(ed.syncURL + "/ops")
	if err != nil || !resp.OK {
		return
	}
	var remoteOps []crdt.Op
	if err := resp.JSON(&remoteOps); err != nil {
		return
	}

	ed.docSync.PullRemoteChanges(ed.doc, remoteOps)
	// Preserves scroll/doesn't yank the viewport back to the cursor --
	// a background sync tick isn't a local edit, so it shouldn't
	// fight a manual scroll any more than the caret blink timer does
	// (see redraw's own doc comment).
	ed.redrawPreservingScroll()
	ed.save()
}

// syncPresence broadcasts this replica's own current cursor position/
// display identity to gojiberry/syncserver's own POST /presence, then
// refreshes ed.peers from every other replica's own last-broadcast
// one (GET /presence?replica=, which already excludes this replica's
// own entry -- see that package's own doc comment). Called every
// syncTick, piggybacked on the same round-trip cadence as real
// document ops rather than its own separate timer, since a peer's
// cursor moving is no more urgent than a peer's own text changes.
// Best-effort like the rest of syncTick: any failure just leaves
// ed.peers at whatever it last successfully held, so one dropped
// request flickers nothing.
func (ed *editor) syncPresence() {
	local := model.LocalPresence(ed.doc, ed.doc.Replica, ed.presenceDisplayName(), model.PeerColorFor(ed.doc.Replica))
	if body, err := json.Marshal(local); err == nil {
		_, _ = browser.FetchOpts(ed.syncURL+"/presence", browser.FetchOptions{
			Method:  "POST",
			Body:    string(body),
			Headers: map[string]string{"Content-Type": "application/json"},
		})
	}

	resp, err := browser.Fetch(ed.syncURL + "/presence?replica=" + url.QueryEscape(ed.doc.Replica))
	if err != nil || !resp.OK {
		return
	}
	var peers []model.PresencePeer
	if err := resp.JSON(&peers); err != nil {
		return
	}
	ed.peers = peers
}

// presenceDisplayName is the name this replica's own cursor is
// labeled with on every other peer's own screen -- the signed-in
// user's own display name when there is one, falling back to
// "Anonymous". Deliberately not commentAuthorName's own "You"
// fallback (identity.go): that one only makes sense in first-person
// context (a comment authored "by me"), not a name shown on someone
// *else's* screen.
func (ed *editor) presenceDisplayName() string {
	if ed.currentUser != nil {
		return model.IdentityDisplayName(*ed.currentUser)
	}
	return "Anonymous"
}

// peerNamesJoined is updateDebugState's own #doc-state rendering of
// ed.peers -- comma-joined display names, in whatever order ed.peers
// itself already holds (GET /presence?replica= gives no ordering
// guarantee, so a test asserting on this should check membership, not
// position). Names aren't expected to contain commas themselves (a
// display name a user picked, not free-form document text), the same
// "no escaping needed in practice" assumption every other #doc-state
// field already makes.
func peerNamesJoined(peers []model.PresencePeer) string {
	names := ""
	for i, p := range peers {
		if i > 0 {
			names += ","
		}
		names += p.Name
	}
	return names
}

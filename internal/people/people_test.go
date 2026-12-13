package people

import (
	"testing"
	"time"

	"github.com/elaous/gojiberry/docstore"
)

func newState(t *testing.T, addresses ...string) *State {
	t.Helper()
	p := New("owner@example.com", func() {}, func() string { return "https://x.example/" })
	for _, a := range addresses {
		if err := p.acl.GrantFor(a, docstore.RoleViewer, p.Links.now(), 0); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func TestHandleOfUsesTheNameBeforeTheAt(t *testing.T) {
	p := newState(t, "Ana.Silva@example.com")
	h, ok := p.HandleOf(" ana.silva@EXAMPLE.com ")
	if !ok || h != "ana.silva" {
		t.Fatalf("HandleOf = %q %v", h, ok)
	}
}

func TestHandlesOfSharedNamesGetNumberedSuffixes(t *testing.T) {
	p := newState(t, "sam@one.example", "sam@two.example")
	a, _ := p.HandleOf("sam@one.example")
	b, _ := p.HandleOf("sam@two.example")
	if a == b || (a != "sam" && b != "sam") {
		t.Fatalf("handles = %q and %q", a, b)
	}
}

func TestHasIsCaseInsensitive(t *testing.T) {
	p := newState(t, "zoe@example.com")
	if !p.Has("ZOE") {
		t.Fatal("Has(ZOE) = false")
	}
	if p.Has("nobody") {
		t.Fatal("Has(nobody) = true")
	}
}

func TestUnknownAddressHasNoHandle(t *testing.T) {
	p := newState(t)
	if _, ok := p.HandleOf("ghost@example.com"); ok {
		t.Fatal("a person who was never added has a handle")
	}
}

func TestHandleCharsAreReplaced(t *testing.T) {
	p := newState(t, "a b!c@example.com")
	h, ok := p.HandleOf("a b!c@example.com")
	if !ok || h != "a-b-c" {
		t.Fatalf("handle = %q %v", h, ok)
	}
}

func TestLinkLabelsFallBack(t *testing.T) {
	if roleLabel("nonsense") != roleLabel(string(docstore.RoleViewer)) {
		t.Fatal("an unknown role does not read as the viewer role")
	}
	if lifeLabel("nonsense") != lifeLabel("7d") {
		t.Fatal("an unknown lifetime does not read as 7 days")
	}
}

func TestLinkLifetimeFollowsTheChosenKey(t *testing.T) {
	p := newState(t)
	p.Links.life = "1h"
	if got := p.Links.lifetime(); got != time.Hour {
		t.Fatalf("lifetime = %v", got)
	}
}

func TestSnapshotCountsIncomingAndInUse(t *testing.T) {
	p := newState(t)
	p.Links.Incoming, p.Links.InUse = "tok", true
	got := p.Links.Snapshot()
	if got["incoming"] != true || got["inUse"] != true {
		t.Fatalf("Snapshot = %v", got)
	}
}

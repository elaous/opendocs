//go:build js && wasm

package main

import (
	"context"
	"net/http"

	"github.com/elaous/gojiberry/docstore"
	"github.com/elaous/gojiberry/saver"
	"github.com/elaous/opendocs/internal/enc"
	"github.com/elaous/opendocs/internal/people"
	"github.com/elaous/opendocs/internal/serverauth"
)

const serverTarget = "server"

type shareUI struct {
	deps  shareDeps
	link  string // the link the Share tab shows
	token string // a share link the person chose to use (#share=); sent with every request to the server
}

type shareDeps struct {
	Saver      func() *saver.Session
	Enc        func() *enc.UI
	People     func() *people.State
	SetMessage func(string)
	Title      func() string
	SetTab     func(string)
}

func newShareUI(deps shareDeps) *shareUI { return &shareUI{deps: deps} }

// serverStore is the saver target for the docstore server the person confirmed (the key directory's
// address, with the same sign-in token): documents saved there are kept by the server, in whichever
// database it runs on, and every device that signs in to it sees them. They are not end-to-end
// encrypted: the server can read them (the label says so), and "confidential" stays a browser-only
// level until the encrypted store itself can live on a server.
func (shu *shareUI) serverStore() (saver.Target, bool) {
	d := shu.deps.Enc().Dir()
	if d.URL() == "" {
		return saver.Target{}, false
	}
	client := &http.Client{Transport: serverauth.BearerTransport{Token: d.SessionToken}}
	adapter := docstore.NewHTTPAdapter(d.URL(), client)
	adapter.UseShareLink(shu.token) // "" removes it
	return saver.Target{
		Name:    serverTarget,
		Label:   T("server.label", "Server %s (the server can read these documents)", d.Hostname()),
		Adapter: adapter,
	}, true
}

// useShareLink applies a share link the person chose to use: the server target sends it with every request
// (docstore.HTTPAdapter.UseShareLink), the saver switches to the server and, when the address names a
// document (/d/{doc}), opens it. It answers in words. The server decides what the link allows.
func (shu *shareUI) useShareLink(token string) string {
	if enc.Target() == "server" {
		return T("links.incoming.encrypted", "A link cannot be used while the encrypted store lives on the server. Switch the store to this browser first.")
	}
	if _, ok := shu.serverStore(); !ok {
		return T("links.incoming.noServer", "There is no server to use it with. Confirm a server below, then open the address again.")
	}
	shu.token = token
	shu.applyServerTarget()
	shu.deps.People().Links.InUse = true
	shu.deps.Saver().Pending.Run(func(ctx context.Context) error {
		if err := shu.deps.Saver().SetTarget(ctx, serverTarget); err != nil {
			return err
		}
		if doc := pageDoc(); doc != "" {
			return shu.deps.Saver().Open(ctx, doc)
		}
		return nil
	})
	return T("links.incoming.started", "The link is in use. Documents it allows are in the Save tab.")
}

// stopShareLink forgets the link: the server target goes back to sending only the person's own sign-in.
func (shu *shareUI) stopShareLink() {
	shu.token = ""
	shu.applyServerTarget()
	shu.deps.People().Links.InUse = false
	shu.deps.People().Links.IncomingNote = ""
	shu.deps.People().Rerender()
}

// applyServerTarget makes the server a save target while a server is confirmed, and removes it when the
// person forgets the server. It draws nothing (the page is not drawn yet when it first runs).
func (shu *shareUI) applyServerTarget() {
	if enc.Target() == "server" {
		return // the encrypted store on the server is the server target
	}
	if t, ok := shu.serverStore(); ok {
		shu.deps.Saver().Saver.AddTarget(t)
		return
	}
	shu.deps.Saver().Saver.RemoveTarget(serverTarget)
}

// syncServerTarget follows a change of the confirmed server: the target comes or goes, and when the
// saver was on the server it goes back to the browser (a document saved there stays there).
func (shu *shareUI) syncServerTarget() {
	if enc.Target() == "server" {
		shu.deps.Enc().Render()
		return // the encrypted store's own target stays; changing the server takes effect at the next load
	}
	if _, ok := shu.serverStore(); !ok {
		if where, _ := shu.deps.Saver().Where(); where == serverTarget {
			shu.deps.Saver().Pending.Run(func(ctx context.Context) error {
				err := shu.deps.Saver().SetTarget(ctx, "browser")
				shu.deps.Saver().Saver.RemoveTarget(serverTarget)
				return err
			})
			return
		}
	}
	shu.applyServerTarget()
	shu.deps.Enc().Render()
}

//go:build js && wasm

package enc

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"syscall/js"

	"github.com/elaous/gojiberry/components"
	"github.com/elaous/opendocs/dirclient"
	"github.com/elaous/opendocs/encstore"
	"github.com/elaous/opendocs/internal/localstore"
	"github.com/elaous/opendocs/internal/policy"
	"github.com/elaous/opendocs/internal/uikit"
	"github.com/elaous/xango"
)

// The key directory of a docstore server, for the People tab: find a person by e-mail (the
// verified or label-only mark comes from what the server answered) and "Publish my keys". The page
// has no sign-in of its own, so the server and, if it needs one, a session token are settings kept
// in this browser (localStorage). The calls go through dirclient.Directory, so they follow the API
// when it changes.
//
// What the directory is given, and what it can say, makes its address a trust decision, so a link
// does not make it: a page opened with ?docstore=https://host only OFFERS the address, and nothing
// is sent to it until the person has confirmed it in a dialog that names the host. The address must
// be https (http only for a host on this machine), it is confirmed again whenever it changes, a
// session token belongs to one address and is dropped when the address changes (the token field is
// a password field), and every "verified" mark says which host it is that vouches for it.

const (
	DirURLKey      = "showcase-enc:docstore"
	DirOKKey       = "showcase-enc:docstore-ok"   // the address the person confirmed
	DirTokenKey    = "showcase-enc:docstoken"     // the session token
	DirTokenURLKey = "showcase-enc:docstoken-for" // the address the token was given for
	dirRequireKey  = "showcase-enc:require-owner" // "1": do not rely on a key of an address with no owner key
)

// Host is what the directory and owner code needs of the page.
type Host struct {
	Ask      func(label, message string, do func()) // nil until main.go sets it
	Render   func()                                 // nil until main.go sets it
	Changed  func()                                 // after the server address was confirmed or forgotten
	Run      func(func(context.Context) error)
	Busy     func() bool
	Store    func() *encstore.Store
	Pick     func(key string)
	Location func() []xango.Node
}

type Dir struct {
	url, token string // the confirmed directory and its token: the only address anything is sent to
	urlDraft   string
	// requireOwner is the person's setting: a key of an address that has not enrolled an owner key is shown
	// without the verified mark and with a note to confirm its fingerprint another way.
	requireOwner bool
	tokenDraft   string
	dir          dirclient.Directory
	// offer is an address that was put forward (by a link, or found in storage without the
	// person's confirmation) and waits for the person to confirm it; refused says why one was not
	// even offered.
	offer, refused string
	Host           Host

	email    string
	rows     []components.DirRow
	searched bool
	// verified is what the directory said of each fingerprint in the last lookup; verifiedAdded of
	// the keys that were added from a verified row. Never set from what was pasted.
	verified      map[string]bool
	verifiedAdded map[string]bool
	// marks and marksAdded are the stronger marks of the same fingerprints (attested, owner-signed).
	marks, marksAdded map[string]dirMarks
	// keys is the last lookup as the client saw it, for the owner keys the person may confirm.
	keys      []dirclient.Key
	keysEmail string
	notice    string

	owner ownerUI // the owner key of my address

	demoToken string // from the server's /demo/provider-session, for the demo server only
}

func NewDir() *Dir {
	d := &Dir{verified: map[string]bool{}, verifiedAdded: map[string]bool{}, marks: map[string]dirMarks{}, marksAdded: map[string]dirMarks{}}
	if stored := localstore.Get(DirURLKey); stored != "" {
		switch clean, _, confirmed, err := storedAddress(); {
		case err != nil:
			d.refused = uikit.T("dir.refused", "The key directory address %q was not used: %s", stored, err.Error())
			localstore.Set(DirURLKey, "")
		case !confirmed:
			d.offer = clean // saved, never confirmed here: asked about like a new one
		default:
			d.url = clean
		}
	}
	// The token belongs to the address it was given for.
	d.requireOwner = localstore.Get(dirRequireKey) == "1"
	d.token = localstore.Get(DirTokenKey)
	if d.token != "" && (d.url == "" || localstore.Get(DirTokenURLKey) != d.url) {
		d.token = ""
		localstore.Set(DirTokenKey, "")
		localstore.Set(DirTokenURLKey, "")
	}
	if q := js.Global().Get("location").Get("search").String(); q != "" {
		if v, err := url.ParseQuery(strings.TrimPrefix(q, "?")); err == nil {
			if u := strings.TrimSpace(v.Get("docstore")); u != "" {
				// Never applied from a link: offered, and the person decides.
				if clean, _, err := policy.CheckDirURL(u); err != nil {
					d.refused = uikit.T("dir.refused", "The key directory address %q was not used: %s", u, err.Error())
				} else if clean != d.url {
					d.offer = clean
				}
			}
		}
	}
	d.urlDraft = d.url
	d.connect()
	return d
}

// setRequireOwner keeps the setting and builds the client again with it.
func (d *Dir) setRequireOwner(on bool) {
	d.requireOwner = on
	if on {
		localstore.Set(dirRequireKey, "1")
	} else {
		localstore.Set(dirRequireKey, "")
	}
	d.rows, d.searched = nil, false // the last answer was read under the other setting
	d.connect()
	d.Host.Render()
}

func (d *Dir) notifyChanged() {
	if d.Host.Changed != nil {
		d.Host.Changed()
	}
}

// Hostname is the host of the confirmed directory, which every verified mark names.
func (d *Dir) Hostname() string {
	if _, h, err := policy.CheckDirURL(d.url); err == nil {
		return h
	}
	return ""
}

// verifiedBy is the host to put on a verified mark (none for a mark that is not one).
func (d *Dir) verifiedBy(verified bool) string {
	if verified {
		return d.Hostname()
	}
	return ""
}

// use makes clean the directory (the person confirmed it). A new address drops the session token:
// it was given for the old one. The same address keeps it.
func (d *Dir) use(clean, token string) {
	if clean != d.url {
		d.token = ""
	}
	if token != "" {
		d.token = token
	}
	d.url, d.offer, d.refused = clean, "", ""
	d.urlDraft, d.tokenDraft = clean, ""
	d.demoToken, d.rows, d.searched, d.notice = "", nil, false, ""
	d.verified, d.verifiedAdded = map[string]bool{}, map[string]bool{}
	d.marks, d.marksAdded, d.keys = map[string]dirMarks{}, map[string]dirMarks{}, nil
	localstore.Set(DirURLKey, clean)
	localstore.Set(DirOKKey, clean)
	localstore.Set(DirTokenKey, d.token)
	if d.token != "" {
		localstore.Set(DirTokenURLKey, clean)
	} else {
		localstore.Set(DirTokenURLKey, "")
	}
	d.connect()
	d.notifyChanged()
}

// clear forgets the directory and its token.
func (d *Dir) clear() {
	d.url, d.token, d.offer, d.refused = "", "", "", ""
	d.urlDraft, d.tokenDraft, d.demoToken, d.rows, d.searched, d.notice = "", "", "", nil, false, ""
	d.verified, d.verifiedAdded = map[string]bool{}, map[string]bool{}
	d.marks, d.marksAdded, d.keys = map[string]dirMarks{}, map[string]dirMarks{}, nil
	for _, k := range []string{DirURLKey, DirOKKey, DirTokenKey, DirTokenURLKey} {
		localstore.Set(k, "")
	}
	d.connect()
	d.notifyChanged()
}

// confirm asks about an address before it is used: the dialog names the host, and says what the
// directory is given.
func (d *Dir) confirm(clean, token string) {
	_, host, _ := policy.CheckDirURL(clean)
	do := func() { d.use(clean, token); d.Host.Render() }
	if d.Host.Ask == nil {
		return
	}
	d.Host.Ask(uikit.T("dir.useHost", "Use %s", host),
		uikit.T("dir.confirmUse", "Use %s as the key directory? It is sent the e-mail addresses you look up and your session token, and the keys it answers with are shown as verified by it. Only use a server you trust: an address you were sent in a link is not a reason to.", host), do)
	d.Host.Render()
}

func (d *Dir) connect() {
	d.dir = nil
	if _, _, err := policy.CheckDirURL(d.url); err == nil {
		c := &dirclient.Client{Base: d.url, Token: d.SessionToken, RequireOwner: d.requireOwner}
		c.OnState = func(st string) { localstore.Set(watchStateKey+d.url, st) }
		d.dir = c
	}
	d.LoadOwner()
	d.loadWatch()
}

// SessionToken is the token the person set, or, for the demo server (it hands one out at
// /demo/provider-session; a real server has no such route), that one.
func (d *Dir) SessionToken(ctx context.Context) (string, error) {
	if d.token != "" {
		return d.token, nil
	}
	if d.demoToken != "" {
		return d.demoToken, nil
	}
	asked := d.url
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(asked, "/")+"/demo/provider-session", nil)
	if err != nil {
		return "", nil
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", nil // not a demo server: no token, and the directory says sign in
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", nil
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<10))
	if err != nil {
		return "", nil
	}
	token := strings.TrimSpace(string(b))
	if d.url != asked {
		return token, nil // the address changed while asking: not kept
	}
	d.demoToken = token
	return d.demoToken, nil
}

// dirMarks are the marks beyond "verified" that a row earned: what this client checked itself.
type dirMarks struct{ Attested, OwnerSigned, OwnerEnrolled bool }

// dirRows turns a lookup into the picker's rows. The marks are what the client proved (the key's own
// attestation, an owner signature by a key somebody confirmed), never the server's word alone.
func (d *Dir) dirRows(keys []dirclient.Key) []components.DirRow {
	rows := make([]components.DirRow, 0, len(keys))
	for _, k := range keys {
		rows = append(rows, components.DirRow{Label: k.Label, Type: k.Type, Fingerprint: k.Fingerprint, Key: k.Key, Verified: k.Verified,
			VerifiedBy: d.verifiedBy(k.Verified), Attested: k.Attested, OwnerSigned: k.OwnerSigned, OwnerEnrolled: k.OwnerEnrolled, Note: SeqNote(k)})
	}
	return rows
}

// Decorate gives a recipient row the marks the directory earned for its fingerprint (added: the
// ones it had when the key was added).
func (d *Dir) Decorate(r *components.RecipientRow, added bool) {
	v, m := d.verified[r.Fingerprint], d.marks[r.Fingerprint]
	if added {
		v, m = d.verifiedAdded[r.Fingerprint], d.marksAdded[r.Fingerprint]
	}
	r.Verified, r.VerifiedBy = v, d.verifiedBy(v)
	r.Attested, r.OwnerSigned, r.OwnerEnrolled = v && m.Attested, v && m.OwnerSigned, v && m.OwnerEnrolled
}

// Wire plugs the directory into the Recipients props: the picker, and Publish.
func (d *Dir) Wire(props *components.RecipientsProps) {
	if d.dir == nil {
		return
	}
	props.Directory = func(ctx context.Context, email string) ([]components.DirRow, error) {
		keys, err := d.dir.Lookup(ctx, email)
		unenrolled := errors.Is(err, dirclient.ErrUnenrolled)
		if err != nil && !unenrolled {
			return nil, DirError(err)
		}
		if unenrolled {
			// The rows are shown, but the server's word alone is not a verification: no verified mark, and the
			// person is told to confirm the fingerprint another way before adding the key.
			for i := range keys {
				if !keys[i].OwnerEnrolled {
					keys[i].Verified = false
				}
			}
		}
		d.keys, d.keysEmail = keys, email
		rows := d.dirRows(keys)
		if unenrolled {
			for i := range rows {
				if rows[i].Note == "" {
					rows[i].Note = uikit.T("dir.unenrolledNote", "This address has no owner key, so only the server's word ties this key to it. Confirm the fingerprint another way (in person, or by a call) before adding it.")
				}
			}
		}
		return rows, nil
	}
	props.DirEmail = d.email
	props.OnDirEmail = func(v string) { d.email = v; d.Host.Render() }
	props.OnDirResults = func(email string, rows []components.DirRow) {
		d.rows, d.searched = rows, true
		d.verified, d.marks = map[string]bool{}, map[string]dirMarks{}
		for _, r := range rows {
			if r.Verified {
				d.verified[r.Fingerprint] = true
			}
			d.marks[r.Fingerprint] = dirMarks{Attested: r.Attested, OwnerSigned: r.OwnerSigned, OwnerEnrolled: r.OwnerEnrolled}
		}
	}
	props.DirResults, props.DirSearched = d.rows, d.searched
	props.OnPick = func(r components.DirRow) { d.Host.Pick(r.Key); d.Host.Render() }
	props.Publish = func(ctx context.Context) error { return d.publish(ctx) }
	props.PublishNotice = d.notice
}

// publish publishes the owner's keys that are meant to be found (a passkey's and an SSH key's;
// never a recovery key, which stays offline) for the signed-in account's address.
func (d *Dir) publish(ctx context.Context) error {
	d.notice = ""
	n := 0
	for _, o := range d.Host.Store().Owners() {
		if o.Kind == encstore.KindRecovery {
			continue
		}
		// the proof of possession needs the private side, which is held only while that key is unlocked
		id, _ := d.Host.Store().IdentityFor(o.Public)
		req := dirclient.PublishRequest{Key: o.Public, Label: o.Label, Identity: id, Email: d.owner.email, Owner: d.owner.key}
		if _, err := d.dir.Publish(ctx, req); err != nil {
			return DirError(err)
		}
		n++
	}
	if n == 0 {
		d.notice = uikit.T("dir.nothingToPublish", "There is no key to publish: recovery keys are never published.")
		return nil
	}
	d.notice = uikit.T("dir.published", "%d key(s) published for your address. Others who look you up see them marked verified.", n)
	return nil
}

// SettingsPanel is where the directory server and token are set.
func (d *Dir) SettingsPanel() []xango.Node {
	status := uikit.T("dir.unset", "No key directory is set: pick people by pasting their keys. Set a docstore server to find them by e-mail and to publish your keys.")
	if d.dir != nil {
		status = uikit.T("dir.using", "Key directory: %s", d.url)
	}
	input := func(id, typ, label, value string, on func(string)) xango.Node {
		return xango.El("input", []xango.Attr{xango.A("type", typ), xango.A("id", id), xango.A("value", value), xango.A("aria-label", label), xango.A("placeholder", label),
			xango.A("autocomplete", "off"), xango.A("style", "width:100%;box-sizing:border-box;font-size:12px;margin:2px 0"),
			xango.On("input", func(ev xango.Event) { on(xango.EventValue[string](ev)) })})
	}
	nodes := []xango.Node{uikit.Para("dir-status", status, false)}
	nodes = append(nodes, components.Checkbox(components.CheckboxProps{
		Label:    uikit.T("dir.requireOwner", "Do not count a key as verified when its address has no owner key (then confirm its fingerprint another way)"),
		Checked:  d.requireOwner,
		OnChange: func(on bool) { d.setRequireOwner(on) },
	}))
	if d.dir != nil {
		if Target() != "server" {
			nodes = append(nodes, uikit.Para("dir-server-store", uikit.T("dir.serverStore", "Documents can also be saved to this server (Save tab, Save to). The server can read them."), false))
		}
		nodes = append(nodes, d.Host.Location()...)
	}
	if d.refused != "" {
		nodes = append(nodes, uikit.Para("dir-refused", d.refused, true))
	}
	if d.offer != "" {
		_, host, _ := policy.CheckDirURL(d.offer)
		nodes = append(nodes, xango.El("div", []xango.Attr{xango.A("id", "dir-offer"), xango.A("style", "border:1px solid #d97706;border-radius:6px;padding:8px;margin:6px 0")},
			uikit.Para("dir-offer-text", uikit.T("dir.offer", "This page was opened with, or has saved, the key directory address %s. Nothing has been sent to it. Use it only if you trust %s.", d.offer, host), false),
			xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:6px")},
				uikit.Button("dir-offer-review", uikit.T("dir.offerReview", "Review and use %s…", host), func() { d.confirm(d.offer, "") }, false),
				uikit.Button("dir-offer-ignore", uikit.T("dir.offerIgnore", "Ignore it"), func() {
					d.offer = ""
					if _, _, confirmed, _ := storedAddress(); localstore.Get(DirURLKey) != "" && !confirmed {
						localstore.Set(DirURLKey, "")
					}
					d.Host.Render()
				}, false))))
	}
	nodes = append(nodes,
		input("dir-url", "text", uikit.T("dir.urlLabel", "Docstore server address (https://…)"), d.urlDraft, func(v string) { d.urlDraft = v }),
		input("dir-token", "password", tokenLabel(d), d.tokenDraft, func(v string) { d.tokenDraft = v }),
		xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:6px")},
			uikit.Button("dir-save", uikit.T("dir.save", "Use this key directory"), func() { d.save() }, false),
			uikit.Button("dir-clear", uikit.T("dir.clear", "Stop using a key directory"), func() { d.clear(); d.Host.Render() }, d.url == "" && d.offer == "")))
	nodes = append(nodes, d.confirmPanel()...)
	nodes = append(nodes, d.ownerPanel()...)
	return []xango.Node{xango.El("div", []xango.Attr{xango.A("id", "dir-settings"), xango.A("style", "margin-top:1em;border-top:1px solid #d1d5db;padding-top:8px")}, nodes...)}
}

func tokenLabel(d *Dir) string {
	if d.token != "" {
		return uikit.T("dir.tokenSet", "A session token is set for this server (type a new one to replace it)")
	}
	return uikit.T("dir.tokenLabel", "Session token, if the server needs one")
}

// save applies what was typed: an unchanged address only changes the token; a new one is checked
// and then confirmed in a dialog that names its host before anything uses it.
func (d *Dir) save() {
	raw := strings.TrimSpace(d.urlDraft)
	if raw == "" {
		d.clear()
		d.Host.Render()
		return
	}
	clean, _, err := policy.CheckDirURL(raw)
	if err != nil {
		d.refused = uikit.T("dir.refused", "The key directory address %q was not used: %s", raw, err.Error())
		d.Host.Render()
		return
	}
	d.refused = ""
	token := strings.TrimSpace(d.tokenDraft)
	if clean == d.url {
		d.use(clean, token)
		d.Host.Render()
		return
	}
	d.confirm(clean, "") // a token typed for another address is dropped: it is given once the address is confirmed
}

// URL is the confirmed directory address ("" none).
func (d *Dir) URL() string { return d.url }

// Token is the session token kept for the confirmed address.
func (d *Dir) Token() string { return d.token }

// Offer is an address put forward that waits for the person to confirm it.
func (d *Dir) Offer() string { return d.offer }

// Refused says why an address was not even offered.
func (d *Dir) Refused() string { return d.refused }

// OwnerKey is the owner-key signer, or nil.
func (d *Dir) OwnerKey() dirclient.OwnerSigner { return d.owner.key }

// AdoptMarks copies fp's marks to the added-key marks.
func (d *Dir) AdoptMarks(fp string) {
	d.verifiedAdded[fp] = d.verified[fp]
	d.marksAdded[fp] = d.marks[fp]
}

// storedAddress is the saved key directory address, cleaned, and whether the person confirmed it.
func storedAddress() (clean, host string, confirmed bool, err error) {
	stored := localstore.Get(DirURLKey)
	if stored == "" {
		return "", "", false, nil
	}
	if clean, host, err = policy.CheckDirURL(stored); err != nil {
		return "", "", false, err
	}
	return clean, host, localstore.Get(DirOKKey) == clean, nil
}

// ConfirmedServer is the address and host of the server the person confirmed; ok is false when there is none.
func ConfirmedServer() (clean, host string, ok bool) {
	clean, host, confirmed, err := storedAddress()
	if err != nil || !confirmed || clean == "" {
		return "", "", false
	}
	return clean, host, true
}

// ServerToken returns a bearer-token source for the server at clean: the live directory's while it is
// that server, else the token saved at load.
func ServerToken(clean string, live func() *Dir) func(ctx context.Context) (string, error) {
	boot := &Dir{url: clean}
	if tok := localstore.Get(DirTokenKey); tok != "" && localstore.Get(DirTokenURLKey) == clean {
		boot.token = tok
	}
	return func(ctx context.Context) (string, error) {
		if live != nil {
			if d := live(); d != nil && d.url == clean {
				return d.SessionToken(ctx)
			}
		}
		return boot.SessionToken(ctx)
	}
}

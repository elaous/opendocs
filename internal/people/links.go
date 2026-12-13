package people

import (
	"context"
	"strings"
	"time"

	"github.com/elaous/gojiberry/docstore"
	"github.com/elaous/opendocs/internal/uikit"
	"github.com/elaous/xango"
)

// Share links (roadmap 75) in the People tab. The model is docstore.ACL, the one a server enforces: a
// link has a role (view or edit) and an end, the list keeps only a hash of its token, an expired or revoked
// link opens nothing, and "who can see this" is built from the same list the server checks. Here the list
// lives in memory like the people above it; against a server, HTTPAdapter.CreateLink, RevokeLink and
// LoadACL do the same over HTTP.

// linkLives are the lifetimes the person can choose; there is no "never".
var linkLives = []struct {
	key  string
	life time.Duration
}{
	{"1h", time.Hour},
	{"1d", 24 * time.Hour},
	{"7d", 7 * 24 * time.Hour},
	{"30d", 30 * 24 * time.Hour},
}

// personLives are the ends the person can give to someone they add by name; the first is no end.
var personLives = []struct {
	key  string
	life time.Duration
}{
	{"never", 0},
	{"1d", 24 * time.Hour},
	{"7d", 7 * 24 * time.Hour},
	{"30d", 30 * 24 * time.Hour},
}

// linksUI is the state of the share links section.
type Links struct {
	people *State
	role   docstore.Role // the role of the next link
	life   string        // a key of linkLives
	// created is the link just made, shown once: the token is not kept anywhere the page can show it again.
	created string
	// tried is the token being checked, and result what it gives.
	tried, result string
	err           string // why a link could not be made
	now           func() time.Time
	base          func() string // the page address a share token is appended to
	// personLife is a key of personLives: how long the people added next keep their access.
	personLife string
	// incoming is a share token found in the address when the page opened (#share=). It is offered to the
	// person and used only when they choose; use applies it and says what happened, stop takes it back.
	Incoming     string
	Use          func(token string) string
	Stop         func()
	InUse        bool
	IncomingNote string
}

func newLinks(p *State, base func() string) *Links {
	return &Links{people: p, base: base, role: docstore.RoleViewer, life: "7d", personLife: "never", now: time.Now}
}

func (l *Links) personDuration() time.Duration {
	for _, c := range personLives {
		if c.key == l.personLife {
			return c.life
		}
	}
	return 0
}

func personLifeLabel(key string) string {
	switch key {
	case "1d":
		return uikit.T("links.life.1d", "1 day")
	case "7d":
		return uikit.T("links.life.7d", "7 days")
	case "30d":
		return uikit.T("links.life.30d", "30 days")
	}
	return uikit.T("links.personNever", "Until I remove them")
}

// offer is the notice for a share link that came with the address. It asks; it changes nothing by itself.
func (l *Links) offer() xango.Node {
	if l.Incoming == "" && !l.InUse && l.IncomingNote == "" {
		return xango.Frag()
	}
	nodes := []xango.Node{xango.El("h4", []xango.Attr{xango.A("id", "incoming-heading")}, xango.Text(uikit.T("links.incoming.title", "This address has a share link")))}
	switch {
	case l.InUse:
		nodes = append(nodes, xango.El("p", []xango.Attr{xango.A("id", "incoming-text")}, xango.Text(uikit.T("links.incoming.inUse", "The link is in use in this tab. It opens what it allows and nothing more."))),
			uikit.Button("incoming-stop", uikit.T("links.incoming.stop", "Stop using it"), l.Stop, false))
	case l.Incoming != "":
		nodes = append(nodes, xango.El("p", []xango.Attr{xango.A("id", "incoming-text")}, xango.Text(uikit.T("links.incoming.ask", "Someone sent you a link to a document. Use it to open that document from your server? Nothing happens until you choose."))),
			uikit.Button("incoming-use", uikit.T("links.incoming.use", "Use this link"), func() {
				l.IncomingNote = l.Use(l.Incoming)
				l.Incoming = ""
				l.people.rerender()
			}, false),
			uikit.Button("incoming-ignore", uikit.T("links.incoming.ignore", "Ignore it"), func() { l.Incoming = ""; l.people.rerender() }, false))
	}
	if l.IncomingNote != "" {
		nodes = append(nodes, xango.El("p", []xango.Attr{xango.A("id", "incoming-note"), xango.A("role", "status")}, xango.Text(l.IncomingNote)))
	}
	return xango.El("section", []xango.Attr{xango.A("id", "incoming"), xango.A("aria-labelledby", "incoming-heading")}, nodes...)
}

func (l *Links) lifetime() time.Duration {
	for _, c := range linkLives {
		if c.key == l.life {
			return c.life
		}
	}
	return docstore.DefaultLinkLife
}

// roleLabel says what a role lets a person do, in plain words.
func roleLabel(role string) string {
	switch role {
	case "owner":
		return uikit.T("links.role.owner", "Owner: full access")
	case string(docstore.RoleEditor):
		return uikit.T("links.role.edit", "Can edit")
	}
	return uikit.T("links.role.view", "Can view and comment")
}

func lifeLabel(key string) string {
	switch key {
	case "1h":
		return uikit.T("links.life.1h", "1 hour")
	case "1d":
		return uikit.T("links.life.1d", "1 day")
	case "30d":
		return uikit.T("links.life.30d", "30 days")
	}
	return uikit.T("links.life.7d", "7 days")
}

func (l *Links) create() {
	if a, id, ok := l.people.server(); ok {
		go func() { // the server makes the link and keeps only its hash
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			token, _, _, err := a.CreateLink(ctx, id, l.role, l.lifetime())
			if err != nil {
				l.err = err.Error()
				l.people.rerender()
				return
			}
			l.err = ""
			l.created = l.base() + "#share=" + token
			l.people.load(a, id)
		}()
		return
	}
	token, err := docstore.NewShareToken()
	if err != nil {
		l.err = err.Error()
		l.people.rerender()
		return
	}
	if _, _, err := l.people.acl.AddLink(token, l.role, l.now(), l.lifetime()); err != nil {
		l.err = err.Error()
		l.people.rerender()
		return
	}
	l.err = ""
	l.created = l.base() + "#share=" + token
	l.people.rerender()
}

func (l *Links) check() {
	token := strings.TrimSpace(l.tried)
	if i := strings.LastIndex(token, "share="); i >= 0 {
		token = token[i+len("share="):]
	}
	now := l.now()
	role := l.people.acl.LinkRole(token, now)
	switch {
	case token == "":
		l.result = ""
	case role == "":
		l.result = uikit.T("links.refused", "This link does not work. It has ended, it was revoked, or it is for another document.")
	default:
		l.result = uikit.T("links.works", "This link works: %s, until %s.", roleLabel(string(role)), uikit.When(l.people.acl.Links[docstore.LinkID(token)].Expires))
	}
	l.people.rerender()
}

func personLifeOptions() [][2]string {
	var out [][2]string
	for _, c := range personLives {
		out = append(out, [2]string{c.key, personLifeLabel(c.key)})
	}
	return out
}

// panel is the section: make a link, check one, and the list of who can see the document.
func (l *Links) panel() xango.Node {
	now := l.now()
	acl := l.people.acl
	acl.PruneLinks(now) // an expired link drops off the list as soon as it ends (acl is a copy of the struct; the map is shared)
	var lives [][2]string
	for _, c := range linkLives {
		lives = append(lives, [2]string{c.key, lifeLabel(c.key)})
	}
	nodes := []xango.Node{
		xango.El("h4", []xango.Attr{xango.A("id", "links-heading")}, xango.Text(uikit.T("links.heading", "Share with a link"))),
		xango.El("p", []xango.Attr{xango.A("id", "links-intro"), xango.A("style", "font-size:13px")}, xango.Text(uikit.T("links.intro", "Anyone who has the link gets the access you choose. It ends on its own, or when you revoke it. A link cannot change who has access. It cannot delete the document."))),
		xango.El("p", []xango.Attr{xango.A("id", "links-comment-note"), xango.A("style", "font-size:13px")}, xango.Text(uikit.T("links.commentNote", "Can view and comment: on a document shared live this is enforced by the hub: a viewer can add comments and replies under their own name and can change nothing else. On a document that is only saved on a server, the server cannot tell a comment from an edit (comments are stored inside the document), so there Can view lets the person read and the server refuses any write."))),
		xango.El("h4", []xango.Attr{xango.A("id", "links-enc-heading")}, xango.Text(uikit.T("links.encHeading", "What encryption protects"))),
		xango.El("p", []xango.Attr{xango.A("id", "links-enc-protects"), xango.A("style", "font-size:13px")}, xango.Text(uikit.T("links.encProtects", "In the encrypted store the server keeps scrambled text. It cannot read your documents. A link or a grant alone does not give a key."))),
		xango.El("p", []xango.Attr{xango.A("id", "links-enc-not"), xango.A("style", "font-size:13px")}, xango.Text(uikit.T("links.encNot", "Encryption does not hide a document from someone you let in. They can read it, copy it and pass it on. It does not hide that the document exists, or when it changed, or how big it is. A link works for anyone who holds it."))),
		xango.El("fieldset", []xango.Attr{xango.A("id", "links-new"), xango.A("style", "border:0;padding:0;margin:6px 0")},
			xango.El("legend", nil, xango.Text(uikit.T("links.new", "New link"))),
			uikit.SelectOf("link-role", uikit.T("links.accessLabel", "Access"), string(l.role), [][2]string{
				{string(docstore.RoleViewer), roleLabel(string(docstore.RoleViewer))},
				{string(docstore.RoleEditor), roleLabel(string(docstore.RoleEditor))},
			}, func(v string) { l.role = docstore.Role(v) }),
			uikit.SelectOf("link-life", uikit.T("links.lifeLabel", "Ends after"), l.life, lives, func(v string) { l.life = v }),
			uikit.Button("link-create", uikit.T("links.create", "Create link"), l.create, false)),
	}
	if l.err != "" {
		nodes = append(nodes, xango.El("p", []xango.Attr{xango.A("id", "link-error"), xango.A("role", "alert")}, xango.Text(l.err)))
	}
	if l.created != "" {
		nodes = append(nodes, xango.El("div", []xango.Attr{xango.A("id", "link-new-box"), xango.A("role", "status")},
			xango.El("label", []xango.Attr{xango.A("for", "link-new-url")}, xango.Text(uikit.T("links.once", "Your new link. It is shown only now. Copy it before you leave."))),
			xango.El("input", []xango.Attr{xango.A("id", "link-new-url"), xango.A("readonly", "readonly"), xango.A("style", "width:100%"), xango.A("value", l.created)}),
			uikit.Button("link-dismiss", uikit.T("links.done", "Done"), func() { l.created = ""; l.people.rerender() }, false)))
	}
	nodes = append(nodes,
		xango.El("h4", []xango.Attr{xango.A("id", "person-life-heading")}, xango.Text(uikit.T("links.personHeading", "People you add by name"))),
		uikit.SelectOf("person-life", uikit.T("links.personLifeLabel", "They keep access"), l.personLife, personLifeOptions(), func(v string) { l.personLife = v }),
		xango.El("h4", []xango.Attr{xango.A("id", "link-check-heading")}, xango.Text(uikit.T("links.checkHeading", "Check a link"))),
		xango.El("label", []xango.Attr{xango.A("for", "link-try"), xango.A("style", "display:block;font-size:13px")}, xango.Text(uikit.T("links.tryLabel", "Paste a link to see what it allows now"))),
		xango.El("input", []xango.Attr{xango.A("id", "link-try"), xango.A("style", "width:100%"), xango.A("value", l.tried),
			xango.On("input", func(e xango.Event) { l.tried = xango.EventValue[string](e) })}),
		uikit.Button("link-check", uikit.T("links.check", "Check"), l.check, false),
		xango.El("p", []xango.Attr{xango.A("id", "link-result"), xango.A("role", "status"), xango.A("style", "font-size:13px")}, xango.Text(l.result)),
		xango.El("h4", []xango.Attr{xango.A("id", "who-heading")}, xango.Text(uikit.T("links.whoHeading", "Who can see this"))),
	)
	var items []xango.Node
	for _, v := range acl.WhoCanSee(now) {
		var text string
		var extra []xango.Node
		switch v.Kind {
		case "link":
			text = uikit.T("links.item", "Link ending %s: %s", uikit.When(v.Expires), roleLabel(v.Role))
			id := v.ID
			extra = append(extra, uikit.Button("revoke-"+id[:12], uikit.T("links.revoke", "Revoke"), func() {
				l.result = ""
				if a, doc, ok := l.people.server(); ok {
					go func() {
						ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
						defer cancel()
						if err := a.RevokeLink(ctx, doc, id); err != nil {
							l.err = err.Error()
						}
						l.people.load(a, doc)
					}()
					return
				}
				l.people.acl.RevokeLink(id)
				l.people.rerender()
			}, false))
		case "owner":
			text = v.ID + ": " + roleLabel("owner")
		default:
			text = v.ID + ": " + roleLabel(v.Role)
			if !v.Expires.IsZero() {
				text = uikit.T("links.personUntil", "%s: %s, until %s", v.ID, roleLabel(v.Role), uikit.When(v.Expires))
			}
		}
		attrs := []xango.Attr{xango.A("data-kind", v.Kind), xango.A("data-role", v.Role)}
		if !v.Expires.IsZero() {
			attrs = append(attrs, xango.A("data-expires", v.Expires.UTC().Format(time.RFC3339)))
		}
		items = append(items, xango.El("li", attrs, append([]xango.Node{xango.Text(text + " ")}, extra...)...))
	}
	nodes = append(nodes, xango.El("ul", []xango.Attr{xango.A("id", "who-list"), xango.A("aria-labelledby", "who-heading"), xango.A("style", "font-size:13px")}, items...))
	return xango.Frag(l.offer(), xango.El("section", []xango.Attr{xango.A("id", "links"), xango.A("aria-labelledby", "links-heading")}, nodes...))
}

// state is what #state shows of the links, for the tests.
func (l *Links) Snapshot() map[string]any {
	var out []map[string]any
	for _, v := range l.people.acl.WhoCanSee(l.now()) {
		if v.Kind == "link" {
			out = append(out, map[string]any{"role": v.Role, "expires": v.Expires.UTC().Format(time.RFC3339)})
		}
	}
	return map[string]any{"links": out, "incoming": l.Incoming != "", "inUse": l.InUse}
}

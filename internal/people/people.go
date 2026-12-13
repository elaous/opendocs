package people

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/elaous/gojiberry/components"
	"github.com/elaous/gojiberry/docstore"
	"github.com/elaous/gojiberry/user"
	"github.com/elaous/xango"
)

// peopleState is who can open the document, held in memory here: a real app keeps
// the ACL where its documents are (docstore's /docs/{id}/acl) and plugs those
// calls into the same props.
type State struct {
	acl         docstore.ACL
	draft, role string
	pending     *components.Pending
	rerender    func()
	Links       *Links // share links (links.go)

	// remote, when set, gives the server's adapter and the id of the document open there (ok false: the
	// document is not on a server). Then the list below is the server's: read from it, and every change is sent.
	Remote    func() (a *docstore.HTTPAdapter, id string, ok bool)
	syncedFor string // the document whose list was asked for
	note      string // how the server answered, in words
}

// New is the people of a document; pageBase is the page address share tokens are appended to.
func New(owner string, rerender func(), pageBase func() string) *State {
	p := &State{acl: docstore.ACL{Owner: owner}, pending: components.NewPending(rerender), rerender: rerender}
	p.Links = newLinks(p, pageBase)
	return p
}

// Panel is the People tab.
func (p *State) Panel(confirm func(string, func())) xango.Node {
	p.sync()
	return xango.Frag(p.serverNote(), p.peoplePanel(confirm), p.Links.panel())
}

func (p *State) peoplePanel(confirm func(string, func())) xango.Node {
	return components.People(components.PeopleProps{
		Confirm: confirm,
		People:  p.List(), Self: p.acl.Owner, Pending: p.pending,
		Draft: p.draft, DraftRole: p.role,
		OnDraft: func(id, role string) { p.draft, p.role = id, role; p.rerender() },
		Invite: func(ctx context.Context, id, role string) error {
			if err := p.acl.GrantFor(id, docstore.Role(role), p.Links.now(), p.Links.personDuration()); err != nil {
				return err
			}
			p.draft = ""
			return p.send(ctx)
		},
		SetRole: func(ctx context.Context, id, role string) error {
			if err := p.acl.Grant(id, docstore.Role(role)); err != nil {
				return err
			}
			return p.send(ctx)
		},
		Remove: func(ctx context.Context, id string) error {
			if err := p.acl.Revoke(id); err != nil {
				return err
			}
			return p.send(ctx)
		},
	})
}

// handles gives each person with access the handle a comment can name them by (their user name, else the part of
// the address before the @, in letters, digits, "_", "." and "-"), keyed by the address in lower case. Two people
// who would share a handle get "-2", "-3" in the order of the list, so the handles are stable while the list is.
func (p *State) handles() map[string]string {
	out := map[string]string{}
	taken := map[string]bool{}
	for _, person := range p.List() {
		addr := strings.ToLower(strings.TrimSpace(person.Email))
		if addr == "" {
			addr = strings.ToLower(strings.TrimSpace(person.ID))
		}
		base := person.Username
		if base == "" {
			base, _, _ = strings.Cut(addr, "@")
		}
		base = strings.Trim(handleChars.ReplaceAllString(base, "-"), "-.")
		if base == "" {
			base = "person"
		}
		h := base
		for i := 2; taken[strings.ToLower(h)]; i++ {
			h = fmt.Sprintf("%s-%d", base, i)
		}
		taken[strings.ToLower(h)] = true
		out[addr] = h
		if id := strings.ToLower(strings.TrimSpace(person.ID)); id != addr {
			out[id] = h
		}
	}
	return out
}

var handleChars = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// Rerender redraws the page.
func (p *State) Rerender() { p.rerender() }

// HandleOf and Has make the people of the document the roster of its comments (canvas.Roster).
func (p *State) HandleOf(address string) (string, bool) {
	h, ok := p.handles()[strings.ToLower(strings.TrimSpace(address))]
	return h, ok
}

// Has reports whether handle names a person with access.
func (p *State) Has(handle string) bool {
	for _, h := range p.handles() {
		if strings.EqualFold(h, handle) {
			return true
		}
	}
	return false
}

// List is who has access now.
func (p *State) List() []user.Person { return p.acl.Active(p.Links.now()).People() }

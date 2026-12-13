package themes

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/elaous/gojiberry/components"
	"github.com/elaous/gojiberry/tokens"
	"github.com/elaous/gojiberry/userconfig"
	cclient "github.com/elaous/gojiberry/userconfig/client"
	"github.com/elaous/opendocs/internal/localstore"
	"github.com/elaous/opendocs/internal/uikit"
	"github.com/elaous/xango"
)

// The person's saved themes live in the settings store of package userconfig, as items called
// "tokens.<name>": on this device always (localStorage, so they work offline) and, when a docstore server is
// confirmed in the People tab, on the server too, so another device of the same person has them.

const cacheKey = "showcase:config"

// cache keeps the device's copy of the settings items in localStorage.
type cache struct{}

func (cache) Load() map[string]cclient.Entry {
	m := map[string]cclient.Entry{}
	_ = json.Unmarshal([]byte(localstore.Get(cacheKey)), &m)
	return m
}

func (cache) Save(m map[string]cclient.Entry) {
	b, _ := json.Marshal(m)
	localstore.Set(cacheKey, string(b))
}

// Host is what the saved-themes panel needs of the page.
type Host struct {
	Server     func() (url, token string)
	Current    func() tokens.Set
	Share      func(item string, render func())
	ShareNodes func(render func()) []xango.Node
	AfterSync  func(render func())
}

// Library is the saved-themes part of the page.
type Library struct {
	Host   Host
	Status string
	c      *cclient.Client
	url    string // the server the client talks to ("" none)
	draft  string // the name being typed
}

// Slug matches what a theme name may not contain.
var Slug = regexp.MustCompile(`[^a-z0-9._-]+`)

// Item is the settings item name for a theme called name ("" when it has no usable letters).
func Item(name string) string {
	slug := strings.Trim(Slug.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-"), "-.")
	if slug == "" {
		return ""
	}
	if len(slug) > 56 {
		slug = slug[:56]
	}
	return userconfig.KindTokens + "." + slug
}

// Config is the settings client, made again when the confirmed server changes.
func (l *Library) Config() *cclient.Client {
	want, tok := l.Host.Server()
	if l.c == nil || l.url != want {
		l.url = want
		l.c = cclient.New(want, cache{})
		if want != "" && tok != "" {
			l.c.Header = func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
		}
	}
	return l.c
}

// Sync sends and pulls the settings in the background (only when a server is confirmed) and draws again.
func (l *Library) Sync(renderUI func()) {
	c := l.Config()
	if l.url == "" {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		switch err := c.Sync(ctx); err {
		case nil:
			l.Status = uikit.T("theme.synced", "Saved themes are in step with the server.")
			l.Host.AfterSync(renderUI)
		case cclient.ErrSignedOut:
			l.Status = uikit.T("theme.signedOut", "Sign in to the server to keep saved themes there; they stay on this device.")
		default:
			l.Status = uikit.T("theme.offline", "The server could not be reached; saved themes stay on this device and are sent later.")
		}
		renderUI()
	}()
}

// Saved are the saved sets, by display name.
func (l *Library) Saved() []struct {
	item string
	set  tokens.Set
} {
	c := l.Config()
	var out []struct {
		item string
		set  tokens.Set
	}
	for _, n := range c.Names() {
		if !strings.HasPrefix(n, userconfig.KindTokens+".") {
			continue
		}
		data, err := c.Get(n)
		if err != nil {
			continue
		}
		var s tokens.Set
		if json.Unmarshal(data, &s) != nil {
			continue
		}
		if s.Name == "" {
			s.Name = strings.TrimPrefix(n, userconfig.KindTokens+".")
		}
		out = append(out, struct {
			item string
			set  tokens.Set
		}{n, s})
	}
	slices.SortFunc(out, func(a, b struct {
		item string
		set  tokens.Set
	}) int {
		return strings.Compare(a.item, b.item)
	})
	return out
}

// Panel is the panel of saved themes: save the one being edited under a name, use one, delete one.
func (l *Library) Panel(use func(tokens.Set), renderUI func()) xango.Node {
	var rows []xango.Node
	for _, st := range l.Saved() {
		st := st
		rows = append(rows, xango.El("li", []xango.Attr{xango.A("class", "gj-theme-saved")},
			xango.El("span", []xango.Attr{xango.A("class", "gj-theme-saved-name")}, xango.Text(st.set.Name)),
			components.Button(components.ButtonProps{Content: []xango.Node{xango.Text(uikit.T("theme.use", "Use")), xango.El("span", []xango.Attr{xango.A("class", "gj-sr-only")}, xango.Text(" "+st.set.Name))}, Variant: components.ButtonSecondary, OnClick: func(xango.Event) {
				if len(st.set.Validate()) > 0 {
					l.Status = uikit.T("theme.cannotUse", "That theme cannot be read comfortably; fix its colours first.")
					renderUI()
					return
				}
				use(st.set)
			}}),
			components.Button(components.ButtonProps{Content: []xango.Node{xango.Text(uikit.T("theme.share", "Share")), xango.El("span", []xango.Attr{xango.A("class", "gj-sr-only")}, xango.Text(" "+st.set.Name))}, Variant: components.ButtonSecondary, OnClick: func(xango.Event) {
				l.Host.Share(st.item, renderUI)
			}}),
			components.Button(components.ButtonProps{Content: []xango.Node{xango.Text(uikit.T("theme.delete", "Delete")), xango.El("span", []xango.Attr{xango.A("class", "gj-sr-only")}, xango.Text(" "+st.set.Name))}, Variant: components.ButtonSecondary, OnClick: func(xango.Event) {
				l.Config().Delete(st.item)
				l.Sync(renderUI)
				renderUI()
			}})))
	}
	children := []xango.Node{
		xango.El("h4", []xango.Attr{xango.A("class", "gj-doc-title")}, xango.Text(uikit.T("theme.savedTitle", "Saved themes"))),
		xango.El("label", []xango.Attr{xango.A("class", "gj-theme-row"), xango.A("for", "gj-theme-name")},
			xango.El("span", []xango.Attr{xango.A("class", "gj-theme-label")}, xango.Text(uikit.T("theme.name", "Name for this theme"))),
			xango.El("input", []xango.Attr{xango.A("id", "gj-theme-name"), xango.A("type", "text"), xango.A("value", l.draft), xango.A("class", "gj-theme-input"), xango.A("autocomplete", "off"),
				xango.On("input", func(ev xango.Event) { l.draft = xango.EventValue[string](ev) })})),
		components.Button(components.ButtonProps{Label: uikit.T("theme.save", "Save this theme"), Variant: components.ButtonSecondary, OnClick: func(xango.Event) {
			item := Item(l.draft)
			set := l.Host.Current()
			switch {
			case item == "":
				l.Status = uikit.T("theme.needName", "Give the theme a name first.")
			case len(set.Validate()) > 0:
				l.Status = uikit.T("theme.notSaved", "Fix what is listed above before saving the theme.")
			default:
				set.Name = strings.TrimSpace(l.draft)
				b, _ := json.Marshal(set)
				l.Config().Set(item, b)
				l.Status = uikit.T("theme.saved", "Theme saved on this device.")
				l.draft = ""
				l.Sync(renderUI)
			}
			renderUI()
		}}),
	}
	if len(rows) == 0 {
		children = append(children, xango.El("p", []xango.Attr{xango.A("class", "gj-doc-meta")}, xango.Text(uikit.T("theme.noneSaved", "No saved themes yet."))))
	} else {
		children = append(children, xango.El("ul", []xango.Attr{xango.A("class", "gj-theme-saved-list"), xango.A("aria-label", uikit.T("theme.savedTitle", "Saved themes"))}, rows...))
	}
	children = append(children, l.Host.ShareNodes(renderUI)...)
	if l.Status != "" {
		children = append(children, xango.El("p", []xango.Attr{xango.A("class", "gj-doc-meta"), xango.A("role", "status")}, xango.Text(l.Status)))
	}
	if n := l.Config().Pending(); n > 0 {
		children = append(children, xango.El("p", []xango.Attr{xango.A("class", "gj-doc-meta")}, xango.Text(uikit.Tn("theme.pending", "%d change waits to be sent to the server.", "%d changes wait to be sent to the server.", n))))
	}
	return xango.El("section", []xango.Attr{xango.A("class", "gj-theme-library"), xango.A("aria-label", uikit.T("theme.savedTitle", "Saved themes"))}, children...)
}

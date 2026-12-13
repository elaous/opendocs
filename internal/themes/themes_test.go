package themes

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/elaous/gojiberry/docfile"
	"github.com/elaous/gojiberry/tokens"
	"github.com/elaous/opendocs/internal/localstore"
	"github.com/elaous/xango"
)

func TestItemNames(t *testing.T) {
	cases := map[string]string{
		"":                      "",
		"  !!! ":                "",
		"Warm Paper":            "tokens.warm-paper",
		" Dark/Mode 2 ":         "tokens.dark-mode-2",
		strings.Repeat("a", 80): "tokens." + strings.Repeat("a", 56),
	}
	for in, want := range cases {
		if got := item(in); got != want {
			t.Errorf("item(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestStateStartsOffAndKeepsTheDefaultSet(t *testing.T) {
	var s State
	if s.On || s.Canvas() != nil {
		t.Fatal("a new state must have no theme")
	}
	if s.Current().Colors == nil {
		t.Fatal("Current must fall back to the default set")
	}
	var d docfile.Document
	s.Into(&d)
	if d.Theme() != "" {
		t.Fatal("an off theme must not reach the document")
	}
}

func TestThemeTravelsWithTheDocument(t *testing.T) {
	s := State{Set: tokens.Default(), On: true}
	var d docfile.Document
	s.Into(&d)
	if d.Theme() == "" {
		t.Fatal("an on theme must be written into the document")
	}
	var back State
	back.Load(d)
	if !back.On || back.Set.Colors[tokens.Text] != s.Set.Colors[tokens.Text] {
		t.Fatalf("loaded theme differs: %+v", back)
	}
	if back.Canvas() == nil {
		t.Fatal("a readable theme must colour the canvas")
	}
	back.Load(docfile.Document{})
	if back.On {
		t.Fatal("a document without a theme must switch the theme off")
	}
}

func newLibrary() *Library {
	return &Library{Host: Host{
		Server:     func() (string, string) { return "", "" },
		Current:    func() tokens.Set { return tokens.Default() },
		Share:      func(string, func()) {},
		ShareNodes: func(func()) []xango.Node { return nil },
		AfterSync:  func(func()) {},
	}}
}

func TestSavedThemesComeFromTheDeviceCopy(t *testing.T) {
	localstore.Set(cacheKey, "")
	l := newLibrary()
	set := tokens.Default()
	set.Name = ""
	b, _ := json.Marshal(set)
	l.Config().Set("tokens.warm", b)
	l.Config().Set("prefs.other", []byte(`{}`))
	got := l.saved()
	if len(got) != 1 || got[0].item != "tokens.warm" || got[0].set.Name != "warm" {
		t.Fatalf("saved = %+v", got)
	}
	first := l.Config()
	if l.Config() != first {
		t.Fatal("the client must be kept while the server is unchanged")
	}
}

func TestConfigIsMadeAgainWhenTheServerChanges(t *testing.T) {
	l := newLibrary()
	url := ""
	l.Host.Server = func() (string, string) { return url, "" }
	first := l.Config()
	url = "https://example.test"
	if l.Config() == first {
		t.Fatal("a new server must give a new client")
	}
}

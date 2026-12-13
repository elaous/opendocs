package uikit

import (
	"testing"
	"time"

	"github.com/elaous/xango"
)

func attr(n xango.Node, name string) (string, bool) {
	for _, a := range n.Attrs {
		if a.Name == name {
			return a.Value, true
		}
	}
	return "", false
}

func TestTFallsBackToTheEnglishDefault(t *testing.T) {
	if got := T("no.such.id", "Hello %s", "there"); got != "Hello there" {
		t.Fatalf("T = %q", got)
	}
}

func TestTnPicksOneOrOther(t *testing.T) {
	if got := Tn("no.such.n", "%d page", "%d pages", 1); got != "1 page" {
		t.Fatalf("one = %q", got)
	}
	if got := Tn("no.such.n", "%d page", "%d pages", 3); got != "3 pages" {
		t.Fatalf("other = %q", got)
	}
}

func TestSetLocaleChangesWhatLocaleReads(t *testing.T) {
	defer SetLocale(Locale())
	SetLocale("pt")
	if Locale() != "pt" {
		t.Fatalf("Locale = %q", Locale())
	}
}

func TestButtonIsDisabledWithoutAHandlerOrWhenAsked(t *testing.T) {
	if _, ok := attr(Button("b", "Go", nil, false), "disabled"); !ok {
		t.Fatal("a button with no handler is not disabled")
	}
	if _, ok := attr(Button("b", "Go", func() {}, true), "disabled"); !ok {
		t.Fatal("a disabled button is not disabled")
	}
	if _, ok := attr(Button("b", "Go", func() {}, false), "disabled"); ok {
		t.Fatal("an enabled button is disabled")
	}
}

func TestParaAlertHasRoleAlert(t *testing.T) {
	if role, _ := attr(Para("p", "x", true), "role"); role != "alert" {
		t.Fatalf("role = %q", role)
	}
	if _, ok := attr(Para("p", "x", false), "role"); ok {
		t.Fatal("a plain paragraph has a role")
	}
}

func TestSelectOfSelectsTheCurrentValue(t *testing.T) {
	n := SelectOf("s", "Pick", "b", [][2]string{{"a", "A"}, {"b", "B"}}, func(string) {})
	sel := n.Children[1]
	if len(sel.Children) != 2 {
		t.Fatalf("options = %d", len(sel.Children))
	}
	if _, ok := attr(sel.Children[0], "selected"); ok {
		t.Fatal("a is selected")
	}
	if _, ok := attr(sel.Children[1], "selected"); !ok {
		t.Fatal("b is not selected")
	}
}

func TestInputsKeepTheirValue(t *testing.T) {
	if v, _ := attr(LineInput("i", "L", "abc", "ph", func(string) {}), "value"); v != "abc" {
		t.Fatalf("value = %q", v)
	}
	if got := Textarea("t", "L", "body", "ph", "3", func(string) {}).Children[0].Text; got != "body" {
		t.Fatalf("textarea text = %q", got)
	}
}

func TestWhenWritesDateAndMinute(t *testing.T) {
	tm := time.Date(2026, 12, 13, 9, 5, 0, 0, time.Local)
	if got := When(tm); got != "13 Dec 2026 09:05" {
		t.Fatalf("When = %q", got)
	}
}

func TestTAndTnFollowTheLocale(t *testing.T) {
	defer SetLocale(Locale())
	const pack = `{"xx": {"t.hello": "Hallo %s"}}`
	if err := Catalog().AddJSON([]byte(pack)); err != nil {
		t.Fatal(err)
	}
	SetLocale("xx")
	if got := T("t.hello", "Hello %s", "Ana"); got != "Hallo Ana" {
		t.Fatalf("T = %q", got)
	}
	SetLocale("en")
	if got := T("t.hello", "Hello %s", "Ana"); got != "Hello Ana" {
		t.Fatalf("T after switching back = %q", got)
	}
}

package mapform

import (
	"testing"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/opendocs/internal/canvasdoc"
	"github.com/elaous/xango"
)

func TestAddressOK(t *testing.T) {
	const tiles = "https://t.example/{z}/{x}/{y}.png"
	cases := []struct {
		addr  string
		tiles bool
		want  bool
	}{
		{"", false, true},
		{"https://nominatim.example", false, true},
		{"/relative/path", false, true},
		{"http://nominatim.example", false, false},
		{"//host/path", false, false},
		{"https://a b", false, false},
		{`https://a"b`, false, false},
		{tiles, true, true},
		{"https://t.example/{z}/{x}.png", true, false},
		{"", true, true},
	}
	for _, c := range cases {
		if got := AddressOK(c.addr, c.tiles); got != c.want {
			t.Errorf("AddressOK(%q, %v) = %v, want %v", c.addr, c.tiles, got, c.want)
		}
	}
}

func TestZoomLabelsDifferAndDefaultToStreet(t *testing.T) {
	if zoomLabel(11) == zoomLabel(14) || zoomLabel(14) == zoomLabel(17) {
		t.Fatal("zoom labels are not distinct")
	}
	if zoomLabel(3) != zoomLabel(17) {
		t.Fatal("an unknown zoom is not the street label")
	}
}

func TestClientsAreKeptUntilTheAddressesChange(t *testing.T) {
	g1, t1 := clients("", "")
	g2, t2 := clients("", "")
	if g1 != g2 || t1 != t2 {
		t.Fatal("the same addresses made new clients")
	}
	g3, _ := clients("https://nom.example", "")
	if g3 == g1 {
		t.Fatal("a new geocoder address kept the old client")
	}
	if g3.Gap != 0 || g1.Gap == 0 {
		t.Fatalf("gaps: named %v, public %v", g3.Gap, g1.Gap)
	}
}

func find(nodes []xango.Node, id string) (xango.Node, bool) {
	for _, n := range nodes {
		for _, a := range n.Attrs {
			if a.Name == "id" && a.Value == id {
				return n, true
			}
		}
		if got, ok := find(n.Children, id); ok {
			return got, true
		}
	}
	return xango.Node{}, false
}

func hasAttr(n xango.Node, name string) bool {
	for _, a := range n.Attrs {
		if a.Name == name {
			return true
		}
	}
	return false
}

func host() Host {
	state := &canvasdoc.State{Mode: canvas.ModeEdit, Role: canvas.RoleEditor}
	return Host{State: state, RenderUI: func() {}, Redraw: func() {}, Flow: func() *canvas.TextFlow { return nil }}
}

func TestSectionDisablesGoUntilThereIsAQuery(t *testing.T) {
	f := &Form{}
	go1, ok := find(f.Section(host()), "map-go")
	if !ok || !hasAttr(go1, "disabled") {
		t.Fatal("the button is not disabled with an empty query")
	}
	f.query = "Eiffel Tower"
	go2, _ := find(f.Section(host()), "map-go")
	if hasAttr(go2, "disabled") {
		t.Fatal("the button is disabled with a query")
	}
}

func TestSectionDisablesGoForAViewer(t *testing.T) {
	f := &Form{query: "x"}
	h := host()
	h.State = &canvasdoc.State{Mode: canvas.ModeEdit, Role: canvas.RoleViewer}
	n, _ := find(f.Section(h), "map-go")
	if !hasAttr(n, "disabled") {
		t.Fatal("a viewer can insert a map")
	}
}

func TestSectionDefaultsTheZoomToStreet(t *testing.T) {
	f := &Form{}
	f.Section(host())
	if f.zoom != 17 {
		t.Fatalf("zoom = %d", f.zoom)
	}
}

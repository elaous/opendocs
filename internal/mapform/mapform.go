// Package mapform is the map part of the Pictures tab (built into the page only with the exp_map or experimental tag): a place named by an address, coordinates or a Plus Code
// becomes a picture of the OpenStreetMap tiles around it, with a marker, its alt text and the credit as its legend.
// Coordinates and Plus Codes are read here and ask nobody; an address is looked up with Nominatim, and the map is made
// of tiles from the tile server: both are the public OpenStreetMap ones unless the operator names others in map.json
// next to the page ({"nominatim": "https://...", "tiles": "https://.../{z}/{x}/{y}.png"}), or ?osm=<address> points
// both at a mirror (or, in tests, a stand-in): <address>/search and <address>/tiles/{z}/{x}/{y}.png.
package mapform

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/osmmap"
	"github.com/elaous/opendocs/internal/canvasdoc"
	"github.com/elaous/opendocs/internal/uikit"
	"github.com/elaous/xango"
)

// Form is what the form shows.
type Form struct {
	query string
	zoom  int // 0 means the default
	msg   string
	busy  bool
}

// Host is what the form needs from the page.
type Host struct {
	State    *canvasdoc.State
	Flow     func() *canvas.TextFlow
	Redraw   func()
	RenderUI func()
	// InsertBytes puts a picture at the caret and lets after adjust it.
	InsertBytes func(fl *canvas.TextFlow, mime string, data []byte, redraw, renderUI func(), after ...func(*canvas.Image))
}

// sources are the page's geocoder and tile source, kept for as long as the page is open so that the same address or
// tile is not asked for twice, and, for the public OpenStreetMap servers, with a gap between requests (their policy is
// light use: Nominatim one a second). A server the operator names in map.json gets the cache and no gap.
var sources struct {
	nom, tileURL string
	geo          *osmmap.PoliteGeocoder
	tiles        *osmmap.PoliteTiles
}

func clients(nom, tileURL string) (*osmmap.PoliteGeocoder, *osmmap.PoliteTiles) {
	s := &sources
	if s.geo == nil || s.nom != nom || s.tileURL != tileURL {
		var geoGap, tileGap time.Duration
		if nom == "" {
			geoGap = time.Second
		}
		if tileURL == "" {
			tileGap = 150 * time.Millisecond
		}
		s.nom, s.tileURL = nom, tileURL
		s.geo = &osmmap.PoliteGeocoder{Source: osmmap.Nominatim{Base: nom, UserAgent: "gojiberry-showcase"}, Gap: geoGap}
		s.tiles = &osmmap.PoliteTiles{Source: osmmap.Tiles{URL: tileURL, UserAgent: "gojiberry-showcase"}, Gap: tileGap}
	}
	return s.geo, s.tiles
}

// AddressOK: empty (the public server), https, or an address relative to the page; a tile address needs {z}, {x} and {y}.
func AddressOK(a string, tiles bool) bool {
	if a == "" {
		return true
	}
	if strings.ContainsAny(a, " \t\r\n\"'<>") || (strings.Contains(a, "://") && !strings.HasPrefix(a, "https://")) || strings.HasPrefix(a, "//") {
		return false
	}
	return !tiles || (strings.Contains(a, "{z}") && strings.Contains(a, "{x}") && strings.Contains(a, "{y}"))
}

func zoomLabel(z int) string {
	switch z {
	case 11:
		return uikit.T("map.zoomCity", "City")
	case 14:
		return uikit.T("map.zoomTown", "Neighbourhood")
	}
	return uikit.T("map.zoomStreet", "Street")
}

var zoomLevels = []int{17, 14, 11}

// Section is the form in the Pictures tab.
func (f *Form) Section(h Host) []xango.Node {
	state, renderUI := h.State, h.RenderUI
	if f.zoom == 0 {
		f.zoom = 17
	}
	canEdit := state.Role.CanEdit() && state.Mode == canvas.ModeEdit
	nodes := []xango.Node{
		xango.El("h4", []xango.Attr{xango.A("class", "gj-doc-title")}, xango.Text(uikit.T("map.title", "Insert a map"))),
		uikit.Para("map-about", uikit.T("map.about", "From an address, coordinates (48.8584, 2.2945) or a Plus Code (8FVC9G8F+6W). The map is made of OpenStreetMap tiles; an address is looked up on OpenStreetMap's Nominatim."), false),
		uikit.LineInput("map-query", uikit.T("map.query", "Address, coordinates or Plus Code"), f.query, uikit.T("map.hint", "for example: Eiffel Tower, Paris"), func(v string) { f.query = v }),
	}
	var zooms []xango.Node
	for _, z := range zoomLevels {
		z := z
		zooms = append(zooms, xango.El("button", []xango.Attr{xango.A("type", "button"), xango.A("id", fmt.Sprintf("map-zoom-%d", z)), xango.A("class", "gj-keybindings-button"),
			xango.A("aria-pressed", fmt.Sprint(f.zoom == z)), xango.On("click", func(xango.Event) { f.zoom = z; renderUI() })}, xango.Text(zoomLabel(z))))
	}
	nodes = append(nodes,
		xango.El("div", []xango.Attr{xango.A("role", "group"), xango.A("aria-label", uikit.T("map.zoom", "How close")), xango.A("style", "display:flex;gap:4px;margin:6px 0")}, zooms...),
		uikit.Button("map-go", uikit.T("map.go", "Insert the map"), func() { f.insert(h) }, !canEdit || f.busy || strings.TrimSpace(f.query) == ""))
	if f.msg != "" {
		nodes = append(nodes, xango.El("p", []xango.Attr{xango.A("id", "map-message"), xango.A("role", "status")}, xango.Text(f.msg)))
	}
	return nodes
}

// insert finds the place, draws the map and puts it at the caret.
func (f *Form) insert(h Host) {
	renderUI, redraw := h.RenderUI, h.Redraw
	fl := h.Flow()
	if fl == nil {
		return
	}
	query, zoom := strings.TrimSpace(f.query), f.zoom
	f.busy, f.msg = true, uikit.T("map.working", "Making the map…")
	renderUI()
	go func() {
		nom, tiles := Config()
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		place, ok, err := osmmap.Locate(query)
		if err != nil {
			f.busy, f.msg = false, uikit.T("map.badCoords", "Latitude must be between -90 and 90 and longitude between -180 and 180.")
			renderUI()
			return
		}
		geo, tileSource := clients(nom, tiles)
		if !ok { // a short Plus Code with the name of a place near it ("9G8F+6W Mountain View")
			var short bool
			if place, short, err = osmmap.LocateShort(ctx, geo, query); short {
				if err != nil {
					f.busy, f.msg = false, uikit.T("map.notFound", "No such place was found. Try another address, coordinates or a Plus Code.")
					renderUI()
					return
				}
				ok = true
			}
		}
		if !ok {
			places, err := geo.Search(ctx, query)
			if err != nil || len(places) == 0 {
				f.busy = false
				f.msg = uikit.T("map.notFound", "No such place was found. Try another address, coordinates or a Plus Code.")
				if err != nil {
					f.msg = uikit.T("map.lookupFailed", "The address could not be looked up (the service did not answer).")
				}
				renderUI()
				return
			}
			place = places[0]
		}
		data, err := osmmap.Render(ctx, tileSource, place.Lat, place.Lng, zoom, 640, 400)
		if err != nil {
			f.busy, f.msg = false, uikit.T("map.renderFailed", "The map could not be drawn (the tile server did not answer).")
			renderUI()
			return
		}
		f.busy, f.msg = false, ""
		name := place.Name
		if place.Kind != "address" {
			name = fmt.Sprintf("%.5f, %.5f", place.Lat, place.Lng)
			if place.Kind == "pluscode" {
				name = place.Name + " (" + name + ")"
			}
		}
		h.InsertBytes(fl, "image/png", data, redraw, renderUI, func(im *canvas.Image) {
			im.Alt = uikit.T("map.alt", "Map of %s", name)
			im.Legend, im.Credit, im.SourceURL = osmmap.Credit, osmmap.Credit, "https://www.openstreetmap.org/copyright"
			im.W, im.H = 320, 200 // the map is made at twice this size, so it stays sharp
		})
	}()
}

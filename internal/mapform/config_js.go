//go:build js && wasm

package mapform

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"syscall/js"
	"time"
)

// Config is the geocoder and tile addresses the operator or the query string names ("" is the public server).
var settings struct {
	loaded           bool
	nominatim, tiles string
}

func Config() (string, string) {
	if settings.loaded {
		return settings.nominatim, settings.tiles
	}
	settings.loaded = true
	q := js.Global().Get("URLSearchParams").New(js.Global().Get("location").Get("search"))
	if b := q.Call("get", "osm"); b.Truthy() {
		base := strings.TrimSuffix(b.String(), "/")
		settings.nominatim, settings.tiles = base, base+"/tiles/{z}/{x}/{y}.png"
		return settings.nominatim, settings.tiles
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if req, err := http.NewRequestWithContext(ctx, http.MethodGet, "map.json", nil); err == nil {
		if resp, err := http.DefaultClient.Do(req); err == nil {
			defer resp.Body.Close()
			if data, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10)); err == nil && resp.StatusCode == http.StatusOK {
				var cfg struct{ Nominatim, Tiles string }
				if json.Unmarshal(data, &cfg) == nil && AddressOK(cfg.Nominatim, false) && AddressOK(cfg.Tiles, true) {
					settings.nominatim, settings.tiles = cfg.Nominatim, cfg.Tiles
				}
			}
		}
	}
	return settings.nominatim, settings.tiles
}

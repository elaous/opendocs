//go:build js && wasm

// Package braille is task #180's own real braille-transcription
// backend client: a thin fetch wrapper around a gojiberry/brailleserver
// deployment, the same shape editor/translate's own Fetch takes for
// gojiberry/translateserver. See docs/ROADMAP.md's own "Braille
// transcription/embossing export" entry for why this needs a backend
// at all: liblouis (the standard open-source braille translation
// engine) is a C library with no Go binding in this stack, so correct
// Grade 1/Grade 2 transcription can only happen server-side, via its
// own lou_translate CLI.
package braille

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
)

// fetchTimeout bounds the wait on backend's own /translate endpoint --
// the same reasoning as translate.Fetch's own fetchTimeout: an
// unbounded wait here can wedge the caller's tryBeginAsync guard
// (task #164) forever against a backend that hangs rather than
// erroring.
const fetchTimeout = 15 * time.Second

// requestBody/responseBody mirror gojiberry/brailleserver's own
// request/response JSON shape exactly -- see that package's server.go
// for the source of truth.
type requestBody struct {
	Text  string `json:"text"`
	Table string `json:"table,omitempty"`
}

type responseBody struct {
	Braille string `json:"braille"`
}

// Fetch POSTs text to backend's own /translate endpoint and returns
// the resulting ASCII braille text. table, if non-empty, overrides
// the server's own configured default translation table (e.g.
// "en-us-g1.ctb" for uncontracted Grade 1 instead of a Grade-2-
// configured server's default) -- callers with no reason to override
// it pass "". Blocks on a real JS Promise (browser.FetchOpts) --
// callers must run this from their own goroutine, never directly
// inside a DOM event callback, the same deadlock rule every other
// blocking network call in this app follows.
func Fetch(backend, text, table string) (string, error) {
	body, err := json.Marshal(requestBody{Text: text, Table: table})
	if err != nil {
		return "", err
	}
	resp, err := browser.FetchOpts(strings.TrimSuffix(backend, "/")+"/translate", browser.FetchOptions{
		Method:  "POST",
		Body:    string(body),
		Headers: map[string]string{"Content-Type": "application/json"},
		Timeout: fetchTimeout,
	})
	if err != nil {
		return "", err
	}
	if !resp.OK {
		return "", fmt.Errorf("braille backend returned status %d", resp.Status)
	}
	var out responseBody
	if err := resp.JSON(&out); err != nil {
		return "", err
	}
	return out.Braille, nil
}

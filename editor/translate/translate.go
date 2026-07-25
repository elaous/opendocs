//go:build js && wasm

// Package translate is task #106's own real translate-backend client:
// a thin fetch wrapper around a gojiberry/translateserver deployment
// (see docs/ROADMAP.md's own "Language" entry for why this needs a
// backend at all -- a real API key can't live safely in a client-side
// wasm binary). Genuinely independent of editor's own document/*editor
// types already -- Fetch takes and returns plain strings -- so, unlike
// editor/export, moving it into its own subpackage needed no DTO
// translation step at all.
package translate

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
)

// fetchTimeout bounds the wait on backend's own /translate endpoint --
// see docs/ROADMAP.md's own "Timeout/cancellation for third-party
// backend fetches" entry for why an unbounded wait here can wedge the
// caller's own tryBeginAsync guard (task #164) forever against a
// backend that hangs rather than erroring.
const fetchTimeout = 15 * time.Second

// requestBody/responseBody mirror gojiberry/translateserver's own
// request/response JSON shape exactly -- see that package's server.go
// for the source of truth.
type requestBody struct {
	Text       string `json:"text"`
	TargetLang string `json:"targetLang"`
}

type responseBody struct {
	TranslatedText string `json:"translatedText"`
}

// Fetch POSTs text to backend's own /translate endpoint and returns
// the translated result. Blocks on a real JS Promise
// (browser.FetchOpts) -- callers must run this from its own goroutine,
// never directly inside a DOM event callback (the same deadlock rule
// every other blocking network call in this app follows).
func Fetch(backend, text, targetLang string) (string, error) {
	body, err := json.Marshal(requestBody{Text: text, TargetLang: targetLang})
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
		return "", fmt.Errorf("translate backend returned status %d", resp.Status)
	}
	var out responseBody
	if err := resp.JSON(&out); err != nil {
		return "", err
	}
	return out.TranslatedText, nil
}

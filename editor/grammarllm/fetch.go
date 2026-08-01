//go:build js && wasm

package grammarllm

import (
	"fmt"
	"strings"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
)

// fetchTimeout bounds the wait on the Ollama backend -- generous
// relative to editor/translate's own 15s, since local LLM inference
// genuinely can take much longer than a typical API round trip. See
// docs/ROADMAP.md's own "Timeout/cancellation for third-party backend
// fetches" entry for why an unbounded wait here can wedge the
// caller's own tryBeginAsync-guarded goroutine forever against a
// backend that hangs rather than erroring.
const fetchTimeout = 90 * time.Second

// Fetch asks backend (an Ollama server's own base URL, e.g.
// "http://localhost:11434") to check text for grammar issues using
// model, and parses its response into Issue values via ParseIssues.
// Blocks on a real JS Promise (browser.FetchOpts) -- callers must run
// this from its own goroutine, never directly inside a DOM event
// callback, the same rule editor/translate's own Fetch follows.
func Fetch(backend, model, text string) ([]Issue, error) {
	body, err := BuildRequestBody(model, text)
	if err != nil {
		return nil, err
	}
	resp, err := browser.FetchOpts(strings.TrimSuffix(backend, "/")+"/api/generate", browser.FetchOptions{
		Method:  "POST",
		Body:    string(body),
		Headers: map[string]string{"Content-Type": "application/json"},
		Timeout: fetchTimeout,
	})
	if err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, fmt.Errorf("grammarllm: ollama backend returned status %d", resp.Status)
	}
	var out generateResponse
	if err := resp.JSON(&out); err != nil {
		return nil, err
	}
	return ParseIssues(out.Response, len([]rune(text)))
}

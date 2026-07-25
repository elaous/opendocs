//go:build js && wasm

package grammarllm

import (
	"fmt"
	"strings"

	"github.com/elaous/gojiberry/domrt/browser"
)

// Fetch asks backend (an Ollama server's own base URL, e.g.
// "http://localhost:11434") to check text for grammar issues using
// model, and parses its response into Issue values via ParseIssues.
// Blocks on a real JS Promise (browser.FetchOpts) -- callers must run
// this from its own goroutine, never directly inside a DOM event
// callback, the same rule editor/translate's own Fetch follows.
func Fetch(backend, model, text string) ([]Issue, error) {
	body, err := buildRequestBody(model, text)
	if err != nil {
		return nil, err
	}
	resp, err := browser.FetchOpts(strings.TrimSuffix(backend, "/")+"/api/generate", browser.FetchOptions{
		Method:  "POST",
		Body:    string(body),
		Headers: map[string]string{"Content-Type": "application/json"},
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

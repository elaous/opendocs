// grammar.go is native's own counterpart to task #115/#160's grammar
// checker -- the second of Tier D item 16's three sub-parts (task
// #107, Phase 46), the LLM-backed half specifically. The offline half
// (model.GrammarCheckRanges' own three pattern-based rules --
// repeated word, doubled space, missing capitalization) is already
// fully portable pure logic with no js/wasm dependency at all, and
// needed no transport of its own: render_document.go's own squiggle
// pass calls it directly every frame, the same "logic already exists
// and is portable, only a new renderer" posture spellcheck squiggles
// (Phase 42) already established for a near-identical shape.
//
// The LLM half is different: it needs a real network call to a local
// Ollama server, and editor/grammarllm's own Fetch (fetch.go, wasm-
// only) reaches it through gojiberry/domrt/browser's own Fetch/
// FetchOpts. That package's own request/response shaping
// (BuildRequestBody/ParseIssues, grammarllm.go) has no js/wasm tag at
// all -- exported specifically so this file could call it directly
// (see BuildRequestBody's own doc comment) rather than duplicating
// Ollama's own /api/generate wire shape here -- so GrammarClient below
// only needs to supply the one genuinely missing piece: a net/http
// transport, the same shape sync.go's own SyncClient took against
// gojiberry/syncserver one phase ago (this file reuses that file's
// own checkStatus helper directly, same package).
package native

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/elaous/OnDesign/editor/grammarllm"
	"github.com/elaous/OnDesign/editor/model"
)

// GrammarClient talks to one local Ollama server's own /api/generate
// endpoint -- Backend is its base URL (e.g. "http://localhost:11434"),
// Model the model name to ask for (editor/model.
// EffectiveGrammarBackendModel's own default when a caller has none
// configured). HTTP defaults to http.DefaultClient when nil, the same
// zero-value-usable shape SyncClient already establishes.
type GrammarClient struct {
	Backend string
	Model   string
	HTTP    *http.Client
}

func (c *GrammarClient) httpClient() *http.Client {
	if c.HTTP != nil {
		return c.HTTP
	}
	return http.DefaultClient
}

// generateResponse mirrors Ollama's own /api/generate response shape
// -- editor/grammarllm's own identically-shaped generateResponse type
// is unexported and only ever referenced from that package's own
// wasm-only fetch.go, so this is a deliberate, minimal duplication of
// one single-field struct rather than a reason to export a second
// type from that package too.
type generateResponse struct {
	Response string `json:"response"`
}

// Fetch asks the configured Ollama backend to check text for grammar
// issues, and parses the result via grammarllm.ParseIssues -- mirrors
// editor/grammarllm's own Fetch exactly, net/http instead of
// browser.FetchOpts. A real network call every time; unlike
// editor/grammarcheck.go's own runGrammarLLMCheck, this has no
// debounce timer of its own -- see DocState.GrammarLLMCheck's own doc
// comment for why that's this phase's own deliberate scope boundary,
// not an oversight.
func (c *GrammarClient) Fetch(ctx context.Context, text string) ([]grammarllm.Issue, error) {
	body, err := grammarllm.BuildRequestBody(c.Model, text)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimSuffix(c.Backend, "/")+"/api/generate", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if err := checkStatus(resp); err != nil {
		return nil, err
	}
	var out generateResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return grammarllm.ParseIssues(out.Response, len([]rune(text)))
}

// EnableGrammarLLM turns on LLM-backed grammar checking for ds against
// backend/llmModel -- mirrors editor's own ed.config.GrammarBackendURL/
// EffectiveGrammarBackendModel gate, called explicitly rather than
// read from *model.AppConfig automatically, so a caller decides when
// (cmd/native/main.go's own call site reads cfg itself and only calls
// this once cfg.GrammarBackendURL is non-empty, the same "opt-in only"
// shape EnableSync already takes for cfg.SpellCheckEnabled-adjacent
// wiring). A no-op if already enabled, keeping the original
// *GrammarClient rather than silently replacing it mid-session.
func (ds *DocState) EnableGrammarLLM(backend, llmModel string) {
	if ds.grammarClient != nil {
		return
	}
	ds.grammarClient = &GrammarClient{Backend: backend, Model: llmModel}
}

// GrammarLLMEnabled reports whether EnableGrammarLLM has been called.
func (ds *DocState) GrammarLLMEnabled() bool {
	return ds.grammarClient != nil
}

// GrammarLLMCheck runs one real LLM grammar check against ds.Doc's
// current text and stores the result in ds.GrammarLLMIssues for
// render_document.go's own squiggle pass to pick up next frame --
// mirrors runGrammarLLMCheck's own real request/parse/store shape,
// with two deliberate simplifications disclosed here, not hidden:
//
//   - No debounce timer of its own. editor/grammarcheck.go's own
//     scheduleGrammarLLMCheck restarts a 2s SetTimeout on every
//     keystroke so a burst of typing doesn't fire one LLM call per
//     pause; this phase leaves *when* to call GrammarLLMCheck entirely
//     up to the caller (a toolbar button, a future debounce timer --
//     no toolbar wiring for this exists yet, since native has no
//     equivalent trigger UI of its own to hang it off yet either).
//   - Synchronous, not backgrounded. The same real data-race reasoning
//     sync.go's own SyncTick doc comment already gives against
//     editor/main.gox.go's own "go ed.syncTick()" applies identically
//     here: a background goroutine mutating ds.GrammarLLMIssues while
//     the render loop concurrently reads it would be a genuine race on
//     native's own real OS threads, a property WASM's single-threaded
//     runtime hides from the web build. A real LLM call is slower than
//     a sync tick's own relay round trip (fetchTimeout in
//     editor/grammarllm/fetch.go is 90s, not sync's own sub-second
//     norm), so this blocks its own caller for a real, sometimes-long
//     duration -- a future phase wanting a responsive UI during a
//     multi-second local-model inference would need the channel-based
//     async handoff sync.go's own doc comment already flags as future
//     work for the identical reason.
//
// A no-op (nil error, GrammarLLMIssues left untouched) when LLM
// grammar checking was never enabled.
func (ds *DocState) GrammarLLMCheck(ctx context.Context) error {
	if ds.grammarClient == nil {
		return nil
	}
	text := ds.Doc.String()
	llmIssues, err := ds.grammarClient.Fetch(ctx, text)
	if err != nil {
		return err
	}
	if ds.Doc.String() != text {
		return nil // stale by the time the response landed, mirrors runGrammarLLMCheck's own guard
	}
	issues := make([]model.GrammarIssue, len(llmIssues))
	for i, iss := range llmIssues {
		issues[i] = model.GrammarIssue{Range: [2]int{iss.Lo, iss.Hi}, Message: iss.Message, Suggestion: iss.Suggestion}
	}
	ds.GrammarLLMIssues = issues
	return nil
}

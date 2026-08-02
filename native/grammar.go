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
	"time"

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
// mirrors runGrammarLLMCheck's own real request/parse/store shape.
// Kept exactly as-is (still a real, synchronous one-shot round trip,
// still fully tested) even after Phase 55 added AsyncGrammarState
// below -- the real fix for "blocks its own caller for as long as
// fetchTimeout allows" lives entirely in that new type, the identical
// read-then-background-then-apply split AsyncSyncState (Phase 52)
// already established for SyncTick's own identical shape; see
// AsyncGrammarState's own doc comment for why GrammarLLMCheck itself
// needed no changes to get there.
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

// GrammarLLMDebounceInterval mirrors editor/grammarcheck.go's own
// grammarLLMDebounceMs (2s) -- the real "when to call GrammarLLMCheck"
// trigger UI this phase adds (task #107, Phase 51), replacing
// cmd/native/main.go's earlier Phase-46 placeholder (an unconditional
// 5s periodic tick, regardless of whether the text had actually
// changed). Named as a const, not a literal in GrammarLLMDebounceState
// below, so a test can reference the exact same value main.go's own
// real caller uses without duplicating the number.
const GrammarLLMDebounceInterval = 2 * time.Second

// GrammarLLMDebounceState tracks cmd/native/main.go's own per-frame
// debounce restart -- a small, directly testable struct (no
// headless-GPU/app.Window needed to exercise it) rather than inlining
// this decision logic in main.go's own untestable run() loop, the same
// "pure decision logic gets a plain unit test, main.go only wires it"
// split every earlier phase's own *State type (FindState, MarginsState,
// CommentsState, PromptState, ...) already follows.
type GrammarLLMDebounceState struct {
	lastText string
	pending  bool
	since    time.Time
}

// Touch restarts the debounce if text differs from whatever the most
// recent Touch call last saw -- mirrors grammarIssues' own
// "text != ed.grammarCacheText" restart condition exactly (just without
// also recomputing the offline pattern-rule pass, which
// render_document.go's squiggle loop already owns separately on
// native). now is the caller's own gtx.Now, not time.Now(), the same
// "Gio's own recommended frame-relative clock" reasoning the sync
// tick's own call site already gives. A no-op once text stops changing,
// so a caller can call this unconditionally every frame without
// re-arming an already-pending debounce on every single call.
func (gs *GrammarLLMDebounceState) Touch(text string, now time.Time) {
	if text == gs.lastText {
		return
	}
	gs.lastText = text
	gs.pending = true
	gs.since = now
}

// Ready reports whether GrammarLLMDebounceInterval has elapsed since
// the most recent text-changing Touch, and if so clears the pending
// flag -- a caller finding this true should call GrammarLLMCheck
// exactly once, mirroring scheduleGrammarLLMCheck's own SetTimeout
// firing exactly once per restart before Touch can arm another one.
func (gs *GrammarLLMDebounceState) Ready(now time.Time) bool {
	if !gs.pending || now.Sub(gs.since) < GrammarLLMDebounceInterval {
		return false
	}
	gs.pending = false
	return true
}

// NextWake reports when cmd/native/main.go's own
// gtx.Execute(op.InvalidateCmd{...}) should next wake the frame loop to
// re-check Ready -- the zero Time if nothing is pending right now (no
// wake needed), the same "only schedule a wake while there's real
// pending work" gate the sync tick's own gtx.Execute call already makes
// implicitly by living inside its own doc.SyncEnabled() branch.
func (gs *GrammarLLMDebounceState) NextWake() time.Time {
	if !gs.pending {
		return time.Time{}
	}
	return gs.since.Add(GrammarLLMDebounceInterval)
}

// GrammarLLMCheckResult is what one real background async grammar
// check hands back to the caller's own thread via AsyncGrammarState's
// own channel -- Issues still needs real application
// (ds.GrammarLLMIssues = ...) by that caller, since that's the only
// thing genuinely unsafe to touch from the goroutine that fetched it
// (see AsyncGrammarState's own doc comment for why). Text is the
// document text this result was actually computed against, carried
// through so Poll can apply the identical staleness guard
// GrammarLLMCheck's own synchronous version already makes (a response
// landing after the text has since changed further must not overwrite
// GrammarLLMIssues with issues computed against stale text).
type GrammarLLMCheckResult struct {
	Issues []model.GrammarIssue
	Text   string
	Err    error
}

// AsyncGrammarPollInterval mirrors AsyncSyncPollInterval (sync.go)
// exactly -- same reasoning, kept as its own const here rather than
// shared across files, the same "each *State type stays self-
// contained" posture GrammarLLMDebounceState/AsyncSyncState already
// both take independently.
const AsyncGrammarPollInterval = 50 * time.Millisecond

// AsyncGrammarState is GrammarLLMCheck's own real channel-based
// handoff (task #107, Phase 55) -- the identical split AsyncSyncState
// (Phase 52, sync.go) already established for SyncTick's own identical
// shape, applied here for the identical reason: a real LLM round trip
// (fetchTimeout, editor/grammarllm/fetch.go, is 90s) blocking the
// render thread for that long is a materially worse UI stall than
// SyncTick's own sub-second norm ever was, and GrammarLLMCheck's own
// doc comment used to flag exactly this as open future work.
//
// The same core safety argument as AsyncSyncState: StartCheck's own
// real network I/O (GrammarClient.Fetch's own HTTP round trip) runs on
// a background goroutine that touches no *DocState field at all --
// only a local snapshot (ds.Doc.String(), a copy of ds.grammarClient)
// captured on the caller's own thread before the goroutine starts,
// since reading ds.Doc from two different goroutines at once (this
// call's own thread, a later frame's own real edit) would be exactly
// the race writing it concurrently would be. The one real mutation --
// ds.GrammarLLMIssues = ... -- happens only inside Poll, back on the
// caller's own thread, once the goroutine's own result lands on the
// results channel. Zero value is ready to use.
type AsyncGrammarState struct {
	inFlight bool
	results  chan GrammarLLMCheckResult
}

// InFlight reports whether a real background check is currently
// outstanding (StartCheck called, Poll not yet drained its result).
func (as *AsyncGrammarState) InFlight() bool {
	return as.inFlight
}

// StartCheck launches one real GrammarClient.Fetch round trip on a new
// goroutine -- a no-op if LLM grammar checking was never enabled, or a
// previous check is still in flight, so a caller can call this
// unconditionally (mirrors AsyncSyncState.StartTick's own "safe to
// call every frame" shape, here gated by
// GrammarLLMDebounceState.Ready instead of a fixed interval) without
// ever launching two overlapping round trips against the same Ollama
// backend.
func (as *AsyncGrammarState) StartCheck(ctx context.Context, ds *DocState) {
	if as.inFlight || ds.grammarClient == nil {
		return
	}

	text := ds.Doc.String()
	client := ds.grammarClient

	as.inFlight = true
	if as.results == nil {
		as.results = make(chan GrammarLLMCheckResult, 1)
	}
	go func() {
		llmIssues, err := client.Fetch(ctx, text)
		if err != nil {
			as.results <- GrammarLLMCheckResult{Err: err}
			return
		}
		issues := make([]model.GrammarIssue, len(llmIssues))
		for i, iss := range llmIssues {
			issues[i] = model.GrammarIssue{Range: [2]int{iss.Lo, iss.Hi}, Message: iss.Message, Suggestion: iss.Suggestion}
		}
		as.results <- GrammarLLMCheckResult{Issues: issues, Text: text}
	}()
}

// Poll drains one pending result, if any, without ever blocking -- a
// caller should call this every frame regardless of whether
// StartCheck was just called in that same frame. Applies the real
// ds.GrammarLLMIssues assignment itself, here, on the caller's own
// thread -- the one and only place it's touched, the same "no lock
// needed" property AsyncSyncState's own Poll already establishes.
// Mirrors GrammarLLMCheck's own staleness guard exactly: a result
// whose own Text no longer matches ds.Doc's current text (the document
// changed again while the round trip was still in flight) is dropped
// rather than applied. Returns the real error a failed round trip
// returned, if any (nil on success or when nothing was pending).
func (as *AsyncGrammarState) Poll(ds *DocState) error {
	select {
	case res := <-as.results:
		as.inFlight = false
		if res.Err != nil {
			return res.Err
		}
		if ds.Doc.String() == res.Text {
			ds.GrammarLLMIssues = res.Issues
		}
		return nil
	default:
		return nil
	}
}

// NextWake reports when cmd/native/main.go's own
// gtx.Execute(op.InvalidateCmd{...}) should next wake the frame loop:
// AsyncGrammarPollInterval away while a real check is in flight (so
// Poll gets re-checked promptly), or debounceWake (the caller's own
// GrammarLLMDebounceState.NextWake() result) otherwise -- whichever is
// sooner, mirroring AsyncSyncState.NextWake's own combination logic.
// debounceWake may itself be the zero Time (nothing pending there); a
// real in-flight poll deadline still wins in that case, since Poll
// itself always needs checking regardless of the debounce's own state.
func (as *AsyncGrammarState) NextWake(now, debounceWake time.Time) time.Time {
	if as.inFlight {
		soon := now.Add(AsyncGrammarPollInterval)
		if debounceWake.IsZero() || soon.Before(debounceWake) {
			return soon
		}
	}
	return debounceWake
}

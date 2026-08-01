// Package grammarllm is task #160's own local-LLM grammar backend
// client: a thin fetch wrapper around a locally-running Ollama server
// (see docs/ROADMAP.md's own "local LLM" entry, and
// scripts/start-ollama.sh, for why this can run with no API key,
// unlike editor/translate's own hosted-backend case). Genuinely
// independent of editor's own model package, the same "plain types
// in, plain types out" shape editor/translate/editor/export already
// establish for every other subpackage here -- Issue is this
// package's own DTO, not model.GrammarIssue; grammarcheck.go (editor
// package) converts between the two.
//
// Split into this file (pure request/response shaping, no js/wasm
// dependency, natively unit-testable) and fetch.go (the actual
// browser.FetchOpts call) rather than the one flat file
// editor/translate's own simpler client uses: unlike a translate
// backend's plain string-in-string-out contract, ParseIssues below
// has real, error-prone parsing logic (extracting a JSON array out of
// a real model's own occasionally-noisy response, clamping malformed
// offsets) worth a real test independent of a real network call.
package grammarllm

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Issue is one grammar issue the LLM reported, in rune-offset terms
// (matching model.GrammarIssue's own Range[2]int shape one level
// removed).
type Issue struct {
	Lo, Hi     int
	Message    string
	Suggestion string
}

// generateRequest/generateResponse mirror Ollama's own /api/generate
// request/response JSON shape (https://github.com/ollama/ollama/blob/main/docs/api.md).
// Format: "json" asks the model to emit valid JSON directly (Ollama's
// own structured-output mode); Stream: false collects the whole
// response in one call rather than this package needing to reassemble
// a token stream.
type generateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Format string `json:"format"`
	Stream bool   `json:"stream"`
}

// generateResponse is only referenced from fetch.go, which carries a
// `//go:build js && wasm` tag invisible to golangci-lint's native-only
// pass; make lint's own wasm pass (see ../Makefile) sees it used.
//
//nolint:unused
type generateResponse struct {
	Response string `json:"response"`
}

// llmIssue is one entry in the JSON array promptFor's own instructions
// ask the model to return -- Offset/Length rather than Lo/Hi, matching
// how a prompt more naturally describes a "span" of text.
type llmIssue struct {
	Offset     int    `json:"offset"`
	Length     int    `json:"length"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
}

const promptTemplate = `You are a grammar checker. Find grammar mistakes in the text below -- subject-verb agreement, pronoun agreement, tense consistency, and similar context-dependent errors a fixed pattern rule can't catch. Do not flag spelling or punctuation.

Respond with ONLY a JSON array, no other text, in this exact shape: [{"offset": <int>, "length": <int>, "message": "<short description>", "suggestion": "<replacement text>"}]. offset/length are 0-indexed character positions into the text below. Return [] if there are no issues.

Text:
%s`

// promptFor builds the /api/generate prompt for text.
func promptFor(text string) string {
	return fmt.Sprintf(promptTemplate, text)
}

// BuildRequestBody marshals the request body Fetch (fetch.go) POSTs
// to <backend>/api/generate -- exported (task #107, Phase 46) so
// native/grammar.go's own net/http-based fetch equivalent can build
// the identical Ollama request without duplicating this package's own
// request-shaping logic, the same "reuse the portable half directly"
// posture native/spellcheck.go's own SpellDictFor already takes
// against model.DictFor.
func BuildRequestBody(model, text string) ([]byte, error) {
	return json.Marshal(generateRequest{
		Model:  model,
		Prompt: promptFor(text),
		Format: "json",
		Stream: false,
	})
}

// ParseIssues extracts the JSON array promptFor's own instructions ask
// the model to return from raw (the response body's own "response"
// field), and converts each entry to an Issue clamped to runeCount's
// own valid range so a malformed offset/length can't produce an
// out-of-bounds range downstream -- an LLM's own arithmetic on
// character positions is unreliable (a known, accepted limitation,
// not a bug to fix here), so entries that don't fit are silently
// dropped rather than failing the whole batch. The array is located
// by its own outermost brackets rather than requiring the whole
// response to parse as JSON, since real models occasionally wrap it
// in commentary or a markdown code fence despite being told not to.
func ParseIssues(raw string, runeCount int) ([]Issue, error) {
	start := strings.IndexByte(raw, '[')
	end := strings.LastIndexByte(raw, ']')
	if start < 0 || end < start {
		return nil, fmt.Errorf("grammarllm: no JSON array found in model response")
	}
	var parsed []llmIssue
	if err := json.Unmarshal([]byte(raw[start:end+1]), &parsed); err != nil {
		return nil, err
	}
	issues := make([]Issue, 0, len(parsed))
	for _, p := range parsed {
		lo, hi := p.Offset, p.Offset+p.Length
		if lo < 0 || hi <= lo || hi > runeCount {
			continue
		}
		issues = append(issues, Issue{Lo: lo, Hi: hi, Message: p.Message, Suggestion: p.Suggestion})
	}
	return issues, nil
}

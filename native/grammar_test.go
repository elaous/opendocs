package native

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elaous/OnDesign/editor/model"
)

// newTestGrammarServer starts a real HTTP server mimicking Ollama's own
// /api/generate response shape (the same {"response": "..."} envelope
// grammarllm.ParseIssues unwraps), so GrammarClient.Fetch/
// DocState.GrammarLLMCheck are exercised against a real net/http round
// trip rather than a mocked *GrammarClient -- mirrors sync_test.go's
// own newTestSyncServer, using httptest instead of a real Ollama
// install (not available in this environment either way).
func newTestGrammarServer(t *testing.T, response string) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"response": response})
	}))
	t.Cleanup(ts.Close)
	return ts
}

// TestGrammarClientFetchParsesRealHTTPResponse proves GrammarClient.Fetch
// round-trips a real HTTP request/response against the Ollama wire
// shape: BuildRequestBody's own JSON out, ParseIssues' own JSON in.
func TestGrammarClientFetchParsesRealHTTPResponse(t *testing.T) {
	ts := newTestGrammarServer(t, `[{"offset": 0, "length": 3, "message": "subject-verb agreement", "suggestion": "The"}]`)

	c := &GrammarClient{Backend: ts.URL, Model: "test-model"}
	issues, err := c.Fetch(context.Background(), "teh cat sat")
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}
	if len(issues) != 1 {
		t.Fatalf("Fetch returned %d issues, want 1: %+v", len(issues), issues)
	}
	if issues[0].Lo != 0 || issues[0].Hi != 3 || issues[0].Suggestion != "The" {
		t.Fatalf("issues[0] = %+v, want Lo=0 Hi=3 Suggestion=%q", issues[0], "The")
	}
}

// TestGrammarClientFetchReturnsErrorOnServerFailure mirrors
// TestSyncClientReturnsErrorOnServerFailure's own real-500 check --
// checkStatus (sync.go) is shared by both clients, so this proves
// GrammarClient.Fetch also surfaces a real HTTP failure as a real
// error rather than trying to decode an error page as JSON.
func TestGrammarClientFetchReturnsErrorOnServerFailure(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer ts.Close()

	c := &GrammarClient{Backend: ts.URL}
	if _, err := c.Fetch(context.Background(), "some text"); err == nil {
		t.Error("Fetch returned nil error for a real 500 response")
	}
}

// TestGrammarLLMCheckIsANoOpWhenNeverEnabled mirrors
// TestSyncTickIsANoOpWhenNeverEnabled's own "no extra cost" contract:
// no network call at all (a real, unreachable Backend would error if
// GrammarLLMCheck actually tried to reach it), no error,
// GrammarLLMIssues stays nil.
func TestGrammarLLMCheckIsANoOpWhenNeverEnabled(t *testing.T) {
	ds := NewDocState("grammar-disabled-test")
	if ds.GrammarLLMEnabled() {
		t.Fatal("GrammarLLMEnabled() = true before EnableGrammarLLM was ever called")
	}
	if err := ds.GrammarLLMCheck(context.Background()); err != nil {
		t.Fatalf("GrammarLLMCheck with LLM grammar checking never enabled: %v", err)
	}
	if ds.GrammarLLMIssues != nil {
		t.Fatalf("GrammarLLMIssues = %v, want nil (never enabled)", ds.GrammarLLMIssues)
	}
}

// TestEnableGrammarLLMIsIdempotent mirrors TestEnableSyncIsIdempotent.
func TestEnableGrammarLLMIsIdempotent(t *testing.T) {
	ds := NewDocState("grammar-idempotent-test")
	ds.EnableGrammarLLM("http://first.invalid", "model-a")
	first := ds.grammarClient
	ds.EnableGrammarLLM("http://second.invalid", "model-b")
	if ds.grammarClient != first {
		t.Fatal("EnableGrammarLLM replaced an already-enabled *GrammarClient -- want the original kept")
	}
	if !ds.GrammarLLMEnabled() {
		t.Fatal("GrammarLLMEnabled() = false after EnableGrammarLLM")
	}
}

// TestGrammarLLMCheckStoresRealIssuesFromRealHTTP proves
// DocState.GrammarLLMCheck's own end-to-end path: a real *DocState, a
// real HTTP round trip to a real (test) server, converted into real
// model.GrammarIssue entries and stored on GrammarLLMIssues for
// render_document.go's own squiggle pass to pick up.
func TestGrammarLLMCheckStoresRealIssuesFromRealHTTP(t *testing.T) {
	ts := newTestGrammarServer(t, `[{"offset": 0, "length": 5, "message": "tense", "suggestion": "Hello"}]`)

	ds := NewDocState("grammar-check-test")
	ds.EnableGrammarLLM(ts.URL, "test-model")

	if err := ds.GrammarLLMCheck(context.Background()); err != nil {
		t.Fatalf("GrammarLLMCheck: %v", err)
	}
	if len(ds.GrammarLLMIssues) != 1 {
		t.Fatalf("GrammarLLMIssues = %+v, want exactly 1", ds.GrammarLLMIssues)
	}
	want := model.GrammarIssue{Range: [2]int{0, 5}, Message: "tense", Suggestion: "Hello"}
	if ds.GrammarLLMIssues[0] != want {
		t.Fatalf("GrammarLLMIssues[0] = %+v, want %+v", ds.GrammarLLMIssues[0], want)
	}
}

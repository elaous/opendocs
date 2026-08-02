package native

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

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

// TestGrammarLLMDebounceStateNotReadyBeforeIntervalElapses proves the
// core debounce shape (task #107, Phase 51's own real "trigger UI"):
// Touch arms the debounce, but Ready stays false until
// GrammarLLMDebounceInterval has actually elapsed since that Touch --
// mirrors scheduleGrammarLLMCheck's own "the SetTimeout hasn't fired
// yet" state.
func TestGrammarLLMDebounceStateNotReadyBeforeIntervalElapses(t *testing.T) {
	var gs GrammarLLMDebounceState
	start := time.Now()
	gs.Touch("hello", start)
	if gs.Ready(start) {
		t.Fatal("Ready() = true at the exact moment of Touch, want false")
	}
	if gs.Ready(start.Add(GrammarLLMDebounceInterval - time.Millisecond)) {
		t.Fatal("Ready() = true just before the debounce interval elapsed, want false")
	}
}

// TestGrammarLLMDebounceStateReadyOnceAfterIntervalElapses proves Ready
// fires exactly once per real Touch-triggered restart -- mirrors
// scheduleGrammarLLMCheck's own SetTimeout firing exactly once, not
// repeatedly, until something restarts it again.
func TestGrammarLLMDebounceStateReadyOnceAfterIntervalElapses(t *testing.T) {
	var gs GrammarLLMDebounceState
	start := time.Now()
	gs.Touch("hello", start)
	after := start.Add(GrammarLLMDebounceInterval)
	if !gs.Ready(after) {
		t.Fatal("Ready() = false once the debounce interval has fully elapsed, want true")
	}
	if gs.Ready(after.Add(time.Second)) {
		t.Fatal("Ready() = true a second time with no new Touch in between, want false")
	}
}

// TestGrammarLLMDebounceStateTouchWithUnchangedTextIsANoOp proves Touch
// only restarts the debounce when text actually differs from the last
// real Touch -- mirrors grammarIssues' own
// "text != ed.grammarCacheText" guard, the reason a caller can call
// Touch unconditionally every frame without re-arming an
// already-pending debounce forever.
func TestGrammarLLMDebounceStateTouchWithUnchangedTextIsANoOp(t *testing.T) {
	var gs GrammarLLMDebounceState
	start := time.Now()
	gs.Touch("hello", start)
	// A later Touch call with the identical text (as every frame's own
	// call would be, absent a real edit) must not push the debounce's
	// own deadline further out.
	gs.Touch("hello", start.Add(GrammarLLMDebounceInterval/2))
	if !gs.Ready(start.Add(GrammarLLMDebounceInterval)) {
		t.Fatal("Ready() = false at the original deadline -- an unchanged-text Touch pushed the deadline out, want it unaffected")
	}
}

// TestGrammarLLMDebounceStateTouchWithChangedTextRestarts proves the
// actual per-edit restart shape: a second Touch with genuinely
// different text (a further keystroke arriving before the first
// debounce fired) pushes the deadline out from the second Touch's own
// time, the same "keeps pushing the actual request out until typing
// actually stops" behavior scheduleGrammarLLMCheck's own doc comment
// describes.
func TestGrammarLLMDebounceStateTouchWithChangedTextRestarts(t *testing.T) {
	var gs GrammarLLMDebounceState
	start := time.Now()
	gs.Touch("hello", start)
	restart := start.Add(GrammarLLMDebounceInterval / 2)
	gs.Touch("hello world", restart)
	if gs.Ready(start.Add(GrammarLLMDebounceInterval)) {
		t.Fatal("Ready() = true at the original deadline -- a changed-text Touch should have pushed it out, want false")
	}
	if !gs.Ready(restart.Add(GrammarLLMDebounceInterval)) {
		t.Fatal("Ready() = false a full interval after the restarting Touch, want true")
	}
}

// TestGrammarLLMDebounceStateNextWake proves NextWake reports the zero
// Time with nothing pending (so cmd/native/main.go's own caller knows
// not to schedule a wake at all), and the real deadline once a Touch
// has armed one -- the value that same caller's own
// gtx.Execute(op.InvalidateCmd{At: ...}) call needs.
func TestGrammarLLMDebounceStateNextWake(t *testing.T) {
	var gs GrammarLLMDebounceState
	if !gs.NextWake().IsZero() {
		t.Fatal("NextWake() is non-zero with no Touch ever called, want zero")
	}
	start := time.Now()
	gs.Touch("hello", start)
	want := start.Add(GrammarLLMDebounceInterval)
	if got := gs.NextWake(); !got.Equal(want) {
		t.Fatalf("NextWake() = %v, want %v", got, want)
	}
	gs.Ready(want) // fires, clearing pending
	if !gs.NextWake().IsZero() {
		t.Fatal("NextWake() is non-zero right after Ready() fired and cleared pending, want zero")
	}
}

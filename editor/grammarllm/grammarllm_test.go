package grammarllm

import (
	"strings"
	"testing"
)

func TestParseIssuesValidArray(t *testing.T) {
	raw := `[{"offset": 0, "length": 3, "message": "subject-verb agreement", "suggestion": "The"}]`
	issues, err := ParseIssues(raw, 20)
	if err != nil {
		t.Fatalf("ParseIssues: %v", err)
	}
	if len(issues) != 1 {
		t.Fatalf("ParseIssues = %v, want 1 issue", issues)
	}
	want := Issue{Lo: 0, Hi: 3, Message: "subject-verb agreement", Suggestion: "The"}
	if issues[0] != want {
		t.Fatalf("issues[0] = %+v, want %+v", issues[0], want)
	}
}

func TestParseIssuesEmptyArray(t *testing.T) {
	issues, err := ParseIssues("[]", 20)
	if err != nil {
		t.Fatalf("ParseIssues: %v", err)
	}
	if len(issues) != 0 {
		t.Fatalf("ParseIssues([]) = %v, want empty", issues)
	}
}

func TestParseIssuesExtractsArrayFromSurroundingNoise(t *testing.T) {
	// A real model occasionally ignores "respond with ONLY a JSON
	// array" and wraps it in commentary or a markdown fence anyway.
	raw := "Here is the JSON:\n```json\n[{\"offset\": 2, \"length\": 4, \"message\": \"m\", \"suggestion\": \"s\"}]\n```\nHope that helps!"
	issues, err := ParseIssues(raw, 20)
	if err != nil {
		t.Fatalf("ParseIssues: %v", err)
	}
	if len(issues) != 1 || issues[0].Lo != 2 || issues[0].Hi != 6 {
		t.Fatalf("ParseIssues(noisy) = %v, want one issue at [2,6)", issues)
	}
}

func TestParseIssuesDropsOutOfRangeOffsets(t *testing.T) {
	raw := `[{"offset": 0, "length": 3, "message": "ok", "suggestion": "x"}, {"offset": 100, "length": 5, "message": "bad", "suggestion": "y"}, {"offset": -1, "length": 2, "message": "negative", "suggestion": "z"}, {"offset": 5, "length": 0, "message": "zero-length", "suggestion": "w"}]`
	issues, err := ParseIssues(raw, 10)
	if err != nil {
		t.Fatalf("ParseIssues: %v", err)
	}
	if len(issues) != 1 || issues[0].Lo != 0 || issues[0].Hi != 3 {
		t.Fatalf("ParseIssues(mixed valid/invalid) = %v, want only the one in-range issue", issues)
	}
}

func TestParseIssuesNoArrayFoundReturnsError(t *testing.T) {
	if _, err := ParseIssues("I found no issues.", 20); err == nil {
		t.Fatalf("ParseIssues(no array) should return an error, got nil")
	}
}

func TestParseIssuesMalformedJSONReturnsError(t *testing.T) {
	if _, err := ParseIssues(`[{"offset": "not a number"}]`, 20); err == nil {
		t.Fatalf("ParseIssues(malformed) should return an error, got nil")
	}
}

func TestPromptForIncludesTheText(t *testing.T) {
	p := promptFor("hello world")
	if !strings.Contains(p, "hello world") {
		t.Fatalf("promptFor should embed the input text, got %q", p)
	}
}

func TestBuildRequestBodyIncludesModelAndPrompt(t *testing.T) {
	body, err := BuildRequestBody("llama3.2", "hello")
	if err != nil {
		t.Fatalf("BuildRequestBody: %v", err)
	}
	s := string(body)
	if !strings.Contains(s, `"model":"llama3.2"`) {
		t.Fatalf("BuildRequestBody should include the model name, got %s", s)
	}
	if !strings.Contains(s, `"format":"json"`) {
		t.Fatalf("BuildRequestBody should request JSON format, got %s", s)
	}
	if !strings.Contains(s, `"stream":false`) {
		t.Fatalf("BuildRequestBody should disable streaming, got %s", s)
	}
}

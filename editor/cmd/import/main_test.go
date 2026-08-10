package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elaous/opendocs/editor/export"
)

// docxFixture writes a real .docx (built via export.DOCX{}.Export,
// the same "a genuinely different implementation of the format, not
// a hand-rolled fixture" reasoning editor/docximport's own tests
// already follow) to a fresh temp dir and returns its path.
func docxFixture(t *testing.T) string {
	t.Helper()
	data, err := export.DOCX{}.Export(export.Snapshot{Blocks: []export.Block{
		{Kind: export.Heading1, Segments: []export.Segment{{Text: "Imported Title"}}},
		{Kind: export.Paragraph, Segments: []export.Segment{{Text: "hello "}, {Text: "world", Format: export.Format{Bold: true}}}},
	}})
	if err != nil {
		t.Fatalf("export.DOCX{}.Export() error = %v", err)
	}
	path := filepath.Join(t.TempDir(), "fixture.docx")
	if err := os.WriteFile(path, data, 0644); err != nil {
		t.Fatalf("os.WriteFile: %v", err)
	}
	return path
}

func TestRunWritesToStdoutByDefault(t *testing.T) {
	var stdout bytes.Buffer
	if err := run([]string{docxFixture(t)}, &stdout); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(stdout.String(), "Imported Title") {
		t.Fatalf("stdout = %q, want it to contain the imported heading text", stdout.String())
	}
	var decoded map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &decoded); err != nil {
		t.Fatalf("stdout isn't valid JSON: %v\noutput: %s", err, stdout.String())
	}
}

func TestRunWritesToOutFile(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "out.json")
	var stdout bytes.Buffer
	if err := run([]string{"-out", outPath, docxFixture(t)}, &stdout); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want nothing written when -out is set", stdout.String())
	}
	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("reading -out file: %v", err)
	}
	if !strings.Contains(string(got), "Imported Title") {
		t.Fatalf("-out file = %q, want it to contain the imported heading text", got)
	}
}

func TestRunRejectsUnsupportedExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixture.pdf")
	if err := os.WriteFile(path, []byte("not a real pdf"), 0644); err != nil {
		t.Fatalf("os.WriteFile: %v", err)
	}
	var stdout bytes.Buffer
	err := run([]string{path}, &stdout)
	if err == nil {
		t.Fatalf("run(.pdf) = nil error, want one rejecting the unsupported extension")
	}
	if !strings.Contains(err.Error(), "unsupported file extension") {
		t.Fatalf("run(.pdf) error = %v, want it to mention the unsupported extension", err)
	}
}

func TestRunRejectsMissingFile(t *testing.T) {
	var stdout bytes.Buffer
	err := run([]string{"/nonexistent/does-not-exist.docx"}, &stdout)
	if err == nil {
		t.Fatalf("run(missing file) = nil error, want one")
	}
}

func TestRunRejectsOutAndRemoteTogether(t *testing.T) {
	var stdout bytes.Buffer
	err := run([]string{"-out", "x.json", "-remote", "http://localhost:8090", docxFixture(t)}, &stdout)
	if err == nil {
		t.Fatalf("run(-out and -remote together) = nil error, want one rejecting the combination")
	}
}

func TestRunPutsToRemoteDocstore(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		body, _ := io.ReadAll(r.Body)
		gotBody = string(body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	var stdout bytes.Buffer
	if err := run([]string{"-remote", srv.URL, "-docid", "doc123", docxFixture(t)}, &stdout); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if gotMethod != http.MethodPut {
		t.Errorf("method = %q, want PUT", gotMethod)
	}
	if gotPath != "/docs/doc123" {
		t.Errorf("path = %q, want /docs/doc123", gotPath)
	}
	if !strings.Contains(gotBody, "Imported Title") {
		t.Errorf("body = %q, want it to contain the imported heading text", gotBody)
	}
	if strings.TrimSpace(stdout.String()) != "doc123" {
		t.Errorf("stdout = %q, want the document ID doc123", stdout.String())
	}
}

func TestRunRemoteReportsServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "quota exceeded", http.StatusInsufficientStorage)
	}))
	defer srv.Close()

	var stdout bytes.Buffer
	err := run([]string{"-remote", srv.URL, docxFixture(t)}, &stdout)
	if err == nil {
		t.Fatalf("run() = nil error, want one surfacing the server's own failure")
	}
	if !strings.Contains(err.Error(), "quota exceeded") {
		t.Fatalf("run() error = %v, want it to include the server's own response body", err)
	}
}

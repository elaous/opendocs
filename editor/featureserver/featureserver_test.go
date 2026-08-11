package featureserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestSite(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	html := "<html><head><title>t</title></head><body>hello</body></html>"
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.wasm"), []byte("wasm-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadConfigEmpty(t *testing.T) {
	cfg, err := LoadConfig("")
	if err != nil {
		t.Fatalf("LoadConfig(\"\") = %v", err)
	}
	if cfg != nil {
		t.Fatalf("LoadConfig(\"\") = %v, want nil", cfg)
	}
}

func TestLoadConfigTOML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "features.toml")
	toml := "[features]\ncomments = \"hidden\"\ngrammar = \"disabled\"\n"
	if err := os.WriteFile(path, []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg["comments"] != "hidden" || cfg["grammar"] != "disabled" {
		t.Fatalf("LoadConfig = %v, want comments=hidden grammar=disabled", cfg)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	if _, err := LoadConfig("/nonexistent/features.toml"); err == nil {
		t.Fatal("LoadConfig(missing file) = nil error, want an error")
	}
}

func TestHandlerInjectsFeatureConfig(t *testing.T) {
	dir := writeTestSite(t)
	h := NewHandler(dir, map[string]string{"comments": "hidden"})
	srv := httptest.NewServer(h)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)
	if !strings.Contains(got, `id="opendocs-features"`) {
		t.Fatalf("response missing injected script tag, got: %s", got)
	}
	if !strings.Contains(got, `"comments":"hidden"`) {
		t.Fatalf("response missing feature config JSON, got: %s", got)
	}
	if !strings.Contains(got, "<title>t</title>") {
		t.Fatalf("response lost original index.html content, got: %s", got)
	}
}

func TestHandlerServesOtherFilesUnmodified(t *testing.T) {
	dir := writeTestSite(t)
	h := NewHandler(dir, map[string]string{"comments": "hidden"})
	srv := httptest.NewServer(h)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/main.wasm")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "wasm-bytes" {
		t.Fatalf("GET /main.wasm = %q, want %q", body, "wasm-bytes")
	}
}

func TestHandlerNilConfigServesUnmodifiedHTML(t *testing.T) {
	dir := writeTestSite(t)
	h := NewHandler(dir, nil)
	srv := httptest.NewServer(h)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	got := string(body)
	if !strings.Contains(got, `>null</script>`) {
		t.Fatalf("nil config should inject null, got: %s", got)
	}
}

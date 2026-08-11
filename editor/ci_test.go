//go:build test

package editor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// repoRoot returns this repo's root directory (one level up from
// editor/, where go.mod, .github/, and .githooks/ live).
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatalf("resolving repo root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("expected %s to be the repo root (go.mod not found): %v", root, err)
	}
	return root
}

func TestPrePushHookIsExecutableAndRunsLint(t *testing.T) {
	path := filepath.Join(repoRoot(t), ".githooks", "pre-push")
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat .githooks/pre-push: %v", err)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatalf(".githooks/pre-push is not executable (mode %v)", info.Mode())
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading .githooks/pre-push: %v", err)
	}
	if !strings.Contains(string(content), "make lint") {
		t.Fatalf(".githooks/pre-push does not appear to run `make lint`:\n%s", content)
	}
}

func TestCIWorkflowIsValidYAMLWithExpectedJobs(t *testing.T) {
	path := filepath.Join(repoRoot(t), ".github", "workflows", "ci.yml")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading .github/workflows/ci.yml: %v", err)
	}

	var doc struct {
		Jobs map[string]struct {
			RunsOn string `yaml:"runs-on"`
			Steps  []struct {
				Name string `yaml:"name"`
				Uses string `yaml:"uses"`
				Run  string `yaml:"run"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(content, &doc); err != nil {
		t.Fatalf(".github/workflows/ci.yml is not valid YAML: %v", err)
	}

	for _, job := range []string{"fast-checks", "e2e"} {
		j, ok := doc.Jobs[job]
		if !ok {
			t.Fatalf("ci.yml has no %q job, got %v", job, doc.Jobs)
		}
		if j.RunsOn != "ubuntu-latest" {
			t.Fatalf("ci.yml job %q runs-on = %q, want ubuntu-latest (free tier only)", job, j.RunsOn)
		}
	}

	fast := doc.Jobs["fast-checks"]
	var sawLint bool
	for _, step := range fast.Steps {
		if strings.Contains(step.Run, "make lint") {
			sawLint = true
		}
	}
	if !sawLint {
		t.Fatalf("fast-checks job never runs `make lint`, got steps %+v", fast.Steps)
	}

	e2e := doc.Jobs["e2e"]
	var sawGoTest bool
	for _, step := range e2e.Steps {
		if strings.Contains(step.Run, "go test") {
			sawGoTest = true
		}
	}
	if !sawGoTest {
		t.Fatalf("e2e job never runs `go test`, got steps %+v", e2e.Steps)
	}
}

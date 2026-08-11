//go:build integration

// Package integration holds task #161's own real multi-service
// integration test: everything else that talks to a backend
// (verify_canvascontextmenu.ts's own configured-Translate-backend
// case, verify_saveerror.ts) mocks that backend at the browser layer
// via page.route rather than running it for real, and sync_e2e_test.go/
// fontpicker_e2e_test.go do start a real service, but in-process
// (an httptest-style server inside the same test binary), never as its
// own separately-built container. Nothing before this exercised
// task #143's own docker-compose.yml stack as a whole: real images,
// real containers, real networking between them.
//
// Gated behind its own build tag rather than editor's plain
// `go test ./...` -- bringing up a multi-container Docker Compose
// stack (image builds included) takes tens of seconds to minutes, far
// too slow to pay on every local run this repo's other tests are fast
// enough for. Run explicitly:
//
//	go test -tags=integration -timeout 10m ./integration/...
//
// Skips (not fails) when Docker/Compose/a reachable daemon, gojiberry
// as a sibling checkout, or the Playwright infra editor's own e2e
// tests already require aren't available -- the same "skip when
// infra is missing" posture every other e2e test here already takes.
package integration

import (
	"context"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// composeProjectName scopes every container/network/volume this test
// creates under its own name, so `docker compose -p` cleanup can never
// collide with an unrelated compose project (including a human
// developer's own already-running `docker compose up` for manual
// testing) on the same machine.
const composeProjectName = "opendocs-integration-test"

func TestComposeStackRoundTrip(t *testing.T) {
	repoRoot := requireComposeInfra(t)
	nodePath, chromiumPath, nodePathEnv := requirePlaywrightInfra(t)

	composeFile := filepath.Join(repoRoot, "docker-compose.yml")
	up := exec.Command("docker", "compose", "-p", composeProjectName, "-f", composeFile, "up", "--build", "-d")
	up.Dir = repoRoot
	if out, err := up.CombinedOutput(); err != nil {
		t.Fatalf("docker compose up --build failed: %v\n%s", err, out)
	}
	t.Cleanup(func() {
		down := exec.Command("docker", "compose", "-p", composeProjectName, "-f", composeFile, "down", "-v")
		down.Dir = repoRoot
		if out, err := down.CombinedOutput(); err != nil {
			t.Logf("docker compose down -v failed (containers may need manual cleanup): %v\n%s", err, out)
		}
	})

	if err := waitForHTTP("http://localhost:8090/health", 60*time.Second); err != nil {
		t.Fatalf("docstore never became reachable on :8090: %v", err)
	}
	if err := waitForHTTP("http://localhost:8888/index.html", 60*time.Second); err != nil {
		t.Fatalf("the editor client never became reachable on :8888: %v", err)
	}

	cmd := exec.Command(nodePath, filepath.Join(repoRoot, "integration", "e2e", "compose_roundtrip.js"))
	cmd.Env = append(os.Environ(),
		"NODE_PATH="+nodePathEnv,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
		"EDITOR_PORT=8888",
		"DOCSTORE_PORT=8090",
	)
	out, err := cmd.CombinedOutput()
	t.Logf("compose_roundtrip.js output:\n%s", out)
	if err != nil {
		t.Fatalf("compose_roundtrip.js failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("compose_roundtrip.js did not report success")
	}
}

// waitForHTTP polls url until it responds (any status -- reachability
// is all that's being confirmed here, not a specific response) or
// timeout elapses.
func waitForHTTP(url string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	client := &http.Client{Timeout: 2 * time.Second}
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err == nil {
			if resp, err := client.Do(req); err == nil {
				resp.Body.Close()
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// requireComposeInfra skips the test when Docker/Compose/a reachable
// daemon isn't available, or gojiberry isn't checked out as this
// repo's own sibling (docker-compose.yml's own build contexts assume
// exactly that layout) -- returning this repo's own root directory
// (one level up from this package) once every precondition holds.
func requireComposeInfra(t *testing.T) (repoRoot string) {
	t.Helper()
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("docker not found on PATH")
	}
	if out, err := exec.Command("docker", "compose", "version").CombinedOutput(); err != nil {
		t.Skipf("docker compose not available: %v\n%s", err, out)
	}
	if out, err := exec.Command("docker", "info").CombinedOutput(); err != nil {
		t.Skipf("docker daemon not reachable: %v\n%s", err, out)
	}

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	repoRoot = filepath.Dir(wd) // integration/ -> repo root
	gojiberryPath := filepath.Join(repoRoot, "..", "gojiberry")
	if info, err := os.Stat(gojiberryPath); err != nil || !info.IsDir() {
		t.Skipf("gojiberry not checked out as a sibling directory (%s): %v", gojiberryPath, err)
	}
	return repoRoot
}

// requirePlaywrightInfra mirrors editor's own canvas-editor-app-style
// preflight (node on PATH, a real chromium executable, the playwright
// module resolvable via a global NODE_PATH).
func requirePlaywrightInfra(t *testing.T) (nodePath, chromiumPath, nodePathEnv string) {
	t.Helper()
	var err error
	nodePath, err = exec.LookPath("node")
	if err != nil {
		t.Skip("node not found on PATH")
	}

	chromiumPath = os.Getenv("PLAYWRIGHT_CHROMIUM")
	if chromiumPath == "" {
		chromiumPath = "/opt/pw-browsers/chromium"
	}
	if _, err := os.Stat(chromiumPath); err != nil {
		t.Skipf("no chromium executable at %s: %v", chromiumPath, err)
	}

	npmRoot, err := exec.Command("npm", "root", "-g").Output()
	if err != nil {
		t.Skipf("npm root -g failed: %v", err)
	}
	nodePathEnv = strings.TrimSpace(string(npmRoot))
	probe := exec.Command(nodePath, "-e", "require('playwright')")
	probe.Env = append(os.Environ(), "NODE_PATH="+nodePathEnv)
	if out, err := probe.CombinedOutput(); err != nil {
		t.Skipf("playwright module not resolvable (NODE_PATH=%s): %v\n%s", nodePathEnv, err, out)
	}
	return nodePath, chromiumPath, nodePathEnv
}

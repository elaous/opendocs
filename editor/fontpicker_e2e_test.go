//go:build e2e

package editor

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elaous/gojiberry/fontserver"
)

// TestFontPickerEndToEnd builds the WASM client, serves it over a real
// HTTP server, and runs a real gojiberry/fontserver instance (local
// repo only -- no Google API key, so /google/fonts degrades to its
// documented empty-list response, the same as an unconfigured
// deployment) over a second HTTP server, then drives
// e2e/verify_fontpicker.ts: opening the editor with ?fonts=<url>,
// confirming the scanned test font's family name shows up in the
// picker's search results, and that clicking it applies the family to
// the current selection -- proving the whole
// loadFonts/renderFontPickerList/ensureFontFaceLoaded/onFontPicked
// chain against a real server, not just each half in isolation (the
// fontserver package's own tests cover the HTTP API;
// e2e/verify_editing.ts's own use of testkit.ts's pickFont helper
// covers the built-in-only picker UI without a fontserver at all).
// Skips under the same conditions as TestEditorEndToEnd.
func TestFontPickerEndToEnd(t *testing.T) {
	t.Parallel()
	bunPath, chromiumPath := requirePlaywright(t)

	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	fontsDir := t.TempDir()
	// A space-free family name: #doc-state is a flat "key=value ..."
	// string (updateDebugState), and selFontFamily is neither the last
	// field nor escaped, so a real-world space-containing family name
	// (e.g. "Open Sans") isn't reliably parseable back out of it here --
	// a pre-existing limitation of that debug format, not something
	// this test works around by touching product code.
	writeMinimalTestFont(t, filepath.Join(fontsDir, "E2ETestSans-Regular.ttf"), "E2ETestSans", "Regular")

	fileSrv := httptest.NewServer(http.FileServer(http.Dir(".")))
	defer fileSrv.Close()
	filePort := fileSrv.URL[strings.LastIndex(fileSrv.URL, ":")+1:]

	fontSrv := fontserver.NewServer(fontserver.Config{FontsDir: fontsDir})
	fontHTTP := httptest.NewServer(fontSrv.Handler())
	defer fontHTTP.Close()

	cmd := exec.Command(bunPath, "e2e/verify_fontpicker.ts")
	cmd.Env = append(os.Environ(),
		"PORT="+filePort,
		"FONTS_URL="+fontHTTP.URL,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
	)
	out, err := cmd.CombinedOutput()
	t.Logf("verify_fontpicker.ts output:\n%s", out)
	if err != nil {
		t.Fatalf("e2e/verify_fontpicker.ts failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("e2e/verify_fontpicker.ts did not report success")
	}
}

// TestFontRepoEndToEnd builds the WASM client and runs two real,
// separate gojiberry/fontserver instances (mirroring
// TestFontPickerEndToEnd's own single-server setup) -- the second
// added at runtime through the font picker's own "More..." panel
// (fontrepo.go, task: font repository manager) -- then drives
// e2e/verify_fontrepo.ts: confirms both repositories' own scanned
// families end up merged into the picker, that the added repository
// survives a page reload, and that removing it drops its own family
// back out. Entirely offline (two local httptest.Servers, no real
// Google Fonts network access) -- see verify_fontrepo.ts's own doc
// comment for why the download-a-Google-Font half isn't covered here
// the same automated way.
func TestFontRepoEndToEnd(t *testing.T) {
	t.Parallel()
	bunPath, chromiumPath := requirePlaywright(t)

	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	primaryDir := t.TempDir()
	writeMinimalTestFont(t, filepath.Join(primaryDir, "E2ERepoSansOne-Regular.ttf"), "E2ERepoSansOne", "Regular")
	extraDir := t.TempDir()
	writeMinimalTestFont(t, filepath.Join(extraDir, "E2ERepoSansTwo-Regular.ttf"), "E2ERepoSansTwo", "Regular")

	fileSrv := httptest.NewServer(http.FileServer(http.Dir(".")))
	defer fileSrv.Close()
	filePort := fileSrv.URL[strings.LastIndex(fileSrv.URL, ":")+1:]

	primarySrv := httptest.NewServer(fontserver.NewServer(fontserver.Config{FontsDir: primaryDir}).Handler())
	defer primarySrv.Close()
	extraSrv := httptest.NewServer(fontserver.NewServer(fontserver.Config{FontsDir: extraDir}).Handler())
	defer extraSrv.Close()

	cmd := exec.Command(bunPath, "e2e/verify_fontrepo.ts")
	cmd.Env = append(os.Environ(),
		"PORT="+filePort,
		"FONTS_URL="+primarySrv.URL,
		"EXTRA_FONTS_URL="+extraSrv.URL,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
	)
	out, err := cmd.CombinedOutput()
	t.Logf("verify_fontrepo.ts output:\n%s", out)
	if err != nil {
		t.Fatalf("e2e/verify_fontrepo.ts failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("e2e/verify_fontrepo.ts did not report success")
	}
}

// writeMinimalTestFont lives in wasmbuild_test.go, shared with the
// cdp-tagged suite -- see that file's own doc comment for why.

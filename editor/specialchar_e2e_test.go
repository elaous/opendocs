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

// TestSpecialCharPickerFontBrowseEndToEnd builds the WASM client,
// serves it over a real HTTP server, and runs a real
// gojiberry/fontserver instance (local repo only) over a second HTTP
// server scanning a directory with one synthetic test font that
// carries a real 'cmap' table (unlike fontpicker_e2e_test.go's own
// writeMinimalTestFont, which deliberately carries only 'name' --
// this is the special-character picker's own "browse a font's real
// symbols" mode, which needs the fontserver's own /local/symbols
// endpoint to have something real to parse and return). Drives
// e2e/verify_specialchar.ts: opening the editor with ?fonts=<url>,
// picking the scanned test font from #specialchar-font, confirming
// the grid renders exactly the cmap's own declared codepoints, and
// that clicking one inserts it -- proving the whole
// populateSpecialCharFontOptions/renderFontSymbols/symbolCache chain
// against a real server and a real cmap parse, not just each half in
// isolation (fontserver's own cmap_test.go covers the parser itself;
// specialcharmodel_test.go covers expandSymbolRanges in isolation).
// Skips under the same conditions as TestEditorEndToEnd.
func TestSpecialCharPickerFontBrowseEndToEnd(t *testing.T) {
	t.Parallel()
	bunPath, chromiumPath := requirePlaywright(t)

	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	fontsDir := t.TempDir()
	writeTestFontWithCmapTable(t, filepath.Join(fontsDir, "E2ESymbolFont-Regular.ttf"), "E2ESymbolFont", "Regular")

	fileSrv := httptest.NewServer(http.FileServer(http.Dir(".")))
	defer fileSrv.Close()
	filePort := fileSrv.URL[strings.LastIndex(fileSrv.URL, ":")+1:]

	fontSrv := fontserver.NewServer(fontserver.Config{FontsDir: fontsDir})
	fontHTTP := httptest.NewServer(fontSrv.Handler())
	defer fontHTTP.Close()

	cmd := exec.Command(bunPath, "e2e/verify_specialchar.ts")
	cmd.Env = append(os.Environ(),
		"PORT="+filePort,
		"FONTS_URL="+fontHTTP.URL,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
	)
	out, err := cmd.CombinedOutput()
	t.Logf("verify_specialchar.ts output:\n%s", out)
	if err != nil {
		t.Fatalf("e2e/verify_specialchar.ts failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("e2e/verify_specialchar.ts did not report success")
	}
}

// writeTestFontWithCmapTable lives in wasmbuild_test.go, shared with
// the cdp-tagged suite -- see that file's own doc comment for why.

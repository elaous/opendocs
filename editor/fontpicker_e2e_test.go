package editor

import (
	"bytes"
	"encoding/binary"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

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

// writeMinimalTestFont writes a minimal, otherwise-empty sfnt file (an
// offset table, a one-entry table directory, and a 'name' table
// carrying just family/subfamily) to path -- exactly what
// gojiberry/fontserver's own Repo.Scan reads, and a real enough .ttf
// for it to accept without needing an actual font-authoring tool in
// this test's dependency chain. Mirrors gojiberry/fontserver's own
// (unexported, so not reusable from here) buildTestSFNT test helper.
func writeMinimalTestFont(t *testing.T, path, family, subfamily string) {
	t.Helper()

	encodeUTF16BE := func(s string) []byte {
		var b []byte
		for _, u := range utf16.Encode([]rune(s)) {
			b = append(b, byte(u>>8), byte(u))
		}
		return b
	}
	familyBytes := encodeUTF16BE(family)
	subfamilyBytes := encodeUTF16BE(subfamily)

	const nameFamily, nameSubfamily = 1, 2
	const platformWindows, encodingWindowsBMP, langWindowsEnUS = 3, 1, 0x0409

	var storage bytes.Buffer
	familyOff := storage.Len()
	storage.Write(familyBytes)
	subfamilyOff := storage.Len()
	storage.Write(subfamilyBytes)

	var nameTable bytes.Buffer
	_ = binary.Write(&nameTable, binary.BigEndian, uint16(0)) // format
	_ = binary.Write(&nameTable, binary.BigEndian, uint16(2)) // count
	headerLen := uint16(6 + 2*12)
	_ = binary.Write(&nameTable, binary.BigEndian, headerLen) // stringOffset
	writeRecord := func(nameID uint16, off, length int) {
		_ = binary.Write(&nameTable, binary.BigEndian, uint16(platformWindows))
		_ = binary.Write(&nameTable, binary.BigEndian, uint16(encodingWindowsBMP))
		_ = binary.Write(&nameTable, binary.BigEndian, uint16(langWindowsEnUS))
		_ = binary.Write(&nameTable, binary.BigEndian, nameID)
		_ = binary.Write(&nameTable, binary.BigEndian, uint16(length))
		_ = binary.Write(&nameTable, binary.BigEndian, uint16(off))
	}
	writeRecord(nameFamily, familyOff, len(familyBytes))
	writeRecord(nameSubfamily, subfamilyOff, len(subfamilyBytes))
	nameTable.Write(storage.Bytes())

	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.BigEndian, uint32(0x00010000)) // sfntVersion
	_ = binary.Write(&buf, binary.BigEndian, uint16(1))          // numTables
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	nameOffset := uint32(12 + 16)
	buf.WriteString("name")
	_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // checksum, unchecked by our reader
	_ = binary.Write(&buf, binary.BigEndian, nameOffset)
	_ = binary.Write(&buf, binary.BigEndian, uint32(nameTable.Len()))
	buf.Write(nameTable.Bytes())

	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

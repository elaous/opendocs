package main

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

// TestSpecialCharPickerFontBrowseEndToEnd builds the WASM client,
// serves it over a real HTTP server, and runs a real
// gojiberry/fontserver instance (local repo only) over a second HTTP
// server scanning a directory with one synthetic test font that
// carries a real 'cmap' table (unlike fontpicker_e2e_test.go's own
// writeMinimalTestFont, which deliberately carries only 'name' --
// this is the special-character picker's own "browse a font's real
// symbols" mode, which needs the fontserver's own /local/symbols
// endpoint to have something real to parse and return). Drives
// e2e/verify_specialchar.js: opening the editor with ?fonts=<url>,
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
	nodePath, nodePathEnv, chromiumPath := requirePlaywright(t)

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

	cmd := exec.Command(nodePath, "e2e/verify_specialchar.js")
	cmd.Env = append(os.Environ(),
		"NODE_PATH="+nodePathEnv,
		"PORT="+filePort,
		"FONTS_URL="+fontHTTP.URL,
		"PLAYWRIGHT_CHROMIUM="+chromiumPath,
	)
	out, err := cmd.CombinedOutput()
	t.Logf("verify_specialchar.js output:\n%s", out)
	if err != nil {
		t.Fatalf("e2e/verify_specialchar.js failed: %v", err)
	}
	if !strings.Contains(string(out), "ALL CHECKS PASSED") {
		t.Fatalf("e2e/verify_specialchar.js did not report success")
	}
}

// writeTestFontWithCmapTable writes a minimal sfnt file carrying both
// a 'name' table (family/subfamily, so Repo.Scan groups it correctly)
// and a 'cmap' table with one format-4 subtable directly covering
// U+0041-U+005A (A-Z, 26 codepoints) -- small and easy to assert an
// exact count against in verify_specialchar.js, and a real enough
// format-4 subtable (Windows/BMP platform+encoding, the one
// cmapPreferredSubtable scores highest among formats a picker like
// this would realistically see) for the actual /local/symbols
// round trip to exercise, not a synthetic byte layout the Go-side
// cmap_test.go already covers directly.
func writeTestFontWithCmapTable(t *testing.T, path, family, subfamily string) {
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

	// One format-4 subtable, two segments: A-Z (direct, idRangeOffset
	// 0) and the format's own required terminal sentinel
	// (startCode==endCode==0xFFFF).
	const segCount = 2
	var cmapSubtable bytes.Buffer
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(4))               // format
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(14+segCount*2*4)) // length
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0))               // language
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(segCount*2))      // segCountX2
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0))               // searchRange
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0))               // entrySelector
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0))               // rangeShift
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0x5A))            // endCode[0] = 'Z'
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0xFFFF))          // endCode[1] = terminal sentinel
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0))               // reservedPad
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0x41))            // startCode[0] = 'A'
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0xFFFF))          // startCode[1] = terminal sentinel
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0))               // idDelta[0], unused for coverage
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(1))               // idDelta[1] = 1, the terminal segment's own required value
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0))               // idRangeOffset[0] -- direct
	_ = binary.Write(&cmapSubtable, binary.BigEndian, uint16(0))               // idRangeOffset[1] -- direct (unused, terminal)

	var cmapTable bytes.Buffer
	_ = binary.Write(&cmapTable, binary.BigEndian, uint16(0)) // version
	_ = binary.Write(&cmapTable, binary.BigEndian, uint16(1)) // numTables
	_ = binary.Write(&cmapTable, binary.BigEndian, uint16(platformWindows))
	_ = binary.Write(&cmapTable, binary.BigEndian, uint16(encodingWindowsBMP))
	_ = binary.Write(&cmapTable, binary.BigEndian, uint32(4+8)) // offset: right after this one subtable record
	cmapTable.Write(cmapSubtable.Bytes())

	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.BigEndian, uint32(0x00010000)) // sfntVersion
	_ = binary.Write(&buf, binary.BigEndian, uint16(2))          // numTables
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	nameOffset := uint32(12 + 2*16)
	cmapOffset := nameOffset + uint32(nameTable.Len())
	buf.WriteString("name")
	_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // checksum, unchecked by our reader
	_ = binary.Write(&buf, binary.BigEndian, nameOffset)
	_ = binary.Write(&buf, binary.BigEndian, uint32(nameTable.Len()))
	buf.WriteString("cmap")
	_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // checksum, unchecked
	_ = binary.Write(&buf, binary.BigEndian, cmapOffset)
	_ = binary.Write(&buf, binary.BigEndian, uint32(cmapTable.Len()))
	buf.Write(nameTable.Bytes())
	buf.Write(cmapTable.Bytes())

	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

package editor

// wasmbuild_test.go: shared, build-tag-agnostic test infrastructure --
// compiling main.wasm, staging wasm_exec.js, and building small
// synthetic test fixtures (fonts, a .docx) -- used by BOTH the
// Playwright-driven suite (*_test.go files tagged "e2e") and the
// chromedp-driven suite (*_cdp_test.go files tagged "cdp"). Kept in
// its own untagged file rather than living inside whichever e2e file
// happened to define it first: tagging that file "e2e" would make
// every "cdp"-tagged file calling it fail to compile with -tags cdp
// (and vice versa) -- these helpers themselves don't drive a browser
// or know which suite is asking, so they carry no suite tag at all
// and compile into every variant.
import (
	"bytes"
	"encoding/binary"
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"unicode/utf16"

	"github.com/gomutex/godocx"
)

// init registers .css's own MIME type explicitly, overriding whatever
// (if anything) this host's own /etc/mime.types provides -- every e2e
// and cdp test in this package serves index.html plus its sibling
// fonts.css/theme.css/app.css through a plain httptest.NewServer(http.
// FileServer(http.Dir("."))), which asks Go's mime package for each
// file's own Content-Type by extension. That package's own OS-specific
// initMime loads whichever system mime.types file(s) it finds (Unix
// only, and only if present at all) *instead of* a hardcoded built-in
// table, so a sufficiently minimal host's own mime.types could
// genuinely lack a .css entry -- http.FileServer would then fall back
// to content-sniffing, read plain CSS text, and serve it as
// "text/plain", which every modern browser's own strict MIME-type
// checking refuses to apply as a stylesheet at all. mime.
// AddExtensionType is idempotent and safe to call unconditionally.
func init() {
	_ = mime.AddExtensionType(".css", "text/css; charset=utf-8")
}

// wasmBuildOnce/wasmBuildErr and wasmExecJSOnce/wasmExecJSErr guard
// buildWASM/ensureWasmExecJS so the actual build/copy work happens at
// most once per test binary run, however many of this package's own
// Test functions call them -- each still calls buildWASM/
// ensureWasmExecJS itself, since a test file shouldn't have to know
// whether some other file's test already did, but with `go test`'s
// own top-level tests able to run in parallel via t.Parallel(), two of
// them racing to `go build -o main.wasm ./cmd/opendocs` at once would
// otherwise risk one truncating the file mid-read by an httptest
// server already serving it to a live browser page.
var (
	wasmBuildOnce sync.Once
	wasmBuildErr  error

	wasmExecJSOnce sync.Once
	wasmExecJSErr  error
)

// buildWASM cross-compiles cmd/opendocs (the thin package main shim
// over this package) for GOOS=js GOARCH=wasm into main.wasm, the same
// build a real `make wasm` performs.
func buildWASM(t *testing.T) error {
	t.Helper()
	wasmBuildOnce.Do(func() {
		cmd := exec.Command("go", "build", "-o", "main.wasm", "./cmd/opendocs")
		cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Logf("go build output:\n%s", out)
		}
		wasmBuildErr = err
	})
	return wasmBuildErr
}

// ensureWasmExecJS copies the Go toolchain's own wasm_exec.js next to
// main.wasm if it isn't already there.
func ensureWasmExecJS(t *testing.T) error {
	t.Helper()
	wasmExecJSOnce.Do(func() {
		if _, err := os.Stat("wasm_exec.js"); err == nil {
			return
		}
		out, err := exec.Command("go", "env", "GOROOT").Output()
		if err != nil {
			wasmExecJSErr = err
			return
		}
		src := filepath.Join(strings.TrimSpace(string(out)), "lib", "wasm", "wasm_exec.js")
		data, err := os.ReadFile(src)
		if err != nil {
			wasmExecJSErr = err
			return
		}
		wasmExecJSErr = os.WriteFile("wasm_exec.js", data, 0o644)
	})
	return wasmExecJSErr
}

// buildWASMVariant builds cmd/opendocs into a fresh temp directory
// with the given -ldflags, copies index.html/wasm_exec.js alongside
// it, and serves that directory from its own httptest.Server --
// unlike buildWASM's own single shared build, task #170's
// signInRequired()/devAuthBypassActive() build flags (authgate.go)
// only take effect at compile time, so testing them for real needs a
// genuinely different compiled main.wasm per flag combination, not
// just a different runtime config against the same binary.
func buildWASMVariant(t *testing.T, ldflags string) (port string) {
	t.Helper()
	dir := t.TempDir()

	cmd := exec.Command("go", "build", "-ldflags", ldflags, "-o", filepath.Join(dir, "main.wasm"), "./cmd/opendocs")
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("building main.wasm with ldflags %q: %v\n%s", ldflags, err, out)
	}

	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	// fonts.css/theme.css/app.css (index.html's own <link>s, since CSS
	// moved out of an inline <style> block): missing here originally,
	// which 404'd -- and Go's own http.NotFound response body is
	// "text/plain", so the browser's own error ("Refused to apply
	// style... because its MIME type ('text/plain') is not a supported
	// stylesheet MIME type") read exactly like a real MIME
	// misconfiguration rather than what it actually was, a missing
	// file this helper's own curated copy list never got updated for.
	for _, name := range []string{"index.html", "wasm_exec.js", "fonts.css", "theme.css", "app.css"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("reading %s: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			t.Fatalf("writing %s into %s: %v", name, dir, err)
		}
	}

	srv := httptest.NewServer(http.FileServer(http.Dir(dir)))
	t.Cleanup(func() { srv.Close() })
	return srv.URL[strings.LastIndex(srv.URL, ":")+1:]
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

// writeTestFontWithCmapTable writes a minimal sfnt file carrying both
// a 'name' table (family/subfamily, so Repo.Scan groups it correctly)
// and a 'cmap' table with one format-4 subtable directly covering
// U+0041-U+005A (A-Z, 26 codepoints) -- small and easy to assert an
// exact count against, and a real enough format-4 subtable (Windows/
// BMP platform+encoding, the one cmapPreferredSubtable scores highest
// among formats a picker like this would realistically see) for the
// actual /local/symbols round trip to exercise, not a synthetic byte
// layout the Go-side cmap_test.go already covers directly.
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
	_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // checksum, unchecked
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

// buildDocxFixture writes a small, real .docx file (a heading and a
// paragraph with a bold run) to a fresh temp directory and returns its
// path -- built via godocx's own public Paragraph/Run API (the same
// package editor/docximport parses, and editor/export/docx.go already
// writes with), not editor/docximport itself, so this fixture is
// genuinely independent of the code under test: a bug that made
// FromBytes silently accept its own broken output wouldn't be caught
// by a fixture built the same broken way.
func buildDocxFixture(t *testing.T) string {
	t.Helper()
	doc, err := godocx.NewDocument()
	if err != nil {
		t.Fatalf("godocx.NewDocument() error = %v", err)
	}
	heading := doc.AddEmptyParagraph()
	heading.Style("Heading1")
	heading.AddText("Imported Title")
	p := doc.AddEmptyParagraph()
	p.AddText("plain ")
	p.AddText("bold").Bold(true)

	dir := t.TempDir()
	path := filepath.Join(dir, "fixture.docx")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("os.Create(%s) error = %v", path, err)
	}
	defer func() { _ = f.Close() }()
	if err := doc.Write(f); err != nil {
		t.Fatalf("doc.Write() error = %v", err)
	}
	return path
}

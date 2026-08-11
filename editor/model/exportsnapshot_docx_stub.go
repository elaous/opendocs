//go:build opendocs_no_docx

// exportsnapshot_docx_stub.go is exportsnapshot_docx.go's excluded-
// build counterpart -- task #181's build-time feature config. Built
// with `-tags opendocs_no_docx`, this file replaces ExportDOCX
// entirely rather than leaving the real one compiled in, so
// github.com/gomutex/godocx and everything it pulls in become
// unreachable from cmd/opendocs's own build graph and the Go/WASM
// linker's dead-code elimination drops them from main.wasm.
// docximport_wire_stub.go is this flag's other half, excluding the
// import side (editor/docximport, which also depends on godocx) the
// same way -- see that file's own doc comment for the paired
// File-menu-side behavior.
//
// Measured (GOOS=js GOARCH=wasm go build -o main.wasm ./cmd/opendocs,
// with vs. without -tags opendocs_no_docx): excluding both (docx
// import + export together, the only way this flag is offered, since
// they share the same dependency and there's no real deployment
// reason to want one without the other) shrinks main.wasm from
// 14,239,988 to 12,766,601 bytes -- 1,473,387 bytes (~1.41MB, ~10.3%
// of the full build).
package model

import "errors"

// ExportDOCX is unavailable in this build (opendocs_no_docx).
func (d *Document) ExportDOCX() ([]byte, error) {
	return nil, errors.New("DOCX export not included in this build")
}

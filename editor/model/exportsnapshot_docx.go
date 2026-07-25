//go:build !ondesign_no_docx

// exportsnapshot_docx.go holds ExportDOCX's own real implementation,
// split out of exportsnapshot.go so it (and, with it, the
// github.com/gomutex/godocx dependency it pulls in) can be excluded
// from a constrained-deployment build entirely -- task #181's own
// build-time feature config. See exportsnapshot_docx_stub.go's own
// doc comment for the matching excluded-build stub and the measured
// size this actually saves.
package model

import "github.com/elaous/OnDesign/editor/export"

// ExportDOCX serializes d to a DOCX document.
func (d *Document) ExportDOCX() ([]byte, error) {
	return export.DOCX{}.Export(d.exportSnapshot())
}

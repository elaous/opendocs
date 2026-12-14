package zine

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/elaous/gojiberry/docfile"
	"github.com/elaous/gojiberry/export"
	"github.com/elaous/gojiberry/export/remote"
	"github.com/elaous/gojiberry/export/remote/serve"
	"github.com/elaous/gojiberry/transfer"
)

const formatPrefix = "pdf-"

// Format is the export format name of an imposed PDF in layout l.
func Format(l Layout) string { return formatPrefix + string(l) }

// LayoutOf is the layout an export format name stands for.
func LayoutOf(format string) (Layout, bool) {
	l := Layout(strings.TrimPrefix(format, formatPrefix))
	return l, strings.HasPrefix(format, formatPrefix) && l.Valid()
}

var labels = map[Layout]string{
	SaddleStitch: "PDF, imposed as a saddle-stitch booklet",
	PerfectBound: "PDF, imposed as a perfect-bound book",
	MiniZine:     "PDF, imposed as a one-sheet mini zine",
}

// Exporters are the imposed PDF formats, one per layout.
func Exporters() []transfer.Format {
	var out []transfer.Format
	for _, l := range Layouts() {
		out = append(out, transfer.Format{Name: Format(l), Label: labels[l], Exts: []string{".pdf"}, MIME: "application/pdf"})
	}
	return out
}

// Register adds the imposed PDF formats to r; call does the export (the file worker).
func Register(r *transfer.Registry, call remote.Caller) {
	for _, f := range Exporters() {
		r.AddExporter(exporter{f, call})
	}
}

type exporter struct {
	f    transfer.Format
	call remote.Caller
}

func (e exporter) Format() transfer.Format { return e.f }

func (e exporter) Export(d docfile.Document) ([]byte, error) {
	in, err := docfile.JSON.Marshal(d)
	if err != nil {
		return nil, err
	}
	return e.call(remote.OpExport, e.f.Name, in)
}

// Handle answers a request of package remote like serve.Handle, and also the imposed PDF formats.
func Handle(op, format string, in []byte) ([]byte, error) {
	l, ok := LayoutOf(format)
	if !ok {
		return serve.Handle(op, format, in)
	}
	switch op {
	case remote.OpExport:
		pdf, err := serve.Handle(op, "pdf", in)
		if err != nil {
			return nil, err
		}
		return Impose(pdf, l)
	case remote.OpFidelity:
		out, err := serve.Handle(op, "pdf", in)
		if err != nil {
			return nil, err
		}
		var r export.Report
		if err := json.Unmarshal(out, &r); err != nil {
			return nil, err
		}
		r.Format = format
		if !slices.ContainsFunc(r.Losses, func(l export.Loss) bool { return l.Feature == export.FeatPageSize }) {
			r.Losses = append(r.Losses, export.Loss{Feature: export.FeatPageSize, Treatment: export.Simplified})
		}
		return json.Marshal(r)
	}
	return nil, serve.ErrUnknownOp
}

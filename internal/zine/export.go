package zine

import (
	"encoding/json"
	"errors"
	"regexp"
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

// Register adds the imposed PDF formats to r; call does the export (the file worker) with the
// print options opts gives at that moment.
func Register(r *transfer.Registry, call remote.Caller, opts func() Options) {
	for _, f := range Exporters() {
		r.AddExporter(exporter{f, call, opts})
	}
}

type exporter struct {
	f    transfer.Format
	call remote.Caller
	opts func() Options
}

// request is the data of an imposed export: the document as JSON and the print options.
type request struct {
	Options Options         `json:"options"`
	Doc     json.RawMessage `json:"doc"`
}

func (e exporter) Format() transfer.Format { return e.f }

func (e exporter) Export(d docfile.Document) ([]byte, error) {
	doc, err := docfile.JSON.Marshal(d)
	if err != nil {
		return nil, err
	}
	var o Options
	if e.opts != nil {
		o = e.opts()
	}
	in, err := json.Marshal(request{o, doc})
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
		var req request
		if err := json.Unmarshal(in, &req); err != nil || len(req.Doc) == 0 {
			return nil, errors.New("zine: the export request could not be read; reload the page")
		}
		pdf, err := serve.Handle(op, "pdf", req.Doc)
		if err != nil {
			return nil, err
		}
		d, err := docfile.JSON.Unmarshal(req.Doc)
		if err != nil {
			return nil, err
		}
		return Impose(pdf, l, req.Options, themeBackground(d.Theme()))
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

var backgroundDecl = regexp.MustCompile(`--gj-color-background\s*:\s*#([0-9a-fA-F]{6}|[0-9a-fA-F]{3})\b`)

// themeBackground is the page colour ("RRGGBB") of a document theme's CSS, or "" for white paper.
func themeBackground(css string) string {
	m := backgroundDecl.FindStringSubmatch(css)
	if m == nil {
		return ""
	}
	h := strings.ToUpper(m[1])
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	return h
}

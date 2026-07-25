package model

import "testing"

func TestApplyTemplateProducesExpectedBlocksAndText(t *testing.T) {
	tmpl, ok := TemplateByID("meeting-notes")
	if !ok {
		t.Fatal("TemplateByID(\"meeting-notes\") not found")
	}
	d := newDocument()
	ApplyTemplate(d, tmpl)

	if got, want := len(d.Blocks), len(tmpl.Lines); got != want {
		t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
	}
	for i, l := range tmpl.Lines {
		if got := d.Blocks[i].Kind; got != l.Kind {
			t.Errorf("Blocks[%d].Kind = %v, want %v", i, got, l.Kind)
		}
		if got := d.Blocks[i].Level; got != l.Level {
			t.Errorf("Blocks[%d].Level = %d, want %d", i, got, l.Level)
		}
	}
	if got, want := d.Blocks[0].Kind, BlockHeading1; got != want {
		t.Errorf("first block Kind = %v, want %v", got, want)
	}
	lines := d.LogicalLines()
	if got, want := len(lines), len(tmpl.Lines); got != want {
		t.Fatalf("len(logical lines) = %d, want %d", got, want)
	}
	if got, want := d.TextRange(lines[0].Start, lines[0].End), "Meeting Notes"; got != want {
		t.Errorf("first line text = %q, want %q", got, want)
	}
}

func TestApplyTemplateEveryBuiltinTemplateRoundTrips(t *testing.T) {
	for _, tmpl := range BuiltinTemplates {
		tmpl := tmpl
		t.Run(tmpl.ID, func(t *testing.T) {
			if tmpl.Name == "" {
				t.Fatal("template has no Name")
			}
			if len(tmpl.Lines) == 0 {
				t.Fatal("template has no Lines")
			}
			d := newDocument()
			ApplyTemplate(d, tmpl)
			if got, want := len(d.Blocks), len(tmpl.Lines); got != want {
				t.Fatalf("len(d.Blocks) = %d, want %d", got, want)
			}
			if got, want := len(d.LogicalLines()), len(tmpl.Lines); got != want {
				t.Fatalf("len(logical lines) = %d, want %d", got, want)
			}
		})
	}
}

func TestTemplateByIDUnknownReturnsFalse(t *testing.T) {
	if _, ok := TemplateByID("does-not-exist"); ok {
		t.Fatal("TemplateByID(\"does-not-exist\") returned ok=true")
	}
}

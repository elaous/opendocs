package canvasdoc

import (
	"testing"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/components"
)

func TestTransformIsMarkdownForSource(t *testing.T) {
	if (State{Source: "# a"}).transform() == nil {
		t.Fatal("transform is nil for a Source document")
	}
}

func TestTransformIsNoneForItems(t *testing.T) {
	state := State{Items: []canvas.Item{canvas.Break{}}}
	if state.transform() != nil {
		t.Fatal("transform is not nil for an Items document")
	}
}

func TestHyphenatorFollowsHyphenate(t *testing.T) {
	if (State{}).hyphenator() != nil {
		t.Fatal("hyphenator is set while Hyphenate is off")
	}
	if (State{Hyphenate: true}).hyphenator() == nil {
		t.Fatal("hyphenator is nil while Hyphenate is on")
	}
}

func TestAutoCloseFollowsPreference(t *testing.T) {
	if (State{NoAutoClose: true}).autoClose() != nil {
		t.Fatal("autoClose is set while turned off")
	}
	if got := (State{}).autoClose(); got['('] != ')' {
		t.Fatalf("autoClose of ( = %q, want )", got['('])
	}
}

func TestFeaturesIncludeColumnsAndDefaults(t *testing.T) {
	got := State{}.features()
	if len(got) <= len(canvas.DefaultFeatures()) {
		t.Fatalf("features = %d, want more than the defaults", len(got))
	}
	var columns bool
	for _, f := range got {
		if _, ok := f.(canvas.Columns); ok {
			columns = true
		}
	}
	if !columns {
		t.Fatal("features do not include Columns")
	}
}

func TestPageSizeFollowsOrientation(t *testing.T) {
	portrait := State{Setup: components.PageSetup{Landscape: false}}
	landscape := State{Setup: components.PageSetup{Landscape: true}}
	if portrait.PageWidth() != landscape.PageHeight() || portrait.PageHeight() != landscape.PageWidth() {
		t.Fatalf("landscape %vx%v is not portrait %vx%v turned",
			landscape.PageWidth(), landscape.PageHeight(), portrait.PageWidth(), portrait.PageHeight())
	}
	if portrait.PageWidth() >= portrait.PageHeight() {
		t.Fatalf("portrait is %vx%v, want taller than wide", portrait.PageWidth(), portrait.PageHeight())
	}
}

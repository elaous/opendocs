package telemetry

import (
	"testing"
	"time"
)

func TestRecordIgnoresAnythingNotOnTheAllowlist(t *testing.T) {
	r := NewRecorder(time.Now())
	r.Record("bold")
	r.Record("typedTheLetterQ")    // not a real command identifier
	r.Record("selectionRangeLo=5") // definitely not a real command identifier
	payload, ok := r.Flush(time.Now())
	if !ok {
		t.Fatalf("Flush ok = false, want true (bold was recorded)")
	}
	if len(payload.Commands) != 1 {
		t.Fatalf("payload.Commands = %v, want exactly {bold: 1}", payload.Commands)
	}
	if payload.Commands["bold"] != 1 {
		t.Fatalf("payload.Commands[bold] = %d, want 1", payload.Commands["bold"])
	}
}

func TestRecordAccumulatesCountsAcrossMultipleCalls(t *testing.T) {
	r := NewRecorder(time.Now())
	r.Record("bold")
	r.Record("bold")
	r.Record("undo")
	payload, ok := r.Flush(time.Now())
	if !ok {
		t.Fatalf("Flush ok = false, want true")
	}
	if payload.Commands["bold"] != 2 {
		t.Fatalf("payload.Commands[bold] = %d, want 2", payload.Commands["bold"])
	}
	if payload.Commands["undo"] != 1 {
		t.Fatalf("payload.Commands[undo] = %d, want 1", payload.Commands["undo"])
	}
}

func TestFlushReportsNotOkWhenNothingWasRecorded(t *testing.T) {
	r := NewRecorder(time.Now())
	payload, ok := r.Flush(time.Now())
	if ok {
		t.Fatalf("Flush ok = true with nothing recorded, want false")
	}
	if len(payload.Commands) != 0 {
		t.Fatalf("payload.Commands = %v, want empty", payload.Commands)
	}
}

func TestFlushStartsAFreshWindow(t *testing.T) {
	start := time.Date(2026, 7, 25, 12, 0, 0, 0, time.UTC)
	r := NewRecorder(start)
	r.Record("bold")
	mid := start.Add(time.Minute)
	payload, ok := r.Flush(mid)
	if !ok {
		t.Fatalf("Flush ok = false, want true")
	}
	if !payload.IntervalStart.Equal(start) || !payload.IntervalEnd.Equal(mid) {
		t.Fatalf("payload interval = [%v, %v], want [%v, %v]", payload.IntervalStart, payload.IntervalEnd, start, mid)
	}

	// A second Record after the flush should count against the new
	// window, not silently vanish or double up with the first one.
	r.Record("undo")
	end := mid.Add(time.Minute)
	payload2, ok := r.Flush(end)
	if !ok {
		t.Fatalf("second Flush ok = false, want true")
	}
	if len(payload2.Commands) != 1 || payload2.Commands["undo"] != 1 {
		t.Fatalf("second payload.Commands = %v, want exactly {undo: 1}", payload2.Commands)
	}
	if !payload2.IntervalStart.Equal(mid) {
		t.Fatalf("second payload.IntervalStart = %v, want %v (the first Flush's own end)", payload2.IntervalStart, mid)
	}
}

func TestIsCommandCoversExpectedIdentifiers(t *testing.T) {
	for _, id := range []string{"bold", "undo", "redo", "insertTable", "export-pdf", "export-md", "export-brf"} {
		if !IsCommand(id) {
			t.Errorf("IsCommand(%q) = false, want true", id)
		}
	}
	for _, id := range []string{"", "document-id-abc123", "raw-keystroke-a", "selection"} {
		if IsCommand(id) {
			t.Errorf("IsCommand(%q) = true, want false (not a real command identifier)", id)
		}
	}
}

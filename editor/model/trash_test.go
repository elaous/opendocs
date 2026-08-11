package model

import (
	"testing"
	"time"
)

func TestSoftDeleteAndRestore(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	if d.Deleted {
		t.Fatalf("a fresh document should not start deleted")
	}
	d.SoftDelete()
	if !d.Deleted || d.DeletedAt == "" {
		t.Fatalf("SoftDelete() should set Deleted=true and a non-empty DeletedAt, got Deleted=%v DeletedAt=%q", d.Deleted, d.DeletedAt)
	}
	if _, err := time.Parse(time.RFC3339, d.DeletedAt); err != nil {
		t.Fatalf("DeletedAt = %q, want a valid RFC3339 timestamp: %v", d.DeletedAt, err)
	}

	d.Restore()
	if d.Deleted || d.DeletedAt != "" {
		t.Fatalf("Restore() should clear both fields, got Deleted=%v DeletedAt=%q", d.Deleted, d.DeletedAt)
	}
}

func TestSoftDeleteRoundTripsThroughMarshal(t *testing.T) {
	d := NewDocumentWithReplica("r1")
	d.Insert("hello")
	d.SoftDelete()
	deletedAt := d.DeletedAt

	data, err := MarshalDocument(d)
	if err != nil {
		t.Fatalf("MarshalDocument: %v", err)
	}
	loaded, err := UnmarshalDocument(data, "r2")
	if err != nil {
		t.Fatalf("UnmarshalDocument: %v", err)
	}
	if !loaded.Deleted || loaded.DeletedAt != deletedAt {
		t.Fatalf("round-tripped Deleted=%v DeletedAt=%q, want Deleted=true DeletedAt=%q", loaded.Deleted, loaded.DeletedAt, deletedAt)
	}
}

func TestActiveAndTrashedDocumentSummaries(t *testing.T) {
	summaries := []DocumentSummary{
		{ID: "a", Deleted: false},
		{ID: "b", Deleted: true},
		{ID: "c", Deleted: false},
		{ID: "d", Deleted: true},
	}
	active := ActiveDocumentSummaries(summaries)
	if len(active) != 2 || active[0].ID != "a" || active[1].ID != "c" {
		t.Fatalf("ActiveDocumentSummaries() = %v, want [a, c]", active)
	}
	trashed := TrashedDocumentSummaries(summaries)
	if len(trashed) != 2 || trashed[0].ID != "b" || trashed[1].ID != "d" {
		t.Fatalf("TrashedDocumentSummaries() = %v, want [b, d]", trashed)
	}
}

func TestIsTrashExpired(t *testing.T) {
	now := time.Date(2026, 8, 11, 12, 0, 0, 0, time.UTC)

	notDeleted := DocumentSummary{Deleted: false}
	if IsTrashExpired(notDeleted, now) {
		t.Fatalf("a document that was never deleted should never report expired")
	}

	fresh := DocumentSummary{Deleted: true, DeletedAt: now.Add(-1 * time.Hour).Format(time.RFC3339)}
	if IsTrashExpired(fresh, now) {
		t.Fatalf("a document deleted an hour ago should not be expired yet")
	}

	justUnder := DocumentSummary{Deleted: true, DeletedAt: now.Add(-(TrashRetentionDays*24 - 1) * time.Hour).Format(time.RFC3339)}
	if IsTrashExpired(justUnder, now) {
		t.Fatalf("a document one hour short of TrashRetentionDays should not be expired yet")
	}

	exactlyAt := DocumentSummary{Deleted: true, DeletedAt: now.Add(-TrashRetentionDays * 24 * time.Hour).Format(time.RFC3339)}
	if !IsTrashExpired(exactlyAt, now) {
		t.Fatalf("a document deleted exactly TrashRetentionDays ago should be expired")
	}

	wayPast := DocumentSummary{Deleted: true, DeletedAt: now.Add(-90 * 24 * time.Hour).Format(time.RFC3339)}
	if !IsTrashExpired(wayPast, now) {
		t.Fatalf("a document deleted 90 days ago should be expired")
	}

	corrupt := DocumentSummary{Deleted: true, DeletedAt: "not-a-timestamp"}
	if IsTrashExpired(corrupt, now) {
		t.Fatalf("a document with an unparseable DeletedAt should not be swept away by surprise")
	}
}

func TestTrashExpiryText(t *testing.T) {
	now := time.Date(2026, 8, 11, 12, 0, 0, 0, time.UTC)

	oneDayIn := DocumentSummary{Deleted: true, DeletedAt: now.Add(-1 * 24 * time.Hour).Format(time.RFC3339)}
	if got := TrashExpiryText(oneDayIn, now); got != "Trashed · 29 days left" {
		t.Fatalf("TrashExpiryText() = %q, want %q", got, "Trashed · 29 days left")
	}

	oneDayLeft := DocumentSummary{Deleted: true, DeletedAt: now.Add(-29 * 24 * time.Hour).Format(time.RFC3339)}
	if got := TrashExpiryText(oneDayLeft, now); got != "Trashed · 1 day left" {
		t.Fatalf("TrashExpiryText() = %q, want %q", got, "Trashed · 1 day left")
	}

	expired := DocumentSummary{Deleted: true, DeletedAt: now.Add(-31 * 24 * time.Hour).Format(time.RFC3339)}
	if got := TrashExpiryText(expired, now); got != "Trashed · expires soon" {
		t.Fatalf("TrashExpiryText() = %q, want %q", got, "Trashed · expires soon")
	}
}

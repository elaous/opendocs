package storage

import "testing"

func TestStorageDefaultDocIDIsNonEmpty(t *testing.T) {
	if DefaultDocID == "" {
		t.Fatalf("DefaultDocID is empty, want a real fixed document ID")
	}
}

func TestStorageBackendConstantsAreAllValid(t *testing.T) {
	for _, name := range []string{LocalStorage, IndexedDB, Remote} {
		if !IsValidBackend(name) {
			t.Fatalf("IsValidBackend(%q) = false, want true", name)
		}
	}
}

func TestDefaultStorageBackendIsLocalStorage(t *testing.T) {
	// Upgrading a caller must never silently switch an existing
	// user's storage out from under them -- see DefaultBackend's own
	// doc comment.
	if DefaultBackend != LocalStorage {
		t.Fatalf("DefaultBackend = %q, want LocalStorage", DefaultBackend)
	}
}

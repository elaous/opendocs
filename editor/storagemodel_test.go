package main

import "testing"

func TestStorageDefaultDocIDIsNonEmpty(t *testing.T) {
	if storageDefaultDocID == "" {
		t.Fatalf("storageDefaultDocID is empty, want a real fixed document ID")
	}
}

func TestStorageBackendConstantsAreAllValid(t *testing.T) {
	for _, name := range []string{storageBackendLocalStorage, storageBackendIndexedDB, storageBackendRemote} {
		if !isValidStorageBackend(name) {
			t.Fatalf("isValidStorageBackend(%q) = false, want true", name)
		}
	}
}

func TestDefaultStorageBackendIsLocalStorage(t *testing.T) {
	// Upgrading this editor must never silently switch an existing
	// user's storage out from under them -- see defaultStorageBackend's
	// own doc comment.
	if defaultStorageBackend != storageBackendLocalStorage {
		t.Fatalf("defaultStorageBackend = %q, want storageBackendLocalStorage", defaultStorageBackend)
	}
}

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

func TestFormatByteSize64(t *testing.T) {
	cases := []struct {
		n    int64
		want string
	}{
		{0, "0 B"},
		{999, "999 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1024 * 1024, "1.0 MB"},
		{1024 * 1024 * 1024, "1.0 GB"},
		{500 * 1024 * 1024 * 1024, "500.0 GB"}, // a real disk size, well past int32's own ~2.1 billion max
	}
	for _, c := range cases {
		if got := FormatByteSize64(c.n); got != c.want {
			t.Errorf("FormatByteSize64(%d) = %q, want %q", c.n, got, c.want)
		}
	}
}

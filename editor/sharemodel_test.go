package editor

import (
	"testing"

	"github.com/elaous/OnDesign/editor/storage"
)

func TestCanShareByLink(t *testing.T) {
	tests := []struct {
		name string
		cfg  AppConfig
		want bool
	}{
		{"remote with URL", AppConfig{StorageBackend: storage.Remote, StorageRemoteURL: "https://docs.example.com"}, true},
		{"remote without URL", AppConfig{StorageBackend: storage.Remote, StorageRemoteURL: ""}, false},
		{"localstorage with URL set anyway", AppConfig{StorageBackend: storage.LocalStorage, StorageRemoteURL: "https://docs.example.com"}, false},
		{"indexeddb", AppConfig{StorageBackend: storage.IndexedDB, StorageRemoteURL: "https://docs.example.com"}, false},
	}
	for _, tt := range tests {
		if got := CanShareByLink(tt.cfg); got != tt.want {
			t.Errorf("%s: canShareByLink(%+v) = %v, want %v", tt.name, tt.cfg, got, tt.want)
		}
	}
}

func TestBuildShareURL(t *testing.T) {
	got := BuildShareURL("https://app.example.com/index.html?doc=old&other=1#frag", "doc42", "https://docs.example.com", ShareModeView)
	want := "https://app.example.com/index.html?doc=doc42&server=https%3A%2F%2Fdocs.example.com&share=view"
	if got != want {
		t.Errorf("buildShareURL = %q, want %q", got, want)
	}
}

func TestBuildShareURLUnparseable(t *testing.T) {
	if got := BuildShareURL("://not a url", "doc42", "https://docs.example.com", shareModeEdit); got != "" {
		t.Errorf("buildShareURL with an unparseable pageURL = %q, want \"\"", got)
	}
}

func TestParseShareParams(t *testing.T) {
	tests := []struct {
		name                            string
		href                            string
		wantDocID, wantServer, wantMode string
	}{
		{
			"not a share link",
			"https://app.example.com/index.html",
			"", "", "",
		},
		{
			"full share-view link",
			"https://app.example.com/index.html?doc=doc42&server=https%3A%2F%2Fdocs.example.com&share=view",
			"doc42", "https://docs.example.com", ShareModeView,
		},
		{
			"share-edit link",
			"https://app.example.com/index.html?doc=doc42&server=https%3A%2F%2Fdocs.example.com&share=edit",
			"doc42", "https://docs.example.com", shareModeEdit,
		},
		{
			"garbled share mode defaults to view",
			"https://app.example.com/index.html?doc=doc42&server=https%3A%2F%2Fdocs.example.com&share=bogus",
			"doc42", "https://docs.example.com", ShareModeView,
		},
		{
			"missing share mode defaults to view",
			"https://app.example.com/index.html?doc=doc42&server=https%3A%2F%2Fdocs.example.com",
			"doc42", "https://docs.example.com", ShareModeView,
		},
		{
			"doc without server",
			"https://app.example.com/index.html?doc=doc42&share=edit",
			"doc42", "", shareModeEdit,
		},
		{
			"unparseable href",
			"://not a url",
			"", "", "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docID, server, mode := ParseShareParams(tt.href)
			if docID != tt.wantDocID || server != tt.wantServer || mode != tt.wantMode {
				t.Errorf("parseShareParams(%q) = (%q, %q, %q), want (%q, %q, %q)",
					tt.href, docID, server, mode, tt.wantDocID, tt.wantServer, tt.wantMode)
			}
		})
	}
}

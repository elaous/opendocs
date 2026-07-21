package editor

import (
	"reflect"
	"testing"
)

func TestACLURL(t *testing.T) {
	tests := []struct{ base, docID, want string }{
		{"https://docs.example.com", "default", "https://docs.example.com/docs/default/acl"},
		{"https://docs.example.com/", "abc123", "https://docs.example.com/docs/abc123/acl"},
	}
	for _, tt := range tests {
		if got := AclURL(tt.base, tt.docID); got != tt.want {
			t.Errorf("aclURL(%q, %q) = %q, want %q", tt.base, tt.docID, got, tt.want)
		}
	}
}

func TestRoleLabel(t *testing.T) {
	tests := []struct{ role, want string }{
		{aclRoleEditor, "Editor"},
		{aclRoleViewer, "Viewer"},
		{"", "Viewer"},
		{"bogus", "Viewer"},
	}
	for _, tt := range tests {
		if got := RoleLabel(tt.role); got != tt.want {
			t.Errorf("roleLabel(%q) = %q, want %q", tt.role, got, tt.want)
		}
	}
}

func TestCloneACLGrantsIsIndependentCopy(t *testing.T) {
	original := AclData{Owner: "owner@example.com", Grants: map[string]string{"a@example.com": aclRoleEditor}}
	clone := CloneACLGrants(original)
	if !reflect.DeepEqual(clone, original.Grants) {
		t.Fatalf("clone = %+v, want a copy equal to %+v", clone, original.Grants)
	}
	clone["b@example.com"] = aclRoleViewer
	if _, ok := original.Grants["b@example.com"]; ok {
		t.Fatal("mutating the clone should not affect the original ACL's own Grants map")
	}
}

func TestCloneACLGrantsHandlesNilGrants(t *testing.T) {
	clone := CloneACLGrants(AclData{})
	if clone == nil {
		t.Fatal("cloneACLGrants should never return a nil map -- callers add to it immediately")
	}
	if len(clone) != 0 {
		t.Fatalf("clone = %+v, want empty", clone)
	}
}

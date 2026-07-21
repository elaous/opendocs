// aclmodel.go holds task #140's own pure logic -- no js/wasm build
// tag, the same "pure logic gets a plain native unit test" split
// identitymodel.go/sharemodel.go already establish. See
// collaborators.go for the browser-side wiring built on top of this.
package editor

const (
	aclRoleEditor = "editor"
	aclRoleViewer = "viewer"
)

// AclData mirrors gojiberry/docstore.ACL's own JSON shape -- this app
// can't import that package (server-only: OIDC/storage-backend code
// with no business in a WASM client), so this is a hand-kept-in-sync
// copy of its wire format, the exact same relationship
// identitymodel.go's identityUser already has with gojiberry/auth.User.
type AclData struct {
	Owner  string            `json:"owner"`
	Grants map[string]string `json:"grants,omitempty"`
}

// AclURL builds the GET/PUT target for docID's own ACL -- matches
// gojiberry/docstore's own GET/PUT /docs/{id}/acl route, and
// editor/storage's RemoteAdapter.docURL's own "no escaping" convention
// for joining a configured base URL to a document ID.
func AclURL(baseURL, docID string) string {
	return trimBaseURL(baseURL) + "/docs/" + docID + "/acl"
}

// RoleLabel is what the People-with-access list shows for a Grant's
// own role -- "Viewer" for any value that isn't literally
// aclRoleEditor, including an unrecognized one, so a future server-
// side role this client doesn't know about yet degrades to the safer
// (read-only) label rather than an empty or misleading one.
func RoleLabel(role string) string {
	if role == aclRoleEditor {
		return "Editor"
	}
	return "Viewer"
}

// CloneACLGrants returns a shallow copy of acl's own Grants map (or a
// fresh empty one for a nil/never-shared ACL) -- inviteCollaborator/
// removeCollaborator (collaborators.go) both mutate a copy before
// PUTting it back, never the cached ed.shareACL in place, so a failed
// PUT can't leave the in-memory cache out of sync with what the
// server actually holds.
func CloneACLGrants(acl AclData) map[string]string {
	out := make(map[string]string, len(acl.Grants))
	for email, role := range acl.Grants {
		out[email] = role
	}
	return out
}

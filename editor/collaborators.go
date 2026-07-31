//go:build js && wasm

// collaborators.go is the browser-side half of task #140's per-user
// document sharing: the "People with access" section inside
// #share-panel (ui/sharepanel.gox), listing whoever a document's own
// ACL currently grants access to and letting its Owner invite/remove
// people, backed by real server-side enforcement
// (gojiberry/docstore's ACL, checked on every GET/PUT/DELETE
// /docs/{id} -- see that package's own acl.go) rather than a
// client-side-only toggle. acl.go holds the pure logic
// (aclURL/roleLabel/cloneACLGrants) this file wires up to the DOM and
// network.
//
// Needs both a Remote server (config.StorageRemoteURL, same as task
// #86's own link sharing) and a signed-in identity (task #141) to
// mean anything at all -- an ACL is meaningless without a real "who
// is asking" to check it against. showPeopleState's own four
// mutually-exclusive states cover every combination: not signed in,
// signed in but not this document's own Owner (only an Owner may
// manage its own sharing -- GET/PUT /docs/{id}/acl are Owner-only
// server-side, not just hidden client-side), a network/other failure,
// or the real management UI.
package editor

import (
	"encoding/json"
	"errors"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/domrt/browser"
)

const (
	peopleStateSignInRequired = "signin"
	peopleStateOwnerOnly      = "ownerOnly"
	peopleStateError          = "error"
	peopleStateContent        = "content"
)

// wirePeopleSection hooks up the Invite button -- Remove buttons are
// wired per-item, dynamically, in renderPeopleList (there's no static
// id for a row that doesn't exist until the ACL is fetched).
func (ed *editor) wirePeopleSection() {
	ed.on("people-invite-add", "click", ed.inviteCollaborator)
}

// refreshPeopleSection re-fetches this document's own ACL (if
// meaningful at all -- see this file's own top doc comment) and
// repaints the People-with-access section. Called every time the
// Share panel opens (share.go's openSharePanel), so it never shows a
// stale state left over from a previously-open document.
func (ed *editor) refreshPeopleSection() {
	if !model.CanShareByLink(ed.config) {
		return
	}
	if ed.currentUser == nil {
		ed.showPeopleState(peopleStateSignInRequired, model.AclData{})
		return
	}
	go func() {
		acl, status, err := ed.fetchACL()
		if err != nil {
			ed.showPeopleState(peopleStateError, model.AclData{})
			return
		}
		switch status {
		case 200:
			ed.shareACL = &acl
			ed.showPeopleState(peopleStateContent, acl)
		case 401:
			ed.showPeopleState(peopleStateSignInRequired, model.AclData{})
		case 403:
			ed.showPeopleState(peopleStateOwnerOnly, model.AclData{})
		default:
			ed.showPeopleState(peopleStateError, model.AclData{})
		}
	}()
}

// showPeopleState shows exactly one of the four People-with-access
// states, hiding the other three -- the single place that toggling
// happens, so a caller never has to remember to hide siblings itself.
func (ed *editor) showPeopleState(state string, acl model.AclData) {
	for _, id := range []string{"people-signin-required", "people-owner-only", "people-error", "people-content"} {
		ed.element(id).ClassListAdd("hidden")
	}
	switch state {
	case peopleStateSignInRequired:
		ed.element("people-signin-required").ClassListRemove("hidden")
	case peopleStateOwnerOnly:
		ed.element("people-owner-only").ClassListRemove("hidden")
	case peopleStateError:
		ed.element("people-error").ClassListRemove("hidden")
	case peopleStateContent:
		ed.element("people-content").ClassListRemove("hidden")
		ed.renderPeopleList(acl)
	}
}

// renderPeopleList rebuilds #people-list from acl -- CreateElement/
// AppendChild, not SetInnerHTML(htmlString), the same reasoning
// identity.go's renderAccountPanel already documents: a collaborator's
// own email is untrusted server-supplied text.
func (ed *editor) renderPeopleList(acl model.AclData) {
	// Safe to release unconditionally here, unlike some of this
	// package's other dynamic lists (documentmanager.go's own
	// docManagerMenuFuncs, say): every caller that reaches this
	// (refreshPeopleSection, saveACL) does so from inside its own
	// goroutine, never synchronously nested inside one of this list's
	// own still-executing Remove-button funcs -- inviteCollaborator/
	// removeCollaborator below only ever kick off saveACL's goroutine
	// and return immediately, they never call this directly.
	releaseJSFuncs(ed.peopleListFuncs)
	ed.peopleListFuncs = nil
	list := ed.element("people-list")
	list.SetInnerHTML("")

	if acl.Owner == "" {
		hint := ed.document.CreateElement("p")
		hint.SetTextContent("Nobody has been invited yet. Inviting someone below makes you this document's own Owner.")
		list.AppendChild(hint)
	} else {
		owner := ed.document.CreateElement("div")
		owner.ClassListAdd("people-item")
		owner.SetTextContent(acl.Owner + " — Owner")
		list.AppendChild(owner)
	}

	for email, role := range acl.Grants {
		email := email
		item := ed.document.CreateElement("div")
		item.ClassListAdd("people-item")

		label := ed.document.CreateElement("span")
		label.SetTextContent(email + " — " + model.RoleLabel(role))
		item.AppendChild(label)

		removeBtn := ed.document.CreateElement("button")
		removeBtn.SetTextContent("Remove")
		removeBtn.SetAttribute("title", "Revoke this collaborator's access")
		removeFn := jsFuncOf(func() { ed.removeCollaborator(email) })
		removeBtn.AddEventListener("click", removeFn)
		ed.peopleListFuncs = append(ed.peopleListFuncs, removeFn)
		item.AppendChild(removeBtn)

		list.AppendChild(item)
	}
}

// inviteCollaborator reads #people-invite-email/#people-invite-role,
// adds (or updates) that grant on a copy of the currently-cached ACL,
// and saves it -- a no-op with no email entered.
func (ed *editor) inviteCollaborator() {
	email := ed.element("people-invite-email").GetValue()
	role := ed.element("people-invite-role").GetValue()
	if email == "" {
		return
	}
	acl := model.AclData{Grants: model.CloneACLGrants(model.AclData{})}
	if ed.shareACL != nil {
		acl.Owner = ed.shareACL.Owner
		acl.Grants = model.CloneACLGrants(*ed.shareACL)
	}
	acl.Grants[email] = role
	ed.saveACL(acl)
	ed.element("people-invite-email").SetValue("")
}

// removeCollaborator drops email's own grant on a copy of the
// currently-cached ACL and saves it -- a no-op with no ACL cached yet
// (nothing to remove from).
func (ed *editor) removeCollaborator(email string) {
	if ed.shareACL == nil {
		return
	}
	acl := model.AclData{Owner: ed.shareACL.Owner, Grants: model.CloneACLGrants(*ed.shareACL)}
	delete(acl.Grants, email)
	ed.saveACL(acl)
}

// saveACL PUTs acl to the server and repaints from the response --
// see fetchACL's own doc comment on why this runs in its own
// goroutine.
func (ed *editor) saveACL(acl model.AclData) {
	go func() {
		status, err := ed.putACL(acl)
		if err != nil || status != 204 {
			ed.showPeopleState(peopleStateError, model.AclData{})
			return
		}
		ed.shareACL = &acl
		ed.showPeopleState(peopleStateContent, acl)
	}()
}

// fetchACL/putACL are the two raw network calls this file's own
// exported behavior is built on -- always called from inside a
// goroutine (refreshPeopleSection/saveACL), never directly from a DOM
// event callback, per copySelection's own doc comment (clipboard.go)
// on why a blocking Fetch can't run there.
func (ed *editor) fetchACL() (acl model.AclData, status int, err error) {
	base := ed.authBaseURL()
	token, ok := ed.authToken()
	if base == "" || !ok {
		return model.AclData{}, 0, errors.New("acl: not signed in or no server configured")
	}
	resp, err := browser.FetchOpts(model.AclURL(base, ed.docID), browser.FetchOptions{
		Headers: map[string]string{"Authorization": "Bearer " + token},
		Timeout: backendFetchTimeout,
	})
	if err != nil {
		return model.AclData{}, 0, err
	}
	if resp.Status != 200 {
		return model.AclData{}, resp.Status, nil
	}
	if err := resp.JSON(&acl); err != nil {
		return model.AclData{}, resp.Status, err
	}
	return acl, resp.Status, nil
}

func (ed *editor) putACL(acl model.AclData) (status int, err error) {
	base := ed.authBaseURL()
	token, ok := ed.authToken()
	if base == "" || !ok {
		return 0, errors.New("acl: not signed in or no server configured")
	}
	data, err := json.Marshal(acl)
	if err != nil {
		return 0, err
	}
	resp, err := browser.FetchOpts(model.AclURL(base, ed.docID), browser.FetchOptions{
		Method:  "PUT",
		Body:    string(data),
		Headers: map[string]string{"Authorization": "Bearer " + token, "Content-Type": "application/json"},
		Timeout: backendFetchTimeout,
	})
	if err != nil {
		return 0, err
	}
	return resp.Status, nil
}

//go:build cdp

package editor

// collaborators_cdp_test.go is the chromedp port of
// e2e/verify_collaborators.ts -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
)

// configureRemoteAndSignInCDP seeds a fake auth token, switches to a
// Remote backend pointed at the (already-mocked) fakedocstore.test,
// and opens/closes the Account panel once so its own
// refreshCurrentUser (identity.go) resolves the mocked /auth/me into
// ed.currentUser -- opening Share alone never calls it.
func configureRemoteAndSignInCDP(t *testing.T, ed *cdpEditor) {
	t.Helper()
	if err := chromedp.Run(ed.ctx, chromedp.Evaluate(`localStorage.setItem('opendocs-auth-token', 'fake-token')`, nil)); err != nil {
		t.Fatalf("seeding the auth token: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
		t.Fatalf("opening Settings: %v", err)
	}
	selectOptionCDP(t, ed, "#settings-storage-backend", "remote")
	setInputValueCDP(t, ed, "#settings-storage-remote-url", "https://fakedocstore.test")
	if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
		t.Fatalf("saving Settings: %v", err)
	}
	if err := chromedp.Run(ed.ctx,
		chromedp.Click("#toolbar-file-btn", chromedp.ByID),
		chromedp.Click("#file-menu-account", chromedp.ByID),
	); err != nil {
		t.Fatalf("opening File > Account: %v", err)
	}
	var signedIn bool
	if err := chromedp.Run(ed.ctx, chromedp.Poll(
		`(document.getElementById('account-content')?.textContent || '').includes('Signed in as')`,
		&signedIn, chromedp.WithPollingTimeout(5*time.Second),
	)); err != nil {
		t.Fatalf("waiting to be signed in: %v", err)
	}
	if err := chromedp.Run(ed.ctx, chromedp.Click("#account-close", chromedp.ByID)); err != nil {
		t.Fatalf("closing the Account panel: %v", err)
	}
}

// TestCollaboratorsEndToEndCDP mirrors verify_collaborators.ts: the
// Share panel's "People with access" section shows a sign-in-required
// state with nobody signed in, an owner-only message on a 403 (signed
// in but not the document's own Owner), and -- signed in as the real
// Owner -- the collaborator list renders and Invite/Remove PUT the
// expected ACL back, preserving unrelated grants.
func TestCollaboratorsEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}
	port := newFileServerCDP(t, ".")

	// --- Signed out entirely: People asks you to sign in. ---
	{
		ed := launchEditorCDP(t, port, "")
		routeFuncCDP(t, ed, "*fakedocstore.test/*", func(_, url, _ string) (routeResponseCDP, bool) {
			if strings.HasSuffix(url, "/auth/me") {
				return routeResponseCDP{Status: 401, ContentType: "text/plain", Body: "sign in required"}, true
			}
			return routeResponseCDP{}, false
		})
		if err := chromedp.Run(ed.ctx, chromedp.Click("#toolbar-settings", chromedp.ByID)); err != nil {
			t.Fatalf("opening Settings: %v", err)
		}
		selectOptionCDP(t, ed, "#settings-storage-backend", "remote")
		setInputValueCDP(t, ed, "#settings-storage-remote-url", "https://fakedocstore.test")
		if err := chromedp.Run(ed.ctx, chromedp.Click("#settings-save", chromedp.ByID)); err != nil {
			t.Fatalf("saving Settings: %v", err)
		}

		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-file-btn", chromedp.ByID),
			chromedp.Click("#file-menu-share", chromedp.ByID),
			chromedp.Sleep(200*time.Millisecond),
		); err != nil {
			t.Fatalf("opening Share: %v", err)
		}
		checkCDP(t, isVisibleCDP(t, ed, "#people-signin-required"), "expected the sign-in-required People state with nobody signed in")
		checkCDP(t, !isVisibleCDP(t, ed, "#people-content"), "expected the real People content hidden with nobody signed in")
		reportCDP(t, ed)
	}

	// --- Signed in, but not this document's own Owner (403). ---
	{
		ed := launchEditorCDP(t, port, "")
		routeFuncCDP(t, ed, "*fakedocstore.test/*", func(method, url, _ string) (routeResponseCDP, bool) {
			if strings.HasSuffix(url, "/auth/me") {
				return routeResponseCDP{Status: 200, ContentType: "application/json",
					Body: `{"ID":"test:sub","Email":"notowner@example.com","Name":"Not Owner"}`}, true
			}
			if strings.HasSuffix(url, "/acl") && method == "GET" {
				return routeResponseCDP{Status: 403, ContentType: "text/plain", Body: "forbidden"}, true
			}
			return routeResponseCDP{}, false
		})
		configureRemoteAndSignInCDP(t, ed)

		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-file-btn", chromedp.ByID),
			chromedp.Click("#file-menu-share", chromedp.ByID),
		); err != nil {
			t.Fatalf("opening Share: %v", err)
		}
		var ownerOnlyVisible bool
		if err := chromedp.Run(ed.ctx, chromedp.Poll(
			`!document.getElementById('people-owner-only')?.classList.contains('hidden')`,
			&ownerOnlyVisible, chromedp.WithPollingTimeout(5*time.Second),
		)); err != nil {
			t.Fatalf("waiting for the owner-only message: %v", err)
		}
		checkCDP(t, isVisibleCDP(t, ed, "#people-owner-only"), "expected the owner-only message on a 403")
		checkCDP(t, !isVisibleCDP(t, ed, "#people-content"), "expected the real People content hidden on a 403")
		reportCDP(t, ed)
	}

	// --- Signed in as the real Owner: the list renders, and
	// Invite/Remove PUT the expected ACL back. ---
	{
		ed := launchEditorCDP(t, port, "")
		type acl struct {
			Owner  string            `json:"owner"`
			Grants map[string]string `json:"grants"`
		}
		currentACL := acl{Owner: "owner@example.com", Grants: map[string]string{"viewer@example.com": "viewer"}}
		var putBodies []acl
		var mu sync.Mutex
		routeFuncCDP(t, ed, "*fakedocstore.test/*", func(method, url, postData string) (routeResponseCDP, bool) {
			if strings.HasSuffix(url, "/auth/me") {
				return routeResponseCDP{Status: 200, ContentType: "application/json",
					Body: `{"ID":"test:owner-sub","Email":"owner@example.com","Name":"Owner"}`}, true
			}
			if strings.HasSuffix(url, "/acl") && method == "GET" {
				mu.Lock()
				body, _ := json.Marshal(currentACL)
				mu.Unlock()
				return routeResponseCDP{Status: 200, ContentType: "application/json", Body: string(body)}, true
			}
			if strings.HasSuffix(url, "/acl") && method == "PUT" {
				var body acl
				if err := json.Unmarshal([]byte(postData), &body); err == nil {
					mu.Lock()
					putBodies = append(putBodies, body)
					currentACL = acl{Owner: "owner@example.com", Grants: body.Grants}
					mu.Unlock()
				}
				return routeResponseCDP{Status: 204, ContentType: "text/plain", Body: ""}, true
			}
			return routeResponseCDP{}, false
		})
		lastPut := func() acl {
			mu.Lock()
			defer mu.Unlock()
			return putBodies[len(putBodies)-1]
		}
		configureRemoteAndSignInCDP(t, ed)

		if err := chromedp.Run(ed.ctx,
			chromedp.Click("#toolbar-file-btn", chromedp.ByID),
			chromedp.Click("#file-menu-share", chromedp.ByID),
		); err != nil {
			t.Fatalf("opening Share: %v", err)
		}
		var peopleReady bool
		if err := chromedp.Run(ed.ctx, chromedp.Poll(
			`!document.getElementById('people-content')?.classList.contains('hidden')`,
			&peopleReady, chromedp.WithPollingTimeout(5*time.Second),
		)); err != nil {
			t.Fatalf("waiting for the People content to render: %v", err)
		}
		listText := textContentCDP(t, ed, "#people-list")
		checkCDP(t, strings.Contains(listText, "owner@example.com") && strings.Contains(listText, "Owner"),
			"expected the Owner listed, got %q", listText)
		checkCDP(t, strings.Contains(listText, "viewer@example.com") && strings.Contains(listText, "Viewer"),
			"expected the existing Viewer grant listed, got %q", listText)

		// --- Invite a new Editor. ---
		setInputValueCDP(t, ed, "#people-invite-email", "editor@example.com")
		selectOptionCDP(t, ed, "#people-invite-role", "editor")
		if err := chromedp.Run(ed.ctx, chromedp.Click("#people-invite-add", chromedp.ByID)); err != nil {
			t.Fatalf("clicking Invite: %v", err)
		}
		var invited bool
		if err := chromedp.Run(ed.ctx, chromedp.Poll(
			`(document.getElementById('people-list')?.textContent || '').includes('editor@example.com')`,
			&invited, chromedp.WithPollingTimeout(5*time.Second),
		)); err != nil {
			t.Fatalf("waiting for the new Editor to appear: %v", err)
		}
		listText = textContentCDP(t, ed, "#people-list")
		checkCDP(t, strings.Contains(listText, "editor@example.com") && strings.Contains(listText, "Editor"),
			"expected the newly-invited Editor listed, got %q", listText)
		checkCDP(t, strings.Contains(listText, "viewer@example.com"), "expected the pre-existing Viewer grant to survive an unrelated invite")
		last := lastPut()
		checkCDP(t, last.Grants["editor@example.com"] == "editor", "expected the PUT body to carry the new grant, got %v", last)
		checkCDP(t, last.Grants["viewer@example.com"] == "viewer", "expected the PUT body to preserve the existing grant, got %v", last)

		// --- Remove the original Viewer. ---
		removeXPath := `//div[contains(@class,"people-item")][contains(.,"viewer@example.com")]//button[contains(text(),"Remove")]`
		if err := chromedp.Run(ed.ctx, chromedp.Click(removeXPath)); err != nil {
			t.Fatalf("removing the Viewer: %v", err)
		}
		var removed bool
		if err := chromedp.Run(ed.ctx, chromedp.Poll(
			`!(document.getElementById('people-list')?.textContent || '').includes('viewer@example.com')`,
			&removed, chromedp.WithPollingTimeout(5*time.Second),
		)); err != nil {
			t.Fatalf("waiting for the Viewer to be removed: %v", err)
		}
		listText = textContentCDP(t, ed, "#people-list")
		checkCDP(t, !strings.Contains(listText, "viewer@example.com"), "expected the removed Viewer gone from the list")
		checkCDP(t, strings.Contains(listText, "editor@example.com"), "expected the unrelated Editor grant to survive the removal")

		reportCDP(t, ed)
	}
}

//go:build js && wasm

// identity.go is the browser-side half of task #141's user identity:
// signing in through a gojiberry/auth.Manager mounted on the same
// server config.StorageRemoteURL already points at (docstore
// optionally mounts /auth/* alongside /docs/* -- see that package's
// own doc comment), and remembering who's signed in. identityUser/
// identityProviderInfo/the authXxxURL builders/parseAuthTokenFragment
// themselves live in identity.go, pure logic with no js/wasm
// dependency of its own.
//
// The session is a bearer token, not a cookie -- see gojiberry/auth's
// own top doc comment for why -- stored under authTokenStorageKey,
// its own dedicated LocalStorage key (not folded into appConfig's
// JSON blob the way theme/autosave-interval are) since a session
// token is a runtime credential, not a user preference: it shouldn't
// round-trip through the settings panel's own load/save form, get
// exported in a config backup, or survive a "reset settings to
// defaults" the way an actual preference should.
//
// This is the first real user-identity concept anywhere in this app;
// commentAuthorName (below) is what comment.go's own commentAuthor
// constant became once there was a real signed-in user to name a
// comment's author after instead.
package editor

import (
	"syscall/js"

	"github.com/elaous/OnDesign/editor/model"
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
)

const authTokenStorageKey = "ondesign-auth-token"

// authBaseURL is the document server's own base URL -- the same one
// config.StorageRemoteURL already names for /docs/*, since docstore
// mounts /auth/* on that one server rather than needing a second
// configured URL. "" (config.StorageRemoteURL unset, or a backend
// other than "remote" chosen) means sign-in is unavailable; every
// caller below checks for that and degrades to "no-op" rather than
// firing a request at an empty URL.
func (ed *editor) authBaseURL() string {
	return model.TrimBaseURL(ed.config.StorageRemoteURL)
}

// consumeAuthTokenFromLocation reads a #auth_token=... left in the
// page's own URL by auth.Manager's login callback (see that
// package's own doc comment on why it's a fragment, never a query
// parameter), stores it, and scrubs it from the address bar via
// ReplaceState so a refresh, bookmark, or copy-pasted link never
// resurfaces it. Called once at startup, before the first redraw --
// see main.gox's own main().
func (ed *editor) consumeAuthTokenFromLocation() {
	href := browser.Window().Location().Get("href").String()
	token, cleaned := model.ParseAuthTokenFragment(href)
	if token == "" {
		return
	}
	browser.LocalStorage.Set(authTokenStorageKey, token)
	browser.Window().ReplaceState(cleaned)
}

func (ed *editor) authToken() (string, bool) {
	return browser.LocalStorage.Get(authTokenStorageKey)
}

func (ed *editor) clearAuthToken() {
	browser.LocalStorage.Remove(authTokenStorageKey)
}

// refreshCurrentUser resolves the stored session token (if any)
// against GET /auth/me, updating ed.currentUser. A 401 means the
// token is stale (expired, or the server signed it out) -- cleared so
// this app doesn't keep sending a token it already knows is dead. Any
// other failure (no token, no server configured, a network error)
// just leaves ed.currentUser nil without touching the stored token,
// since those are all conditions that might resolve on their own
// (server comes back up, StorageRemoteURL gets configured later) --
// except under task #170's own dev auth bypass (authgate.go), where
// "no token, no server configured" is the *expected*, permanent state
// (there's no real session to ever resolve), so this leaves
// ed.currentUser untouched instead of clobbering the fixed devUser
// Main() installed back to nil on every call (this one included --
// openAccountPanel's own goroutine calls this again each time the
// Account panel opens, which would otherwise silently sign the dev
// identity back out the moment anyone looked at it).
func (ed *editor) refreshCurrentUser() {
	base := ed.authBaseURL()
	token, ok := ed.authToken()
	if base == "" || !ok {
		if !devAuthBypassActive() {
			ed.currentUser = nil
		}
		return
	}
	resp, err := browser.FetchOpts(model.AuthMeURL(base), browser.FetchOptions{
		Headers: map[string]string{"Authorization": "Bearer " + token},
		Timeout: backendFetchTimeout,
	})
	if err != nil {
		return
	}
	if resp.Status == 401 {
		ed.clearAuthToken()
		ed.currentUser = nil
		return
	}
	if !resp.OK {
		return
	}
	var u model.IdentityUser
	if err := resp.JSON(&u); err != nil {
		return
	}
	ed.currentUser = &u
}

// fetchAuthProviders loads the configured server's own /auth/providers
// list -- one "Sign in with ..." button per entry -- into
// ed.authProviders. Leaves it nil (no buttons to render) on any
// failure or when no server is configured.
func (ed *editor) fetchAuthProviders() {
	base := ed.authBaseURL()
	if base == "" {
		ed.authProviders = nil
		return
	}
	resp, err := browser.FetchTimeout(model.AuthProvidersURL(base), backendFetchTimeout)
	if err != nil || !resp.OK {
		ed.authProviders = nil
		return
	}
	var providers []model.IdentityProviderInfo
	if err := resp.JSON(&providers); err != nil {
		ed.authProviders = nil
		return
	}
	ed.authProviders = providers
}

// beginSignIn navigates the whole page to provider's own login
// endpoint -- a real navigation, not a fetch, since the provider's own
// consent screen has to load in this tab. returnTo is this page's own
// current URL, so auth.Manager's callback redirect lands the browser
// right back where Sign In was clicked from.
func (ed *editor) beginSignIn(provider string) {
	base := ed.authBaseURL()
	if base == "" {
		return
	}
	returnTo := browser.Window().Location().Get("href").String()
	browser.Window().SetLocation(model.AuthLoginURL(base, provider, returnTo))
}

// signOut clears all local sign-in state immediately (a browser stuck
// "signed in" against a server it can't reach isn't useful, so there's
// no reason to wait on the network before doing this part), then best-
// effort invalidates the session server-side in its own goroutine --
// see copySelection's own doc comment for why a blocking network call
// can never run directly in a DOM event callback: this method is
// itself always reached from one (the Account panel's own Sign Out
// button, renderAccountPanel). The network half is guarded by
// tryBeginAsync/endAsync (task #164, key "account-signout") -- the
// button itself vanishes once ed.currentUser clears and the panel
// repaints, but a click queued up just before that repaint could still
// reach this method a second time with the same now-cleared token.
func (ed *editor) signOut() {
	base := ed.authBaseURL()
	token, ok := ed.authToken()
	ed.clearAuthToken()
	ed.currentUser = nil
	ed.renderAccountPanel()
	if ok && base != "" && ed.tryBeginAsync("account-signout") {
		go func() {
			defer ed.endAsync("account-signout")
			_, _ = browser.FetchOpts(model.AuthLogoutURL(base), browser.FetchOptions{
				Method:  "POST",
				Headers: map[string]string{"Authorization": "Bearer " + token},
				Timeout: backendFetchTimeout,
			})
		}()
	}
}

// commentAuthorName is every new comment's own Author field
// (comment.go's commitCommentPanel) -- the signed-in user's own
// display name/email when there is one, falling back to the fixed
// "You" placeholder comment.go used before this file existed, for a
// browser with no document server configured (or nobody signed in
// yet) rather than leaving Author blank.
func (ed *editor) commentAuthorName() string {
	if ed.currentUser != nil {
		return model.IdentityDisplayName(*ed.currentUser)
	}
	return "You"
}

// wireAccountPanel hooks up the Account panel's own Close button and
// its dynamically-rendered Sign Out button (renderAccountPanel wires
// that one itself, each time it repaints, since it only exists in the
// DOM when someone's actually signed in).
func (ed *editor) wireAccountPanel() {
	ed.on("account-close", "click", func() {
		ed.element("account-panel").ClassListAdd("hidden")
	})
}

// openAccountPanel shows the panel immediately against whatever's
// already cached (instant, no network wait -- correct right after
// consumeAuthTokenFromLocation's own startup refresh), then re-fetches
// both the current session and the provider list from the server in
// their own goroutine and repaints once that lands, so the panel never
// stays stuck showing a stale "signed out" state right after a login
// redirect, or a stale provider list after a server config change. See
// copySelection's own doc comment for why the actual network calls
// can't run directly in this DOM event callback. Guarded by
// tryBeginAsync/endAsync (task #164, key "account-refresh") -- a rapid
// close/reopen of the panel would otherwise be able to fire a second
// overlapping refresh whose response could land, and repaint, after a
// later one's.
func (ed *editor) openAccountPanel() {
	releaseJSFuncs(ed.accountPanelFuncs)
	ed.accountPanelFuncs = nil
	ed.renderAccountPanel()
	ed.element("account-panel").ClassListRemove("hidden")
	if !ed.tryBeginAsync("account-refresh") {
		return
	}
	go func() {
		defer ed.endAsync("account-refresh")
		ed.refreshCurrentUser()
		ed.fetchAuthProviders()
		// Reached only from this goroutine, never nested inside one of
		// accountPanelFuncs' own still-executing callbacks (the awaits
		// above already yielded past any such call stack), so releasing
		// here is safe -- unlike renderAccountPanel's own internal call
		// from signOut below, see that function's own doc comment.
		releaseJSFuncs(ed.accountPanelFuncs)
		ed.accountPanelFuncs = nil
		ed.renderAccountPanel()
	}()
}

// renderAccountPanel rebuilds #account-content from ed.currentUser/
// ed.authProviders/ed.authBaseURL -- built with CreateElement/
// AppendChild rather than SetInnerHTML(htmlString), the same clear-
// then-build-real-nodes idiom renderDocumentManagerCards
// (documentmanager.go) uses, since a
// provider's own DisplayName or a user's own Name/Email is untrusted
// server-supplied text that has no business being parsed as markup.
//
// Deliberately does not release accountPanelFuncs itself: signOut
// below calls this synchronously from inside the very "Sign out"
// button's own click handler, one of the funcs this would otherwise
// release mid-call -- see documentmanager.go's closeDocManagerMenu doc
// comment for the same hazard in more detail. openAccountPanel
// releases before both of its own (safe, non-reentrant) calls here
// instead.
func (ed *editor) renderAccountPanel() {
	container := ed.element("account-content")
	container.SetInnerHTML("")

	// Checked before authBaseURL()'s own "no server configured" branch
	// below: a signed-in identity is meaningful on its own regardless
	// of *how* it got there -- normally that implies a server (real
	// sign-in needs one to talk to), but task #170's own dev auth
	// bypass (authgate.go) installs a fixed identity with no server
	// configured at all, and "Signed in as Dev User" is the true,
	// non-misleading thing to show then, not the same "configure a
	// server" hint someone who's never signed in at all would see.
	if ed.currentUser != nil {
		info := ed.document.CreateElement("p")
		info.SetTextContent("Signed in as " + model.IdentityDisplayName(*ed.currentUser))
		container.AppendChild(info)

		signOutBtn := ed.document.CreateElement("button")
		signOutBtn.SetTextContent("Sign out")
		signOutBtn.SetAttribute("title", "Sign out of your account")
		signOutFn := jsFuncOf(func() { ed.signOut() })
		signOutBtn.AddEventListener("click", signOutFn)
		ed.accountPanelFuncs = append(ed.accountPanelFuncs, signOutFn)
		container.AppendChild(signOutBtn)
		return
	}

	if ed.authBaseURL() == "" {
		msg := ed.document.CreateElement("p")
		msg.SetTextContent("Configure a document server URL in Settings (Storage backend: Remote) to sign in.")
		container.AppendChild(msg)
		return
	}

	ed.accountPanelFuncs = append(ed.accountPanelFuncs, ed.appendSignInProviderButtons(container)...)
}

// appendSignInProviderButtons appends the "No sign-in providers..."
// message or one "Sign in with ..." button per ed.authProviders entry
// to container -- the shared tail end of renderAccountPanel and
// showSignInGate's own renderSignInGateContent (authgate.go), factored
// out once the gate needed the exact same rendering a second time.
// Returns every js.Func it attached so each caller can track them in
// its own dedicated slice (accountPanelFuncs here; showSignInGate's
// own doc comment explains why it doesn't bother).
func (ed *editor) appendSignInProviderButtons(container *html.Element) []js.Func {
	if len(ed.authProviders) == 0 {
		msg := ed.document.CreateElement("p")
		msg.SetTextContent("No sign-in providers are configured on this server.")
		container.AppendChild(msg)
		return nil
	}
	var funcs []js.Func
	for _, p := range ed.authProviders {
		name := p.Name
		label := p.DisplayName
		if label == "" {
			label = name
		}
		btn := ed.document.CreateElement("button")
		btn.ClassListAdd("account-provider-btn")
		btn.SetTextContent("Sign in with " + label)
		btn.SetAttribute("title", "Sign in using "+label)
		clickFn := jsFuncOf(func() { ed.beginSignIn(name) })
		btn.AddEventListener("click", clickFn)
		funcs = append(funcs, clickFn)
		container.AppendChild(btn)
	}
	return funcs
}

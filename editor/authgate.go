//go:build js && wasm

// authgate.go is the deployment-opt-in half of task #141's identity
// work: signing in is entirely optional today (identity.go's own
// Account panel), the app stays fully usable, every document fully
// editable, with nobody signed in at all -- the default this app was
// built to support, and unaffected by anything in this file unless a
// deployment's own build explicitly opts in.
//
// requireSignInBuildFlag/devAuthBypassBuildFlag are ldflags-settable
// build-time strings (Go's -ldflags "-X ..." only sets string
// package-level vars, hence string rather than bool), each defaulting
// to "" (disabled):
//
//	make wasm                  -- ordinary build, sign-in stays opt-in
//	make wasm-signin-required  -- gates the whole app behind sign-in
//	make wasm-dev              -- skips that gate with a fixed,
//	                               obviously-fake local identity
//
// requireSignInBuildFlag is a real *deployment* decision, not a
// per-document/browser preference the way AppConfig's own fields are
// (Theme, StorageBackend, ...) -- it belongs baked into the compiled
// bundle a deployer chooses to ship, not something a client-side
// setting could ever safely gate (a client could just clear its own
// config and skip it). devAuthBypassBuildFlag is separate and
// narrower: convenience for local dev/test/CI runs, never meant to
// reach a real deployment -- kept to its own build target precisely so
// "did I accidentally ship the bypass" is a build-target choice, not
// a config file someone forgot to flip back.
package editor

import "github.com/elaous/OnDesign/editor/model"

var (
	requireSignInBuildFlag = ""
	devAuthBypassBuildFlag = ""
)

// signInRequired reports whether this build gates the whole app
// behind sign-in (requireSignInBuildFlag set at build time).
func signInRequired() bool {
	return requireSignInBuildFlag != ""
}

// devAuthBypassActive reports whether this build installs devUser in
// place of an unauthenticated session (devAuthBypassBuildFlag set at
// build time).
func devAuthBypassActive() bool {
	return devAuthBypassBuildFlag != ""
}

// devUser is the fixed, obviously-fake identity devAuthBypassActive
// installs when nobody's really signed in -- a clearly-not-real
// address/name so it's never mistaken for a genuine credential (a
// screenshot, a log line) if it ever leaks somewhere it shouldn't, and
// stable across runs so dev/test/CI exercising of comments/@mentions/
// ACLs stays deterministic rather than depending on whichever OAuth
// account happened to sign in.
var devUser = model.IdentityUser{ID: "dev:local", Email: "dev-user@local.test", Name: "Dev User"}

// showSignInGate is Main()'s own early-return path when
// signInRequired() is true and ed.currentUser is still nil after the
// normal startup refresh (and any dev bypass) -- shows #signin-gate as
// the only visible thing on the page. Main() returns immediately after
// calling this, before ever reaching ed.wire() or any of the rest of
// normal startup, so no toolbar/canvas interaction is wired at all
// while the gate is up; clicking a provider button navigates the whole
// page away to that provider's own login flow (identity.go's
// beginSignIn), and the redirect back lands on a fresh page load --
// this function, and everything before it in Main(), runs again from
// scratch, this time with a real session to consume.
func (ed *editor) showSignInGate() {
	ed.element("signin-gate").ClassListRemove("hidden")
	ed.fetchAuthProviders()
	ed.renderSignInGateContent()
}

// renderSignInGateContent rebuilds #signin-gate-content -- the same
// "no server configured" / provider-button-list content
// renderAccountPanel (identity.go) already knows how to render, minus
// the "already signed in" branch, since showSignInGate is only ever
// reached when ed.currentUser is nil.
func (ed *editor) renderSignInGateContent() {
	container := ed.element("signin-gate-content")
	container.SetInnerHTML("")

	if ed.authBaseURL() == "" {
		msg := ed.document.CreateElement("p")
		msg.SetTextContent("Sign-in is required, but no document server is configured. Contact your administrator.")
		container.AppendChild(msg)
		return
	}

	// Return value (the js.Func values this attached) deliberately
	// discarded, unlike identity.go's own renderAccountPanel: this
	// whole function runs at most once per page load (Main's own doc
	// comment above -- a provider click navigates the entire page away,
	// and the OAuth redirect back lands on a fresh load that runs this
	// from scratch), not a rebuild loop within one session, so there's
	// no repeated-render leak here to track against.
	ed.appendSignInProviderButtons(container)
}

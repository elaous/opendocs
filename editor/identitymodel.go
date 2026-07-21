// identitymodel.go holds the Account panel's pure data model and URL
// helpers -- no js/wasm build tag, the same "pure logic gets a plain
// native unit test" split configmodel.go's own doc comment describes.
// See identity.go for the browser-side wiring (fetch calls, the
// stored session token, DOM rendering) built on top of this.
package editor

import (
	"net/url"
	"strings"
)

// identityUser mirrors gojiberry/auth.User's JSON shape -- ID
// ("{provider}:{sub}"), Email, Name -- the decode target for whatever
// GET {authBaseURL}/auth/me returns. This app can't import
// gojiberry/auth itself: it's a server-only package (OIDC discovery,
// ID-token signature verification, an in-memory session store), none
// of which belongs in -- or would even compile for -- a WASM client.
type identityUser struct {
	ID    string
	Email string
	Name  string
}

// identityProviderInfo mirrors gojiberry/auth.ProviderInfo's JSON
// shape -- what GET {authBaseURL}/auth/providers returns, one entry
// per configured "Sign in with ..." button the Account panel renders.
type identityProviderInfo struct {
	Name        string `json:"name"`
	DisplayName string `json:"displayName"`
}

// identityDisplayName is what the Account panel and comment authoring
// (see identity.go's commentAuthorName) show for a signed-in user --
// Name if the provider supplied one, else Email (every provider this
// app's own auth.Manager registers requests the "email" scope), else
// a non-empty fallback so a signed-in state never renders as
// literally nothing.
func identityDisplayName(u identityUser) string {
	if u.Name != "" {
		return u.Name
	}
	if u.Email != "" {
		return u.Email
	}
	return "Signed in"
}

// trimBaseURL strips a trailing slash, matching editor/storage's
// RemoteAdapter.docURL's own convention for joining a configured base
// URL to a path.
func trimBaseURL(baseURL string) string {
	return strings.TrimSuffix(baseURL, "/")
}

// authProvidersURL/authMeURL/authLogoutURL/authLoginURL build the
// gojiberry/auth.Manager.Routes endpoints (see that package's own doc
// comment) against baseURL -- the same server config.StorageRemoteURL
// already points at, since docstore mounts /auth/* alongside /docs/*
// on that one server rather than needing a second configured URL (see
// identity.go's authBaseURL).
func authProvidersURL(baseURL string) string {
	return trimBaseURL(baseURL) + "/auth/providers"
}

func authMeURL(baseURL string) string {
	return trimBaseURL(baseURL) + "/auth/me"
}

func authLogoutURL(baseURL string) string {
	return trimBaseURL(baseURL) + "/auth/logout"
}

// authLoginURL builds the browser-navigation target for signing in
// through provider -- returnTo is where auth.Manager's own callback
// sends the browser back to once login finishes, with the new session
// token in the URL fragment (see parseAuthTokenFragment).
func authLoginURL(baseURL, provider, returnTo string) string {
	u := url.URL{Path: "/auth/" + provider + "/login"}
	if returnTo != "" {
		q := url.Values{}
		q.Set("return_to", returnTo)
		u.RawQuery = q.Encode()
	}
	return trimBaseURL(baseURL) + u.String()
}

// parseAuthTokenFragment extracts auth_token from href's own URL
// fragment -- what auth.Manager's callback redirect leaves behind,
// #auth_token=... -- and returns href with that fragment stripped, so
// the caller (identity.go's consumeAuthTokenFromLocation) can scrub it
// from the address bar right after reading it rather than leaving a
// bearer token sitting in a bookmarkable/sharable URL. Returns ("",
// href unchanged) when href doesn't parse or carries no auth_token.
func parseAuthTokenFragment(href string) (token, cleanedHref string) {
	u, err := url.Parse(href)
	if err != nil || u.Fragment == "" {
		return "", href
	}
	// EscapedFragment, not the auto-decoded Fragment field: url.Parse
	// already percent-decodes Fragment once, so feeding that into
	// ParseQuery (which expects a *raw*, still-encoded query string)
	// would double-decode a token containing "%2F"/"%3D"/etc.
	values, err := url.ParseQuery(u.EscapedFragment())
	if err != nil {
		return "", href
	}
	token = values.Get("auth_token")
	if token == "" {
		return "", href
	}
	u.Fragment = ""
	return token, u.String()
}

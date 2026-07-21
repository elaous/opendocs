package editor

import "testing"

func TestIdentityDisplayName(t *testing.T) {
	tests := []struct {
		name string
		user identityUser
		want string
	}{
		{"name wins", identityUser{Name: "Ada", Email: "ada@example.com"}, "Ada"},
		{"email fallback", identityUser{Email: "ada@example.com"}, "ada@example.com"},
		{"final fallback", identityUser{}, "Signed in"},
	}
	for _, tt := range tests {
		if got := identityDisplayName(tt.user); got != tt.want {
			t.Errorf("%s: identityDisplayName(%+v) = %q, want %q", tt.name, tt.user, got, tt.want)
		}
	}
}

func TestTrimBaseURL(t *testing.T) {
	tests := []struct{ in, want string }{
		{"https://docs.example.com", "https://docs.example.com"},
		{"https://docs.example.com/", "https://docs.example.com"},
	}
	for _, tt := range tests {
		if got := trimBaseURL(tt.in); got != tt.want {
			t.Errorf("trimBaseURL(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestAuthProvidersURL(t *testing.T) {
	tests := []struct{ base, want string }{
		{"https://docs.example.com", "https://docs.example.com/auth/providers"},
		{"https://docs.example.com/", "https://docs.example.com/auth/providers"},
	}
	for _, tt := range tests {
		if got := authProvidersURL(tt.base); got != tt.want {
			t.Errorf("authProvidersURL(%q) = %q, want %q", tt.base, got, tt.want)
		}
	}
}

func TestAuthMeURL(t *testing.T) {
	if got, want := authMeURL("https://docs.example.com"), "https://docs.example.com/auth/me"; got != want {
		t.Errorf("authMeURL = %q, want %q", got, want)
	}
}

func TestAuthLogoutURL(t *testing.T) {
	if got, want := authLogoutURL("https://docs.example.com"), "https://docs.example.com/auth/logout"; got != want {
		t.Errorf("authLogoutURL = %q, want %q", got, want)
	}
}

func TestAuthLoginURL(t *testing.T) {
	tests := []struct {
		base, provider, returnTo, want string
	}{
		{
			"https://docs.example.com", "google", "",
			"https://docs.example.com/auth/google/login",
		},
		{
			"https://docs.example.com/", "google", "https://app.example.com/doc/1",
			"https://docs.example.com/auth/google/login?return_to=https%3A%2F%2Fapp.example.com%2Fdoc%2F1",
		},
	}
	for _, tt := range tests {
		if got := authLoginURL(tt.base, tt.provider, tt.returnTo); got != tt.want {
			t.Errorf("authLoginURL(%q, %q, %q) = %q, want %q", tt.base, tt.provider, tt.returnTo, got, tt.want)
		}
	}
}

func TestParseAuthTokenFragment(t *testing.T) {
	tests := []struct {
		name            string
		href            string
		wantToken       string
		wantCleanedHref string
	}{
		{
			"no fragment",
			"https://app.example.com/doc/1",
			"", "https://app.example.com/doc/1",
		},
		{
			"fragment without auth_token",
			"https://app.example.com/doc/1#section-2",
			"", "https://app.example.com/doc/1#section-2",
		},
		{
			"real token",
			"https://app.example.com/doc/1#auth_token=abc123",
			"abc123", "https://app.example.com/doc/1",
		},
		{
			"preserves query string alongside the fragment",
			"https://app.example.com/doc/1?tab=comments#auth_token=abc123",
			"abc123", "https://app.example.com/doc/1?tab=comments",
		},
		{
			"url-encoded token round-trips",
			"https://app.example.com/#auth_token=a%2Fb%3Dc",
			"a/b=c", "https://app.example.com/",
		},
		{
			"unparseable href",
			"://not a url",
			"", "://not a url",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, cleaned := parseAuthTokenFragment(tt.href)
			if token != tt.wantToken || cleaned != tt.wantCleanedHref {
				t.Errorf("parseAuthTokenFragment(%q) = (%q, %q), want (%q, %q)",
					tt.href, token, cleaned, tt.wantToken, tt.wantCleanedHref)
			}
		})
	}
}

package serverauth

import (
	"context"
	"net/http"
)

// BearerTransport adds the signed-in account's token to every request the server store makes. The token is
// asked for each request (the key directory's session token, which may be handed out by a demo server
// on first use), and a request is sent without one when there is none: the server then answers 401 and
// the saver shows it.
type BearerTransport struct {
	Token func(ctx context.Context) (string, error)
	Next  http.RoundTripper
}

func (t BearerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.Token != nil {
		tok, err := t.Token(req.Context())
		if err != nil {
			return nil, err
		}
		if tok != "" {
			req = req.Clone(req.Context()) // a RoundTripper must not change the request it is given
			req.Header.Set("Authorization", "Bearer "+tok)
		}
	}
	next := t.Next
	if next == nil {
		next = http.DefaultTransport
	}
	return next.RoundTrip(req)
}

package policy

import (
	"net/url"
	"strings"
)

// WithoutQueryParam returns href without the query parameter key (all its occurrences), keeping the order and
// encoding of the others and the fragment. The result is absolute, so it is the same origin as href.
func WithoutQueryParam(href, key string) string {
	u, err := url.Parse(href)
	if err != nil || u.RawQuery == "" {
		return href
	}
	var keep []string
	for _, pair := range strings.Split(u.RawQuery, "&") {
		name, _, _ := strings.Cut(pair, "=")
		if n, err := url.QueryUnescape(name); err == nil && n == key {
			continue
		}
		keep = append(keep, pair)
	}
	u.RawQuery = strings.Join(keep, "&")
	return u.String()
}

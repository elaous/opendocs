// Package nginxconf reads the location blocks and add_header directives of an nginx server file.
package nginxconf

import (
	"fmt"
	"regexp"
	"strings"
)

type Header struct{ Name, Value string }

type Location struct {
	Modifier string
	Pattern  string
	Headers  []Header
	re       *regexp.Regexp
}

type Config struct{ Locations []Location }

var (
	locationStart = regexp.MustCompile(`(?m)^\s*location\s+(?:(=|\^~|~\*|~)\s+)?(\S+)\s*\{`)
	addHeader     = regexp.MustCompile(`(?m)^\s*add_header\s+(\S+)\s+"((?:[^"\\]|\\.)*)"(?:\s+always)?\s*;`)
	commentLine   = regexp.MustCompile(`(?m)^\s*#.*$`)
)

func Parse(src string) (*Config, error) {
	src = commentLine.ReplaceAllString(src, "")
	var c Config
	for _, m := range locationStart.FindAllStringSubmatchIndex(src, -1) {
		bodyStart := m[1]
		depth, end := 1, -1
		for i := bodyStart; i < len(src) && end < 0; i++ {
			switch src[i] {
			case '{':
				depth++
			case '}':
				if depth--; depth == 0 {
					end = i
				}
			}
		}
		if end < 0 {
			return nil, fmt.Errorf("nginxconf: location %q is not closed", src[m[4]:m[5]])
		}
		loc := Location{Pattern: src[m[4]:m[5]]}
		if m[2] >= 0 {
			loc.Modifier = src[m[2]:m[3]]
		}
		if loc.Modifier == "~" || loc.Modifier == "~*" {
			expr := loc.Pattern
			if loc.Modifier == "~*" {
				expr = "(?i)" + expr
			}
			re, err := regexp.Compile(expr)
			if err != nil {
				return nil, fmt.Errorf("nginxconf: location %q: %w", loc.Pattern, err)
			}
			loc.re = re
		}
		body := src[bodyStart:end]
		if n, parsed := strings.Count(body, "add_header "), len(addHeader.FindAllString(body, -1)); n != parsed {
			return nil, fmt.Errorf("nginxconf: location %q has an add_header that is not name, quoted value and semicolon", loc.Pattern)
		}
		for _, h := range addHeader.FindAllStringSubmatch(body, -1) {
			loc.Headers = append(loc.Headers, Header{Name: h[1], Value: strings.ReplaceAll(h[2], `\"`, `"`)})
		}
		c.Locations = append(c.Locations, loc)
	}
	if len(c.Locations) == 0 {
		return nil, fmt.Errorf("nginxconf: no location blocks")
	}
	return &c, nil
}

// Match picks the location nginx uses for a request path, or nil when none applies.
func (c *Config) Match(path string) *Location {
	var best *Location
	for i := range c.Locations {
		l := &c.Locations[i]
		switch {
		case l.Modifier == "=" && l.Pattern == path:
			return l
		case l.Modifier == "" || l.Modifier == "^~":
			if strings.HasPrefix(path, l.Pattern) && (best == nil || len(l.Pattern) > len(best.Pattern)) {
				best = l
			}
		}
	}
	if best != nil && best.Modifier == "^~" {
		return best
	}
	for i := range c.Locations {
		if l := &c.Locations[i]; l.re != nil && l.re.MatchString(path) {
			return l
		}
	}
	return best
}

func (l *Location) Header(name string) string {
	for _, h := range l.Headers {
		if strings.EqualFold(h.Name, name) {
			return h.Value
		}
	}
	return ""
}

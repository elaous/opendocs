// mentionmodel.go is task #138's own pure logic -- @mention syntax in
// a comment's own text. No js/wasm build tag, the same "pure logic
// gets a plain native unit test" split every other *model.go file in
// this package already establishes.
//
// Scoped to email mentions only ("@alice@example.com"), not a bare
// handle ("@alice") -- an email is unambiguous to parse (it never
// contains a second "@") and is the one identifier this app can
// always resolve without a real user directory: task #140's own
// per-document collaborator list (a document's own ACL, gojiberry/
// docstore) is the closest thing to one that exists, but nothing here
// requires it -- a mention is recognized purely as text, whether or
// not that email is actually one of the document's own invited
// collaborators. Autocomplete (suggesting real collaborators as you
// type "@") isn't attempted -- a real improvement, not attempted here
// to keep this task's own scope to what a comment's Text already
// carries.
//
// Email notification on mention is explicitly out of scope: this
// stack has no outbound-email-sending backend anywhere (the same gap
// docs/ROADMAP.md's own Collaboration entry already named before this
// task started), and building one -- a real SMTP relay or transactional-
// email API integration, with all the deliverability/abuse-prevention
// concerns that come with actually sending mail on someone's behalf --
// is a materially larger, security-sensitive undertaking out of
// proportion to this task's own slice. A mention today is purely
// visual: highlighted in the comments sidebar (commentSegments,
// rendered by comment.go), and filterable via task #137's own "To Me"
// tab (commentfiltermodel.go) -- nothing else observes it.
package editor

import (
	"regexp"
	"strings"
)

// mentionPattern matches "@" immediately followed by an email address
// -- deliberately anchored to a real email shape (not just "@word"),
// so ordinary text like a Twitter/X handle or "the meeting @ 3pm"
// never gets misread as a mention.
var mentionPattern = regexp.MustCompile(`@[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)

// parseMentions returns every distinct email mentioned in text, in
// first-appearance order, lower-cased (email addresses are treated
// case-insensitively throughout this feature, the same assumption
// every real mail provider's own delivery already makes) -- empty
// for text with no mentions.
func parseMentions(text string) []string {
	matches := mentionPattern.FindAllString(text, -1)
	seen := make(map[string]bool, len(matches))
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		email := strings.ToLower(strings.TrimPrefix(m, "@"))
		if seen[email] {
			continue
		}
		seen[email] = true
		out = append(out, email)
	}
	return out
}

// MentionsUser reports whether text mentions email -- "" (nobody
// signed in) never matches anything, so task #137's own "To Me" tab
// degrades to "no results" rather than matching every unmentioned
// comment when there's no real "me" to check against.
func MentionsUser(text, email string) bool {
	if email == "" {
		return false
	}
	email = strings.ToLower(email)
	for _, m := range parseMentions(text) {
		if m == email {
			return true
		}
	}
	return false
}

// commentSegment is one piece of a comment's own Text, in reading
// order -- either plain prose or a single "@email" mention, as
// commentSegments below splits it. comment.go's own renderComments
// builds one styled <span> per mention segment (so a mention visually
// stands out, the same way Slack/Google Docs render one) and a plain
// text node for everything else, rather than one opaque
// SetTextContent call that could never distinguish the two.
type commentSegment struct {
	Text      string
	IsMention bool
}

// CommentSegments splits text into commentSegment values covering the
// whole string, in order -- a single non-mention segment for text
// with no "@email" mentions at all, the common case.
func CommentSegments(text string) []commentSegment {
	matches := mentionPattern.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return []commentSegment{{Text: text}}
	}
	segments := make([]commentSegment, 0, len(matches)*2+1)
	last := 0
	for _, m := range matches {
		if m[0] > last {
			segments = append(segments, commentSegment{Text: text[last:m[0]]})
		}
		segments = append(segments, commentSegment{Text: text[m[0]:m[1]], IsMention: true})
		last = m[1]
	}
	if last < len(text) {
		segments = append(segments, commentSegment{Text: text[last:]})
	}
	return segments
}

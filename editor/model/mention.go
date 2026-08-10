// mention.go is task #138's own pure logic, since extended (docs/
// ROADMAP.md's own "Rich comment text" entry) to cover a comment's
// whole inline syntax, not just @mentions: @mentions (a plain email,
// plus the special @me/@here forms), #<N> cross-references to another
// comment, bare-URL/Markdown-link auto-linking, and basic inline
// Markdown emphasis (**bold**/_italic_/~~strikethrough~~). No js/wasm
// build tag, the same "pure logic gets a plain native unit test" split
// every other *document.go file in this package already establishes.
// All of this is read/render-side only -- a Comment's own Text is
// still one plain string in storage (comment.go); CommentSegments is
// what turns it into a mix of plain runs and these special spans for
// comment.go's own renderComments (and native/commentspanel.go's own
// commentItemNode) to build real DOM/gox nodes from, in original
// left-to-right order.
//
// @mentions scoped to email mentions ("@alice@example.com") plus the
// two special forms below, not a bare handle ("@alice") -- an email is
// unambiguous to parse (it never contains a second "@") and is the one
// identifier this app can always resolve without a real user
// directory: task #140's own per-document collaborator list
// (gojiberry/docstore's own ACL) is the closest thing to one that
// exists, but nothing here requires it -- a mention is recognized
// purely as text, whether or not that email is actually one of the
// document's own invited collaborators. Autocomplete (suggesting real
// collaborators as you type "@") isn't attempted, matching this file's
// own established scope.
//
// @me and @here are resolved against *whoever is currently looking*,
// not the comment's own author, and not stored any differently than
// the literal four/five characters "@me"/"@here" -- "resolved at
// render time" (the roadmap entry's own words) means MentionsUser
// treats either form as unconditionally addressed to any signed-in
// viewer (see its own doc comment below), the same way a real
// "@here"/"@channel" broadcasts to everyone reading it rather than
// meaning something fixed at write time. CommentSegmentKind still
// tags the two forms distinctly from a literal email mention purely so
// renderComments can style a self/broadcast mention differently from a
// named one; there's no separate display-name resolution to perform.
//
// #<N> cross-references another comment by its 1-based position in
// the []Comment slice passed to CommentSegments -- deliberately the
// full, stable creation-order slice (Document.Comments itself), not
// whatever filtered/reordered subset is currently on screen, so the
// same "#3" always means the same comment across every filter tab. A
// real, disclosed limitation: deleting an earlier comment shifts every
// later comment's own number (DeleteComment's own slice-compaction),
// so a #ref written down before a deletion can silently point at a
// different comment afterward -- the same "recognized purely as text,
// no durable identity, no notification" posture this file's own
// @mention already has, not attempted to fix with a separate stable-id
// scheme here.
//
// Email notification on mention is explicitly out of scope: this
// stack has no outbound-email-sending backend anywhere (the same gap
// docs/ROADMAP.md's own Collaboration entry already named before this
// task started), and building one -- a real SMTP relay or transactional-
// email API integration, with all the deliverability/abuse-prevention
// concerns that come with actually sending mail on someone's behalf --
// is a materially larger, security-sensitive undertaking out of
// proportion to this task's own slice.
package model

import (
	"regexp"
	"strconv"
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
// comment when there's no real "me" to check against. "@me" and
// "@here" both count as mentioning any signed-in email (see this
// file's own package doc comment for why neither is resolved against
// the comment's own author): a non-empty email is, by construction,
// "whoever is currently looking," which is exactly who both forms
// address.
func MentionsUser(text, email string) bool {
	if email == "" {
		return false
	}
	if meOrHerePattern.MatchString(text) {
		return true
	}
	email = strings.ToLower(email)
	for _, m := range parseMentions(text) {
		if m == email {
			return true
		}
	}
	return false
}

// meOrHerePattern matches a bare "@me"/"@here" token -- \b after each
// keeps "@meeting"/"@herein" from misfiring (RE2 supports \b/\B as a
// plain ASCII word-boundary assertion despite having no general
// lookaround). Deliberately checked as its own pattern (not folded
// into mentionPattern's own single regexp) so MentionsUser can test
// for it without running the full alternation richPattern below needs
// for ordering against the email pattern to work correctly (see
// richPattern's own doc comment).
var meOrHerePattern = regexp.MustCompile(`@(me|here)\b`)

// CommentSegmentKind distinguishes what a CommentSegment actually is,
// beyond just "mention or not" -- CommentSegments below can produce
// any of these, in reading order, covering the whole input string.
type CommentSegmentKind int

const (
	SegPlain CommentSegmentKind = iota
	SegMentionEmail
	SegMentionMe
	SegMentionHere
	SegRef
	SegBold
	SegItalic
	SegStrike
	SegLink
)

// CommentSegment is one piece of a comment's own Text, in reading
// order, as CommentSegments below splits it. Text is the *display*
// text: for SegBold/SegItalic/SegStrike, the inner text with its own
// delimiters already stripped; for SegLink, the label (a Markdown
// link's own `[label]`, or the raw URL itself for a bare-URL
// auto-link); for SegRef, "#<N>"; otherwise the mention/plain text
// verbatim. Href is set only for SegLink. RefTarget is set only for a
// SegRef that actually resolved to a real comment (see CommentSegments'
// own doc comment on #<N> resolution) -- comment.go's own
// renderComments (and native/commentspanel.go's own commentItemNode)
// use it to know which comment a ref's own click should jump to.
type CommentSegment struct {
	Text      string
	Kind      CommentSegmentKind
	Href      string
	RefTarget string
}

// richPattern is CommentSegments' own single-pass tokenizer: one
// combined alternation (Go's regexp package matches leftmost-first
// among alternatives, like Perl, not POSIX-leftmost-longest -- see the
// package doc's own "leftmost match... a match that a backtracking
// search would have found first"), so listing the email pattern before
// the @me/@here one matters: for input like "@me@example.com",
// alphaEmail successfully matches the *whole* thing from position 0
// (its own local-part class already accepts "me"), so Go's regexp
// engine never even tries the shorter @me alternative at that same
// starting position, exactly the same way a backtracking Perl matcher
// wouldn't either. Every other alternative pair here is unambiguous by
// construction (distinct leading characters), so only this one pair's
// relative order actually matters.
var richPattern = regexp.MustCompile(
	`(?P<email>` + mentionPattern.String() + `)` +
		`|(?P<here>@here\b)` +
		`|(?P<me>@me\b)` +
		`|(?P<ref>#[0-9]+\b)` +
		`|(?P<bold>\*\*[^*\n]+\*\*)` +
		`|(?P<strike>~~[^~\n]+~~)` +
		`|(?P<italic>_[^_\n]+_)` +
		`|(?P<mdlink>\[[^\]\n]+\]\([^)\s]+\))` +
		`|(?P<url>https?://[^\s]+)`,
)

// urlTrailingPunct is trimmed off the end of a bare-URL auto-link
// match -- the common "visit https://example.com." case, where the
// period ends the *sentence*, not the URL. Deliberately not trimming a
// trailing ')' the same way (a URL legitimately ending in one, e.g. a
// Wikipedia article title, is common enough that guessing wrong there
// is worse than leaving an unbalanced-paren URL as-is).
const urlTrailingPunct = ".,;:!?"

// CommentSegments splits text into CommentSegment values covering the
// whole string, in order, recognizing (in richPattern's own priority
// order at any one position) an @email/@me/@here mention, a "#<N>"
// cross-reference to comments[N-1] (1-based; out of range or non-
// positive falls back to a plain segment carrying the literal "#N"
// text, the same "recognized purely as text" fallback an unmatched
// construct anywhere else in this file gets), **bold**/_italic_/
// ~~strikethrough~~, a `[label](url)` Markdown link, or a bare
// "https://..." URL auto-linked the same way. comments is the
// document's own full, stable-order Comment slice (see this file's own
// package doc comment on why #<N> resolves against it, not a filtered
// view) -- pass nil when ref resolution doesn't matter (e.g. a hover
// preview that only needs plain text back).
func CommentSegments(text string, comments []Comment) []CommentSegment {
	matches := richPattern.FindAllStringSubmatchIndex(text, -1)
	if len(matches) == 0 {
		return []CommentSegment{{Text: text}}
	}
	names := richPattern.SubexpNames()
	segments := make([]CommentSegment, 0, len(matches)*2+1)
	last := 0
	for _, m := range matches {
		start, end := m[0], m[1]
		if start > last {
			segments = append(segments, CommentSegment{Text: text[last:start]})
		}
		seg, consumed := buildSegment(text[start:end], names, m)
		segments = append(segments, resolveSegment(seg, comments))
		last = start + consumed
	}
	if last < len(text) {
		segments = append(segments, CommentSegment{Text: text[last:]})
	}
	return segments
}

// buildSegment turns one richPattern match (full is the matched
// substring itself, names/idx the same SubexpNames/index-pair data
// CommentSegments' own FindAllStringSubmatchIndex call produced) into
// a CommentSegment, before #<N> resolution (resolveSegment, below), and
// how many of full's own leading bytes it actually consumed -- always
// len(full) except for a "url" match, where trailing punctuation
// trimmed off the end (urlTrailingPunct) must flow back into the
// *next* plain-text segment instead of silently vanishing, so
// CommentSegments' own last cursor needs to stop short of the full
// match there. Split out purely so CommentSegments' own loop body
// stays readable with nine alternative kinds to handle.
func buildSegment(full string, names []string, idx []int) (CommentSegment, int) {
	for gi := 1; gi < len(names); gi++ {
		if idx[2*gi] < 0 {
			continue // this alternative didn't match; try the next
		}
		switch names[gi] {
		case "email":
			return CommentSegment{Text: full, Kind: SegMentionEmail}, len(full)
		case "here":
			return CommentSegment{Text: full, Kind: SegMentionHere}, len(full)
		case "me":
			return CommentSegment{Text: full, Kind: SegMentionMe}, len(full)
		case "ref":
			return CommentSegment{Text: full, Kind: SegRef}, len(full)
		case "bold":
			return CommentSegment{Text: full[2 : len(full)-2], Kind: SegBold}, len(full)
		case "strike":
			return CommentSegment{Text: full[2 : len(full)-2], Kind: SegStrike}, len(full)
		case "italic":
			return CommentSegment{Text: full[1 : len(full)-1], Kind: SegItalic}, len(full)
		case "mdlink":
			label, href := splitMarkdownLink(full)
			return CommentSegment{Text: label, Kind: SegLink, Href: href}, len(full)
		case "url":
			trimmed := strings.TrimRight(full, urlTrailingPunct)
			return CommentSegment{Text: trimmed, Kind: SegLink, Href: trimmed}, len(trimmed)
		}
	}
	return CommentSegment{Text: full}, len(full)
}

// splitMarkdownLink splits a already-matched "[label](url)" match into
// its label and url halves -- richPattern's own mdlink group already
// guarantees this exact shape (a "[", no "]"/"\n" until "]", then "(",
// no ")"/whitespace until ")"), so a plain byte scan for the first "]("
// pair suffices; no need for a second regexp pass.
func splitMarkdownLink(full string) (label, url string) {
	i := strings.Index(full, "](")
	return full[1:i], full[i+2 : len(full)-1]
}

// resolveSegment finishes a SegRef segment by looking up its own
// "#<N>" against comments (1-based) -- any other Kind passes through
// unchanged. An out-of-range or non-numeric-looking N (can't actually
// happen given richPattern's own `[0-9]+`, guarded anyway since
// strconv.Atoi is the only thing that could fail) falls back to a
// plain segment carrying the original literal text, same as this
// file's own established "unresolved construct reads as plain text"
// rule.
func resolveSegment(seg CommentSegment, comments []Comment) CommentSegment {
	if seg.Kind != SegRef {
		return seg
	}
	n, err := strconv.Atoi(seg.Text[1:])
	if err != nil || n < 1 || n > len(comments) {
		return CommentSegment{Text: seg.Text}
	}
	seg.RefTarget = comments[n-1].ID
	return seg
}

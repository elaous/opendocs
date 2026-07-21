// commentfiltermodel.go is task #137's own pure logic -- the comments
// sidebar's own filter tabs (To Me / All / Resolved / Open). No
// js/wasm build tag, the same "pure logic gets a plain native unit
// test" split every other *model.go file in this package already
// establishes. See comment.go for the browser-side wiring
// (renderComments' own call to filterComments, and the tab buttons
// themselves, ui/commentpanel.gox) built on top of this.
package editor

const (
	CommentFilterAll      = "all"
	CommentFilterToMe     = "tome"
	CommentFilterResolved = "resolved"
	CommentFilterOpen     = "open"
)

// DefaultCommentFilter is what the comments sidebar starts on --
// every comment, the same list it always showed before this task
// existed, so opening the panel is never a behavior change on its
// own.
const DefaultCommentFilter = CommentFilterAll

// FilterComments returns the subset of comments filter selects, in
// their original order -- myEmail is only consulted for
// commentFilterToMe (mentionmodel.go's own mentionsUser); an
// unrecognized filter value (should never happen once the tab
// buttons' own ids are the only way to set it, but defensive here
// too) behaves like commentFilterAll rather than silently returning
// nothing.
func FilterComments(comments []Comment, filter, myEmail string) []Comment {
	out := make([]Comment, 0, len(comments))
	for _, c := range comments {
		switch filter {
		case CommentFilterResolved:
			if !c.Resolved {
				continue
			}
		case CommentFilterOpen:
			if c.Resolved {
				continue
			}
		case CommentFilterToMe:
			if !MentionsUser(c.Text, myEmail) {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

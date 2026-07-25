//go:build js && wasm

// guard.go implements task #164's own shared fix for its "buttons that
// kick off real async work with nothing guarding a second click"
// category (docs/ROADMAP.md's own audit): a keyed re-entrancy guard any
// goroutine-launching action can wrap itself in, generalizing the one
// existing correct example in this codebase (langpack.go's
// ensureLanguageLoaded, gated by its own single-purpose
// ed.spellLanguageLoading bool) to every other identified call site --
// translateSelection (clipboard.go), documentmanager.go's open/
// duplicate/delete/edit-tags actions, identity.go's account refresh/
// sign-out, and fontpicker.go's loadFonts -- without each needing its
// own dedicated bool field. A second call under the same key while the
// first is still in flight is silently ignored (returns false, and the
// caller is expected to return immediately) rather than racing it --
// "whichever response resolves last silently wins" is exactly the
// failure mode this closes off.
package editor

import "time"

// backendFetchTimeout bounds an ordinary REST-ish third-party-backend
// fetch launched under a tryBeginAsync guard in this package (fontpicker.go's
// loadFonts, identity.go's account refresh/sign-out, specialchar.go's
// symbol lookup) -- without it, a backend that hangs rather than
// erroring leaves that key permanently in flight, silently no-op'ing
// every future call the way an unpaired tryBeginAsync/endAsync would
// (see this file's own doc comment), just via a different route.
// translate/grammarllm/voice are separate subpackages with their own
// matching constants (grammarllm/voice's own generous 90s, since those
// do real local-model inference, not a typical API round trip); this
// one's theirs to reuse for the shorter, ordinary-REST-call case.
const backendFetchTimeout = 15 * time.Second

// tryBeginAsync reports whether key is not already in flight, marking
// it in-flight if so. Callers must pair a true result with a deferred
// (or completion-callback) endAsync(key) once the async work
// finishes, success or failure alike -- an unpaired tryBeginAsync
// would permanently wedge that key, silently no-op'ing every future
// call.
func (ed *editor) tryBeginAsync(key string) bool {
	if ed.busyKeys == nil {
		ed.busyKeys = map[string]bool{}
	}
	if ed.busyKeys[key] {
		return false
	}
	ed.busyKeys[key] = true
	return true
}

// endAsync clears key's own in-flight guard, letting a future
// tryBeginAsync(key) succeed again.
func (ed *editor) endAsync(key string) {
	delete(ed.busyKeys, key)
}

// clampInt bounds v to [lo, hi] -- link.go/table.go's own task #164
// fix uses this to keep a position captured when a non-modal panel
// opened from going out of range if the document shrank (content
// deleted elsewhere) while that panel sat open.
func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

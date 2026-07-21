// sharemodel.go holds task #86's own pure logic -- no js/wasm build
// tag, the same "pure logic gets a plain native unit test" split
// configmodel.go/identitymodel.go already establish. See share.go for
// the browser-side wiring built on top of this.
package editor

import (
	"net/url"

	"github.com/elaous/OnDesign/editor/storage"
)

const (
	shareModeView = "view"
	shareModeEdit = "edit"
)

// canShareByLink reports whether cfg's own storage configuration
// supports a working share link at all -- a link only means anything
// once the document actually lives on a server URL the recipient's
// own, entirely separate browser can independently reach, which only
// the Remote backend (editor/storage's RemoteAdapter) provides --
// LocalStorage/IndexedDB never leave the sender's own browser, so a
// link to a document saved through either one would just 404 for
// anyone else.
func canShareByLink(cfg appConfig) bool {
	return cfg.StorageBackend == storage.Remote && cfg.StorageRemoteURL != ""
}

// buildShareURL builds a link that reopens docID directly from
// server, in mode (shareModeView/shareModeEdit) -- regardless of
// whatever document or Edit/View state the recipient's own browser
// last had. pageURL is this page's own current URL; its query string
// and fragment are dropped (only scheme+host+path carry over), since
// a shared link should reopen exactly this one document, not compound
// onto whatever params/hash the sharer's own tab happened to have at
// share time.
func buildShareURL(pageURL, docID, server, mode string) string {
	u, err := url.Parse(pageURL)
	if err != nil {
		return ""
	}
	u.Fragment = ""
	q := url.Values{}
	q.Set("doc", docID)
	q.Set("server", server)
	q.Set("share", mode)
	u.RawQuery = q.Encode()
	return u.String()
}

// parseShareParams reads a share link's own ?doc=/&server=/&share=
// params off href. docID == "" means this isn't a share link at all
// (the ordinary case) -- the caller falls back to
// loadCurrentDocID/the configured storage.Adapter exactly as before
// this feature existed; server/mode are meaningless in that case. An
// unrecognized or missing mode value defaults to shareModeView, not
// shareModeEdit -- a garbled or hand-edited link should degrade to the
// safer read-only default, not the more permissive one.
func parseShareParams(href string) (docID, server, mode string) {
	u, err := url.Parse(href)
	if err != nil {
		return "", "", ""
	}
	q := u.Query()
	docID = q.Get("doc")
	if docID == "" {
		return "", "", ""
	}
	server = q.Get("server")
	mode = q.Get("share")
	if mode != shareModeView && mode != shareModeEdit {
		mode = shareModeView
	}
	return docID, server, mode
}

//go:build js && wasm

// fontrepo.go is the font picker's own "More..." panel (#font-repo-panel,
// ui/fontrepopanel.gox, opened from fontpicker.go's own
// appendFontPickerMoreItem): task's own font repository manager --
// (a) download a Google Fonts family to the primary configured
// fontserver for local, offline-capable hosting (gojiberry/fontserver's
// new POST /local/download, download.go/server.go in that repo), and
// (b) add another fontserver base entirely, so a deployment isn't
// limited to the single ?fonts= URL its own page load started with.
//
// Both are read/render-side additions to fontpicker.go's own existing
// fontsBases/fonts/localVariants -- loadFonts (unchanged in shape,
// just widened to loop over every configured base instead of one) is
// what actually re-populates the picker once either action here
// succeeds.
package editor

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/elaous/gojiberry/domrt/browser"
)

const extraFontBasesStorageKey = "ondesign-font-repos"

// loadExtraFontBases restores every fontserver base URL the user has
// added at runtime (addFontRepoBase) across sessions -- a plain JSON
// string array in LocalStorage, the same "no saved value, no
// override" degrade every other *StorageKey in this codebase already
// takes for a first run/corrupt save (a decode failure here just
// yields nil, same as never having added one at all).
func loadExtraFontBases() []string {
	saved, ok := browser.LocalStorage.Get(extraFontBasesStorageKey)
	if !ok || saved == "" {
		return nil
	}
	var bases []string
	if err := json.Unmarshal([]byte(saved), &bases); err != nil {
		return nil
	}
	return bases
}

func saveExtraFontBases(bases []string) {
	if data, err := json.Marshal(bases); err == nil {
		browser.LocalStorage.Set(extraFontBasesStorageKey, string(data))
	}
}

// wireFontRepoPanel wires #font-repo-panel's own close button and its
// two forms (download-by-family, add-a-repository-URL) -- called once
// from wire, the same posture every other wireXPanel here takes.
func (ed *editor) wireFontRepoPanel() {
	ed.on("font-repo-close", "click", func() {
		ed.element("font-repo-panel").ClassListAdd("hidden")
	})
	ed.on("font-repo-download", "click", ed.downloadGoogleFontFromPanel)
	ed.on("font-repo-add", "click", ed.addFontRepoBaseFromPanel)
}

// openFontRepoPanel shows the panel and refreshes its own repository
// list (renderFontRepoList) -- called by fontpicker.go's own
// appendFontPickerMoreItem.
func (ed *editor) openFontRepoPanel() {
	ed.element("font-repo-download-status").ClassListAdd("hidden")
	ed.element("font-repo-download-name").SetValue("")
	ed.element("font-repo-url").SetValue("")
	ed.renderFontRepoList()
	ed.element("font-repo-panel").ClassListRemove("hidden")
}

// downloadFontStatus sets #font-repo-download-status' own text and
// shows it -- both downloadGoogleFontFromPanel's own success and
// failure paths report through here, so the panel always ends with
// some visible confirmation of what happened rather than silently
// succeeding or failing.
func (ed *editor) downloadFontStatus(text string) {
	el := ed.element("font-repo-download-status")
	el.SetTextContent(text)
	el.ClassListRemove("hidden")
}

// downloadGoogleFontFromPanel reads #font-repo-download-name and asks
// the *first* configured fontsBases entry (fontServerURL's own
// ?fonts=, or the first added repository if that's unset) to fetch and
// cache that family locally (gojiberry/fontserver's own POST
// /local/download) -- a no-op with a status message, not a silent
// failure, when either the field is empty or no fontserver is
// configured at all to send the request to (this feature needs a real
// fontserver on the other end; Google's own css2 endpoint that
// index.html's own <link>-based loading already uses for free has no
// "download and cache" concept of its own to ask). Reloads the whole
// font list afterward on success, the same as addFontRepoBaseFromPanel
// does, so the newly downloaded family shows up in the picker
// immediately without a manual refresh.
func (ed *editor) downloadGoogleFontFromPanel() {
	family := strings.TrimSpace(ed.element("font-repo-download-name").GetValue())
	if family == "" {
		ed.downloadFontStatus("Enter a font family name first.")
		return
	}
	if len(ed.fontsBases) == 0 {
		ed.downloadFontStatus("No font repository configured -- add one below first.")
		return
	}
	base := ed.fontsBases[0]
	ed.downloadFontStatus("Downloading " + family + "...")
	if !ed.tryBeginAsync("download-font") {
		return
	}
	go func() {
		defer ed.endAsync("download-font")
		resp, err := browser.FetchOpts(base+"/local/download?family="+url.QueryEscape(family), browser.FetchOptions{Method: "POST", Timeout: backendFetchTimeout})
		if err != nil || !resp.OK {
			ed.downloadFontStatus("Couldn't download " + family + " -- check the name and try again.")
			return
		}
		ed.downloadFontStatus(family + " downloaded.")
		ed.loadFonts()
	}()
}

// addFontRepoBaseFromPanel reads #font-repo-url, appends it to the
// persisted extra-bases list (deduped against every base already
// configured, ?fonts= included -- adding the same URL twice would just
// mean fetching and merging it twice for no benefit), and reloads the
// font list so its own catalog is merged in immediately.
func (ed *editor) addFontRepoBaseFromPanel() {
	raw := strings.TrimSpace(ed.element("font-repo-url").GetValue())
	if raw == "" {
		return
	}
	raw = strings.TrimSuffix(raw, "/")
	for _, b := range ed.fontsBases {
		if b == raw {
			ed.element("font-repo-url").SetValue("")
			return
		}
	}
	extra := loadExtraFontBases()
	extra = append(extra, raw)
	saveExtraFontBases(extra)
	ed.element("font-repo-url").SetValue("")
	ed.loadFonts()
	ed.renderFontRepoList()
}

// removeFontRepoBase drops base from the persisted extra-bases list --
// the page's own ?fonts= base (fontsBases[0] whenever fontServerURL()
// is set) is never removable this way, since it isn't part of that
// persisted list at all; reloading the page with a different URL (or
// none) is what changes it, the same as it always has been.
func (ed *editor) removeFontRepoBase(base string) {
	extra := loadExtraFontBases()
	out := extra[:0]
	for _, b := range extra {
		if b != base {
			out = append(out, b)
		}
	}
	saveExtraFontBases(out)
	ed.loadFonts()
	ed.renderFontRepoList()
}

// renderFontRepoList rebuilds #font-repo-list from loadExtraFontBases
// -- each entry gets its own Remove button (removeFontRepoBase); the
// page's own ?fonts= base isn't listed here at all (this panel only
// manages the *additional* bases a user adds at runtime, not the
// deployment's own default), with a one-line note instead when there
// are none.
func (ed *editor) renderFontRepoList() {
	list := ed.element("font-repo-list")
	releaseJSFuncs(ed.fontRepoListFuncs)
	ed.fontRepoListFuncs = nil
	list.SetInnerHTML("")

	extra := loadExtraFontBases()
	if len(extra) == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetClassName("font-repo-empty")
		empty.SetTextContent("No additional font repositories added yet.")
		list.AppendChild(empty)
		return
	}
	for _, base := range extra {
		base := base
		row := ed.document.CreateElement("div")
		row.SetClassName("font-repo-item")
		label := ed.document.CreateElement("span")
		label.SetTextContent(base)
		row.AppendChild(label)
		removeBtn, removeFn := ed.newButton("Remove", "Remove this font repository", func() {
			ed.removeFontRepoBase(base)
		})
		ed.fontRepoListFuncs = append(ed.fontRepoListFuncs, removeFn)
		row.AppendChild(removeBtn)
		list.AppendChild(row)
	}
}

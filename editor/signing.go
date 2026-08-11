//go:build js && wasm

// signing.go is the browser-side half of Digital signatures (task
// #98, ui/signingpanel.gox): generating/persisting this browser's own
// signing key, the Sign Document action, and rendering the panel's
// own fingerprint/signature list. Everything about a signature's own
// cryptography (SignDocument/VerifySignature/RemoveSignature) lives in
// model/signing.go, pure logic reachable from a native test with no
// browser at all -- this file only supplies LocalStorage-backed key
// persistence and the panel's own wiring.
//
// Unlike documentmanager.go/versions.go, nothing here needs a
// goroutine: LocalStorage access and every model/signing.go operation
// are synchronous, CPU-only work (no IndexedDB/network round trip
// involved at all), so this whole feature runs directly inside its own
// DOM event callbacks.
package editor

import (
	"crypto/ecdsa"
	"strconv"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/model"
)

// signingKeyStorageKey is where this browser's own signing key
// persists -- a plain LocalStorage key, the same "meta-information
// outlives any one document" reasoning docManagerStorageKey/
// authTokenStorageKey's own doc comments already give, since a signing
// key is this browser's own identity, not part of any one document's
// saved content (Signature.PublicKey, embedded in the document itself,
// is the only piece of key material a saved document ever carries).
const signingKeyStorageKey = "opendocs-signing-key"

// ensureSigningKey returns this browser's own signing key, generating
// and persisting a fresh one the first time it's ever needed. A
// corrupt/unparseable stored value (should never happen outside manual
// LocalStorage tampering) is treated the same as "none yet" rather
// than surfaced as an error -- generating a replacement is strictly
// more useful than refusing to sign at all.
func (ed *editor) ensureSigningKey() (*ecdsa.PrivateKey, error) {
	if stored, ok := browser.LocalStorage.Get(signingKeyStorageKey); ok && stored != "" {
		if priv, err := model.DecodeSigningKey(stored); err == nil {
			return priv, nil
		}
	}
	priv, err := model.GenerateSigningKey()
	if err != nil {
		return nil, err
	}
	encoded, err := model.EncodeSigningKey(priv)
	if err != nil {
		return nil, err
	}
	browser.LocalStorage.Set(signingKeyStorageKey, encoded)
	return priv, nil
}

// wireSigningPanel wires the toolbar's own File menu entry (opened via
// filemenu.go's own file-menu-signing handler, not here), the panel's
// own Close/Sign Document controls.
func (ed *editor) wireSigningPanel() {
	ed.on("signing-close", "click", func() {
		ed.element("signing-panel").ClassListAdd("hidden")
	})
	ed.on("signing-sign-now", "click", ed.signCurrentDocument)
}

// openSigningPanel renders the panel fresh (in case the document
// changed, invalidating an earlier signature, since it was last open)
// and shows it.
func (ed *editor) openSigningPanel() {
	releaseJSFuncs(ed.signingFuncs)
	ed.signingFuncs = nil
	ed.renderSigningList()
	ed.element("signing-panel").ClassListRemove("hidden")
}

// signCurrentDocument prompts for the signer's own name (defaulted to
// the signed-in user's own display name, commentAuthorName's own
// "You" fallback included, the same default comment.go's own Add
// Comment flow already uses), signs the live in-memory document (no
// flush-then-load race to worry about -- signing reads ed.doc directly,
// the same "marshal live memory" posture duplicateDocument's own doc
// comment explains for the same reason), and re-renders the list.
//
// An empty/cancelled prompt aborts the whole sign action rather than
// signing under a blank name -- unlike a version's own optional label
// (versions.go's saveNamedVersion, where "" is a legitimate, common
// outcome) or a form field/tag's own "leave the prior value alone"
// precedent (there's no prior value here to leave alone: this is a
// fresh action, not an edit), a signature with no identified signer
// would be actively misleading, not just unlabeled.
func (ed *editor) signCurrentDocument() {
	ed.promptText("Sign as", ed.commentAuthorName(), func(name string, ok bool) {
		if !ok || name == "" {
			return
		}
		priv, err := ed.ensureSigningKey()
		if err != nil {
			return
		}
		if _, err := model.SignDocument(ed.doc, priv, name, time.Now().UTC().Format(time.RFC3339)); err != nil {
			return
		}
		releaseJSFuncs(ed.signingFuncs)
		ed.signingFuncs = nil
		ed.renderSigningList()
		// Mutated ed.doc.Signatures directly (unlike versions.go's own
		// saveNamedVersion/deleteVersion, which act on a separate
		// VersionStore, never on ed.doc itself) -- redraw so #doc-state's
		// own signatures= field (and anything else keyed off ed.doc)
		// reflects it immediately, the same way fillFormField's own
		// ed.doc mutation is followed by a redraw.
		ed.redraw()
		ed.save()
	})
}

// removeSignatureAt deletes the signature at index after a
// confirmation prompt -- the same destructive-action posture
// deleteDocument/deleteVersion already take.
//
// Deliberately does NOT release ed.signingFuncs before its own
// renderSigningList call, unlike openSigningPanel/signCurrentDocument:
// under the common case (confirmAction's own tryNativeConfirm path),
// this runs synchronously inside the very "Remove" button's own click
// handler (renderSigningList's own removeBtn below), which is itself
// one of the funcs tracked in ed.signingFuncs -- releasing here would
// release that handler's own underlying js.Func mid-call, the same
// hazard documentmanager.go's closeDocManagerMenu doc comment covers
// in more detail. Left for the next openSigningPanel/
// signCurrentDocument to release instead, bounding rather than
// eliminating the leak from repeated Remove clicks within one open
// session. (Under confirmAction's own in-app-modal fallback -- native
// confirm() unsupported, e.g. Electron -- this callback instead runs
// later, from #confirm-ok's own separate click handler, well after
// the Remove button's own handler has already returned; the same
// non-release choice is still correct there, just no longer load-
// bearing for the reason above.)
func (ed *editor) removeSignatureAt(index int) {
	ed.confirmAction("Remove signature", "Remove this signature? This can't be undone.", "Remove", true, func() {
		if !model.RemoveSignature(ed.doc, index) {
			return
		}
		ed.renderSigningList()
		ed.redraw()
		ed.save()
	})
}

// renderSigningList rebuilds #signing-fingerprint and #signing-list
// from ed.doc's own current content/Signatures -- called on open and
// after every sign/remove, so the panel never shows a stale
// Verified/Tampered status once the underlying document (or its own
// signature list) has changed.
func (ed *editor) renderSigningList() {
	fingerprint := ed.element("signing-fingerprint")
	if hash, err := model.HashDocumentContent(ed.doc); err == nil {
		fingerprint.SetTextContent("Current content fingerprint: " + hash)
	} else {
		fingerprint.SetTextContent("")
	}

	list := ed.element("signing-list")
	list.SetInnerHTML("")
	if len(ed.doc.Signatures) == 0 {
		empty := ed.document.CreateElement("div")
		empty.SetTextContent("No signatures yet")
		empty.ClassListAdd("signing-empty")
		list.AppendChild(empty)
		return
	}
	for i, sig := range ed.doc.Signatures {
		index := i
		valid, _ := model.VerifySignature(ed.doc, sig)

		item := ed.document.CreateElement("div")
		item.ClassListAdd("signing-item")

		info := ed.document.CreateElement("div")
		label := ed.document.CreateElement("div")
		label.ClassListAdd("signing-item-label")
		label.SetTextContent(sig.SignerName)
		info.AppendChild(label)
		meta := ed.document.CreateElement("div")
		meta.ClassListAdd("signing-item-meta")
		meta.SetTextContent(formatSigningTimestamp(sig.SignedAt))
		info.AppendChild(meta)
		status := ed.document.CreateElement("div")
		if valid {
			status.ClassListAdd("signing-item-status-valid")
			status.SetTextContent("Verified -- document unchanged since signing")
		} else {
			status.ClassListAdd("signing-item-status-invalid")
			status.SetTextContent("Tampered -- document changed since signing")
		}
		info.AppendChild(status)
		item.AppendChild(info)

		removeBtn, removeFn := ed.newButton("Remove", "Remove this signature", func() { ed.removeSignatureAt(index) })
		ed.signingFuncs = append(ed.signingFuncs, removeFn)
		item.AppendChild(removeBtn)

		list.AppendChild(item)
	}
}

// formatSigningTimestamp renders a Signature.SignedAt (RFC3339) in
// local time -- the same "Jan 2, 3:04 PM" layout formatVersionTimestamp
// (versions.go) already uses for its own list. A parse failure (should
// never happen, since SignedAt is always written by signCurrentDocument
// itself) falls back to the raw string rather than panicking.
func formatSigningTimestamp(signedAt string) string {
	t, err := time.Parse(time.RFC3339, signedAt)
	if err != nil {
		return signedAt
	}
	return t.Local().Format("Jan 2, 3:04 PM")
}

// signaturesDebugSummary is #doc-state's own hook for confirming
// Sign/Remove actually reached the document, and whether every current
// signature still verifies -- "N" (count) plus "/valid" or
// "/invalid" once at least one signature exists, entirely omitted
// (empty string) for a document with none, so a test can distinguish
// "no signatures" from "0 valid" without a separate boolean field.
func (ed *editor) signaturesDebugSummary() string {
	if len(ed.doc.Signatures) == 0 {
		return ""
	}
	allValid := true
	for _, sig := range ed.doc.Signatures {
		if ok, err := model.VerifySignature(ed.doc, sig); err != nil || !ok {
			allValid = false
			break
		}
	}
	suffix := "/valid"
	if !allValid {
		suffix = "/invalid"
	}
	return strconv.Itoa(len(ed.doc.Signatures)) + suffix
}

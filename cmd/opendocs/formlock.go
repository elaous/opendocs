//go:build js && wasm && (experimental || exp_forms)

package main

import (
	"crypto"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/elaous/gojiberry/canvas"
	"github.com/elaous/gojiberry/formseal"
	"github.com/elaous/opendocs/dirclient"
	"github.com/elaous/opendocs/internal/enc"
	"github.com/elaous/xango"
)

// The key behind a lock. A lock on a form field is sealed with a key (package formseal): the field says which key locked
// it and whether it is still as it was locked, and only that key unlocks it. The key is the person's owner key when they
// have enrolled one (the encrypted store's directory), else a key of this browser for locks, made on request from the
// Forms tab: a non-extractable one where the browser can, kept for this site only. Locking without a key asks for one.

const (
	formKeyID   = "form-lock:local"       // where the browser's key is kept (the same store as the owner keys)
	formKeyText = "showcase:formlock-key" // the key as text, where the browser cannot keep it any other way
)

// formKey is the browser's key for locks.
var formKey struct {
	signer  crypto.Signer
	plain   bool
	loaded  bool
	secret  string // the backup text of a key just made, shown until hidden
	restore string
	open    bool // the restore field is open
}

// loadFormKey looks for the browser's key (once); the panel is drawn again when it is there.
func loadFormKey(renderUI func()) {
	if formKey.loaded {
		return
	}
	formKey.loaded = true
	if raw := lsGet(formKeyText); raw != "" {
		if k, err := dirclient.ImportOwnerKey(raw); err == nil {
			formKey.signer, formKey.plain = k, true
			return
		}
	}
	go func() {
		if _, w, ok, err := enc.WebOwnerLoad(formKeyID); err == nil && ok {
			formKey.signer = w
			renderUI()
		}
	}()
}

// lockSigner is the key a lock is made with now: the owner key if the person has one, else the browser's, else nil.
func (fu *formsUI) lockSigner() crypto.Signer {
	if fu.deps.Enc() != nil && fu.deps.Enc().Dir().OwnerKey() != nil {
		return fu.deps.Enc().Dir().OwnerKey()
	}
	return formKey.signer
}

// keepFormKey keeps a key made or restored from k; it reports true when the key lives in memory only.
func keepFormKey(k dirclient.OwnerKey, made bool) bool {
	signer, plain := enc.SignerFor(k)
	memoryOnly := false
	if w, ok := signer.(*enc.WebKey); ok && !plain && enc.WebOwnerSave(formKeyID, "", w) != nil {
		signer, plain, memoryOnly = k, true, true
		if made {
			formKey.secret = dirclient.ExportOwnerKey(k)
		}
	}
	if plain && !memoryOnly {
		lsSet(formKeyText, dirclient.ExportOwnerKey(k))
	} else if !plain {
		lsSet(formKeyText, "")
		if made {
			formKey.secret = dirclient.ExportOwnerKey(k)
		}
		clear(k)
	}
	formKey.signer, formKey.plain = signer, plain
	return memoryOnly
}

// createFormKey makes the browser's key.
func (fu *formsUI) createFormKey(renderUI func()) {
	go func() { // the browser's key is made by promises, which cannot be waited for on the event's own thread
		k, err := dirclient.GenerateOwnerKey()
		if err != nil {
			fu.forms.msg = err.Error()
			renderUI()
			return
		}
		fu.forms.msg = T("forms.keyMade", "A key was made. Locks you make now are sealed with it. Keep the backup: without the key a lock cannot be taken off here.")
		if keepFormKey(k, true) {
			fu.forms.msg = T("forms.keyMemoryOnly", "A key was made, but this browser cannot keep it. It lasts until you reload: save the backup now.")
		}
		fu.deps.Announce(fu.forms.msg)
		renderUI()
	}()
}

func sealProps(ff *canvas.FormFieldObject) formseal.Props {
	return formseal.Props{Kind: string(ff.Kind), Name: ff.Name, Label: ff.Label, Placeholder: ff.Placeholder, Pattern: ff.Pattern, Required: ff.Required, Options: ff.Options}
}

// lockField locks a field with the key, or says a key is needed.
func (fu *formsUI) lockField(fl *canvas.TextFlow, ff *canvas.FormFieldObject, redraw, renderUI func()) {
	signer := fu.lockSigner()
	if signer == nil {
		fu.forms.msg = T("forms.needKey", "Locking needs a key: it proves the lock is yours, and only the key takes it off. Make one with \"Make a key\" below.")
		fu.deps.Announce(fu.forms.msg)
		renderUI()
		return
	}
	go func() { // signing may wait for the browser
		sl, err := formseal.Make(signer, sealProps(ff))
		if err != nil {
			fu.forms.msg = err.Error()
			renderUI()
			return
		}
		ff.Locked, ff.LockKey, ff.LockSig = true, sl.Key, sl.Sig
		if fu.forms.target == ff && fu.forms.edit {
			fu.forms.edit = false
		}
		fl.Touch()
		redraw()
		renderUI()
	}()
}

// unlockField takes a lock off when the key that made it is held; a lock without a seal (made before keys) comes off
// for the owner.
func (fu *formsUI) unlockField(fl *canvas.TextFlow, ff *canvas.FormFieldObject, redraw, renderUI func()) {
	if ff.LockKey != "" && !formseal.Holds(fu.lockSigner(), formseal.Seal{Key: ff.LockKey, Sig: ff.LockSig}) {
		fu.forms.msg = fmt.Sprintf(T("forms.wrongKey", "This field was locked with another key (%s). Only that key takes the lock off."), formseal.Fingerprint(ff.LockKey))
		fu.deps.Announce(fu.forms.msg)
		renderUI()
		return
	}
	ff.Locked, ff.LockKey, ff.LockSig = false, "", ""
	fl.Touch()
	redraw()
	renderUI()
}

// signerFingerprint is the short form of a signer's public key.
func signerFingerprint(s crypto.Signer) string {
	pub, ok := s.Public().(ed25519.PublicKey)
	if !ok {
		return ""
	}
	return formseal.Fingerprint(base64.StdEncoding.EncodeToString(pub))
}

// sealNote says in words who locked a field and whether it still is as it was locked ("" for a field without a seal).
func sealNote(ff *canvas.FormFieldObject) (text string, broken bool) {
	if ff.LockKey == "" {
		return "", false
	}
	fp := formseal.Fingerprint(ff.LockKey)
	if !formseal.Verify(formseal.Seal{Key: ff.LockKey, Sig: ff.LockSig}, sealProps(ff)) {
		return fmt.Sprintf(T("forms.sealBroken", "The seal does not match: this field was changed after it was locked with key %s."), fp), true
	}
	return fmt.Sprintf(T("forms.sealed", "Locked with key %s; the field is as it was locked."), fp), false
}

// formKeyPanel is the part of the Forms tab about the key: what locks are made with, a button to make one, a backup shown
// once, and a way to restore one.
func (fu *formsUI) formKeyPanel(renderUI func()) []xango.Node {
	var nodes []xango.Node
	if s := fu.lockSigner(); s != nil {
		who := T("forms.keyBrowser", "this browser's key")
		if fu.deps.Enc() != nil && fu.deps.Enc().Dir().OwnerKey() != nil {
			who = T("forms.keyOwner", "your owner key")
		}
		fp := signerFingerprint(s)
		nodes = append(nodes, para("forms-key", fmt.Sprintf(T("forms.keyIs", "Locks are made with %s (%s)."), who, fp), false))
		if formKey.secret != "" && who == T("forms.keyBrowser", "this browser's key") {
			nodes = append(nodes,
				para("forms-key-backup-about", T("forms.keyBackup", "Backup of the key. It is shown once; keep it where only you can read it."), false),
				xango.El("textarea", []xango.Attr{xango.A("id", "forms-key-backup"), xango.A("readonly", "readonly"), xango.A("rows", "3"), xango.A("spellcheck", "false"), xango.A("aria-label", T("forms.keyBackupLabel", "Backup of the key")), xango.A("style", "width:100%;box-sizing:border-box;font-family:monospace;font-size:12px")}, xango.Text(formKey.secret)),
				btn("forms-key-hide", T("forms.keyHide", "I have saved it"), func() { formKey.secret = ""; renderUI() }, false))
		}
		return nodes
	}
	nodes = append(nodes,
		para("forms-nokey", T("forms.noKey", "Locking a field needs a key: it proves the lock is yours, and only the key takes it off."), false),
		btn("forms-create-key", T("forms.makeKey", "Make a key"), func() { fu.createFormKey(renderUI) }, false),
		btn("forms-restore-key", T("forms.restoreKey", "Restore a key from its backup"), func() { formKey.open = !formKey.open; renderUI() }, false))
	if formKey.open {
		nodes = append(nodes,
			lineInput("forms-restore-text", T("forms.restoreText", "The backup text"), formKey.restore, "", func(v string) { formKey.restore = v }),
			btn("forms-restore-go", T("forms.restoreGo", "Restore"), func() {
				k, err := dirclient.ImportOwnerKey(strings.TrimSpace(formKey.restore))
				if err != nil {
					fu.forms.msg = T("forms.restoreBad", "That is not a backup of a key.")
					renderUI()
					return
				}
				go func() {
					memoryOnly := keepFormKey(k, false)
					formKey.restore, formKey.open = "", false
					fu.forms.msg = T("forms.restored", "The key was restored.")
					if memoryOnly {
						fu.forms.msg = T("forms.restoredMemoryOnly", "The key was restored, but this browser cannot keep it: it lasts until you reload or lock.")
					}
					renderUI()
				}()
			}, false))
	}
	return nodes
}

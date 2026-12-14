//go:build js && wasm

package enc

import (
	"context"
	"errors"
	"strings"

	"github.com/elaous/gojiberry/auth/passkey/client"
	"github.com/elaous/gojiberry/docstore/encrypt"
	"github.com/elaous/gojiberry/saver"
	"github.com/elaous/gojiberry/transfer"
	"github.com/elaous/opendocs/encstore"
	"github.com/elaous/opendocs/internal/uikit"
)

// passkeyFailed turns a failed ceremony into what the person is told. A closed prompt is a notice,
// not silence and not an alarm; the other failures say what happened and what to do.
func (e *UI) passkeyFailed(err error) error {
	switch {
	case errors.Is(err, client.ErrTimedOut):
		return &ShownError{Msg: uikit.T("enc.passkey.timedOut", "The passkey prompt timed out before anything was chosen. Nothing was changed: try again."), Err: err}
	case errors.Is(err, client.ErrNotVerified):
		return &ShownError{Msg: uikit.T("enc.passkey.notVerified", "The authenticator could not verify you (a wrong PIN or fingerprint, or no screen lock is set up on this device). Nothing was changed."), Err: err}
	case errors.Is(err, client.ErrCancelled):
		e.notice = uikit.T("enc.passkey.cancelled", "The passkey prompt was closed or refused, so nothing was changed. If you did not close it, the authenticator may not have been able to verify you, or the prompt may have timed out: try again.")
		return ErrHandled
	case errors.Is(err, client.ErrNoPRF):
		e.noPRF = true
		return &ShownError{Msg: uikit.T("enc.passkey.noPRF", "This passkey cannot be used to encrypt (the authenticator does not support the PRF extension). A passkey for this site was still created on it: delete it in your browser's or authenticator's passkey settings (it is called \"%s\"). Use another passkey, an SSH key or a recovery key instead.", uikit.T("enc.passkeyUser", "Showcase owner")), Err: err}
	case errors.Is(err, client.ErrPRFLength):
		return &ShownError{Msg: uikit.T("enc.passkey.prfLength", "This passkey answered in a form that cannot be used to encrypt. Use another passkey, an SSH key or a recovery key."), Err: err}
	case errors.Is(err, client.ErrAlreadyRegistered):
		return &ShownError{Msg: uikit.T("enc.passkey.already", "This device already has a passkey for this site; use another device or another security key."), Err: err}
	case errors.Is(err, client.ErrInsecureContext):
		return &ShownError{Msg: uikit.T("enc.passkey.insecure", "Passkeys work only on https pages and on localhost, for the page's own domain."), Err: err}
	case errors.Is(err, client.ErrUnsupportedAuthenticator):
		return &ShownError{Msg: uikit.T("enc.passkey.unsupported", "This authenticator cannot make the passkey the page asked for (a discoverable passkey with user verification)."), Err: err}
	}
	return Explain(err)
}

// run is pending.Run with the page's errors in the interface's language and handled stops dropped.
func (e *UI) run(f func(ctx context.Context) error) { e.pending.Run(e.wrapDo(f)) }

// wrapDo is run for an operation a component calls itself (it runs it under e.pending).
func (e *UI) wrapDo(f func(ctx context.Context) error) func(ctx context.Context) error {
	return func(ctx context.Context) error {
		err := f(ctx)
		if e.swap != nil {
			e.swap()
		}
		if errors.Is(err, ErrHandled) {
			return nil
		}
		return Explain(err)
	}
}

// --- the passkey ceremony ---

// makePasskey makes (or, after a derivation that failed, reuses) this device's passkey and derives
// the owner key from it. A passkey that was made and could not be used yet is remembered
// (pendingCred) so retrying does not make another one; Forget drops it.
func (e *UI) makePasskey(ctx context.Context) (encstore.NewKey, error) {
	e.notice = ""
	if e.pendingCred == "" {
		id, err := client.CreateLocal(ctx, Slot(), uikit.T("enc.passkeyRP", "Gojiberry showcase"), uikit.T("enc.passkeyUser", "Showcase owner"))
		if err != nil {
			return encstore.NewKey{}, e.passkeyFailed(err)
		}
		e.pendingCred = id
	}
	_, secret, err := client.DeriveKey(ctx, e.pendingCred, encrypt.PRFSalt)
	if err != nil {
		return encstore.NewKey{}, e.passkeyFailed(err)
	}
	k, err := encstore.NewPasskeyKey(secret, uikit.T("enc.passkeyLabel", "My passkey"))
	clear(secret) // the secret is the root of the key: do not keep it around
	if err != nil {
		return encstore.NewKey{}, err
	}
	return k, nil
}

func (e *UI) forgetPasskey() {
	prev := e.pendingCred
	e.pendingCred, e.noPRF = "", false
	if prev != "" && client.LocalCredential(Slot()) == prev {
		client.ForgetLocal(Slot())
	}
	e.notice = uikit.T("enc.passkey.forgotten", "Forgotten here. The passkey is still in your authenticator: delete it in your browser's or authenticator's passkey settings if you do not want it.")
	e.render()
}

// --- unlock and lock ---

// afterUnlock shows the real names of the confidential documents and folders now that they can
// be read, on the target in use.
func (e *UI) afterUnlock(ctx context.Context) error {
	if t, _ := e.Host.Session().Where(); t != Target() {
		return nil
	}
	list, trashed, folders, err := e.Host.Session().Saver.Overview(ctx, Target())
	if err != nil {
		return err
	}
	for _, en := range append(list, trashed...) {
		if en.Protection == saver.ProtectionE2EE {
			_ = e.Host.Session().Reveal(ctx, en.ID) // best effort: one that no key opens stays under its placeholder
		}
	}
	for _, f := range folders {
		if f.Protection == saver.ProtectionE2EE {
			_ = e.Host.Session().RevealFolder(ctx, f.ID)
		}
	}
	return e.Host.Session().Refresh(ctx)
}

// lockNow forgets the keys and everything on screen that they opened: the document in the editor
// and what the session knows of it (its name, ID, tag filter, revealed names), the lists' real names
// and what the People tab showed.
func (e *UI) lockNow() {
	e.store.Lock()
	e.prep, e.peopleKey, e.unlockRecovery, e.sharedFor, e.shared, e.myAdded = nil, nil, "", "", nil, nil
	e.draft, e.confirm, e.docConfidential, e.removedNotice = "", "", false, ""
	e.Host.Session().Forget()
	e.Host.Session().Clear()
	if e.Host.ClearEditor != nil {
		e.Host.ClearEditor()
	}
}

// hasUnsavedEdits says whether the document in the editor holds changes that are not stored.
func (e *UI) hasUnsavedEdits() bool {
	switch e.Host.Session().SaveState() {
	case saver.SaveUnsaved, saver.SaveSaving, saver.SaveFailed:
		return true
	}
	return false
}

// lockDiscard locks without saving: the one way to drop unsaved changes on purpose.
func (e *UI) lockDiscard() {
	e.lockNow()
	e.run(e.Host.Session().Refresh)
}

// askLockDiscard asks before lockDiscard: what was changed since the last save is lost.
func (e *UI) askLockDiscard() {
	e.Host.Session().Asker.AskWith(uikit.T("enc.lockDiscard", "Lock and discard unsaved changes"),
		uikit.T("enc.lockDiscardConfirm", "Discard the changes you have not saved, close the document and lock? What you changed since the last save is lost and cannot be brought back."),
		e.lockDiscard)
	e.render()
}

// encLock locks the store. With edits that are not saved it asks first (Save and lock): locking
// closes the document, and would drop them.
func (e *UI) encLock() {
	if e.hasUnsavedEdits() {
		e.Host.Session().Asker.AskWith(uikit.T("enc.saveAndLock", "Save and lock"),
			uikit.T("enc.lockUnsaved", "The document that is open has changes that are not saved. Locking closes it. Save it and lock, or cancel to keep working."),
			func() {
				e.run(func(ctx context.Context) error {
					if err := e.Host.Session().Save(ctx); err != nil {
						return err // not locked: nothing is lost
					}
					e.lockNow()
					return e.Host.Session().Refresh(ctx)
				})
			})
		e.render()
		return
	}
	e.lockNow()
	e.run(e.Host.Session().Refresh)
}

func (e *UI) encUnlockPasskey() {
	e.notice = ""
	e.run(func(ctx context.Context) error {
		_, secret, err := client.DeriveLocal(ctx, Slot(), encrypt.PRFSalt)
		if err != nil {
			return e.passkeyFailed(err)
		}
		if err := e.store.UnlockPasskey(secret); err != nil { // clears secret on every path
			return err
		}
		return e.afterUnlock(ctx)
	})
}

func (e *UI) encUnlockRecovery() {
	key := strings.TrimSpace(e.unlockRecovery)
	e.run(func(ctx context.Context) error {
		if err := e.store.UnlockRecovery(key); err != nil {
			return err
		}
		e.unlockRecovery = ""
		return e.afterUnlock(ctx)
	})
}

func (e *UI) encUnlockSSH() {
	transfer.PickFile("", func(_ string, data []byte, err error) {
		e.run(func(ctx context.Context) error {
			defer clear(data) // the private key file: dropped on every path (UnlockSSH clears it too); the run is asynchronous, so it is dropped here, not in the callback
			if err != nil {
				return err
			}
			if err := e.store.UnlockSSH(data); err != nil {
				var fu *encstore.FirstUseError
				if errors.As(err, &fu) {
					e.firstUse = fu // nothing is unlocked: the person is asked to check the list first
					return nil
				}
				return err
			}
			e.firstUse = nil
			return e.afterUnlock(ctx)
		})
	})
}

// --- turning encryption on ---

// encEnable is the setup form's button. With a recovery key chosen it only makes the key and shows
// its secret (nothing is committed); the person confirms they saved it, and encCommit does the
// rest. Without one it commits at once.
func (e *UI) encEnable() {
	e.notice = ""
	if e.prep == nil && e.wantRecover {
		k, secret, err := encstore.NewRecoveryKey(uikit.T("enc.recoveryLabel", "Recovery key"))
		if err != nil {
			e.run(func(context.Context) error { return err })
			return
		}
		e.prep = &prepared{key: k, secret: secret}
		e.render()
		return
	}
	e.encCommit()
}

// encCommit makes the passkey (if chosen), takes the SSH key, and turns encryption on with them and
// the recovery key whose secret was confirmed.
func (e *UI) encCommit() {
	want := struct {
		passkey bool
		ssh     string
	}{e.wantPasskey && client.Supported(), strings.TrimSpace(e.sshPub)}
	e.run(func(ctx context.Context) error {
		var keys []encstore.NewKey
		if want.passkey {
			k, err := e.makePasskey(ctx)
			if err != nil {
				return err
			}
			keys = append(keys, k)
		}
		if e.prep != nil {
			rk := e.prep.key
			rk.SecretSaved = e.prep.acked
			rk.Forget = len(keys) > 0 // the passkey unlocks; the recovery key is for the day it is lost
			keys = append(keys, rk)
		}
		if want.ssh != "" {
			k, err := encstore.NewSSHKey(want.ssh)
			if err != nil {
				return err
			}
			keys = append(keys, k)
		}
		if len(keys) == 0 {
			return encstore.ErrNoKeys
		}
		if err := e.store.Enable(ctx, encstore.Options{AcceptPasskeyOnly: e.passkeyAck}, keys...); err != nil {
			return err // the passkey (if made) stays pending: retrying does not make another
		}
		e.setup, e.sshPub, e.prep, e.pendingCred, e.passkeyAck, e.noPRF = false, "", nil, "", false, false
		e.sharedFor = ""
		e.Retarget()
		return e.Host.Session().Refresh(ctx)
	})
}

// --- turning it off, erasing, recovering ---

// encDisable turns encryption off: the store must be unlocked and have nothing confidential.
func (e *UI) encDisable() {
	e.run(func(ctx context.Context) error {
		if !e.store.Unlocked() {
			return errors.New(uikit.T("enc.unlockFirst", "Unlock the store first: turning encryption off decrypts what is saved."))
		}
		list, trashed, folders, err := e.Host.Session().Saver.Overview(ctx, Target())
		if err != nil {
			return err
		}
		for _, en := range append(list, trashed...) {
			if en.Protection == saver.ProtectionE2EE {
				return encstore.ErrConfidentialLeft
			}
		}
		for _, f := range folders {
			if f.Protection == saver.ProtectionE2EE {
				return encstore.ErrConfidentialLeft
			}
		}
		if err := e.store.Disable(ctx); err != nil {
			return err
		}
		client.ForgetLocal(Slot())
		forgetStoreMemory()
		e.Retarget()
		e.Host.Session().Forget()
		e.prep, e.peopleKey, e.sharedFor, e.shared, e.myAdded = nil, nil, "", nil, nil
		return e.Host.Session().Refresh(ctx)
	})
}

// encErase deletes the encrypted store's documents and forgets its keys.
func (e *UI) encErase() {
	e.run(func(ctx context.Context) error {
		if err := e.store.Erase(ctx); err != nil {
			return err
		}
		client.ForgetLocal(Slot())
		forgetStoreMemory()
		e.eraseTyping, e.eraseWord, e.setup, e.broken = false, "", false, nil
		e.prep, e.peopleKey, e.pendingCred, e.noPRF = nil, nil, "", false
		e.Retarget()
		e.lockNow()
		e.notice = uikit.T("enc.erased", "The encrypted store was erased. Other places you saved to were not touched. A passkey you used stays in your authenticator: delete it there if you do not want it.")
		return e.Host.Session().Refresh(ctx)
	})
}

// encRecover finishes or undoes a change that was cut short.
func (e *UI) encRecover(finish bool) {
	e.run(func(ctx context.Context) error {
		if err := e.store.Recover(ctx, finish); err != nil {
			if errors.Is(err, encstore.ErrConfigChanged) && !errors.Is(err, encstore.ErrStaleConfig) {
				return &ShownError{Msg: uikit.T("enc.err.journalRefused", "This unfinished change is not vouched for by the key unlocked here: it does not belong to this store's keys, so it may not have been made by you. Unlock with another key of the store, undo it, or erase the store."), Err: err}
			}
			return err
		}
		e.sharedFor = ""
		e.Retarget()
		if finish {
			e.notice = uikit.T("enc.recovered", "The change was finished.")
		} else {
			e.notice = uikit.T("enc.undone", "The change was undone: the store is as it was before.")
		}
		return e.Host.Session().Refresh(ctx)
	})
}

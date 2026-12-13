// Package enc holds what the encrypted-store tab says: the errors of the store, the passkey client and the key
// directory, put into the interface's language.
package enc

import (
	"errors"
	"strings"

	"github.com/elaous/gojiberry/docstore"
	"github.com/elaous/gojiberry/docstore/encrypt"
	"github.com/elaous/opendocs/dirclient"
	"github.com/elaous/opendocs/encstore"
	"github.com/elaous/opendocs/internal/uikit"
)

// ErrHandled says a step stopped for a reason the page already put on screen (a notice): the caller
// returns it and Run drops it.
var ErrHandled = errors.New("handled")

// ShownError is an error with the words to show; the original stays reachable (errors.Is).
type ShownError struct {
	Msg string
	Err error
}

func (s *ShownError) Error() string { return s.Msg }

func (s *ShownError) Unwrap() error { return s.Err }

// UserMessage says the text is already in words for a person: components.ExplainError shows it and keeps the
// original error's text behind "Details".
func (s *ShownError) UserMessage() string { return s.Msg }

// Explain puts the errors this page knows into the interface's language; others pass as they are, and
// components.ExplainError gives them a generic message with the text behind "Details".
func Explain(err error) error {
	if err == nil || errors.Is(err, ErrHandled) {
		return err
	}
	var shown *ShownError
	if errors.As(err, &shown) {
		return err // already in words
	}
	var nr *encstore.NoRoomError
	var ur *encstore.UnreadableError
	var msg string
	switch {
	case errors.Is(err, encstore.ErrRollbackFailed):
		cause := strings.TrimSpace(strings.TrimPrefix(err.Error(), encstore.ErrRollbackFailed.Error()))
		msg = uikit.T("enc.err.rollbackFailed", "The change failed and could not be undone completely. Reload this page: the store will offer to finish the change or undo it.") + " " + cause
	case errors.As(err, &nr):
		msg = uikit.T("enc.err.noRoom", "There is not enough room in the browser's storage: about %d more bytes are needed and about %d are free. Nothing was changed. Download your documents and delete what you do not need, then try again.", nr.Need, nr.Free)
	case errors.As(err, &ur):
		msg = uikit.T("enc.err.unreadable", "%d stored files cannot be opened with the keys unlocked here, so the change would lose them. Nothing was changed. Unlock with another key, or erase the store if its keys are lost.", len(ur.IDs))
	case errors.Is(err, encstore.ErrLocked):
		msg = uikit.T("enc.err.locked", "The store is locked. Unlock it with one of its keys first.")
	case errors.Is(err, encstore.ErrNotAKey):
		msg = uikit.T("enc.err.notAKey", "That is not one of this store's keys.")
	case errors.Is(err, encstore.ErrStaleConfig):
		msg = uikit.T("enc.err.stale", "The keys of this store were changed in another tab or window since this page loaded, so this tab does nothing with them. Reload the page.")
	case errors.Is(err, encstore.ErrConfigChanged):
		msg = uikit.T("enc.err.configChanged", "The key configuration on this device was changed since this key last opened the store, so it was not unlocked. If you did not change it, someone who can write this site's storage did: do not use the store here.")
	case errors.Is(err, encstore.ErrInterrupted):
		msg = uikit.T("enc.err.interrupted", "An earlier change to this store's keys did not finish. Finish it or undo it first.")
	case errors.Is(err, encstore.ErrStopped):
		msg = uikit.T("enc.err.stopped", "Stopped. Nothing was changed: the keys are as they were.")
	case errors.Is(err, encstore.ErrSecretNotSaved):
		msg = uikit.T("enc.err.secretNotSaved", "The recovery key's secret has not been saved: confirm that you saved it first.")
	case errors.Is(err, encstore.ErrPasskeyOnly):
		msg = uikit.T("enc.err.passkeyOnly", "Passkeys alone are refused unless you accept that losing them loses every document in this store.")
	case errors.Is(err, encstore.ErrLastOwner):
		msg = uikit.T("enc.err.lastOwner", "That is the store's only key.")
	case errors.Is(err, encstore.ErrWouldLoseRecovery):
		msg = uikit.T("enc.err.wouldLoseRecovery", "That would leave only passkeys: keep a recovery key or an SSH key.")
	case errors.Is(err, encstore.ErrUseAnotherKey):
		msg = uikit.T("enc.err.useAnotherKey", "Unlock the store with a different key to do that.")
	case errors.Is(err, encstore.ErrNoSuchOwner):
		msg = uikit.T("enc.err.noSuchOwner", "That key is not one of the store's.")
	case errors.Is(err, encstore.ErrKeyTwice):
		msg = uikit.T("enc.err.keyTwice", "That key is already one of the store's, or was given twice.")
	case errors.Is(err, encstore.ErrNoKeys):
		msg = uikit.T("enc.chooseKey", "Choose at least one key: a passkey, a recovery key or an SSH public key.")
	case errors.Is(err, encstore.ErrAlreadyOn):
		msg = uikit.T("enc.err.alreadyOn", "Encryption is already on.")
	case errors.Is(err, encstore.ErrDisabled):
		msg = uikit.T("enc.err.disabled", "Encryption is not on for this store.")
	case errors.Is(err, encstore.ErrNothingPending):
		msg = uikit.T("enc.err.nothingPending", "There is no unfinished change.")
	case errors.Is(err, encstore.ErrConfidentialLeft):
		msg = uikit.T("enc.confidentialLeft", "Make the confidential documents and folders not confidential first: turning encryption off would leave their names and files unreadable.")
	case errors.Is(err, encrypt.ErrNeedSecondRecipient):
		msg = uikit.T("enc.err.needSecond", "A passkey cannot be the only key: add a recovery key or an SSH key too")
	case errors.Is(err, encrypt.ErrFingerprint):
		msg = uikit.T("enc.badFingerprint", "That is not the fingerprint of this key")
	case errors.Is(err, docstore.ErrStorageFull):
		msg = uikit.T("enc.err.storageFull", "The browser's storage is full. Nothing was changed.")
	}
	if msg == "" {
		return err
	}
	return &ShownError{Msg: msg, Err: err}
}

// DirError puts the directory's failures in the interface's language.
func DirError(err error) error {
	var msg string
	switch {
	case errors.Is(err, dirclient.ErrNoDirectory):
		msg = uikit.T("dir.err.none", "That server has no key directory (its directory routes are absent), so keys cannot be looked up or published there.")
	case errors.Is(err, dirclient.ErrSignInRequired):
		msg = uikit.T("dir.err.signIn", "The key directory needs a signed-in account: set a session token below.")
	case errors.Is(err, dirclient.ErrNotAllowed):
		msg = uikit.T("dir.err.notAllowed", "This account may not do that: the directory needs an account with a verified e-mail from an identity provider (a passkey account cannot look up or publish).")
	case errors.Is(err, dirclient.ErrProofRequired):
		msg = uikit.T("dir.err.proof", "The directory wants proof that you hold this key, and it is locked: unlock it (with its passkey or key file) and publish again.")
	case errors.Is(err, dirclient.ErrBadProof):
		msg = uikit.T("dir.err.badProof", "The directory did not accept the proof that you hold this key.")
	case errors.Is(err, dirclient.ErrOwnerRequired):
		msg = uikit.T("dir.err.owner", "This address has an owner key, so the directory only takes entries signed by it. Make or restore its owner key in the settings below.")
	case errors.Is(err, dirclient.ErrRateLimited):
		msg = uikit.T("dir.err.rate", "The key directory is rate limited: try again in a minute.")
	default:
		return Explain(err)
	}
	return &ShownError{Msg: msg, Err: err}
}

// SeqNote warns when the log number of an unsigned row is not the one the first look showed.
func SeqNote(k dirclient.Key) string {
	if !k.SeqChanged {
		return ""
	}
	return uikit.T("dir.seqChanged", "The directory now names another log entry for this key than before. Nothing signs that number for an address without an owner key: it may be a republication, or the server naming another entry.")
}

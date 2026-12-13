//go:build js && wasm

package main

import (
	"github.com/elaous/opendocs/internal/searchindex"
	"github.com/elaous/opendocs/internal/speechstore"
	"github.com/elaous/opendocs/internal/uikit"
)

// speechKeyFor is the key the Speech tab's kept data is sealed under, with the vault, or why there is none. With an
// encrypted store it is the unlocked owner key's (so a locked store keeps and reads nothing); without one, the
// per-device key the browser holds non-extractable (see internal/speechstore).
func (u *ui) speechKeyFor() ([]byte, searchindex.SealedVault, string) {
	var secret []byte
	if e := u.enc; e != nil && (e.broken != nil || e.store.Enabled()) {
		if e.broken != nil {
			return nil, nil, uikit.T("speech.keepBroken", "The encrypted store cannot be read, so nothing is kept.")
		}
		s, ok := e.store.SearchSecret()
		if !ok {
			return nil, nil, uikit.T("speech.keepLocked", "Unlock the encrypted store first: recordings are kept sealed under its key.")
		}
		secret = s
	} else {
		s, err := deviceSecret()
		if err != nil {
			return nil, nil, uikit.T("speech.keepNoKey", "This browser cannot hold a key for them, so they are not kept.")
		}
		secret = s
	}
	key, err := speechstore.SealKey(secret)
	if err != nil {
		return nil, nil, uikit.T("speech.keepNoKey", "This browser cannot hold a key for them, so they are not kept.")
	}
	return key, idbVault{}, ""
}

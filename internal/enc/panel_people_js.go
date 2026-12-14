//go:build js && wasm

package enc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/elaous/gojiberry/auth/passkey/client"
	"github.com/elaous/gojiberry/components"
	"github.com/elaous/gojiberry/docstore/encrypt"
	"github.com/elaous/gojiberry/saver"
	"github.com/elaous/gojiberry/transfer"
	"github.com/elaous/opendocs/encstore"
	"github.com/elaous/opendocs/internal/localstore"
	"github.com/elaous/opendocs/internal/uikit"
	"github.com/elaous/xango"
)

// encPeopleOrNone is encPeople, or nothing while encryption is off.
func (e *UI) PeopleOrNone() xango.Node {
	if !e.store.Enabled() {
		// Without encryption there are no keys to show, but the server is still set here: it is also
		// where documents can be saved to (Save tab, "Save to").
		return xango.Frag(e.dir.SettingsPanel()...)
	}
	return e.encPeople()
}

// ownerList says a list of owner keys in words, with the fingerprint of each: what a journal would
// make the store's keys, shown so the person can tell their own keys from someone else's.
func ownerList(list []encstore.Owner) string {
	var parts []string
	for _, o := range list {
		parts = append(parts, fmt.Sprintf("%s (%s, %s)", o.Label, o.Kind, o.Fingerprint()))
	}
	return strings.Join(parts, "; ")
}

// --- the People tab ---

func recipientRows(rs []encrypt.Recipient) []components.RecipientRow {
	var out []components.RecipientRow
	for _, r := range rs {
		out = append(out, components.RecipientRow{Label: r.Label, Type: r.Type, Fingerprint: r.Fingerprint})
	}
	return out
}

func parseRecipient(text string) (encrypt.Recipient, error) {
	if strings.HasPrefix(strings.TrimSpace(text), "age1") {
		return encrypt.ParseAgeRecipient(text)
	}
	return encrypt.ParseSSHRecipient(text)
}

// ownerRows are the store's keys with whether each can be removed and why not.
func (e *UI) ownerRows() []components.RecipientRow {
	rows := recipientRows(e.store.Recipients())
	used := lastUsedHere()
	if Target() == "server" && e.store.Unlocked() && !e.usesLoaded {
		e.usesLoaded = true
		go e.refreshDeviceUses(context.Background())
	}
	for i := range rows {
		if u, ok := e.deviceUses[rows[i].Fingerprint]; ok && Target() == "server" {
			// A record in the store says it for every device that shares it.
			device := u.Device
			if device == "" {
				device = uikit.T("enc.anotherDevice", "a device without a name")
			}
			rows[i].Detail = uikit.T("enc.lastUsedOn", "Last used on %s: %s", device, u.At.Local().Format("2006-01-02 15:04"))
		} else if t, ok := used[rows[i].Fingerprint]; ok {
			rows[i].Detail = uikit.T("enc.lastUsedHere", "Last used in this browser: %s", t.Format("2006-01-02"))
		} else {
			rows[i].Detail = uikit.T("enc.neverUsedHere", "Not used in this browser")
		}
		err := e.store.CanRemoveOwner(rows[i].Fingerprint)
		rows[i].CanRemove = err == nil
		if err != nil {
			rows[i].RemoveBlocked = Explain(err).Error()
		}
	}
	return rows
}

// refreshDeviceUses reads the records of when each key last unlocked the store, from every device
// that shares it, and draws the list again.
func (e *UI) refreshDeviceUses(ctx context.Context) {
	uses, err := e.store.DeviceUses(ctx)
	if err != nil {
		return
	}
	m := make(map[string]encrypt.DeviceUse, len(uses))
	for _, u := range uses {
		m[u.Fingerprint] = u
	}
	e.deviceUses = m
	e.render()
}

// deviceLabelNodes is the field that names this device in the records other devices read (only for a
// store on a server, where there are other devices).
func (e *UI) deviceLabelNodes() []xango.Node {
	if Target() != "server" {
		return nil
	}
	return []xango.Node{xango.El("label", []xango.Attr{xango.A("style", "display:block;font-size:12px;margin:6px 0")},
		xango.Text(uikit.T("enc.deviceLabel", "Name this device (your other devices see it next to the keys it used)")),
		xango.El("input", []xango.Attr{xango.A("type", "text"), xango.A("id", "enc-device-label"), xango.A("maxlength", "60"), xango.A("value", localstore.Get(DeviceLabelKey)),
			xango.A("autocomplete", "off"), xango.A("style", "width:100%;box-sizing:border-box"),
			xango.On("input", func(ev xango.Event) { localstore.Set(DeviceLabelKey, xango.EventValue[string](ev)) })}))}
}

// refreshShared reads the current document's list of keys (and whether it is confidential) in the
// background when something it depends on changed.
func (e *UI) refreshShared() {
	id := e.Host.Session().ID()
	key := fmt.Sprintf("%s|%v|%d", id, e.store.Unlocked(), len(e.store.Owners()))
	if key == e.sharedFor {
		return
	}
	e.sharedFor = key
	go func() {
		ctx := context.Background()
		conf, rows := false, []components.RecipientRow(nil)
		if id != "" {
			if en, err := e.Host.Session().Saver.Get(ctx, Target(), id); err == nil {
				conf = en.Protection == saver.ProtectionE2EE
			}
			if sh, err := e.store.Sharing(); err == nil && conf {
				own := map[string]bool{}
				for _, o := range e.store.Recipients() {
					own[o.Fingerprint] = true
				}
				if list, err := sh.List(ctx, id); err == nil {
					for _, s := range list {
						if !own[s.Fingerprint] {
							row := components.RecipientRow{Label: s.Label, Type: s.Type, Fingerprint: s.Fingerprint}
							e.dir.Decorate(&row, true)
							rows = append(rows, row)
						}
					}
				}
			}
		}
		e.docConfidential, e.shared = conf, rows
		e.render()
	}()
}

// encPeople is the keys control of the People tab: the store's owner keys, with "Add my passkey",
// "Create a recovery key", removing and replacing keys (the same host code as
// examples/people-keys-demo, over the encrypted store), and, for a confidential document, who it is
// shared with.
func (e *UI) encPeople() xango.Node {
	e.refreshShared()
	unlocked := e.store.Unlocked() && !e.store.Interrupted()
	docID := e.Host.Session().ID()
	props := components.RecipientsProps{
		Owner: e.ownerRows(), Shared: e.shared,
		Pending: e.pending, Ask: e.Host.Session().Asker.Ask,
		Confidential: true, SecondKeyMessage: uikit.T("enc.err.needSecond", "A passkey cannot be the only key: add a recovery key or an SSH key too"),
		PasskeySupported: client.Supported(),
		Copy:             func(text string) { e.Host.Session().Copy(text) },
		Download:         func(name, text string) { transfer.Download(name, "text/plain", []byte(text)) },
	}
	var note string
	switch {
	case e.store.Interrupted():
		note = uikit.T("enc.peopleInterrupted", "A change to the keys did not finish (Save tab): finish it or undo it before changing keys here.")
	case !unlocked:
		note = uikit.T("enc.peopleLocked", "Unlock the store (Save tab) to add keys or share documents.")
	default:
		props.AddMyPasskey, props.MyPasskeyAdded = e.wrapDo(e.addMyPasskey), e.myAdded
		props.RemoveOwner = func(ctx context.Context, fp string) error {
			return e.wrapDo(func(ctx context.Context) error { return e.removeOwner(ctx, fp) })(ctx)
		}
		props.ReplaceOwner = func(ctx context.Context, fp string) error {
			return e.wrapDo(func(ctx context.Context) error { return e.replacePasskey(ctx, fp) })(ctx)
		}
		if !e.store.HasKind(encstore.KindRecovery) || e.peopleKey != nil {
			props.CreateRecoveryKey = func(ctx context.Context) (string, error) { return e.prepareRecoveryKey() }
			props.OnRecoveryKey = func(string) { e.render() }
			props.CommitRecoveryKey = e.wrapDo(e.commitRecoveryKey)
			props.CancelRecoveryKey = func() { e.peopleKey = nil; e.render() }
			props.OnRecoveryAcknowledge = func(on bool) {
				if e.peopleKey != nil {
					e.peopleKey.acked = on
				}
				e.render()
			}
			if e.peopleKey != nil {
				props.RecoverySecret, props.RecoveryAcknowledged = e.peopleKey.secret, e.peopleKey.acked
			}
		}
		props.OnRecoveryDone = nil
		switch {
		case docID == "":
			note = uikit.T("enc.peopleNoDoc", "Save the document to share it with other keys.")
		case !e.docConfidential:
			note = uikit.T("enc.peopleNotConfidential", "This document is encrypted to your keys. Make it confidential (Save tab) to share it with other keys.")
		default:
			props.Draft, props.Confirm = e.draft, e.confirm
			if strings.TrimSpace(e.draft) != "" {
				if r, err := parseRecipient(e.draft); err == nil {
					props.Parsed = &components.RecipientRow{Label: r.Label, Type: r.Type, Fingerprint: r.Fingerprint}
					e.dir.Decorate(props.Parsed, false)
				} else {
					props.ParseError = err.Error()
				}
			}
			props.OnDraft = func(k, c string) { e.draft, e.confirm = k, c; e.render() }
			props.Add = func(ctx context.Context, key, confirm string) error {
				return e.wrapDo(func(ctx context.Context) error {
					r, err := parseRecipient(key)
					if err != nil {
						return err
					}
					sh, err := e.store.Sharing()
					if err != nil {
						return err
					}
					if err := sh.Add(ctx, docID, r, confirm); err != nil {
						return err
					}
					e.dir.AdoptMarks(r.Fingerprint)
					e.draft, e.confirm, e.sharedFor = "", "", ""
					return nil
				})(ctx)
			}
			props.Remove = func(ctx context.Context, fp string) (int, error) {
				sh, err := e.store.Sharing()
				if err != nil {
					return 0, Explain(err)
				}
				n, err := sh.Remove(ctx, docID, fp)
				e.sharedFor = ""
				return n, Explain(err)
			}
			props.OnRemoved = func(_ string, n int) { e.removedNotice = components.RemovedNotice(n) }
			props.Notice = e.removedNotice
		}
		e.dir.Wire(&props)
	}
	nodes := []xango.Node{components.Recipients(props)}
	nodes = append(nodes, e.rekeyProgress()...)
	nodes = append(nodes, e.deviceLabelNodes()...)
	nodes = append(nodes, e.Host.KeyList()...)
	nodes = append(nodes, e.dir.SettingsPanel()...)
	if note != "" {
		nodes = append([]xango.Node{uikit.Para("enc-people-note", note, false)}, nodes...)
	}
	if e.notice != "" && e.tabIsPeople() {
		nodes = append([]xango.Node{xango.El("p", []xango.Attr{xango.A("id", "enc-people-message"), xango.A("role", "status"), xango.A("style", "font-size:13px")}, xango.Text(e.notice))}, nodes...)
	}
	return xango.El("div", []xango.Attr{xango.A("id", "enc-people"), xango.A("style", "margin-top:1.2em")}, nodes...)
}

func (e *UI) tabIsPeople() bool { return e.Host.Tab() == "people" }

func (e *UI) addMyPasskey(ctx context.Context) error {
	if e.store.HasKind(encstore.KindPasskey) {
		return errors.New(uikit.T("enc.havePasskey", "Your passkey is already one of this store's keys."))
	}
	k, err := e.makePasskey(ctx)
	if err != nil {
		return err
	}
	if err := e.store.AddOwner(ctx, k); err != nil {
		return err // the passkey stays pending: pressing the button again does not make another
	}
	e.pendingCred = ""
	row := components.RecipientRow{Label: k.Label, Type: k.Recipient.Type, Fingerprint: k.Recipient.Fingerprint}
	e.myAdded, e.sharedFor = &row, ""
	return nil
}

// replacePasskey swaps the passkey for a new one in one transaction. The slot that remembers which
// passkey to ask is put back if the swap fails, so the next unlock still asks the one that works.
func (e *UI) replacePasskey(ctx context.Context, fp string) error {
	prev := client.LocalCredential(Slot())
	id, err := client.CreateLocal(ctx, Slot(), uikit.T("enc.passkeyRP", "Gojiberry showcase"), uikit.T("enc.passkeyUser", "Showcase owner"))
	if err != nil {
		client.SetLocalCredential(Slot(), prev)
		return e.passkeyFailed(err)
	}
	restore := func() { client.SetLocalCredential(Slot(), prev) }
	_, secret, err := client.DeriveKey(ctx, id, encrypt.PRFSalt)
	if err != nil {
		restore()
		return e.passkeyFailed(err)
	}
	k, err := encstore.NewPasskeyKey(secret, uikit.T("enc.passkeyLabel", "My passkey"))
	clear(secret)
	if err != nil {
		restore()
		return err
	}
	if err := e.store.ReplaceOwner(ctx, fp, k); err != nil {
		restore()
		return err
	}
	e.sharedFor, e.myAdded = "", nil
	e.removedNotice = uikit.T("enc.replaced", "The passkey was replaced: the new one opens the store from now on. The old one is still in your authenticator: delete it in your browser's or authenticator's passkey settings.")
	return e.Host.Session().Refresh(ctx)
}

func (e *UI) removeOwner(ctx context.Context, fp string) error {
	if err := e.store.RemoveOwner(ctx, fp); err != nil {
		return err
	}
	e.sharedFor, e.myAdded = "", nil
	e.removedNotice = uikit.T("enc.keyRemoved", "The key was removed and everything saved was encrypted again without it. Whoever held it keeps what they already read or copied.")
	if !e.store.HasKind(encstore.KindPasskey) {
		client.ForgetLocal(Slot())
	}
	return e.Host.Session().Refresh(ctx)
}

// prepareRecoveryKey makes a recovery key and returns its secret to be shown. Nothing is added to
// the store: commitRecoveryKey does that once the person confirmed they saved the secret.
func (e *UI) prepareRecoveryKey() (string, error) {
	k, secret, err := encstore.NewRecoveryKey(uikit.T("enc.recoveryLabel", "Recovery key"))
	if err != nil {
		return "", err
	}
	e.peopleKey = &prepared{key: k, secret: secret}
	return secret, nil
}

func (e *UI) commitRecoveryKey(ctx context.Context) error {
	p := e.peopleKey
	if p == nil {
		return nil
	}
	k := p.key
	k.SecretSaved, k.Forget = p.acked, true // another key is unlocked; this one is for the day it is lost
	if err := e.store.AddOwner(ctx, k); err != nil {
		return err // the secret stays on screen: it can be tried again
	}
	e.peopleKey = nil
	e.sharedFor = ""
	return nil
}

func lastUsedHere() map[string]time.Time {
	out := map[string]time.Time{}
	var raw map[string]string
	if json.Unmarshal([]byte(localstore.Get(KeysUsedKey())), &raw) != nil {
		return out
	}
	for fp, v := range raw {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			out[fp] = t
		}
	}
	return out
}

// hookStore connects the store's hooks to the page: a key that unlocks is noted as used here, and a
// change that re-encrypts the store reports its progress.
func (e *UI) hookStore() {
	e.store.ConfirmFirstUse = true
	var known []string
	if json.Unmarshal([]byte(localstore.Get(TrustedListsKey())), &known) == nil {
		for _, d := range known {
			e.store.TrustList(d)
		}
	}
	e.store.OnTrust = func(d string) {
		var k []string
		_ = json.Unmarshal([]byte(localstore.Get(TrustedListsKey())), &k)
		if !slices.Contains(k, d) {
			b, _ := json.Marshal(append(k, d))
			localstore.Set(TrustedListsKey(), string(b))
		}
	}
	e.store.OnUnlock = func(o encstore.Owner) {
		fp := o.Fingerprint()
		if fp == "" {
			return
		}
		raw := map[string]string{}
		_ = json.Unmarshal([]byte(localstore.Get(KeysUsedKey())), &raw)
		raw[fp] = time.Now().UTC().Format(time.RFC3339)
		b, _ := json.Marshal(raw)
		localstore.Set(KeysUsedKey(), string(b))
		if Target() == "server" {
			// The store is on a server that other devices use too: leave a record of this use in it (encrypted
			// to the store's keys), so each device can say when the others last used each key.
			go func() {
				ctx := context.Background()
				if err := e.store.RecordUse(ctx, o, localstore.Get(DeviceLabelKey), time.Now()); err == nil {
					e.refreshDeviceUses(ctx)
				}
			}()
		}
	}
	e.store.Progress = func(done, total int) {
		e.rekeyDone, e.rekeyTotal = done, total
		if done >= total {
			e.rekeyDone, e.rekeyTotal = 0, 0
		}
		e.render()
	}
}

// rekeyProgress is the status line while the store is being encrypted again: "Encrypting again: 3 of 12
// documents".
func (e *UI) rekeyProgress() []xango.Node {
	if e.rekeyTotal == 0 {
		return nil
	}
	return []xango.Node{
		xango.El("p", []xango.Attr{xango.A("id", "enc-progress"), xango.A("role", "status")},
			xango.Text(uikit.T("enc.progress", "Encrypting again: %d of %d documents", e.rekeyDone, e.rekeyTotal))),
		// Stop puts everything back and leaves the keys as they were; it is on while the change runs.
		uikit.Button("enc-stop", uikit.T("enc.stop", "Stop and put everything back"), func() { e.store.Stop() }, false),
	}
}

// forgetStoreMemory drops what this browser remembers about a store that is gone: the key lists the
// person confirmed, when each key was used and when the recovery key was checked.
func forgetStoreMemory() {
	for _, k := range []string{TrustedListsKey(), KeysUsedKey(), RecoveryCheckedKey(), RecoverySnoozeKey()} {
		localstore.Set(k, "")
	}
}

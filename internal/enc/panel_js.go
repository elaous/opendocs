//go:build js && wasm

package enc

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"syscall/js"
	"time"

	"github.com/elaous/gojiberry/auth/passkey/client"
	"github.com/elaous/gojiberry/components"
	"github.com/elaous/gojiberry/docstore"
	"github.com/elaous/gojiberry/docstore/encrypt"
	"github.com/elaous/gojiberry/saver"
	"github.com/elaous/gojiberry/transfer"
	"github.com/elaous/opendocs/encstore"
	"github.com/elaous/opendocs/internal/localstore"
	"github.com/elaous/opendocs/internal/policy"
	"github.com/elaous/opendocs/internal/uikit"
	"github.com/elaous/xango"
)

// The "Encrypt this store" switch of the Save tab and the key controls of the People tab: the
// browser target (localStorage) wrapped in encrypt.Adapter by the encstore package, with the
// owner's keys set up here, in the page. A static page has no server for a passkey to sign in
// to, so the passkey is a local one (client.CreateLocal / DeriveKey): the browser's
// authenticator derives the encryption key, nothing is sent anywhere. Encryption is OFF unless
// the person turns it on; the keys' public halves are kept on this device (enc.ConfigKey()), the
// private side is in memory only, while unlocked.
//
// Every change to the keys is a transaction in encstore (a journal, each file read back, the old
// state put back on failure); this file is the screens around it: a recovery key's secret is
// shown and confirmed BEFORE anything is committed, a passkey alone needs an explicit
// acknowledgement, a change that was cut short is finished or undone from the panel, and a store
// whose keys are all lost can be erased.

const BrowserLabel = "This browser (localStorage)"

// prepared is a recovery key that was made and whose secret is on screen: it is not an owner key
// until the person has said they saved the secret and confirmed.
type prepared struct {
	key    encstore.NewKey
	secret string
	acked  bool
}

// PanelHost is what the panel needs from the page around it.
type PanelHost struct {
	Session       func() *saver.Session
	ClearEditor   func()
	Tab           func() string
	KeyList       func() []xango.Node
	KeyListImport func() []xango.Node
	PrintSheet    func(label, secret string)
	Location      func() []xango.Node
}

// encUI is the encryption state of the page.
type UI struct {
	Host    PanelHost
	store   *encstore.Store
	browser docstore.Adapter // where the store lives: this browser's storage or a server (see encscope.go)
	pending *components.Pending
	render  func()

	setup                    bool // the switch was turned on and the form is open
	wantPasskey, wantRecover bool
	sshPub                   string
	passkeyAck               bool      // the person accepted that a passkey alone puts every document at risk
	prep                     *prepared // setup: the recovery key waiting for its secret to be confirmed
	pendingCred              string    // a passkey that was made and could not be used yet: retry or forget it
	noPRF                    bool      // the authenticator made a passkey that cannot encrypt: the person has to delete it
	unlockRecovery           string
	notice                   string

	eraseTyping bool // the first question was answered: the word is asked
	eraseWord   string

	// broken is why the key configuration cannot be trusted (encstore.ErrConfigMissing: it is gone
	// over encrypted files; encstore.ErrConfigCorrupt: it cannot be read): the store is read-only
	// and the panel offers a restore or Erase, never "encryption off".
	broken                error
	restoreRecover        string                  // the recovery key typed to restore with
	firstUse              *encstore.FirstUseError // an SSH unlock that waits for the person to confirm the key list's fingerprint
	rekeyDone, rekeyTotal int                     // while a change re-encrypts the store: documents done and to do (0 total: none)
	checkRecovery         string                  // the recovery key typed to be checked (never kept past the check)
	checkMsg              string                  // the answer to the last check
	checkOK               bool

	// the People tab: the current document's keys
	sharedFor       string
	docConfidential bool
	shared          []components.RecipientRow
	draft, confirm  string
	myAdded         *components.RecipientRow
	removedNotice   string
	peopleKey       *prepared // the recovery key being added from the People tab

	dir Dir

	keyListDraft string // a key list pasted from another device, not yet used

	// deviceUses are the records of when each key last unlocked a store kept on a server, from all the
	// devices that share it; usesLoaded says they were asked for since the store was unlocked.
	deviceUses map[string]encrypt.DeviceUse
	usesLoaded bool

	// swap makes the saver use the store's adapter as it stands now (set by the page): called after
	// every change, so a change that left the store interrupted, or one that finished, is followed.
	swap func()
}

// readEncConfig reads the key configuration. Nothing stored is an empty Config and no error;
// something stored that cannot be read is an error (a corrupt configuration is not "encryption
// off").
func readEncConfig() (cfg encstore.Config, err error) {
	defer func() {
		if recover() != nil {
			cfg, err = encstore.Config{}, errors.New("the browser's storage could not be read")
		}
	}()
	v := js.Global().Get("localStorage").Call("getItem", ConfigKey())
	if v.IsNull() || v.IsUndefined() {
		return encstore.Config{}, nil
	}
	if err := json.Unmarshal([]byte(v.String()), &cfg); err != nil {
		return encstore.Config{}, err
	}
	return cfg, nil
}

func WriteConfig(cfg encstore.Config) (err error) {
	defer func() {
		if recover() != nil {
			err = errors.New(uikit.T("enc.err.keyList", "The browser refused to keep the key list."))
		}
	}()
	ls := js.Global().Get("localStorage")
	if len(cfg.Owners) == 0 && cfg.Pending == nil {
		ls.Call("removeItem", ConfigKey())
		ls.Call("removeItem", SealedKey())
		return nil
	}
	b, _ := json.Marshal(cfg)
	ls.Call("setItem", ConfigKey(), string(b))
	ls.Call("setItem", SealedKey(), "1")
	return nil
}

// reloadEncConfig is what the store compares its own Config with before every write: whatever is
// stored now, or an empty Config when it cannot be read (the store that started with a configuration
// it could not read has an empty one too).
func reloadEncConfig() (encstore.Config, error) {
	c, _ := readEncConfig()
	return c, nil
}

func encSealedHint() bool {
	defer func() { _ = recover() }()
	v := js.Global().Get("localStorage").Call("getItem", SealedKey())
	return !v.IsNull() && !v.IsUndefined() && v.String() == "1"
}

func newEncStore(browser docstore.Adapter, cfg encstore.Config) (*encstore.Store, error) {
	st, err := encstore.New(browser, Target(), cfg)
	if err != nil {
		return nil, err
	}
	// Capacity is counted in the characters localStorage keeps (some browsers count 2 bytes each):
	// 5 Mi characters is the least any of them gives.
	st.Persist, st.Reload = WriteConfig, reloadEncConfig
	if Target() == "browser" {
		st.Capacity = 5 << 20 // a server has no such limit
	}
	return st, nil
}

// newEncOff is the page with encryption off after the key list could not be read: why is the
// notice the Save tab shows. (Kept for a configuration that parses but cannot be used.)
func NewOff(browser docstore.Adapter, render func(), why error) (*UI, error) {
	st, err := newEncStore(browser, encstore.Config{})
	if err != nil {
		return nil, err
	}
	e := &UI{store: st, browser: browser, render: render, notice: uikit.T("enc.err.keyListRead", "The saved key list could not be read: ") + why.Error()}
	e.hookStore()
	e.pending = components.NewPending(render)
	e.dir = NewDir()
	e.hostDir()
	return e, nil
}

func New(browser docstore.Adapter, render func()) (*UI, error) {
	cfg, rerr := readEncConfig()
	why := encstore.Inspect(context.Background(), browser, cfg, rerr)
	if why == nil && len(cfg.Owners) == 0 && cfg.Pending == nil && encSealedHint() {
		why = encstore.ErrConfigMissing // set once, and the configuration is gone: not "off"
	}
	if why != nil {
		cfg = encstore.Config{} // nothing is trusted: the store stays read-only until restored or erased
	}
	st, err := newEncStore(browser, cfg)
	if err != nil {
		return nil, err
	}
	e := &UI{store: st, browser: browser, render: render, wantPasskey: client.Supported(), wantRecover: true, broken: why}
	e.hookStore()
	e.pending = components.NewPending(render)
	e.dir = NewDir()
	e.hostDir()
	return e, nil
}

// target is the browser target as it stands: the encrypted adapter when encryption is on.
func (e *UI) Target() saver.Target {
	if e.broken != nil {
		return saver.Target{Name: Target(), Label: Label(uikit.T("enc.browserLabelBroken", "This browser (read-only: key configuration lost)"), "%s (read-only: key configuration lost)"), Adapter: encstore.ReadOnly(e.browser, e.broken), Capacity: Capacity()}
	}
	if e.store.Enabled() {
		return saver.Target{Name: Target(), Label: Label(uikit.T("enc.browserLabel", "This browser (encrypted)"), "%s (encrypted)"), Adapter: e.store.Adapter(), Capacity: Capacity()}
	}
	return saver.Target{Name: Target(), Label: Label(BrowserLabel, "%s"), Adapter: e.browser, Capacity: Capacity()}
}

// state is what #state says about it, for the e2e test.
func (e *UI) State() map[string]any {
	kinds := []string{}
	for _, o := range e.store.Owners() {
		kinds = append(kinds, o.Kind)
	}
	return map[string]any{"enabled": e.store.Enabled(), "unlocked": e.store.Unlocked(), "owners": kinds, "setup": e.setup,
		"interrupted": e.store.Interrupted(), "prepared": e.prep != nil, "pendingPasskey": e.pendingCred != "",
		"secretShown": e.prep != nil || e.peopleKey != nil, "stale": e.store.Stale(), "broken": e.brokenKind(),
		"dir": map[string]any{"url": e.dir.URL(), "offer": e.dir.Offer(), "host": e.dir.Hostname(), "tokenSet": e.dir.Token() != "", "refused": e.dir.Refused()}}
}

// brokenKind names why the configuration cannot be trusted for the e2e test: "", "missing" or "corrupt".
func (e *UI) brokenKind() string {
	switch {
	case errors.Is(e.broken, encstore.ErrConfigMissing):
		return "missing"
	case e.broken != nil:
		return "corrupt"
	}
	return ""
}

func (e *UI) Retarget() { e.Host.Session().Saver.AddTarget(e.Target()) }

// secretBox shows a recovery key before it is committed: the secret, Copy and Download, a
// confirmation that it was saved, and the button that adds the key. The key is not an owner key
// until that button is pressed, which needs the confirmation.
func (e *UI) secretBox(prefix string, p *prepared, commitLabel string, commit, cancel func()) xango.Node {
	return xango.El("div", []xango.Attr{xango.A("id", prefix+"-box"), xango.A("style", "border:1px solid #d97706;border-radius:6px;padding:8px;margin:8px 0")},
		uikit.Para(prefix+"-warning", uikit.T("enc.recoveryWarning", "This is your recovery key. It is shown only now. Keep it offline (print it or store it in a password manager). We cannot recover it: if you lose it and your passkey, what you made confidential is lost."), true),
		uikit.Textarea(prefix+"-secret", uikit.T("enc.recoverySecret", "Recovery key (secret)"), p.secret, "", "2", func(string) {}),
		xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:6px;margin-top:6px")},
			uikit.Button(prefix+"-copy", uikit.T("enc.copy", "Copy"), func() { e.Host.Session().Copy(p.secret) }, false),
			uikit.Button(prefix+"-download", uikit.T("enc.download", "Download"), func() { transfer.Download("recovery-key.txt", "text/plain", []byte(p.secret+"\n")) }, false),
			uikit.Button(prefix+"-print", uikit.T("enc.printSheet", "Print a sheet"), func() { e.Host.PrintSheet(uikit.T("enc.recoveryLabel", "Recovery key"), p.secret) }, false)),
		uikit.Para(prefix+"-notyet", uikit.T("enc.notYet", "Nothing has been changed yet: the key is added only when you confirm below."), false),
		xango.El("div", []xango.Attr{xango.A("id", prefix+"-ack")}, components.Checkbox(components.CheckboxProps{
			Label: uikit.T("enc.ackSaved", "I have saved this recovery key somewhere safe"), Checked: p.acked,
			OnChange: func(on bool) { p.acked = on; e.render() }})),
		xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:6px;margin-top:6px")},
			uikit.Button(prefix+"-commit", commitLabel, commit, !p.acked || e.pending.Busy()),
			uikit.Button(prefix+"-cancel", uikit.T("enc.cancelKey", "Cancel: do not add it"), cancel, e.pending.Busy())))
}

// encPanel is the "Encrypt this store" control above the save form.
func (e *UI) Panel() xango.Node {
	if e.broken != nil {
		return e.encBrokenPanel()
	}
	enabled, unlocked := e.store.Enabled(), e.store.Unlocked()
	var kids []xango.Node
	if e.store.Stale() {
		kids = append(kids, e.stalePanel()...)
	}
	kids = append(kids, xango.El("div", []xango.Attr{xango.A("id", "enc-switch-box")}, components.Switch(components.SwitchProps{
		Label: uikit.T("enc.switch", "Encrypt this store"), Checked: enabled || e.setup, Disabled: e.pending.Busy(),
		OnChange: func(on bool) {
			switch {
			case on && !enabled:
				e.setup = true
				e.render()
			case !on && enabled:
				e.Host.Session().Asker.AskWith(uikit.T("enc.turnOff", "Turn off encryption"),
					uikit.T("enc.confirmOff", "Turn off encryption? Everything saved in this browser is decrypted and stored as plain text again, and the keys are forgotten here. Documents that are confidential must be made not confidential first."),
					e.encDisable)
				e.render()
			case !on:
				e.setup, e.prep = false, nil
				e.render()
			}
		}})))
	switch {
	case enabled:
		kids = append(kids, e.encStatus(unlocked)...)
	case e.setup:
		kids = append(kids, e.encSetup()...)
	default:
		kids = append(kids, uikit.Para("enc-hint", uikit.T("enc.hint", "Off by default. When on, everything saved in this browser is encrypted to keys only you hold, so a copy of the browser's storage holds no document text. The catalog stays readable: the names, tags, sizes and times of ordinary documents are visible to anyone who can read this browser's storage. Documents you make confidential also hide their names and tags."), false))
	}
	if e.prep != nil && !enabled {
		kids = append(kids, e.secretBox("enc-recovery", e.prep, uikit.T("enc.commit", "Add this key and turn on encryption"), e.encCommit, func() { e.prep = nil; e.render() }))
	}
	if e.pendingCred != "" || e.noPRF {
		kids = append(kids, e.orphanPasskey()...)
	}
	if enabled {
		kids = append(kids, e.encErasePanel()...)
	}
	if err := e.pending.Err(); err != nil {
		kids = append(kids, components.ErrorView("enc-error", err))
	} else if e.notice != "" {
		kids = append(kids, xango.El("p", []xango.Attr{xango.A("id", "enc-message"), xango.A("role", "status"), xango.A("style", "font-size:13px")}, xango.Text(e.notice)))
	}
	return xango.El("div", []xango.Attr{xango.A("id", "enc-panel"), xango.A("style", "margin-bottom:1em")}, kids...)
}

// stalePanel is shown by a tab whose key configuration was changed elsewhere: it is locked and
// refuses every change until the page is reloaded.
func (e *UI) stalePanel() []xango.Node {
	return []xango.Node{
		uikit.Para("enc-stale", uikit.T("enc.stale", "The keys of this store were changed in another tab or window since this page loaded. This tab is locked so it cannot overwrite that change: reload the page."), true),
		uikit.Button("enc-reload", uikit.T("enc.reload", "Reload the page"), func() { js.Global().Get("location").Call("reload") }, false)}
}

// watchEncConfig locks this tab when another one changes the key configuration (the browser's
// storage event, which fires in the other tabs of the origin, not in the one that wrote).
func (e *UI) WatchConfig() {
	cb := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) == 0 {
			return nil
		}
		key := args[0].Get("key")
		if key.IsNull() || key.IsUndefined() || key.String() == ConfigKey() {
			e.encConfigChanged()
		}
		return nil
	})
	js.Global().Call("addEventListener", "storage", cb) // kept for the life of the page
}

// encConfigChanged is the storage event's work: the store checks whether the stored configuration is
// still its own and, if not, locks; the editor is cleared like on any lock.
func (e *UI) encConfigChanged() {
	e.store.ConfigChangedElsewhere()
	if e.store.Stale() {
		e.lockNow()
		e.notice = ""
		e.render()
	}
}

// orphanPasskey explains a passkey that was made and is not in use: retry it, or forget it.
func (e *UI) orphanPasskey() []xango.Node {
	if e.pendingCred == "" {
		return []xango.Node{uikit.Para("enc-orphan", uikit.T("enc.orphanNoPRF", "A passkey was made on your authenticator but cannot encrypt (no PRF). Delete it in your browser's or authenticator's passkey settings."), true),
			uikit.Button("enc-orphan-forget", uikit.T("enc.orphanDismiss", "Dismiss"), e.forgetPasskey, false)}
	}
	return []xango.Node{
		uikit.Para("enc-orphan", uikit.T("enc.orphan", "A passkey was made on this device but not used yet, so nothing was changed. You can try it again (no new passkey is made), or forget it here and delete it in your browser's or authenticator's passkey settings."), false),
		xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:6px")},
			uikit.Button("enc-orphan-retry", uikit.T("enc.orphanRetry", "Try the passkey again"), func() {
				if e.store.Enabled() {
					e.render() // the retry is the action that needed it: Add my passkey (People tab)
					return
				}
				e.encCommit()
			}, e.pending.Busy()),
			uikit.Button("enc-orphan-forget", uikit.T("enc.orphanForget", "Forget it"), e.forgetPasskey, e.pending.Busy()))}
}

// encBrokenPanel is what the Save tab shows when the key configuration is gone (over encrypted
// files) or cannot be read: not "encryption off", but a read-only store with the ways out, which
// are a restore from a key that opens the files, or Erase.
func (e *UI) encBrokenPanel() xango.Node {
	title := uikit.T("enc.missingTitle", "Configuration missing: encrypted files found")
	if e.brokenKind() == "corrupt" {
		title = uikit.T("enc.corruptTitle", "The key configuration could not be read")
	}
	kids := []xango.Node{
		uikit.Para("enc-broken", title, true),
		uikit.Para("enc-broken-text", uikit.T("enc.brokenText", "The documents in this browser's store are encrypted, but the list of their keys is gone or damaged, so this page does not know the store's keys. The store is read-only: nothing new is saved here (saving plain text next to the ciphertext would be wrong). If you hold one of the store's keys, restore from the files: that key opens them and becomes the store's only key (add the others again afterwards; files whose lists were signed by another key than the one you restore with may not restore, and then only Erase is left). Otherwise erase the store."), false)}
	kids = append(kids, e.Host.KeyListImport()...)
	if client.Supported() && client.LocalCredential(Slot()) != "" {
		kids = append(kids, uikit.Button("enc-restore-passkey", uikit.T("enc.restorePasskey", "Restore with my passkey"), func() {
			e.encRestore(func(ctx context.Context) (encstore.NewKey, error) {
				_, secret, err := client.DeriveLocal(ctx, Slot(), encrypt.PRFSalt)
				if err != nil {
					return encstore.NewKey{}, e.passkeyFailed(err)
				}
				defer clear(secret)
				return encstore.NewPasskeyKey(secret, uikit.T("enc.passkeyLabel", "My passkey"))
			})
		}, e.pending.Busy()))
	}
	kids = append(kids,
		uikit.Textarea("enc-restore-recovery-input", uikit.T("enc.recoveryInput", "Recovery key"), e.restoreRecover, "AGE-SECRET-KEY-1…", "2", func(v string) { e.restoreRecover = v; e.render() }),
		uikit.Button("enc-restore-recovery", uikit.T("enc.restoreRecovery", "Restore with the recovery key"), func() {
			secret := strings.TrimSpace(e.restoreRecover)
			e.encRestore(func(context.Context) (encstore.NewKey, error) {
				return encstore.RecoveryKeyFromSecret(uikit.T("enc.recoveryLabel", "Recovery key"), secret)
			})
		}, e.pending.Busy() || strings.TrimSpace(e.restoreRecover) == ""),
		uikit.Button("enc-restore-ssh", uikit.T("enc.restoreSSH", "Restore with an SSH private key file…"), func() {
			transfer.PickFile("", func(_ string, data []byte, err error) {
				e.encRestore(func(context.Context) (encstore.NewKey, error) {
					defer clear(data)
					if err != nil {
						return encstore.NewKey{}, err
					}
					return encstore.SSHKeyFromPrivate(data)
				})
			})
		}, e.pending.Busy()))
	kids = append(kids, e.encErasePanel()...)
	if err := e.pending.Err(); err != nil {
		kids = append(kids, components.ErrorView("enc-error", err))
	} else if e.notice != "" {
		kids = append(kids, xango.El("p", []xango.Attr{xango.A("id", "enc-message"), xango.A("role", "status"), xango.A("style", "font-size:13px")}, xango.Text(e.notice)))
	}
	return xango.El("div", []xango.Attr{xango.A("id", "enc-panel"), xango.A("style", "margin-bottom:1em")}, kids...)
}

// encRestore rebuilds the configuration from the key make returns (encstore.Store.Restore), leaves
// the store unlocked with it and shows the names it opens.
func (e *UI) encRestore(make func(ctx context.Context) (encstore.NewKey, error)) {
	e.run(func(ctx context.Context) error {
		k, err := make(ctx)
		if err != nil {
			return err
		}
		if err := e.store.Restore(ctx, k); err != nil {
			return err
		}
		e.broken, e.restoreRecover, e.sharedFor = nil, "", ""
		e.Retarget()
		e.notice = uikit.T("enc.restored", "Restored: this key opens the store and is now its only key. Add your other keys again in the People tab.")
		return e.afterUnlock(ctx)
	})
}

// encErasePanel is "Erase the encrypted store": the way out when every key is lost. Two questions:
// a confirmation that says what it does, and the word typed.
func (e *UI) encErasePanel() []xango.Node {
	word := uikit.T("enc.eraseWord", "ERASE")
	nodes := []xango.Node{
		xango.El("div", []xango.Attr{xango.A("id", "enc-erase-box"), xango.A("style", "margin-top:10px;border-top:1px solid #d1d5db;padding-top:8px")},
			uikit.Para("enc-erase-hint", uikit.T("enc.eraseHint", "Lost every key? Without a key nothing here can be read, and nothing can bring it back. Erasing deletes everything this browser store holds (documents, versions, folders, the catalog) and forgets its keys, so you can start again. It touches nothing saved anywhere else (memory, a folder on this computer, a server)."), false),
			uikit.Button("enc-erase", uikit.T("enc.erase", "Erase the encrypted store…"), func() {
				e.Host.Session().Asker.AskWith(uikit.T("enc.erase", "Erase the encrypted store…"),
					uikit.T("enc.eraseConfirm", "Erase the encrypted store? Every document, version and folder saved in this browser's encrypted store is deleted for good. This cannot be undone, and nothing can read them afterwards, with or without a key. Other places you saved to are not touched."),
					func() { e.eraseTyping = true; e.render() })
				e.render()
			}, e.pending.Busy()))}
	if e.eraseTyping {
		typed := policy.EraseWordMatches(e.eraseWord, word)
		nodes = append(nodes, xango.El("div", []xango.Attr{xango.A("id", "enc-erase-typing"), xango.A("style", "margin-top:6px")},
			xango.El("label", []xango.Attr{xango.A("style", "font-size:13px;display:block")}, xango.Text(uikit.T("enc.eraseType", "Type %s to confirm:", word))),
			xango.El("input", []xango.Attr{xango.A("type", "text"), xango.A("id", "enc-erase-word"), xango.A("value", e.eraseWord), xango.A("autocomplete", "off"),
				xango.A("aria-label", uikit.T("enc.eraseTypeLabel", "Word typed to confirm erasing")),
				xango.On("input", func(ev xango.Event) { e.eraseWord = xango.EventValue[string](ev); e.render() })}),
			xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:6px;margin-top:6px")},
				uikit.Button("enc-erase-go", uikit.T("enc.eraseGo", "Erase everything"), e.encErase, !typed || e.pending.Busy()),
				uikit.Button("enc-erase-cancel", uikit.T("enc.cancel", "Cancel"), func() { e.eraseTyping, e.eraseWord = false, ""; e.render() }, false))))
	}
	return nodes
}

// encSetup is the form that chooses the owner's keys.
func (e *UI) encSetup() []xango.Node {
	supported := client.Supported()
	passkeyOn := e.wantPasskey && supported
	locked := e.prep != nil // the secret is on screen: the choice is made
	var rows []xango.Node
	rows = append(rows, uikit.Para("enc-intro", uikit.T("enc.intro", "Choose the keys that open this store. The private side stays with you; this page keeps only the public halves, and forgets the private ones when you lock it. Everything saved here is encrypted to these keys, so what you choose is what keeps your documents readable."), false))
	pk := components.Checkbox(components.CheckboxProps{Label: uikit.T("enc.optPasskey", "A passkey on this device (needs the PRF extension)"), Checked: passkeyOn, Disabled: !supported || locked,
		OnChange: func(on bool) { e.wantPasskey = on; e.render() }})
	rows = append(rows, xango.El("div", []xango.Attr{xango.A("id", "enc-opt-passkey")}, pk))
	if !supported {
		rows = append(rows, uikit.Para("enc-unsupported", uikit.T("enc.noPasskeys", "Passkeys need a secure page (https or localhost) and a browser that supports them."), false))
	}
	rows = append(rows, xango.El("div", []xango.Attr{xango.A("id", "enc-opt-recovery")}, components.Checkbox(components.CheckboxProps{
		Label: uikit.T("enc.optRecovery", "A recovery key, shown once"), Checked: e.wantRecover, Disabled: locked, OnChange: func(on bool) { e.wantRecover = on; e.render() }})))
	rows = append(rows,
		xango.El("label", []xango.Attr{xango.A("style", "font-size:13px;display:block;margin-top:6px")}, xango.Text(uikit.T("enc.optSSH", "An SSH public key (ed25519), optional:"))),
		uikit.Textarea("enc-ssh", uikit.T("enc.sshPublic", "SSH public key"), e.sshPub, "ssh-ed25519 AAAA… you@laptop", "2", func(v string) { e.sshPub = v; e.render() }))
	passkeyOnly := passkeyOn && !e.wantRecover && strings.TrimSpace(e.sshPub) == ""
	if passkeyOnly {
		rows = append(rows,
			uikit.Para("enc-second", uikit.T("enc.passkeyOnlyWarn", "A passkey alone is risky. In this store EVERY document is encrypted to your keys, not only the confidential ones: if you lose the passkey (a new device, a reset, deleting it), everything saved here becomes unreadable for good. A recovery key (or an SSH key) is the way back. We strongly recommend choosing one above."), true),
			xango.El("div", []xango.Attr{xango.A("id", "enc-passkey-ack")}, components.Checkbox(components.CheckboxProps{
				Label: uikit.T("enc.passkeyOnlyAck", "I understand: if I lose the passkey, all documents in this store are lost. Use the passkey alone anyway."), Checked: e.passkeyAck,
				OnChange: func(on bool) { e.passkeyAck = on; e.render() }})))
	}
	if !locked {
		rows = append(rows, uikit.Button("enc-enable", uikit.T("enc.enable", "Turn on encryption"), e.encEnable, e.pending.Busy() || (passkeyOnly && !e.passkeyAck)))
	}
	return rows
}

// encStatus is the state of an encrypted store: locked or not, and how to change that.
func (e *UI) encStatus(unlocked bool) []xango.Node {
	var rows []xango.Node
	state := uikit.T("enc.locked", "Locked")
	if unlocked {
		state = uikit.T("enc.unlocked", "Unlocked")
	}
	head := []xango.Node{xango.El("strong", []xango.Attr{xango.A("id", "enc-status"), xango.A("role", "status"), xango.A("aria-live", "polite")}, xango.Text(state))}
	if unlocked && !e.store.Interrupted() {
		head = append(head, uikit.Button("enc-lock", uikit.T("enc.lock", "Lock"), e.encLock, false))
		if e.hasUnsavedEdits() {
			head = append(head, uikit.Button("enc-lock-discard", uikit.T("enc.lockDiscard", "Lock and discard unsaved changes"), e.askLockDiscard, e.pending.Busy()))
		}
	}
	rows = append(rows, xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:8px;align-items:center;margin:6px 0")}, head...))
	var kinds []string
	for _, o := range e.store.Owners() {
		kinds = append(kinds, o.Label+" ("+o.Kind+")")
	}
	rows = append(rows, uikit.Para("enc-owners", uikit.T("enc.keys", "Keys")+": "+strings.Join(kinds, ", "), false))
	rows = append(rows, e.rekeyProgress()...)
	if len(e.store.Owners()) > 0 {
		rows = append(rows, uikit.Para("enc-list-fingerprint", uikit.T("enc.listFingerprint", "Key list fingerprint: %s", e.store.ListFingerprint()), false))
	}
	rows = append(rows, e.recoveryAdvice()...)
	if p := e.store.PendingChange(); p != nil {
		rows = append(rows, e.interruptedPanel(p)...)
	}
	if unlocked {
		rows = append(rows, uikit.Para("enc-note", uikit.T("enc.unlockedNote", "Lock forgets the keys and closes the document that is open: it is cleared from the editor (with unsaved changes you are asked to save first), the names of confidential documents show their placeholder again, and nothing opens until a key unlocks the store again. What is saved stays saved."), false))
	} else {
		rows = append(rows, uikit.Para("enc-lockedNote", uikit.T("enc.lockedNote", "Unlock it with one of its keys to open or save documents. Confidential documents show a placeholder until then."), false))
		if e.store.HasKind(encstore.KindPasskey) && client.Supported() {
			rows = append(rows, uikit.Button("enc-unlock-passkey", uikit.T("enc.unlockPasskey", "Unlock with my passkey"), e.encUnlockPasskey, e.pending.Busy()))
		}
		if e.store.HasKind(encstore.KindRecovery) {
			rows = append(rows,
				uikit.Textarea("enc-recovery-input", uikit.T("enc.recoveryInput", "Recovery key"), e.unlockRecovery, "AGE-SECRET-KEY-1…", "2", func(v string) { e.unlockRecovery = v; e.render() }),
				uikit.Button("enc-unlock-recovery", uikit.T("enc.unlockRecovery", "Unlock with the recovery key"), e.encUnlockRecovery, e.pending.Busy() || strings.TrimSpace(e.unlockRecovery) == ""))
		}
		if e.store.HasKind(encstore.KindSSH) {
			rows = append(rows, uikit.Button("enc-unlock-ssh", uikit.T("enc.unlockSSH", "Unlock with an SSH private key file…"), e.encUnlockSSH, e.pending.Busy()))
			if fu := e.firstUse; fu != nil {
				rows = append(rows, xango.El("div", []xango.Attr{xango.A("id", "enc-first-use"), xango.A("style", "border:1px solid #d97706;border-radius:6px;padding:8px;margin:8px 0")},
					uikit.Para("enc-first-use-text", uikit.T("enc.firstUse", "This store's key list is new to this browser, and an SSH key has nothing older to check it against. Its fingerprint is below. Compare it with the one shown where you made the store (or on another device) before you go on: if it differs, someone changed the list."), true),
					xango.El("code", []xango.Attr{xango.A("id", "enc-first-use-fingerprint")}, xango.Text(fu.Fingerprint)),
					xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:6px;margin-top:6px")},
						uikit.Button("enc-first-use-ok", uikit.T("enc.firstUseOK", "It matches: continue"), func() { e.store.TrustList(fu.Digest); e.firstUse = nil; e.encUnlockSSH() }, e.pending.Busy()),
						uikit.Button("enc-first-use-cancel", uikit.T("enc.firstUseCancel", "Cancel"), func() { e.firstUse = nil; e.render() }, false))))
			}
		}
	}
	rows = append(rows, uikit.Para("enc-trust", uikit.T("enc.trustNote", "The list of this store's keys is kept on this device next to the store. The keys sign it, so a list that someone changed is refused when you unlock (an SSH-only store checks nothing until its key has unlocked it once). Someone who can write this site's storage can still delete the list or put back an older one: do not rely on this on a computer you do not control."), false))
	return rows
}

// interruptedPanel is the banner of a change that was cut short. The journal is data in the browser's
// storage, which another script or person may have written: so it shows what it would make the
// store's keys, with fingerprints, and Finish and Undo ask for an explicit confirmation naming them.
func (e *UI) interruptedPanel(p *encstore.Pending) []xango.Node {
	list := uikit.T("enc.interruptedOff", "turning encryption off")
	if len(p.To) > 0 {
		list = uikit.T("enc.interruptedKeys", "making these the store's keys: %s", ownerList(p.To))
	}
	return []xango.Node{
		xango.El("div", []xango.Attr{xango.A("id", "enc-interrupted"), xango.A("style", "border:1px solid #d97706;border-radius:6px;padding:8px;margin:8px 0")},
			uikit.Para("enc-interrupted-text", uikit.T("enc.interrupted", "An earlier change to this store's keys (%s, %s) did not finish. The store is read-only until it is finished or undone. Finishing completes it; undoing puts the store back as it was before. Re-encrypting needs the store unlocked (sealing files that are still plain text does not).", p.Op, list), true),
			uikit.Para("enc-interrupted-warn", uikit.T("enc.interruptedWarn", "If you did not start this change, do not finish it: someone who can write this site's storage may have made it. Check that these are your keys, and undo it otherwise."), false),
			xango.El("div", []xango.Attr{xango.A("style", "display:flex;gap:6px")},
				uikit.Button("enc-finish", uikit.T("enc.finish", "Finish re-encrypting"), func() { e.askRecover(true, p) }, e.pending.Busy()),
				uikit.Button("enc-undo", uikit.T("enc.undo", "Undo the change"), func() { e.askRecover(false, p) }, e.pending.Busy())))}
}

// askRecover asks before a journal is finished or undone, naming the keys it concerns.
func (e *UI) askRecover(finish bool, p *encstore.Pending) {
	if finish {
		keys := uikit.T("enc.confirmFinishOff", "turn encryption off")
		if len(p.To) > 0 {
			keys = uikit.T("enc.confirmFinishKeys", "make these the only keys of this store: %s", ownerList(p.To))
		}
		e.Host.Session().Asker.AskWith(uikit.T("enc.finish", "Finish re-encrypting"),
			uikit.T("enc.confirmFinish", "Finish the unfinished change? It will %s. Everything saved is encrypted to exactly these keys, so a key you do not know gets all of it. If these are not your keys, cancel and undo the change.", keys),
			func() { e.encRecover(true) })
	} else {
		keys := ownerList(e.store.Owners())
		if keys == "" {
			keys = uikit.T("enc.confirmUndoNone", "no keys (encryption off)")
		}
		e.Host.Session().Asker.AskWith(uikit.T("enc.undo", "Undo the change"),
			uikit.T("enc.confirmUndo", "Undo the unfinished change? The store goes back to these keys: %s. If they are not your keys, do not use this store here.", keys),
			func() { e.encRecover(false) })
	}
	e.render()
}

// recoveryAdvice is what the panel says about losing the keys: the limit in plain words, a nudge while
// only one key is enrolled, and a way to check that a recovery key still works without using it to unlock
// anything.
func (e *UI) recoveryAdvice() []xango.Node {
	rows := []xango.Node{uikit.Para("enc-limit", uikit.T("enc.limitPlain", "If you lose every key of this store, nobody can open its documents, including us. There is no way back."), false)}
	if len(e.store.Owners()) == 1 {
		rows = append(rows, uikit.Para("enc-one-key", uikit.T("enc.oneKey", "This store has only one key. If you lose it, its documents are lost for good. Add a second key (a recovery key kept offline, or an SSH key) now."), true))
	}
	if e.store.HasKind(encstore.KindRecovery) {
		rows = append(rows,
			uikit.Textarea("enc-check-input", uikit.T("enc.checkRecoveryInput", "Check your recovery key"), e.checkRecovery, "AGE-SECRET-KEY-1…", "2", func(v string) { e.checkRecovery = v; e.checkMsg = ""; e.render() }),
			uikit.Button("enc-check-recovery", uikit.T("enc.checkRecovery", "Check that this is my recovery key"), e.encCheckRecovery, strings.TrimSpace(e.checkRecovery) == ""))
		if due, never := recoveryCheckDue(); due {
			text := uikit.T("enc.checkDue", "You last checked your recovery key more than 90 days ago. Check that you still have it.")
			if never {
				text = uikit.T("enc.checkNever", "You have not checked your recovery key in this browser. Check that you still have it.")
			}
			rows = append(rows, uikit.Para("enc-check-due", text, false),
				uikit.Button("enc-check-later", uikit.T("enc.checkLater", "Remind me in a week"), func() {
					localstore.Set(RecoverySnoozeKey(), time.Now().UTC().Add(encstore.SnoozeFor).Format(time.RFC3339))
					e.render()
				}, false))
		}
		if e.checkMsg != "" {
			rows = append(rows, xango.El("p", []xango.Attr{xango.A("id", "enc-check-result"), xango.A("role", "status"), xango.A("style", checkStyle(e.checkOK))}, xango.Text(e.checkMsg)))
		}
	}
	return rows
}

func checkStyle(ok bool) string {
	if ok {
		return "margin:4px 0"
	}
	return "margin:4px 0;color:var(--gj-danger)"
}

// encCheckRecovery checks the typed recovery key against the store's list. Nothing is unlocked or written, and
// the typed secret is cleared at once.
func (e *UI) encCheckRecovery() {
	err := e.store.CheckRecoveryKey(e.checkRecovery)
	e.checkRecovery = ""
	switch {
	case err == nil:
		e.checkOK = true
		e.checkMsg = uikit.T("enc.checkOK", "Yes: this is a recovery key of this store. It would unlock it.")
		localstore.Set(RecoveryCheckedKey(), time.Now().UTC().Format(time.RFC3339))
	case errors.Is(err, encstore.ErrNotAKey):
		e.checkOK = false
		e.checkMsg = uikit.T("enc.checkNo", "No: this is a key, but not one of this store's recovery keys.")
	default:
		e.checkOK = false
		e.checkMsg = uikit.T("enc.checkBad", "That is not a recovery key.")
	}
	e.render()
}

// recoveryCheckDue says whether to remind the person to check their recovery key, and whether they
// never have in this browser.
func recoveryCheckDue() (due, never bool) {
	at := func(key string) time.Time {
		t, _ := time.Parse(time.RFC3339, localstore.Get(key))
		return t
	}
	last := at(RecoveryCheckedKey())
	return encstore.CheckDue(time.Now(), last, at(RecoverySnoozeKey()), encstore.ReminderEvery), last.IsZero()
}

// hostDir fills enc.Dir.Host from the panel; main.go sets Ask, Render, Changed.
func (e *UI) hostDir() {
	e.dir.Host.Run = e.run
	e.dir.Host.Busy = func() bool { return e.pending.Busy() }
	e.dir.Host.Store = func() *encstore.Store { return e.store }
	e.dir.Host.Pick = func(key string) { e.draft, e.confirm = key, "" }
	e.dir.Host.Location = func() []xango.Node { return e.Host.Location() }
}

// Dir is the key-directory client the panel draws.
func (e *UI) Dir() *Dir { return &e.dir }

// Store is the encrypted store the panel controls.
func (e *UI) Store() *encstore.Store { return e.store }

// Render redraws the page.
func (e *UI) Render() { e.render() }

// Guarded says the store is encrypted or read-only after lost keys.
func (e *UI) Guarded() bool { return e.broken != nil || e.store.Enabled() }

// SetSwap sets what runs after every change to the store.
func (e *UI) SetSwap(fn func()) { e.swap = fn }

// KeyListDraft is the key list pasted from another device.
func (e *UI) KeyListDraft() string { return e.keyListDraft }

// SetKeyListDraft keeps the pasted key list and redraws.
func (e *UI) SetKeyListDraft(v string) { e.keyListDraft = v; e.render() }

// SetNotice sets the notice the Save tab shows.
func (e *UI) SetNotice(msg string) { e.notice = msg }

// Broken is why the key configuration cannot be trusted, or nil.
func (e *UI) Broken() error { return e.broken }

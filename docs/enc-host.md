# Design: moving the directory, owner and panel code into `internal/enc`

Stages 2 and 3 of the `enc` extraction in [cmd-split.md](cmd-split.md). Stage 1 (the error helpers) is merged. The design was approved on 2026-12-14.

## Findings

- None of the four stage-2 files (`encdir.go`, `encowner.go`, `encowner_reset.go`, `encowner_webkey.go`) uses `*ui`. They use `e *encUI` in 11 signatures: `e.render()` (22 calls), `e.run(f)` (10), `e.pending.Busy()` (3), `e.store.Owners()` and `e.store.IdentityFor()` (1 each), and one assignment to `e.draft`/`e.confirm`.
- They also use the mutable global `encTarget` and the method `d.locationNodes(e)`, which is defined in `encscope.go`; a method cannot be declared on a type from another package.
- `dirUI` already holds three page callbacks: `ask`, `render` and `changed`.
- Outside the four files, these touch `dirUI`: `main.go` (callbacks, `loadOwner`, `url`, `token`), `encpanel.go`, `encpanel_people.go`, `encscope.go`, `serverstore_js.go` (it reads `d.url`, `d.host()` and `d.sessionToken`), `configsync.go`, `privacy.go` and `formlock.go` (built with `experimental` or `exp_forms`, so the default `experimental` vet run covers it).

## Host for stage 2

The type `dirUI` becomes `enc.Dir` and carries `Host Host`, in the style of `themes.Host`:

```go
type Host struct {
	Ask      func(label, message string, do func())
	Render   func()
	Changed  func()
	Run      func(func(context.Context) error)
	Busy     func() bool
	Store    func() *encstore.Store
	Pick     func(key string)
	Location func() []xango.Node
}
```

- `Ask`, `Render` and `Changed` replace the existing fields. Each MAY be nil, and today's nil checks MUST stay.
- `newEnc` and `newEncOff` MUST set `Run`, `Busy`, `Store`, `Pick` and `Location`. `main.go` MUST keep setting `Ask`, `Render` and `Changed` in the same order.
- Every `e *encUI` parameter is removed. `Host.Render` MUST stay nil until `main.go` sets it, because `loadOwner` starts its goroutine only when `render != nil`.
- The method `host()` MUST be renamed `Hostname()` in PR 3, when the type is exported: a struct cannot have a field `Host` and a method `Host()`. `privacy.go` and `serverstore_js.go` change with it. In PR 2 the type stays in `package main` and the names do not collide.
- Exported API on `*Dir`: `NewDir`, `URL`, `Token`, `Offer`, `Refused`, `Hostname`, `OwnerKey`, `LoadOwner`, `Decorate`, `Wire`, `SettingsPanel`, `AdoptMarks` (the two assignments in `encpanel_people.go`), `SessionToken` (used by `serverstore_js.go`) and `ServerToken(url)` for `chosenServerStore`. `chosenServerStore` stays in `cmd/opendocs` and reads the directory storage keys (`dirURLKey`, `dirOKKey`, `dirTokenKey`, `dirTokenURLKey`), so those constants MUST be exported with the move. `formlock.go` MUST call `enc.WebKey`, `enc.WebOwnerLoad`, `enc.WebOwnerSave` and `enc.SignerFor` directly, so no alias is unused in a default build.

## What moves together

- **Stage 2:** `dirUI` (as `Dir`), `ownerUI`, `ownerRecord`, `ownerAlert`, `dirMarks`, `webKey`, the directory, owner and watch storage-key constants, `tokenLabel`, `signerFor`, `firstOr` and `alertFor`.
- **Stage 3:** `encUI` (as `UI`), `prepared`, `browserLabel`, the config read, write and reload helpers, `newEncStore`, `newEnc` and `newEncOff`, the panel bodies, `lockNow` and `encSwap`.
- **Stays in `cmd/opendocs`:** the `ui` struct and render loop; `chosenServerStore`, `locationNodes`, `keyListNodes` and `keyListImportNodes`; `encsheet.go`; and one-line `func (u *ui)` wrappers for `encPanel`, `encPeopleOrNone` and `watchEncConfig`, since aliases cannot define methods. `encSwap` needs none: `main.go` sets `swap` to the `encUI` method.
- **Scope globals** (`encTarget`, `encServerHost`, `encSlot`, the key variables, `useServerScope`, `encLabel`, `encCapacity`) are pure Go. They SHOULD move to `internal/enc/scope.go` behind getters. This deviates from the boundary map, which keeps all of `encscope.go` in `cmd/opendocs`.

Stage 3 adds a second struct:

```go
type PanelHost struct {
	Session       func() *saver.Session
	ClearEditor   func()
	Tab           func() string
	KeyList       func() []xango.Node
	KeyListImport func() []xango.Node
	PrintSheet    func(label, secret string)
	Location      func() []xango.Node
}
```

`Session` MUST be a getter because `u.saver` is assigned after `newEnc`. `ClearEditor` MAY be nil, as today. PR 4 adds every field but `Location`; PR 5 adds `Location`. PR 5 MUST wire `PanelHost.Location` into `Dir.Host.Location`, and `keyListImportNodes` (which stays in `cmd/opendocs`) MUST then use `Dir.Host.Ask` and an exported config writer in place of `e.dir.ask` and `writeEncConfig`.

## Order of pull requests

Each MUST be separate and change no behavior and no string literal.

1. **Scope globals** (about 90 lines): move to `internal/enc/scope.go`, native, with a test of the suffixing. Every read goes through a getter.
2. **Host in place** (about 200 lines of diff, nothing moves): add `Host` to `dirUI` inside `cmd/opendocs`, drop the `e *encUI` parameters, turn `locationNodes` into a func.
3. **Stage 2 move** (about 1,400 lines): the four files become `internal/enc/{dir,owner,owner_reset,owner_webkey}_js.go`; aliases go in `cmd/opendocs/enc_alias.go`.
4. **Panel host in place** (about 300 lines of diff): turn the panel methods on `*ui` into methods on `*encUI` that use `PanelHost`.
5. **Stage 3 move** (about 1,500 lines): same pattern as PR 3.

## Risks

- **Init order.** `Dir` MUST stay a value field of `encUI`. `Host.Render` MUST NOT be set early, and `Run`, `Busy` and the other funcs MUST NOT be used as a "ready" signal.
- **Mutable globals.** Every read of the scope globals MUST go through a getter. `privacy.go` MUST read the directory URL at call time.
- **Unused aliases.** Aliases with no remaining caller MUST be deleted (`check.sh` and lint report them).
- **`syscall/js`.** All stage-2 and stage-3 files are browser-only: they MUST carry `js && wasm` and the `_js.go` suffix and need no native stub, because nothing native imports them (the `speech` precedent). `errors.go` and `scope.go` stay native.
- **Vet matrix.** `make vet` MUST pass in every tag run, including `exp_forms` for `formlock.go`.

## Tests per pull request

Each PR MUST pass `.claude/skills/extract-package/scripts/check.sh enc`, plus:

- **PR 1:** `TestEncryptedStoreOnTheServer`, `TestTheConfirmedServerIsASaveTarget`, `TestEncryptedStore`.
- **PRs 2 and 3:** every test in `e2e/e2e_encrypt_owner_keys_test.go`, plus `TestPeopleTabUsesTheKeyDirectory`, `TestRequireOwnerSettingWithholdsTheVerifiedMark`, `TestNoAccessibilityViolationsAxeInTheKeyDirectory`, `TestOwnerKeyFallsBackToTextWhereWebCryptoHasNoEd25519`, `TestTheKeyDirectoryFromALinkIsNeverAppliedUnasked`, `TestTheConfirmedServerIsASaveTarget`, `TestEncryptedStoreOnTheServer`, and `make e2e-test-experimental`.
- **PRs 4 and 5:** all of `e2e/e2e_encrypt*_test.go` and `e2e/e2e_serverenc_test.go`, plus `TestTheConfirmedServerIsASaveTarget`.

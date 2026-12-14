# Architecture

OpenDocs is a Go program compiled to WebAssembly and run entirely in the browser. It is built with gojiberry (canvas, components, export and storage packages) and xango (the `.xg` component syntax).

## Two WebAssembly programs

| Program | Source | Role |
| --- | --- | --- |
| The page | `cmd/opendocs/` | The editor: the canvas, the DOM menus, side panels and dialogs, storage and sharing. `js/wasm` only; a native build is an empty stub so `go build ./...` works. |
| The file worker | `cmd/opendocs/files/`, `cmd/opendocs/files-worker.js` | Word, OpenDocument, PDF, RTF, EPUB and HTML readers and writers, and the fidelity reports. Runs in a web worker, started when the page first needs it. |

The page sends the worker `{id, op, format, data}` and receives `{id, ok, data}` or `{id, ok: false, err}`. `internal/filesworker` is the page's side of that call; its native stub answers with an error.

## Packages

Packages under `internal/` hold the parts that do not depend on the browser, so they build and are unit-tested natively as well as for `js/wasm`. The README table lists most of them. In short:

- `canvasdoc`: the canvas tree (`State`, running headers and footers, and `app.xg`, from which `xgc` generates `app.xg.go`).
- `policy`, `serverauth`: what a link or stored setting may point the page at, and the sign-in token sent to a docstore server.
- `prefsdata`, `keymap`: display preferences and key bindings as the text that is kept.
- `searchindex`, `speechstore`: sealed (encrypted) data kept on the device, and replace across documents.
- `readingorder`: where floating notes, tables and pictures go in the screen-reader copy.
- `mapform`: the experimental map form of the Pictures tab.
- `localstore`: localStorage, the IndexedDB vault and the per-device secret.
- `enc`: the encrypted-store tab: its messages, the store scope, the key-directory and owner-key code, and the panel (`UI`), which reaches the page through `PanelHost` and `Dir.Host`.
- `readaloud`: reading aloud and the Reader voices tab; `jsbytes` copies bytes to and from `Uint8Array`.
- `themes`: the document theme and the saved-themes library.
- `speech`: the Speech tab (recording, dictation, kept recordings); `addonjs` reads `window.addons` for it.
- `people`: the People tab and share links.
- `localstore`: the browser's localStorage, with an in-memory stand-in natively.
- `uikit`: the interface language and the form elements the panels share.
- `fidelity`: the Import/Export tab's report of what an export loses and what an import left out.
- `pagecheck`: tests of the page's base href and of the security headers in `nginx.conf`.

## Storage and encryption

- `encstore/` is the encrypted document store: keys, owners, recovery and transactions.
- `dirclient/` is the client of a docstore server's verified e-mail key directory.
- Encrypted documents are sealed to the keys of the people who may open them. In an encrypted store every document is encrypted, not only confidential ones. A passkey alone is refused unless the person acknowledges that losing it loses every document in the store; a recovery key or an SSH key is the way back. The warning is in the Privacy tab's encryption section.

## Serving

`make dist` builds both programs, the page, the worker, a service worker and the language packs into `dist/showcase`. `nginx.conf` and the `Dockerfile` serve that directory with a Content Security Policy (see the README).

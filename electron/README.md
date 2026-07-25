# OnDesign desktop (Electron)

Task #175's own packaging of the existing `editor/main.wasm`/
`editor/index.html` bundle inside a real, installable Electron app.
The canvas-rendered editor itself is completely unmodified -- Electron's
own bundled Chromium provides the identical DOM/`Context2D` APIs the
browser build already targets -- so this directory is packaging plus a
thin main-process integration layer (`main.js`), not a fork of the
editor.

## Running it

```sh
cd ../editor && make wasm   # build main.wasm/wasm_exec.js, if not already built
cd ../electron
npm install
npm start
```

`main.js` serves `../editor` over a real local HTTP server (127.0.0.1,
an OS-assigned port) rather than a bare `file://` URL, and points a
`BrowserWindow` at it -- see its own doc comment for why a `file://`
load doesn't work here (Chromium refuses to `fetch()` a WASM module
from a `file://` origin).

## What's in v1, and what isn't

v1 is the packaging shape itself: an installable desktop shell around
the unmodified renderer, plus one real native-dialog upgrade:
`main.js`'s own `wireNativeSaveDialog` intercepts every File > Export
download at the session level and shows a real OS "Save As" dialog
instead of silently dropping the file in the Downloads folder --
needs no renderer changes at all, since Electron intercepts the
download regardless of how the page triggered it.

Still **not** done: upgrading the image-insert and DOCX-import upload
round trips (both already show a real native OS file picker today,
since that's how `<input type="file">` behaves in any Chromium-based
app, browser tab included -- the open half of "Open/Save dialogs"
already had a native dialog before this app was ever packaged for
Electron), and local machine font enumeration for the font picker.
Font enumeration is real follow-on work, not required for a real
installable app to exist.

## Tests

`electron_test.go`'s own `TestElectronEndToEnd` drives the actual
packaged app via Playwright's `_electron` support under Xvfb, as
parallel subtests (`electronE2EScripts`, mirroring `editor_test.go`'s
own `editorE2EScripts`):

- `e2e/verify_electron.ts` launches the real app, types into the real
  canvas-rendered editor running inside it, and asserts the typed
  text lands in `#doc-state` -- the same round trip `editor/e2e`'s
  own scripts assert against a plain browser tab, just through
  Electron's own app shell instead.
- `e2e/verify_electron_export.ts` drives the real File > Export menu
  (three real clicks, same as `editor/e2e/verify_export.ts`) with
  `dialog.showSaveDialogSync` mocked via Playwright's own
  `app.evaluate` (monkey-patching the module function inside the
  running main process for the test's own lifetime -- the officially
  documented way to test Electron native dialogs, since nothing in a
  headless sandbox can click through a real one), and asserts the
  exported file actually lands, with the right content, at the path
  the mock "chose" -- plus that cancelling the dialog writes nothing
  and doesn't wedge the app for the next export.

```sh
npm install          # electron/ -- installs the electron devDependency
cd e2e && npm install # electron/e2e -- installs playwright
cd .. && go test .
```

Unlike every other e2e script in this repo (which run under bun --
see `editor/editor_test.go`'s own doc comment), `verify_electron.ts`
runs under plain `node`: Playwright's `_electron` support attaches by
reading the launched Electron process's own stderr line by line, and
that wait hung indefinitely every time it was tried under bun's own
child_process stdio implementation, while the identical script worked
first try under node -- see `electron_test.go`'s own doc comment for
the fuller writeup. `node`'s built-in TypeScript type-stripping
(stable by default since Node 22.7-ish) runs `e2e/verify_electron.ts`
directly, no separate build step.

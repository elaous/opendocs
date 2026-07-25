'use strict';

const { app, BrowserWindow, dialog, ipcMain } = require('electron');
const http = require('http');
const fs = require('fs');
const path = require('path');
const fontList = require('font-list');

// OnDesign's own canvas-rendered editor is served over a real local
// HTTP server here, not loaded via a bare file:// URL, for the same
// reason editor_test.go's own e2e suite serves it over
// httptest.NewServer rather than opening index.html directly:
// Chromium refuses to fetch() a WASM module from a file:// origin (no
// Content-Type, and file:// fetches are opaque/CORS-blocked for
// anything but the top-level navigation itself), so main.wasm never
// loads. A plain local HTTP server sidesteps that the same way the Go
// test harness's own httptest.NewServer does -- and this whole file
// only serves editor/ unmodified, matching ROADMAP.md's own framing
// of this task as packaging plus a thin main-process layer, not a
// renderer rewrite.
const EDITOR_DIR = path.join(__dirname, '..', 'editor');

const MIME_TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.wasm': 'application/wasm',
  '.css': 'text/css; charset=utf-8',
  '.woff2': 'font/woff2',
  '.woff': 'font/woff',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
  '.json': 'application/json; charset=utf-8',
};

function startServer() {
  return new Promise((resolve, reject) => {
    const server = http.createServer((req, res) => {
      const reqPath = decodeURIComponent((req.url || '/').split('?')[0]);
      const filePath = path.join(EDITOR_DIR, reqPath === '/' ? '/index.html' : reqPath);
      if (!filePath.startsWith(EDITOR_DIR)) {
        res.writeHead(403);
        res.end('forbidden');
        return;
      }
      fs.readFile(filePath, (err, data) => {
        if (err) {
          res.writeHead(404);
          res.end('not found');
          return;
        }
        const ext = path.extname(filePath);
        res.writeHead(200, { 'Content-Type': MIME_TYPES[ext] || 'application/octet-stream' });
        res.end(data);
      });
    });
    server.listen(0, '127.0.0.1', () => resolve(server));
    server.on('error', reject);
  });
}

// wireNativeSaveDialog upgrades every one of export.go's own
// <a download> clicks (all seven File > Export formats -- text and
// binary alike, since Blob-backed downloads all flow through the same
// session-level 'will-download' event regardless of MIME type) from a
// silent save-to-Downloads-folder into a real native OS "Save As"
// dialog, with zero changes to the renderer: export.go's own doc
// comment already frames this exact upgrade as what Electron's
// `dialog` module buys over a plain browser tab (see ROADMAP.md's own
// task #175 entry), and it turns out the whole thing lives here, in
// the main process, needing no IPC bridge or feature-detection on the
// WASM side at all -- Electron intercepts the download at the
// session level no matter how the page triggered it.
//
// showSaveDialogSync (not the async form) is deliberate: 'will-download'
// itself fires synchronously as part of navigation/download-start
// handling, and the synchronous dialog call blocks that handler until
// the user picks a path or cancels, which is exactly the "pause the
// download until we know where it goes" behavior needed here -- the
// async form would let the download proceed to its default path
// before the dialog's promise resolves.
function wireNativeSaveDialog(win) {
  win.webContents.session.on('will-download', (_event, item) => {
    const defaultPath = path.join(app.getPath('downloads'), item.getFilename());
    const chosenPath = dialog.showSaveDialogSync(win, { defaultPath });
    if (!chosenPath) {
      item.cancel();
      return;
    }
    item.setSavePath(chosenPath);
  });
}

// 'list-fonts' backs preload.js's own ondesignElectron.listFonts()
// bridge -- fontpicker.go's loadSystemFonts merges whatever comes back
// into the picker's own list (Source: "system"), alongside the
// existing builtin/local/google entries. font-list shells out to each
// OS's own font-enumeration mechanism (fc-list on Linux, a
// PowerShell/registry query on Windows, system_profiler on macOS) --
// registered once here, not per-window, since ipcMain.handle itself
// is a single global registration regardless of how many
// BrowserWindows end up calling it.
ipcMain.handle('list-fonts', async () => {
  try {
    return await fontList.getFonts({ disableQuoting: true });
  } catch {
    // A platform this package doesn't support, or its own
    // font-enumeration command missing/failing -- degrade to "no
    // system fonts offered" the same way loadFonts already degrades
    // to just the four builtins with no fontserver configured, rather
    // than surfacing an error the picker has no UI to show.
    return [];
  }
});

let mainWindow = null;
let server = null;

async function createWindow() {
  server = await startServer();
  const port = server.address().port;

  mainWindow = new BrowserWindow({
    width: 1280,
    height: 900,
    webPreferences: {
      contextIsolation: true,
      nodeIntegration: false,
      preload: path.join(__dirname, 'preload.js'),
    },
  });
  mainWindow.setMenuBarVisibility(false);
  wireNativeSaveDialog(mainWindow);
  await mainWindow.loadURL(`http://127.0.0.1:${port}/`);
  return mainWindow;
}

app.whenReady().then(createWindow);

app.on('window-all-closed', () => {
  if (server) server.close();
  if (process.platform !== 'darwin') app.quit();
});

app.on('activate', () => {
  if (BrowserWindow.getAllWindows().length === 0) createWindow();
});

// Exposed for the Playwright e2e test (electron/e2e/verify_electron.ts),
// which drives this app via playwright._electron.launch() against this
// same main.js entry point rather than a separate test-only shim.
module.exports = { EDITOR_DIR };

'use strict';

const { app, BrowserWindow } = require('electron');
const http = require('http');
const fs = require('fs');
const path = require('path');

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
    },
  });
  mainWindow.setMenuBarVisibility(false);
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

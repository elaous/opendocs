'use strict';

// preload.js runs in an isolated world before the page's own scripts
// (main.wasm/main.gox.go) do, with access to both Node's ipcRenderer
// and the page's own window -- contextBridge is the sanctioned way to
// cross that boundary safely (contextIsolation: true, set in
// main.js's own BrowserWindow, keeps the page from touching Node/
// Electron internals directly; this exposes exactly one narrow
// surface instead). opendocsElectron.listFonts() is fontpicker.go's
// own feature-detection hook (systemFontsAvailable) for local machine
// font enumeration -- see main.js's own 'list-fonts' IPC handler for
// where the actual font-list package call happens.
const { contextBridge, ipcRenderer } = require('electron');

contextBridge.exposeInMainWorld('opendocsElectron', {
  listFonts: () => ipcRenderer.invoke('list-fonts'),
});

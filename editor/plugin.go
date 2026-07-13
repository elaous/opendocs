//go:build js && wasm

// plugin.go is the scripting/plugin system: a user pastes plain
// JavaScript into the Plugins panel (#plugins-panel), which runs
// inside a real, isolated dedicated Worker (domrt/browser.Worker) --
// not eval'd in the main thread. A Worker has no access to this
// page's DOM, window, or WASM memory at all; the *only* way it can
// affect the document is by posting one of a small, fixed set of API
// calls (pluginShimJS's own OnDesign.* methods below) across the
// postMessage boundary, which pluginAPIDispatch here validates and
// executes -- "only the exposed API, nothing else" is a property of
// the browser's own process/thread isolation, not just a convention
// the plugin is expected to follow. pluginapi.go carries the one
// document-level primitive (findReplace) this needed that didn't
// already exist; everything else the API exposes reuses toolbar
// commands that already existed (toggleSelectionFormatAllCursors,
// transformSelectionCaseAllCursors, SetBlockStyle, insert).
package main

import (
	"fmt"
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
)

// pluginShimJS is prepended to whatever the user pastes before it
// becomes the Worker's own script: it wraps the raw postMessage
// protocol in an async, Promise-based `OnDesign.*` API a plugin author
// can just call directly (`await OnDesign.insertText("hi")`) without
// knowing postMessage exists at all. `self.<name> = async function ()
// {...}` is how a plugin defines a runnable command; `run` messages
// from the host dispatch to it by name.
const pluginShimJS = `
(function() {
  let nextId = 1;
  const pending = {};
  self.addEventListener('message', function(e) {
    const msg = e.data;
    if (msg.type === 'apiResult') {
      const p = pending[msg.id];
      if (p) { delete pending[msg.id]; p.resolve(msg.result); }
    } else if (msg.type === 'apiError') {
      const p = pending[msg.id];
      if (p) { delete pending[msg.id]; p.reject(new Error(msg.error)); }
    } else if (msg.type === 'run') {
      const fn = self[msg.command];
      if (typeof fn === 'function') {
        Promise.resolve().then(fn).catch(function(err) {
          self.OnDesign.log('error: ' + (err && err.message ? err.message : err));
        });
      } else {
        self.OnDesign.log('error: no such command "' + msg.command + '"');
      }
    }
  });
  function call(method, args) {
    return new Promise(function(resolve, reject) {
      const id = nextId++;
      pending[id] = { resolve: resolve, reject: reject };
      self.postMessage({ type: 'api', id: id, method: method, args: args });
    });
  }
  self.OnDesign = {
    toggleFormat: function(kind) { return call('toggleFormat', [kind]); },
    transformCase: function(kind) { return call('transformCase', [kind]); },
    applyStyle: function(name) { return call('applyStyle', [name]); },
    findReplace: function(oldText, newText) { return call('findReplace', [oldText, newText]); },
    insertText: function(text) { return call('insertText', [text]); },
    getText: function() { return call('getText', []); },
    registerCommand: function(name, label) { self.postMessage({ type: 'registerCommand', name: name, label: label || name }); },
    log: function(message) { self.postMessage({ type: 'log', message: String(message) }); }
  };
})();
`

// pluginCommand is one command a loaded plugin has announced via
// OnDesign.registerCommand -- Name is what "run" messages address it
// by, Label is what the Plugins panel's own Run button shows.
type pluginCommand struct {
	Name  string
	Label string
}

// editorPlugin is the one currently-loaded plugin (this editor
// supports a single plugin at a time -- a deliberate, documented scope
// limit, not a technical ceiling; nothing here prevents multiple
// Workers, there's just one slot's worth of UI for now).
type editorPlugin struct {
	worker   *browser.Worker
	commands []pluginCommand
}

// wirePlugins hooks up the toolbar's Plugins button and the panel's
// own Load/Unload buttons.
func (ed *editor) wirePlugins() {
	ed.document.GetElementByID("toolbar-plugins").AddEventListener("click", jsFuncOf(func() {
		ed.document.GetElementByID("plugins-panel").ClassListRemove("hidden")
	}))
	ed.document.GetElementByID("plugins-close").AddEventListener("click", jsFuncOf(func() {
		ed.document.GetElementByID("plugins-panel").ClassListAdd("hidden")
	}))
	ed.document.GetElementByID("plugins-load").AddEventListener("click", jsFuncOf(func() {
		ed.loadPlugin(ed.document.GetElementByID("plugins-source").GetValue())
	}))
	ed.document.GetElementByID("plugins-unload").AddEventListener("click", jsFuncOf(func() {
		ed.unloadPlugin()
	}))
}

// loadPlugin replaces any currently-loaded plugin with a fresh Worker
// running pluginShimJS followed by source, wired to handlePluginMessage/
// handlePluginError. The combined script becomes a Blob URL (not a
// data: URL -- a Blob's URL is exempt from data:'s own same-origin
// script restrictions in some browsers) that becomes the Worker's own
// script; the URL is deliberately never revoked, a one-object-per-load
// leak accepted for the same reason main.wasm's own long-lived globals
// are: this is a page that lives for one editing session, not a
// server process that needs to reclaim memory over time.
func (ed *editor) loadPlugin(source string) {
	ed.unloadPlugin()

	// pluginReadyJS runs after the user's own top-level code (which is
	// what actually calls OnDesign.registerCommand), not before it, so
	// its "ready" message is guaranteed to arrive after every
	// registerCommand message the plugin's own script posts
	// synchronously at load time -- postMessage preserves order within
	// one Worker, so appendPluginLog("plugin loaded") only ever runs
	// (handlePluginMessage's own "ready" case) once every initial
	// command is already registered. Logging it synchronously here
	// instead raced the Worker's own (necessarily asynchronous) first
	// message: "plugin loaded" could appear in the log before a single
	// registerCommand call had been processed, which the Plugins panel
	// e2e test would only sometimes catch depending on scheduling.
	blob := js.Global().Get("Blob").New(
		[]any{pluginShimJS + "\n" + source + "\nself.postMessage({type:'ready'});\n"},
		map[string]any{"type": "application/javascript"},
	)
	url := browser.CreateObjectURL(browser.WrapFile(blob))

	w := browser.NewWorker(url)
	ed.plugin = &editorPlugin{worker: w}
	w.OnMessage(func(data js.Value) { ed.handlePluginMessage(data) })
	w.OnError(func(err *html.JSError) { ed.appendPluginLog("plugin error: " + err.Message) })

	ed.renderPluginCommands()
	ed.document.GetElementByID("plugins-log").SetInnerHTML("")
}

// unloadPlugin terminates the current plugin's Worker (if any) and
// clears the commands list -- a no-op with nothing loaded, so it's
// safe to call unconditionally from loadPlugin.
func (ed *editor) unloadPlugin() {
	if ed.plugin == nil {
		return
	}
	ed.plugin.worker.Terminate()
	ed.plugin = nil
	ed.renderPluginCommands()
}

// handlePluginMessage dispatches one message the plugin's Worker
// posted: registerCommand adds a runnable command to the panel's own
// list, log appends to the panel's output, and api is the one message
// type that actually reaches the document -- routed through
// pluginAPIDispatch (the whitelist) and replied to with apiResult/
// apiError so the plugin's own awaited OnDesign.* call resolves or
// rejects.
func (ed *editor) handlePluginMessage(data js.Value) {
	if ed.plugin == nil {
		return // a stray message from a Worker unloadPlugin already terminated
	}
	switch data.Get("type").String() {
	case "registerCommand":
		name := data.Get("name").String()
		label := data.Get("label").String()
		ed.registerPluginCommand(name, label)
	case "log":
		ed.appendPluginLog(data.Get("message").String())
	case "ready":
		// Posted after the plugin's own top-level code runs (see
		// loadPlugin's own doc comment) -- every registerCommand call
		// the plugin makes at load time is guaranteed to have already
		// been processed by the time this fires.
		ed.appendPluginLog("plugin loaded")
	case "api":
		id := data.Get("id").Int()
		method := data.Get("method").String()
		result, err := ed.pluginAPIDispatch(method, data.Get("args"))
		if err != nil {
			ed.plugin.worker.PostMessage(map[string]any{"type": "apiError", "id": id, "error": err.Error()})
			return
		}
		ed.plugin.worker.PostMessage(map[string]any{"type": "apiResult", "id": id, "result": result})
	}
}

// pluginAPIDispatch is the whitelist itself: the only document
// operations a plugin's Worker can ever actually trigger, each backed
// by a toolbar command that already existed (see this file's own top
// doc comment) except findReplace (pluginapi.go, new). args is the
// JS array the plugin's own call passed; an unrecognized method or
// kind name is reported back as an error rather than silently doing
// nothing, so a plugin author sees their own mistake immediately.
func (ed *editor) pluginAPIDispatch(method string, args js.Value) (any, error) {
	switch method {
	case "toggleFormat":
		name := args.Index(0).String()
		kind, ok := parseFormatKind(name)
		if !ok {
			return nil, fmt.Errorf("toggleFormat: unknown kind %q", name)
		}
		ed.doc.toggleSelectionFormatAllCursors(kind)
	case "transformCase":
		name := args.Index(0).String()
		kind, ok := parseCaseKind(name)
		if !ok {
			return nil, fmt.Errorf("transformCase: unknown kind %q", name)
		}
		ed.doc.transformSelectionCaseAllCursors(kind)
	case "applyStyle":
		ed.doc.SetBlockStyle(args.Index(0).String())
	case "insertText":
		ed.doc.insert(args.Index(0).String())
	case "findReplace":
		n := ed.doc.findReplace(args.Index(0).String(), args.Index(1).String())
		ed.redraw()
		ed.save()
		return float64(n), nil
	case "getText":
		return ed.doc.String(), nil
	default:
		return nil, fmt.Errorf("unknown method %q", method)
	}
	ed.redraw()
	ed.save()
	return nil, nil
}

// registerPluginCommand adds name/label to the loaded plugin's own
// command list (updating label in place if name was already
// registered, so a plugin re-registering the same command on reload
// doesn't grow duplicate entries) and re-renders the panel's list.
func (ed *editor) registerPluginCommand(name, label string) {
	for i, cmd := range ed.plugin.commands {
		if cmd.Name == name {
			ed.plugin.commands[i].Label = label
			ed.renderPluginCommands()
			return
		}
	}
	ed.plugin.commands = append(ed.plugin.commands, pluginCommand{Name: name, Label: label})
	ed.renderPluginCommands()
}

// runPluginCommand posts a "run" message addressing one of the loaded
// plugin's own registered commands by name -- a Run button's effect.
func (ed *editor) runPluginCommand(name string) {
	if ed.plugin == nil {
		return
	}
	ed.plugin.worker.PostMessage(map[string]any{"type": "run", "command": name})
}

// renderPluginCommands rebuilds #plugins-commands from scratch against
// the currently loaded plugin's own command list (empty -- and so
// cleared -- with none loaded).
func (ed *editor) renderPluginCommands() {
	list := ed.document.GetElementByID("plugins-commands")
	list.SetInnerHTML("")
	if ed.plugin == nil {
		return
	}
	for _, cmd := range ed.plugin.commands {
		name := cmd.Name
		btn := ed.document.CreateElement("button")
		btn.SetTextContent("Run: " + cmd.Label)
		btn.AddEventListener("click", jsFuncOf(func() {
			ed.runPluginCommand(name)
		}))
		list.AppendChild(btn)
	}
}

// appendPluginLog appends one line to #plugins-log -- the plugin's own
// OnDesign.log calls, Worker startup exceptions (OnError), and a
// couple of host-side status lines (loadPlugin's own "plugin loaded").
func (ed *editor) appendPluginLog(message string) {
	line := ed.document.CreateElement("div")
	line.SetTextContent(message)
	ed.document.GetElementByID("plugins-log").AppendChild(line)
}

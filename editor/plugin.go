//go:build js && wasm

// plugin.go is the scripting/plugin system: a user pastes plain
// JavaScript into the Plugins panel (#plugins-panel), which runs
// inside a real, isolated dedicated Worker (domrt/browser.Worker) --
// not eval'd in the main thread. A Worker has no access to this
// page's DOM, window, or WASM memory at all; the *only* way it can
// affect the document is by posting one of a small, fixed set of API
// calls (pluginShimJS's own OpenDocs.* methods below) across the
// postMessage boundary, which pluginAPIDispatch here validates and
// executes -- "only the exposed API, nothing else" is a property of
// the browser's own process/thread isolation, not just a convention
// the plugin is expected to follow. pluginapi.go carries the one
// document-level primitive (findReplace) this needed that didn't
// already exist; everything else the API exposes reuses toolbar
// commands that already existed (toggleSelectionFormatAllCursors,
// transformSelectionCaseAllCursors, SetBlockStyle, insert).
package editor

import (
	"fmt"
	"syscall/js"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
	"github.com/elaous/opendocs/editor/model"
)

// pluginShimJS is prepended to whatever the user pastes before it
// becomes the Worker's own script: it wraps the raw postMessage
// protocol in an async, Promise-based `OpenDocs.*` API a plugin author
// can just call directly (`await OpenDocs.insertText("hi")`) without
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
          self.OpenDocs.log('error: ' + (err && err.message ? err.message : err));
        });
      } else {
        self.OpenDocs.log('error: no such command "' + msg.command + '"');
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
  self.OpenDocs = {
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
// OpenDocs.registerCommand -- Name is what "run" messages address it
// by, Label is what the Plugins panel's own Run button shows.
type pluginCommand struct {
	Name  string
	Label string
}

// editorPlugin is one currently-loaded plugin. Task #245's own multi-
// plugin support: this used to be the one loaded plugin (a deliberate,
// documented scope limit, not a technical ceiling -- nothing here ever
// prevented multiple Workers, there was just one slot's worth of UI)
// -- ed.plugins
// is now a slice, and id is each plugin's own stable identity, handed
// out once at load time (loadPlugin) and never reused: the slice index
// alone isn't stable across an unload (removing plugin 0 would shift
// plugin 1 down to index 0, silently repointing any button/closure
// still holding the old index at the wrong Worker), so every callback
// this file wires closes over id instead and looks the plugin back up
// by it (pluginByID) at call time.
type editorPlugin struct {
	id       int
	worker   *browser.Worker
	commands []pluginCommand
}

// wirePlugins hooks up the toolbar's Plugins button and the panel's
// own Load button; Unload is now per-plugin (renderPluginCommands),
// not a single fixed button, since more than one plugin can be loaded
// at once.
func (ed *editor) wirePlugins() {
	ed.on("toolbar-plugins", "click", func() {
		ed.element("plugins-panel").ClassListRemove("hidden")
	})
	ed.on("plugins-close", "click", func() {
		ed.element("plugins-panel").ClassListAdd("hidden")
	})
	ed.on("plugins-load", "click", func() {
		ed.loadPlugin(ed.element("plugins-source").GetValue())
	})
}

// pluginByID returns the loaded plugin with the given id, or nil if
// it's since been unloaded -- every closure below that needs to reach
// back into ed.plugins looks the plugin up this way rather than
// capturing a *editorPlugin or slice index directly, so an unload
// elsewhere never leaves a callback pointing at a stale or wrong entry.
func (ed *editor) pluginByID(id int) *editorPlugin {
	for _, p := range ed.plugins {
		if p.id == id {
			return p
		}
	}
	return nil
}

// loadPlugin adds one more plugin to ed.plugins, running a fresh
// Worker with pluginShimJS followed by source, wired to
// handlePluginMessage/handlePluginError -- previously-loaded plugins
// keep running untouched (task #241's own multi-plugin follow-up); use
// unloadPlugin to remove one explicitly instead. The combined script
// becomes a Blob URL (not a data: URL -- a Blob's URL is exempt from
// data:'s own same-origin script restrictions in some browsers) that
// becomes the Worker's own script; the URL is deliberately never
// revoked, a one-object-per-load leak accepted for the same reason
// main.wasm's own long-lived globals are: this is a page that lives
// for one editing session, not a server process that needs to reclaim
// memory over time.
func (ed *editor) loadPlugin(source string) {
	// pluginReadyJS runs after the user's own top-level code (which is
	// what actually calls OpenDocs.registerCommand), not before it, so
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

	id := ed.nextPluginID
	ed.nextPluginID++
	w := browser.NewWorker(url)
	pl := &editorPlugin{id: id, worker: w}
	ed.plugins = append(ed.plugins, pl)
	w.OnMessage(func(data js.Value) { ed.handlePluginMessage(id, data) })
	w.OnError(func(err *html.JSError) { ed.appendPluginLog("plugin error: " + err.Message) })

	ed.renderPluginCommands()
}

// unloadPlugin terminates the plugin identified by id (if it's still
// loaded -- a no-op otherwise, so a stale button click after some other
// unload already removed it does nothing) and drops it from
// ed.plugins, leaving every other loaded plugin untouched.
func (ed *editor) unloadPlugin(id int) {
	for i, p := range ed.plugins {
		if p.id == id {
			p.worker.Terminate()
			ed.plugins = append(ed.plugins[:i:i], ed.plugins[i+1:]...)
			ed.renderPluginCommands()
			return
		}
	}
}

// handlePluginMessage dispatches one message the plugin (identified by
// id) posted: registerCommand adds a runnable command to the panel's
// own list, log appends to the panel's output, and api is the one
// message type that actually reaches the document -- routed through
// pluginAPIDispatch (the whitelist) and replied to with apiResult/
// apiError so the plugin's own awaited OpenDocs.* call resolves or
// rejects. pluginAPIDispatch itself is document-level, not
// per-plugin -- every loaded plugin shares the same whitelist and
// operates on the same document, the same way two toolbar buttons do.
func (ed *editor) handlePluginMessage(id int, data js.Value) {
	pl := ed.pluginByID(id)
	if pl == nil {
		return // a stray message from a Worker unloadPlugin already terminated
	}
	switch data.Get("type").String() {
	case "registerCommand":
		name := data.Get("name").String()
		label := data.Get("label").String()
		ed.registerPluginCommand(id, name, label)
	case "log":
		ed.appendPluginLog(data.Get("message").String())
	case "ready":
		// Posted after the plugin's own top-level code runs (see
		// loadPlugin's own doc comment) -- every registerCommand call
		// the plugin makes at load time is guaranteed to have already
		// been processed by the time this fires.
		ed.appendPluginLog("plugin loaded")
	case "api":
		msgID := data.Get("id").Int()
		method := data.Get("method").String()
		result, err := ed.pluginAPIDispatch(method, data.Get("args"))
		if err != nil {
			pl.worker.PostMessage(map[string]any{"type": "apiError", "id": msgID, "error": err.Error()})
			return
		}
		pl.worker.PostMessage(map[string]any{"type": "apiResult", "id": msgID, "result": result})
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
		kind, ok := model.ParseFormatKind(name)
		if !ok {
			return nil, fmt.Errorf("toggleFormat: unknown kind %q", name)
		}
		ed.doc.ToggleSelectionFormatAllCursors(kind)
	case "transformCase":
		name := args.Index(0).String()
		kind, ok := model.ParseCaseKind(name)
		if !ok {
			return nil, fmt.Errorf("transformCase: unknown kind %q", name)
		}
		ed.doc.TransformSelectionCaseAllCursors(kind)
	case "applyStyle":
		ed.doc.SetBlockStyle(args.Index(0).String())
	case "insertText":
		ed.doc.Insert(args.Index(0).String())
	case "findReplace":
		n := ed.doc.FindReplace(args.Index(0).String(), args.Index(1).String())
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

// registerPluginCommand adds name/label to plugin id's own command
// list (updating label in place if name was already registered, so a
// plugin re-registering the same command on reload doesn't grow
// duplicate entries) and re-renders the panel's list. A no-op if id
// has since been unloaded (a message that was already in flight).
func (ed *editor) registerPluginCommand(id int, name, label string) {
	pl := ed.pluginByID(id)
	if pl == nil {
		return
	}
	for i, cmd := range pl.commands {
		if cmd.Name == name {
			pl.commands[i].Label = label
			ed.renderPluginCommands()
			return
		}
	}
	pl.commands = append(pl.commands, pluginCommand{Name: name, Label: label})
	ed.renderPluginCommands()
}

// runPluginCommand posts a "run" message addressing one of plugin id's
// own registered commands by name -- a Run button's effect. A no-op
// if id has since been unloaded.
func (ed *editor) runPluginCommand(id int, name string) {
	pl := ed.pluginByID(id)
	if pl == nil {
		return
	}
	pl.worker.PostMessage(map[string]any{"type": "run", "command": name})
}

// renderPluginCommands rebuilds #plugins-commands from scratch against
// every currently loaded plugin's own command list (task #245's own
// multi-plugin support: one labeled group per plugin, each with its
// own Unload button, rather than a single flat list with one global
// Unload -- otherwise there'd be no way to tell which command belongs
// to which plugin, or to unload just one of several). Empty -- and so
// cleared -- with none loaded.
func (ed *editor) renderPluginCommands() {
	releaseJSFuncs(ed.pluginCommandFuncs)
	ed.pluginCommandFuncs = nil
	list := ed.element("plugins-commands")
	list.SetInnerHTML("")
	for _, pl := range ed.plugins {
		id := pl.id
		group := ed.document.CreateElement("div")
		group.ClassListAdd("plugin-group")

		header := ed.document.CreateElement("div")
		header.ClassListAdd("plugin-group-header")
		header.SetTextContent("Plugin " + itoa(id))
		unloadBtn, unloadFn := ed.newButton("Unload", "Unload this plugin", func() {
			ed.unloadPlugin(id)
		})
		ed.pluginCommandFuncs = append(ed.pluginCommandFuncs, unloadFn)
		header.AppendChild(unloadBtn)
		group.AppendChild(header)

		for _, cmd := range pl.commands {
			name := cmd.Name
			btn, clickFn := ed.newButton("Run: "+cmd.Label, "Run this plugin command", func() {
				ed.runPluginCommand(id, name)
			})
			ed.pluginCommandFuncs = append(ed.pluginCommandFuncs, clickFn)
			group.AppendChild(btn)
		}
		list.AppendChild(group)
	}
}

// appendPluginLog appends one line to #plugins-log -- the plugin's own
// OpenDocs.log calls, Worker startup exceptions (OnError), and a
// couple of host-side status lines (loadPlugin's own "plugin loaded").
func (ed *editor) appendPluginLog(message string) {
	line := ed.document.CreateElement("div")
	line.SetTextContent(message)
	ed.element("plugins-log").AppendChild(line)
}

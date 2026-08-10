//go:build js && wasm

// keybindings.go is task #125's browser-side half: loading/saving a
// user's own key-binding table (keyBindingsStorageKey, the same
// LocalStorage-JSON-with-fallback shape config.go's own
// loadConfig/saveConfig establish), the command registry OnKeyDown
// (main.gox) dispatches a matched model.KeyBinding.Command against,
// and the key-binding editor panel (#keybindings-panel) built on top
// of the previously-static Shortcuts reference table. keybinding.go
// (in editor/model) is the pure logic: the binding table itself,
// parsing/marshaling, matching, and conflict detection.
package editor

import (
	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/gojiberry/domrt/html"
	"github.com/elaous/opendocs/editor/model"
)

const keyBindingsStorageKey = "ondesign-keybindings"

// loadKeyBindings restores a saved table via model.ParseKeyBindings --
// see its own doc comment for the missing/corrupt-save fallback
// behavior. Called once from newEditor, before wire() sets up
// OnKeyDown, so the very first keypress already dispatches against
// whatever the user last saved rather than the built-in defaults.
func loadKeyBindings() []model.KeyBinding {
	saved, _ := browser.LocalStorage.Get(keyBindingsStorageKey)
	return model.ParseKeyBindings(saved)
}

// saveKeyBindings persists ed.keyBindings' current value.
func (ed *editor) saveKeyBindings() {
	if data, err := model.MarshalKeyBindings(ed.keyBindings); err == nil {
		browser.LocalStorage.Set(keyBindingsStorageKey, string(data))
	}
}

// runCommand invokes command's own registered function, if it has
// one -- OnKeyDown's own default case, the key-binding editor's own
// "test this binding" affordance, and Ctrl+Y's fixed Redo alias all
// go through here rather than calling commandRegistry() and indexing
// it themselves. Silently a no-op for an unrecognized command name
// (shouldn't happen given model.FindCommand only ever returns a name
// CommandLabels recognizes, but a caller passing a raw string
// shouldn't panic if that ever changes). Also the single dispatch
// point task #178's own telemetry hooks: recordTelemetryCommand is a
// no-op whenever telemetry isn't active, so this costs nothing for the
// common case of a user who never opted in.
func (ed *editor) runCommand(command string) {
	if fn, ok := ed.commandRegistry()[command]; ok {
		ed.recordTelemetryCommand(command)
		fn()
	}
}

// wireKeyBindingsPanel wires every "Change" button, the Reset to
// Defaults button, and the one keydown listener (on #shortcuts-panel
// itself, so it fires for a keydown on any focused button inside it)
// that captures a new binding while ed.rebindingCommand is set.
// refreshKeyBindingsPanel (called from viewport.go's own
// toolbar-shortcuts open handler) is what first shows each command's
// current binding -- this only wires the interactions on top of that
// static markup.
func (ed *editor) wireKeyBindingsPanel() {
	for _, command := range model.CommandOrder {
		command := command
		ed.on("keybinding-"+command+"-change", "click", func() {
			ed.startRebinding(command)
		})
	}
	ed.on("keybindings-reset", "click", func() {
		ed.keyBindings = model.DefaultKeyBindings()
		ed.saveKeyBindings()
		ed.cancelRebinding()
		ed.refreshKeyBindingsPanel()
	})
	// Registered on document.Body(), not the panel element itself:
	// whichever element inside the panel actually holds focus when the
	// user presses the new combination (a "Change" button, right after
	// its own click) bubbles a keydown up through every ancestor,
	// including Body, regardless of exactly which one -- a listener
	// scoped to the panel div itself would miss it if focus ever ended
	// up somewhere Body-descended but not panel-descended. Harmless the
	// rest of the time: the very first check below is a no-op whenever
	// nothing's actually being recorded, the common case for every
	// other keydown anywhere on the page.
	ed.document.Body().OnKeyDown(func(e html.KeyEvent) {
		if ed.rebindingCommand == "" {
			return // not recording -- let Tab/Enter/etc. behave normally
		}
		switch e.Key {
		case "Control", "Shift", "Alt", "Meta", "OS":
			// A modifier held on its own fires its own keydown (Key ==
			// "Control" etc.) *before* the real combination's own
			// keydown arrives -- e.g. pressing Ctrl+M fires Key=
			// "Control" first, then Key="m" with CtrlKey already true.
			// Capturing the first of those would record a nonsensical
			// "Ctrl+Control" binding and end recording before the real
			// keydown ever arrives -- ignore it and keep waiting.
			return
		}
		e.PreventDefault()
		e.StopPropagation()
		if e.Key == "Escape" {
			ed.cancelRebinding()
			return
		}
		key := e.Key
		if len(key) == 1 && key[0] >= 'A' && key[0] <= 'Z' {
			key = string(key[0] - 'A' + 'a')
		}
		ctrl := e.CtrlKey || e.MetaKey
		if conflict, ok := model.ConflictingCommand(ed.keyBindings, ed.rebindingCommand, key, ctrl, e.ShiftKey, e.AltKey); ok {
			ed.showRebindingConflict(conflict)
			return
		}
		ed.keyBindings = model.ReplaceBinding(ed.keyBindings, ed.rebindingCommand, model.KeyBinding{
			Command: ed.rebindingCommand,
			Key:     key,
			Ctrl:    ctrl,
			Shift:   e.ShiftKey,
			Alt:     e.AltKey,
		})
		ed.saveKeyBindings()
		ed.cancelRebinding()
		ed.refreshKeyBindingsPanel()
	})
}

// startRebinding puts the panel into "waiting for the next keydown"
// mode for command and shows the recording hint -- the actual capture
// happens in wireKeyBindingsPanel's own keydown listener above, since
// a button click alone carries no information about what key comes
// next.
func (ed *editor) startRebinding(command string) {
	ed.rebindingCommand = command
	hint := ed.element("keybinding-recording-hint")
	hint.SetTextContent("Press the new key combination for " + model.CommandLabels[command] + "… (Escape to cancel)")
	hint.ClassListRemove("hidden")
}

// showRebindingConflict keeps recording active (the user can just try
// a different combination immediately) but swaps the hint text to
// name whichever command already holds the combination just pressed.
func (ed *editor) showRebindingConflict(conflictingCommand string) {
	label := model.CommandLabels[conflictingCommand]
	ed.element("keybinding-recording-hint").SetTextContent(
		"That combination is already used by " + label + " -- press a different one, or Escape to cancel.")
}

// cancelRebinding leaves recording mode without changing anything --
// Escape, a successful capture, and Reset to Defaults (which makes any
// in-progress capture moot) all funnel through here.
func (ed *editor) cancelRebinding() {
	ed.rebindingCommand = ""
	ed.element("keybinding-recording-hint").ClassListAdd("hidden")
}

// refreshKeyBindingsPanel shows every rebindable command's own current
// binding -- called once when #shortcuts-panel opens (viewport.go)
// and again after every successful rebind/reset, so the panel never
// shows a stale value.
func (ed *editor) refreshKeyBindingsPanel() {
	for _, command := range model.CommandOrder {
		if b, ok := model.BindingFor(ed.keyBindings, command); ok {
			ed.element("keybinding-" + command + "-value").SetTextContent(model.FormatBinding(b))
		}
	}
}

// commandRegistry maps every rebindable model.CommandXxx name to the
// method that actually runs it -- OnKeyDown looks up a pressed
// combination's own Command via model.FindCommand, then dispatches it
// through here, rather than matching e.Key directly in a hardcoded
// switch. Each entry is (almost) exactly what that switch case's own
// body used to be; a fresh map per call is deliberately cheap enough
// (13 entries, no allocation-heavy captures) not to bother caching on
// ed itself.
func (ed *editor) commandRegistry() map[string]func() {
	return map[string]func(){
		model.CommandSelectAll: ed.doc.SelectAll,
		model.CommandBold: func() {
			if ed.viewMode {
				return
			}
			ed.doc.ToggleSelectionFormatAllCursors(model.FormatBold)
		},
		model.CommandItalic: func() {
			if ed.viewMode {
				return
			}
			ed.doc.ToggleSelectionFormatAllCursors(model.FormatItalic)
		},
		model.CommandUnderline: func() {
			if ed.viewMode {
				return
			}
			ed.doc.ToggleSelectionFormatAllCursors(model.FormatUnderline)
		},
		model.CommandSuperscript: func() {
			if ed.viewMode {
				return
			}
			ed.doc.ToggleSelectionFormatAllCursors(model.FormatSuperscript)
		},
		model.CommandSubscript: func() {
			if ed.viewMode {
				return
			}
			ed.doc.ToggleSelectionFormatAllCursors(model.FormatSubscript)
		},
		model.CommandClearFormatting: func() {
			if ed.viewMode {
				return
			}
			ed.doc.ClearSelectionFormatAllCursors()
		},
		model.CommandCopyFormat: ed.armCopyFormat,
		model.CommandUppercase: func() {
			if ed.viewMode {
				return
			}
			ed.doc.TransformSelectionCaseAllCursors(model.CaseUpper)
		},
		model.CommandLowercase: func() {
			if ed.viewMode {
				return
			}
			ed.doc.TransformSelectionCaseAllCursors(model.CaseLower)
		},
		model.CommandUndo: func() {
			if ed.viewMode {
				return
			}
			ed.undo()
		},
		model.CommandRedo: func() {
			if ed.viewMode {
				return
			}
			ed.redo()
		},
		model.CommandOpenFindPanel: ed.openFindPanel,
		model.CommandMoveLineUp: func() {
			if ed.viewMode {
				return
			}
			ed.doc.MoveLineUp()
		},
		model.CommandMoveLineDown: func() {
			if ed.viewMode {
				return
			}
			ed.doc.MoveLineDown()
		},
		model.CommandDuplicateLine: func() {
			if ed.viewMode {
				return
			}
			ed.doc.DuplicateLine()
		},
		// Not viewMode-gated: only cursor/selection state changes, no
		// document content -- same footing CommandSelectAll stands on.
		model.CommandAddCursorsToLineEnds: ed.doc.AddCursorsToLineEnds,
		model.CommandSelectNextOccurrence: ed.doc.SelectNextOccurrence,
		model.CommandSelectAllOccurrences: ed.doc.SelectAllOccurrences,
	}
}

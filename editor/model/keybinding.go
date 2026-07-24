// keybinding.go holds task #125's own pure logic -- no js/wasm build
// tag, the same "pure logic gets a plain native unit test" split
// config.go's own doc comment describes. keybindings.go (wasm-only,
// in editor) is the thin LocalStorage/DOM layer on top: loading a
// saved table before wire() sets up OnKeyDown, and the command
// registry OnKeyDown dispatches a matched Command name against.
package model

import "encoding/json"

// KeyBinding is one row of the rebindable-shortcut table: Command
// (one of the CommandXxx constants below) fires when Key/Ctrl/Shift/
// Alt all match a keydown exactly -- not "at least these modifiers,"
// since e.g. ArrowUp+Alt (MoveLineUp) and ArrowUp+Alt+Shift would
// otherwise both match a Shift-held press. Ctrl means "Ctrl or Cmd"
// (this app has never distinguished the two -- every existing
// shortcut already checks `e.CtrlKey || e.MetaKey` together), so
// there's deliberately no separate Meta field to keep in sync with
// it.
type KeyBinding struct {
	Command string `json:"command"`
	Key     string `json:"key"`
	Ctrl    bool   `json:"ctrl"`
	Shift   bool   `json:"shift"`
	Alt     bool   `json:"alt"`
}

// The rebindable commands -- every OnKeyDown case that's a modifier-
// triggered editing action rather than plain navigation (arrows/Home/
// End/Escape), an always-contextual key (Backspace/Delete/Enter/Tab,
// whose meaning already depends on what's selected or where the
// cursor sits), or Ctrl+Y (kept as a fixed, non-rebindable alias for
// CommandRedo -- see DefaultKeyBindings' own doc comment).
const (
	CommandSelectAll            = "selectAll"
	CommandBold                 = "bold"
	CommandItalic               = "italic"
	CommandUnderline            = "underline"
	CommandSuperscript          = "superscript"
	CommandSubscript            = "subscript"
	CommandClearFormatting      = "clearFormatting"
	CommandCopyFormat           = "copyFormat"
	CommandUppercase            = "uppercase"
	CommandLowercase            = "lowercase"
	CommandUndo                 = "undo"
	CommandRedo                 = "redo"
	CommandOpenFindPanel        = "openFindPanel"
	CommandMoveLineUp           = "moveLineUp"
	CommandMoveLineDown         = "moveLineDown"
	CommandDuplicateLine        = "duplicateLine"
	CommandAddCursorsToLineEnds = "addCursorsToLineEnds"
	CommandSelectNextOccurrence = "selectNextOccurrence"
	CommandSelectAllOccurrences = "selectAllOccurrences"
)

// CommandOrder lists every rebindable command in the order the
// key-binding editor panel renders its rows -- CommandLabels alone
// (a map) has no stable iteration order of its own.
var CommandOrder = []string{
	CommandSelectAll,
	CommandBold,
	CommandItalic,
	CommandUnderline,
	CommandSuperscript,
	CommandSubscript,
	CommandClearFormatting,
	CommandCopyFormat,
	CommandUppercase,
	CommandLowercase,
	CommandUndo,
	CommandRedo,
	CommandOpenFindPanel,
	CommandMoveLineUp,
	CommandMoveLineDown,
	CommandDuplicateLine,
	CommandAddCursorsToLineEnds,
	CommandSelectNextOccurrence,
	CommandSelectAllOccurrences,
}

// CommandLabels is each rebindable command's own display name for the
// key-binding editor panel -- also doubles as the "is this a
// recognized command" set ParseKeyBindings checks a saved Command
// name against.
var CommandLabels = map[string]string{
	CommandSelectAll:            "Select All",
	CommandBold:                 "Bold",
	CommandItalic:               "Italic",
	CommandUnderline:            "Underline",
	CommandSuperscript:          "Superscript",
	CommandSubscript:            "Subscript",
	CommandClearFormatting:      "Clear Formatting",
	CommandCopyFormat:           "Copy Formatting",
	CommandUppercase:            "UPPERCASE selection",
	CommandLowercase:            "lowercase selection",
	CommandUndo:                 "Undo",
	CommandRedo:                 "Redo",
	CommandOpenFindPanel:        "Open Find & Replace",
	CommandMoveLineUp:           "Move current line up",
	CommandMoveLineDown:         "Move current line down",
	CommandDuplicateLine:        "Duplicate current line",
	CommandAddCursorsToLineEnds: "Add cursors to selected lines' ends",
	CommandSelectNextOccurrence: "Add selection to next occurrence",
	CommandSelectAllOccurrences: "Select all occurrences",
}

// DefaultKeyBindings is every rebindable command's own out-of-the-box
// binding, one row each -- exactly what OnKeyDown's own hardcoded
// switch matched before this task, with one deliberate exception:
// Ctrl+Y (Redo's traditional alternate binding on Windows) stays a
// fixed, always-on alias checked directly in OnKeyDown rather than a
// second table row for the same command -- letting one command have
// a variable number of rows would complicate both the "one row per
// command" editor panel and ReplaceBinding's own "rebinding replaces,
// it doesn't add a second row" semantics for no real benefit, since
// nobody's asking to rebind the *alternate* spelling of Redo
// separately from Redo itself.
func DefaultKeyBindings() []KeyBinding {
	return []KeyBinding{
		{Command: CommandSelectAll, Key: "a", Ctrl: true},
		{Command: CommandBold, Key: "b", Ctrl: true},
		{Command: CommandItalic, Key: "i", Ctrl: true},
		{Command: CommandUnderline, Key: "u", Ctrl: true},
		{Command: CommandSuperscript, Key: ".", Ctrl: true},
		{Command: CommandSubscript, Key: ",", Ctrl: true},
		{Command: CommandClearFormatting, Key: "\\", Ctrl: true},
		// Not Ctrl+Shift+C: that combination is a reserved Chrome
		// DevTools shortcut ("Inspect Element") intercepted at the
		// browser-chrome level before any page JS -- e.PreventDefault()
		// can't stop it, so a default binding there would silently never
		// fire in Chrome. Ctrl+Alt+C instead, matching Google Docs' own
		// "Copy formatting" default on Windows/ChromeOS.
		{Command: CommandCopyFormat, Key: "c", Ctrl: true, Alt: true},
		{Command: CommandUppercase, Key: "u", Ctrl: true, Shift: true},
		{Command: CommandLowercase, Key: "l", Ctrl: true, Shift: true},
		{Command: CommandUndo, Key: "z", Ctrl: true},
		{Command: CommandRedo, Key: "z", Ctrl: true, Shift: true},
		{Command: CommandOpenFindPanel, Key: "f", Ctrl: true},
		{Command: CommandMoveLineUp, Key: "ArrowUp", Alt: true},
		{Command: CommandMoveLineDown, Key: "ArrowDown", Alt: true},
		{Command: CommandDuplicateLine, Key: "ArrowDown", Alt: true, Shift: true},
		// VSCode's own default for "Add Cursors to Line Ends".
		{Command: CommandAddCursorsToLineEnds, Key: "i", Alt: true, Shift: true},
		// VSCode's own default for "Add Selection to Next Find Match".
		{Command: CommandSelectNextOccurrence, Key: "d", Ctrl: true},
		// VSCode itself uses Ctrl+Shift+L for "Select All Occurrences of
		// Find Match", but that's already this app's own CommandLowercase
		// default -- Ctrl+Alt+L instead, the same "pick a free combination
		// when the natural one is already taken" call CommandCopyFormat's
		// own Ctrl+Alt+C makes above.
		{Command: CommandSelectAllOccurrences, Key: "l", Ctrl: true, Alt: true},
	}
}

// ParseKeyBindings decodes a saved key-binding table, falling back to
// DefaultKeyBindings wholesale for an empty or corrupt save (the same
// "missing/bad save degrades to built-in defaults" shape parseConfig
// already establishes) -- and, distinctly, drops (rather than fails
// on) any individual row whose Command isn't one CommandLabels
// recognizes, so a save from a version of this app with a command
// since renamed or removed just loses that one row instead of the
// whole table. Falls back to defaults wholesale if every row turns
// out unrecognized, on the theory that a table with literally nothing
// left in it is no more useful to a user than one that never saved.
func ParseKeyBindings(data string) []KeyBinding {
	if data == "" {
		return DefaultKeyBindings()
	}
	var saved []KeyBinding
	if err := json.Unmarshal([]byte(data), &saved); err != nil {
		return DefaultKeyBindings()
	}
	valid := make([]KeyBinding, 0, len(saved))
	for _, b := range saved {
		if _, ok := CommandLabels[b.Command]; ok {
			valid = append(valid, b)
		}
	}
	if len(valid) == 0 {
		return DefaultKeyBindings()
	}
	return valid
}

// FindCommand looks up which rebindable command (if any) an actual
// keydown matches -- an exact match on every field, not "at least
// these modifiers held," so a binding on plain Alt+ArrowUp doesn't
// also fire when Shift happens to be held too.
func FindCommand(bindings []KeyBinding, key string, ctrl, shift, alt bool) (command string, ok bool) {
	for _, b := range bindings {
		if b.Key == key && b.Ctrl == ctrl && b.Shift == shift && b.Alt == alt {
			return b.Command, true
		}
	}
	return "", false
}

// BindingFor returns command's own current binding (ok=false if it
// somehow has none -- shouldn't happen with DefaultKeyBindings/
// ReplaceBinding's own invariant of exactly one row per command, but
// callers rendering the editor panel check anyway rather than assume
// it).
func BindingFor(bindings []KeyBinding, command string) (KeyBinding, bool) {
	for _, b := range bindings {
		if b.Command == command {
			return b, true
		}
	}
	return KeyBinding{}, false
}

// ConflictingCommand reports the other command (if any) already bound
// to exactly the combination newKey/ctrl/shift/alt describes -- the
// key-binding editor's own "click to record a new binding" checks
// this before accepting the capture, so two commands can never
// silently share one binding.
func ConflictingCommand(bindings []KeyBinding, excludeCommand, newKey string, ctrl, shift, alt bool) (command string, ok bool) {
	for _, b := range bindings {
		if b.Command == excludeCommand {
			continue
		}
		if b.Key == newKey && b.Ctrl == ctrl && b.Shift == shift && b.Alt == alt {
			return b.Command, true
		}
	}
	return "", false
}

// ReplaceBinding returns a copy of bindings with command's own row (if
// it had one) replaced by newBinding -- "record a new binding" always
// replaces a command's existing one rather than adding a second, the
// same one-row-per-command invariant DefaultKeyBindings establishes.
func ReplaceBinding(bindings []KeyBinding, command string, newBinding KeyBinding) []KeyBinding {
	out := make([]KeyBinding, 0, len(bindings)+1)
	for _, b := range bindings {
		if b.Command != command {
			out = append(out, b)
		}
	}
	out = append(out, newBinding)
	return out
}

// FormatBinding renders b the way the key-binding editor panel and
// (still-static) Shortcuts reference table both show a combination to
// the user -- "Ctrl+Shift+U", not the raw KeyboardEvent.key spelling
// ("ArrowUp" becomes "Up", a bare letter is upper-cased for
// readability regardless of whether Shift is actually part of the
// binding).
func FormatBinding(b KeyBinding) string {
	s := ""
	if b.Ctrl {
		s += "Ctrl+"
	}
	if b.Alt {
		s += "Alt+"
	}
	if b.Shift {
		s += "Shift+"
	}
	return s + displayKeyName(b.Key)
}

func displayKeyName(key string) string {
	switch key {
	case "ArrowUp":
		return "Up"
	case "ArrowDown":
		return "Down"
	case "ArrowLeft":
		return "Left"
	case "ArrowRight":
		return "Right"
	}
	if len(key) == 1 && key[0] >= 'a' && key[0] <= 'z' {
		return string(key[0] - 'a' + 'A')
	}
	return key
}

// MarshalKeyBindings encodes bindings for persistence -- the mirror of
// ParseKeyBindings, factored out purely so keybindings.go's own
// saveKeyBindings doesn't need its own encoding/json import for one
// call site.
func MarshalKeyBindings(bindings []KeyBinding) ([]byte, error) {
	return json.Marshal(bindings)
}

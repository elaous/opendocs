package model

import "testing"

func TestDefaultKeyBindingsCoverEveryCommand(t *testing.T) {
	defaults := DefaultKeyBindings()
	seen := map[string]bool{}
	for _, b := range defaults {
		seen[b.Command] = true
	}
	for _, cmd := range CommandOrder {
		if !seen[cmd] {
			t.Errorf("DefaultKeyBindings() has no row for command %q", cmd)
		}
	}
	if len(defaults) != len(CommandOrder) {
		t.Errorf("len(DefaultKeyBindings()) = %d, want %d (one row per command)", len(defaults), len(CommandOrder))
	}
}

func TestDefaultKeyBindingsHaveNoInternalConflicts(t *testing.T) {
	defaults := DefaultKeyBindings()
	for _, b := range defaults {
		if cmd, ok := ConflictingCommand(defaults, b.Command, b.Key, b.Ctrl, b.Shift, b.Alt); ok {
			t.Errorf("default binding for %q (%s) conflicts with %q", b.Command, FormatBinding(b), cmd)
		}
	}
}

func TestParseKeyBindingsEmptyFallsBackToDefaults(t *testing.T) {
	got := ParseKeyBindings("")
	want := DefaultKeyBindings()
	if len(got) != len(want) {
		t.Fatalf("ParseKeyBindings(\"\") returned %d rows, want %d", len(got), len(want))
	}
}

func TestParseKeyBindingsCorruptFallsBackToDefaults(t *testing.T) {
	got := ParseKeyBindings("not json")
	if len(got) != len(DefaultKeyBindings()) {
		t.Fatalf("ParseKeyBindings(corrupt) = %d rows, want defaults (%d)", len(got), len(DefaultKeyBindings()))
	}
}

func TestParseKeyBindingsDropsUnrecognizedCommand(t *testing.T) {
	data := `[
		{"command":"bold","key":"b","ctrl":true},
		{"command":"noLongerExists","key":"q","ctrl":true}
	]`
	got := ParseKeyBindings(data)
	if len(got) != 1 {
		t.Fatalf("ParseKeyBindings() = %d rows, want 1 (unrecognized command dropped)", len(got))
	}
	if got[0].Command != CommandBold {
		t.Errorf("got[0].Command = %q, want %q", got[0].Command, CommandBold)
	}
}

func TestParseKeyBindingsAllUnrecognizedFallsBackToDefaults(t *testing.T) {
	data := `[{"command":"noLongerExists","key":"q","ctrl":true}]`
	got := ParseKeyBindings(data)
	if len(got) != len(DefaultKeyBindings()) {
		t.Fatalf("ParseKeyBindings(all-unrecognized) = %d rows, want defaults (%d)", len(got), len(DefaultKeyBindings()))
	}
}

func TestFindCommandExactModifierMatch(t *testing.T) {
	bindings := DefaultKeyBindings()
	if cmd, ok := FindCommand(bindings, "ArrowUp", false, false, true); !ok || cmd != CommandMoveLineUp {
		t.Fatalf("FindCommand(ArrowUp, Alt) = %q, %v, want %q, true", cmd, ok, CommandMoveLineUp)
	}
	// Alt+Shift+ArrowUp isn't bound to anything -- MoveLineUp's own
	// binding requires Shift false, an exact match, not "at least Alt."
	if _, ok := FindCommand(bindings, "ArrowUp", false, true, true); ok {
		t.Fatalf("FindCommand(ArrowUp, Alt+Shift) matched something, want no match")
	}
	if cmd, ok := FindCommand(bindings, "ArrowDown", false, true, true); !ok || cmd != CommandDuplicateLine {
		t.Fatalf("FindCommand(ArrowDown, Alt+Shift) = %q, %v, want %q, true", cmd, ok, CommandDuplicateLine)
	}
}

func TestFindCommandNoMatch(t *testing.T) {
	if _, ok := FindCommand(DefaultKeyBindings(), "q", true, false, false); ok {
		t.Fatalf("FindCommand(q, Ctrl) matched something, want no match")
	}
}

func TestBindingForKnownAndUnknownCommand(t *testing.T) {
	bindings := DefaultKeyBindings()
	b, ok := BindingFor(bindings, CommandBold)
	if !ok || b.Key != "b" || !b.Ctrl {
		t.Fatalf("BindingFor(bold) = %+v, %v, want key=b ctrl=true, true", b, ok)
	}
	if _, ok := BindingFor(bindings, "notACommand"); ok {
		t.Fatalf("BindingFor(notACommand) ok = true, want false")
	}
}

func TestReplaceBindingReplacesNotAppends(t *testing.T) {
	bindings := DefaultKeyBindings()
	updated := ReplaceBinding(bindings, CommandBold, KeyBinding{Command: CommandBold, Key: "k", Ctrl: true})

	matches := 0
	for _, b := range updated {
		if b.Command == CommandBold {
			matches++
		}
	}
	if matches != 1 {
		t.Fatalf("after ReplaceBinding, found %d rows for %q, want exactly 1", matches, CommandBold)
	}
	got, ok := BindingFor(updated, CommandBold)
	if !ok || got.Key != "k" {
		t.Fatalf("BindingFor(bold) after replace = %+v, %v, want key=k", got, ok)
	}
	if len(updated) != len(bindings) {
		t.Fatalf("len(updated) = %d, want %d (replace, not grow)", len(updated), len(bindings))
	}
}

func TestReplaceBindingOnCommandWithNoExistingRow(t *testing.T) {
	// Exercises the "no prior row for this command" branch -- doesn't
	// happen in practice given DefaultKeyBindings' own one-row-per-
	// command invariant, but ReplaceBinding shouldn't assume it.
	bindings := []KeyBinding{{Command: CommandBold, Key: "b", Ctrl: true}}
	updated := ReplaceBinding(bindings, CommandItalic, KeyBinding{Command: CommandItalic, Key: "i", Ctrl: true})
	if len(updated) != 2 {
		t.Fatalf("len(updated) = %d, want 2", len(updated))
	}
}

func TestConflictingCommandDetectsSameCombination(t *testing.T) {
	bindings := DefaultKeyBindings()
	// Bold is Ctrl+B; trying to rebind Italic to Ctrl+B should conflict.
	if cmd, ok := ConflictingCommand(bindings, CommandItalic, "b", true, false, false); !ok || cmd != CommandBold {
		t.Fatalf("ConflictingCommand(italic -> Ctrl+B) = %q, %v, want %q, true", cmd, ok, CommandBold)
	}
	// Rebinding Bold to its own existing combination isn't a conflict
	// with itself (excludeCommand skips it).
	if _, ok := ConflictingCommand(bindings, CommandBold, "b", true, false, false); ok {
		t.Fatalf("ConflictingCommand(bold -> its own Ctrl+B) reported a conflict, want none")
	}
	// A genuinely free combination conflicts with nothing.
	if _, ok := ConflictingCommand(bindings, CommandBold, "k", true, false, false); ok {
		t.Fatalf("ConflictingCommand(bold -> free Ctrl+K) reported a conflict, want none")
	}
}

func TestFormatBinding(t *testing.T) {
	tests := []struct {
		b    KeyBinding
		want string
	}{
		{KeyBinding{Key: "b", Ctrl: true}, "Ctrl+B"},
		{KeyBinding{Key: "u", Ctrl: true, Shift: true}, "Ctrl+Shift+U"},
		{KeyBinding{Key: "ArrowUp", Alt: true}, "Alt+Up"},
		{KeyBinding{Key: "ArrowDown", Alt: true, Shift: true}, "Alt+Shift+Down"},
		{KeyBinding{Key: "."}, "."},
	}
	for _, tt := range tests {
		if got := FormatBinding(tt.b); got != tt.want {
			t.Errorf("FormatBinding(%+v) = %q, want %q", tt.b, got, tt.want)
		}
	}
}

func TestMarshalKeyBindingsRoundTrips(t *testing.T) {
	original := DefaultKeyBindings()
	data, err := MarshalKeyBindings(original)
	if err != nil {
		t.Fatalf("MarshalKeyBindings: %v", err)
	}
	got := ParseKeyBindings(string(data))
	if len(got) != len(original) {
		t.Fatalf("round-tripped %d bindings, want %d", len(got), len(original))
	}
	for i := range original {
		if got[i] != original[i] {
			t.Errorf("round-tripped binding %d = %+v, want %+v", i, got[i], original[i])
		}
	}
}

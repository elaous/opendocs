package enc

import (
	"strings"
	"testing"
)

func resetScope(t *testing.T) {
	t.Helper()
	scope.Lock()
	keys := []*string{&scope.target, &scope.serverHost, &scope.slot, &scope.configKey, &scope.sealedKey,
		&scope.recoveryChecked, &scope.recoverySnooze, &scope.trusted, &scope.keysUsed}
	saved := make([]string, len(keys))
	for i, k := range keys {
		saved[i] = *k
	}
	scope.Unlock()
	t.Cleanup(func() {
		scope.Lock()
		defer scope.Unlock()
		for i, k := range keys {
			*k = saved[i]
		}
	})
}

func TestBrowserScopeKeepsTheKeysItAlwaysHad(t *testing.T) {
	resetScope(t)
	if Target() != "browser" || ServerHost() != "" || Slot() != "showcase" {
		t.Fatalf("default scope: %q %q %q", Target(), ServerHost(), Slot())
	}
	if ConfigKey() != "showcase-enc:config" || SealedKey() != "showcase-enc:sealed" || KeysUsedKey() != "showcase-enc:keys-used" {
		t.Fatal("the browser store's keys must not change")
	}
	if Capacity() != 5<<20 {
		t.Fatalf("browser capacity = %d", Capacity())
	}
	if Label("This browser", "%s") != "This browser" {
		t.Fatal("the browser label must be the one given")
	}
}

func TestServerScopeSuffixesEveryKeyOfTheStore(t *testing.T) {
	resetScope(t)
	UseServerScope("docs.example.test")
	if Target() != "server" || ServerHost() != "docs.example.test" {
		t.Fatalf("scope after the switch: %q %q", Target(), ServerHost())
	}
	suffix := ConfigKey()[len("showcase-enc:config"):]
	if !strings.HasPrefix(suffix, "@") || len(suffix) != 13 {
		t.Fatalf("suffix = %q", suffix)
	}
	for name, got := range map[string]string{"slot": Slot(), "sealed": SealedKey(), "checked": RecoveryCheckedKey(),
		"snooze": RecoverySnoozeKey(), "trusted": TrustedListsKey(), "used": KeysUsedKey()} {
		if !strings.HasSuffix(got, suffix) {
			t.Errorf("%s key %q lacks the server suffix", name, got)
		}
	}
	if Capacity() != 0 {
		t.Fatalf("a server store has no capacity the page knows of, got %d", Capacity())
	}
	if !strings.Contains(Label("x", "%s"), "docs.example.test") {
		t.Fatalf("label = %q", Label("x", "%s"))
	}
}

func TestServerScopePinsTheSuffixAlgorithm(t *testing.T) {
	resetScope(t)
	UseServerScope("docs.example.test")
	const suffix = "@e092f8bec872"
	want := map[string]string{
		"slot": "showcase" + suffix, "config": "showcase-enc:config" + suffix, "sealed": "showcase-enc:sealed" + suffix,
		"checked": "showcase-enc:recovery-checked" + suffix, "snooze": "showcase-enc:recovery-snooze" + suffix,
		"trusted": "showcase-enc:trusted-lists" + suffix, "used": "showcase-enc:keys-used" + suffix,
	}
	got := map[string]string{"slot": Slot(), "config": ConfigKey(), "sealed": SealedKey(), "checked": RecoveryCheckedKey(),
		"snooze": RecoverySnoozeKey(), "trusted": TrustedListsKey(), "used": KeysUsedKey()}
	for name, w := range want {
		if got[name] != w {
			t.Errorf("%s key = %q, want %q", name, got[name], w)
		}
	}
	if DeviceLabelKey != "showcase-enc:device-label" || LocationKey != "showcase-enc:location" {
		t.Fatal("the device label and location keys are never suffixed")
	}
}

func TestDifferentServersGetDifferentSuffixes(t *testing.T) {
	resetScope(t)
	UseServerScope("a.example.test")
	a := ConfigKey()
	scope.Lock()
	scope.configKey = "showcase-enc:config"
	scope.Unlock()
	UseServerScope("b.example.test")
	if a == ConfigKey() {
		t.Fatal("two servers must not share a store's keys")
	}
}

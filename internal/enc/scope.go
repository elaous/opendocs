package enc

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"

	"github.com/elaous/opendocs/internal/uikit"
)

// LocationKey holds "server" when the person chose to keep the encrypted store on the server.
const LocationKey = "showcase-enc:location"

// Where the encrypted store lives. By default it is this browser's storage and every key below is the one
// it has always been. When the person has chosen to keep it on the docstore server they confirmed
// (LocationKey, applied at the next load), the same screens run over that server's documents: the
// target is called "server", and the things that belong to one store (its key list, the passkey made
// for it, the lists of keys the person confirmed, when keys were used and checked) get a suffix naming
// the server, so a store on a server and the one in the browser never mix.
var scope = struct {
	sync.Mutex
	target, serverHost, slot                                       string
	configKey, sealedKey, recoveryChecked, recoverySnooze, trusted string
	keysUsed                                                       string
}{
	target:          "browser",
	slot:            "showcase",
	configKey:       "showcase-enc:config",
	sealedKey:       "showcase-enc:sealed",
	recoveryChecked: "showcase-enc:recovery-checked",
	recoverySnooze:  "showcase-enc:recovery-snooze",
	trusted:         "showcase-enc:trusted-lists",
	keysUsed:        "showcase-enc:keys-used",
}

// DeviceLabelKey is where this device's name is kept; it is the same for every store.
const DeviceLabelKey = "showcase-enc:device-label"

func read(p *string) string {
	scope.Lock()
	defer scope.Unlock()
	return *p
}

// Target is "browser", or "server" when the store lives on the confirmed server.
func Target() string { return read(&scope.target) }

// ServerHost is the host of the server when the store lives there, else "".
func ServerHost() string { return read(&scope.serverHost) }

// Slot, ConfigKey, SealedKey, RecoveryCheckedKey, RecoverySnoozeKey, TrustedListsKey and KeysUsedKey name what
// belongs to the store in use.
func Slot() string               { return read(&scope.slot) }
func ConfigKey() string          { return read(&scope.configKey) }
func SealedKey() string          { return read(&scope.sealedKey) }
func RecoveryCheckedKey() string { return read(&scope.recoveryChecked) }
func RecoverySnoozeKey() string  { return read(&scope.recoverySnooze) }

// TrustedListsKey is where the digests of the key lists the person confirmed (or that a passkey or a
// recovery key opened) are kept in this browser: a known-hosts file for stores.
func TrustedListsKey() string { return read(&scope.trusted) }

// KeysUsedKey is where the time each key last unlocked the store in this browser is kept: a map from a
// key's fingerprint to an RFC 3339 time. It says what this browser saw, not what happened elsewhere.
func KeysUsedKey() string { return read(&scope.keysUsed) }

// UseServerScope switches the keys above to the store of a server. Called once, before the page builds its
// encryption state.
func UseServerScope(host string) {
	sum := sha256.Sum256([]byte(host))
	suffix := "@" + hex.EncodeToString(sum[:6])
	scope.Lock()
	defer scope.Unlock()
	scope.target, scope.serverHost = "server", host
	for _, k := range []*string{&scope.slot, &scope.configKey, &scope.sealedKey, &scope.recoveryChecked, &scope.recoverySnooze, &scope.trusted, &scope.keysUsed} {
		*k += suffix
	}
}

// Label is the name of the encrypted store's save target: the browser's, or "Server <host>" for a store
// on the server (format has the %s that the browser's own label fills).
func Label(browserText, serverFormat string) string {
	if Target() == "browser" {
		return browserText
	}
	return uikit.T("enc.serverStoreLabel", "Server %s (end-to-end encrypted)", ServerHost())
}

// Capacity is how much the store holds (a server has no limit the page knows of).
func Capacity() int64 {
	if Target() == "browser" {
		return 5 << 20
	}
	return 0
}

// Package uikit is the interface language and the small form elements the panels are built from.
package uikit

import (
	"sync"

	"github.com/elaous/gojiberry/i18n"
)

var (
	catalog = i18n.Default()
	mu      sync.RWMutex
	locale  = "en"
)

// Catalog is the message catalog the interface texts come from.
func Catalog() *i18n.Catalog { return catalog }

// Locale is the interface language code.
func Locale() string {
	mu.RLock()
	defer mu.RUnlock()
	return locale
}

// SetLocale changes the interface language code that T and Tn read.
func SetLocale(code string) {
	mu.Lock()
	locale = code
	mu.Unlock()
}

// T is the text for a message id in the interface language, or def (English).
func T(id, def string, args ...any) string { return catalog.Text(Locale(), id, def, args...) }

// Tn is the text for a message that depends on the number n, in the plural form of the interface
// language; the texts take n as their %d.
func Tn(id, one, other string, n int, args ...any) string {
	return catalog.Plural(Locale(), id, one, other, n, args...)
}

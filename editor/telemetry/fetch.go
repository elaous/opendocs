//go:build js && wasm

package telemetry

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
)

// fetchTimeout bounds the wait on backend's own /telemetry endpoint --
// the same reasoning as translate.Fetch's own fetchTimeout: an
// unbounded wait here can wedge the caller's tryBeginAsync guard
// (task #164) forever against a collector that hangs rather than
// erroring, and telemetry itself is the last place worth blocking a
// real user-facing action on.
const fetchTimeout = 15 * time.Second

// Send POSTs payload to backend's own /telemetry endpoint. Blocks on a
// real JS Promise (browser.FetchOpts) -- callers must run this from
// their own goroutine, never directly inside a DOM event callback, the
// same deadlock rule every other blocking network call in this app
// follows. A delivery failure is silently swallowed by the caller
// (editor's own flushTelemetryNow) rather than surfaced to the user --
// telemetry is best-effort background reporting, not a user-facing
// action with its own error state to show.
func Send(backend string, payload Payload) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	resp, err := browser.FetchOpts(strings.TrimSuffix(backend, "/")+"/telemetry", browser.FetchOptions{
		Method:  "POST",
		Body:    string(body),
		Headers: map[string]string{"Content-Type": "application/json"},
		Timeout: fetchTimeout,
	})
	if err != nil {
		return err
	}
	if !resp.OK {
		return fmt.Errorf("telemetry backend returned status %d", resp.Status)
	}
	return nil
}

//go:build js && wasm

// telemetry_wiring.go is task #178's own browser-side half: recording
// which fixed command identifiers fired (recordTelemetryCommand,
// called from keybindings.go's runCommand, export.go's exportAs, and
// table.go's InsertTable call site -- the fixed set editor/telemetry's
// own Commands allowlist enumerates), and periodically flushing the
// accumulated counts to the configured collector
// (ed.config.TelemetryBackendURL) if the person using the editor has
// actually opted in (ed.config.TelemetryEnabled) -- both have to be
// true, not just the URL being set, since an operator configuring a
// collector for a self-hosted deployment is not the same thing as an
// individual user consenting to it. editor/telemetry itself (pure
// Recorder/Payload/allowlist logic, plus fetch.go's actual POST) is
// genuinely independent of everything here, the same "no document
// content, no document identity, no user identity" split its own doc
// comment describes.
package editor

import (
	"time"

	"github.com/elaous/gojiberry/domrt/browser"
	"github.com/elaous/opendocs/editor/telemetry"
)

// telemetryFlushIntervalMs is how often an active telemetry session
// batches its accumulated command counts into one POST -- coarse by
// design (task #178's own roadmap entry), not per-command, so a real
// collector sees infrequent, low-volume traffic rather than a request
// per keystroke-adjacent action.
const telemetryFlushIntervalMs = 20000

// recordTelemetryCommand records one firing of id against the current
// accumulation window -- a no-op whenever telemetry isn't actually
// active (either the user hasn't opted in, or no collector is
// configured), so nothing accumulates in memory at all for a user who
// never turned this on. editor/telemetry.Recorder.Record's own
// allowlist check is the actual structural guarantee that id can never
// carry anything beyond a fixed command identifier -- this is just the
// gate on whether to call it at all.
func (ed *editor) recordTelemetryCommand(id string) {
	if !ed.config.TelemetryEnabled || ed.config.TelemetryBackendURL == "" {
		return
	}
	if ed.telemetryRecorder == nil {
		ed.telemetryRecorder = telemetry.NewRecorder(time.Now())
	}
	ed.telemetryRecorder.Record(id)
}

// applyTelemetryConfig starts or stops the recurring flush cycle to
// match ed.config's current TelemetryEnabled/TelemetryBackendURL --
// called once at startup (right after applyConfig) and again every
// time the settings panel saves, so toggling telemetry off actually
// cancels the pending timer rather than leaving it to fire one last
// time against a now-unconfigured backend.
func (ed *editor) applyTelemetryConfig() {
	active := ed.config.TelemetryEnabled && ed.config.TelemetryBackendURL != ""
	if !active {
		if ed.telemetryTimerActive {
			browser.Window().ClearTimeout(ed.telemetryTimerID)
			ed.telemetryTimerActive = false
		}
		return
	}
	if ed.telemetryTimerActive {
		return
	}
	ed.scheduleTelemetryFlush()
}

// scheduleTelemetryFlush arms a one-shot SetTimeout that flushes and
// then re-arms itself -- the same self-rescheduling shape a real
// setInterval would give, built from SetTimeout since that's all
// domrt/html's Window exposes (see save()'s own debounce for the
// one-shot version of this same primitive).
func (ed *editor) scheduleTelemetryFlush() {
	ed.telemetryTimerActive = true
	ed.telemetryTimerID = browser.Window().SetTimeout(func() {
		ed.telemetryTimerActive = false
		ed.flushTelemetryNow()
		ed.applyTelemetryConfig()
	}, telemetryFlushIntervalMs)
}

// flushTelemetryNow sends whatever's accumulated since the last flush,
// if anything, guarded by tryBeginAsync/endAsync (task #164) so a
// flush that's still in flight when the next interval fires can't
// overlap it. Runs the actual POST in its own goroutine -- see
// translateSelection's own doc comment for why a blocking network call
// can never run directly in a timer callback. A delivery failure is
// silently dropped: telemetry is best-effort background reporting,
// with no user-facing state of its own to show an error in.
func (ed *editor) flushTelemetryNow() {
	if ed.telemetryRecorder == nil {
		return
	}
	payload, ok := ed.telemetryRecorder.Flush(time.Now())
	if !ok {
		return
	}
	backend := ed.config.TelemetryBackendURL
	if backend == "" {
		return
	}
	if !ed.tryBeginAsync("telemetry") {
		return
	}
	go func() {
		defer ed.endAsync("telemetry")
		_ = telemetry.Send(backend, payload)
	}()
}

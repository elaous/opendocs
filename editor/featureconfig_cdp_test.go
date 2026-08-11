//go:build cdp

package editor

// featureconfig_cdp_test.go is the chromedp port of
// e2e/verify_featureconfig.ts/TestFeatureConfigEndToEnd
// (featureconfig_e2e_test.go) -- see cdptestkit_test.go's own doc
// comment for why this exists alongside (not instead of) the
// Playwright version.
import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elaous/opendocs/editor/featureserver"
)

// TestFeatureConfigEndToEndCDP mirrors TestFeatureConfigEndToEnd: serves
// this directory through featureserver.NewHandler with a fixed feature
// config baked in (comments hidden, grammar/formatting/toc disabled,
// images/findreplace hidden), and confirms the injected config
// actually hides/disables the right toolbar elements client-side, with
// an ungated feature (plugins) and an ungated control (insert-table)
// left untouched.
func TestFeatureConfigEndToEndCDP(t *testing.T) {
	requireChromiumCDP(t)
	if err := buildWASM(t); err != nil {
		t.Fatalf("building main.wasm: %v", err)
	}
	if err := ensureWasmExecJS(t); err != nil {
		t.Fatalf("staging wasm_exec.js: %v", err)
	}

	cfg := map[string]string{
		"comments":    "hidden",
		"grammar":     "disabled",
		"images":      "hidden",
		"formatting":  "disabled",
		"findreplace": "hidden",
		"toc":         "disabled",
	}
	srv := httptest.NewServer(featureserver.NewHandler(".", cfg))
	t.Cleanup(srv.Close)
	port := srv.URL[strings.LastIndex(srv.URL, ":")+1:]

	ed := launchEditorCDP(t, port, "")

	checkCDP(t, hasClassCDP(t, ed, "toolbar-comments", "hidden"),
		`comments configured "hidden" should add the hidden class to #toolbar-comments`)
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-spellgrammar"),
		`grammar configured "disabled" should set disabled on #toolbar-spellgrammar`)
	checkCDP(t, hasClassCDP(t, ed, "toolbar-insert-image", "hidden"),
		`images configured "hidden" should add the hidden class to #toolbar-insert-image`)
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-bold"),
		`formatting configured "disabled" should set disabled on #toolbar-bold (one of its own many gated controls)`)
	checkCDP(t, isDisabledCDP(t, ed, "toolbar-align-center"),
		`formatting configured "disabled" should set disabled on #toolbar-align-center too`)
	checkCDP(t, !hasClassCDP(t, ed, "toolbar-plugins", "hidden"),
		"plugins has no config entry, so #toolbar-plugins should not be hidden")
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-plugins"),
		"plugins has no config entry, so #toolbar-plugins should not be disabled")
	checkCDP(t, !isDisabledCDP(t, ed, "toolbar-insert-table"),
		"tables has no config entry, so #toolbar-insert-table should not be disabled")
	checkCDP(t, hasClassCDP(t, ed, "toolbar-find", "hidden"),
		`findreplace configured "hidden" should add the hidden class to #toolbar-find`)
	checkCDP(t, isDisabledCDP(t, ed, "file-menu-toc"),
		`toc configured "disabled" should set disabled on #file-menu-toc`)
	checkCDP(t, isDisabledCDP(t, ed, "file-menu-index"),
		`toc configured "disabled" should also set disabled on #file-menu-index (both gated together)`)

	reportCDP(t, ed)
}

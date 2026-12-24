package pagecheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elaous/opendocs/internal/nginxconf"
)

const headersScript = "../../docker/40-opendocs-headers.sh"

func runHeadersScript(t *testing.T, env ...string) (written, output string, err error) {
	t.Helper()
	return runHeadersScriptOn(t, filepath.Join(t.TempDir(), "default.conf"), env...)
}

func runHeadersScriptOn(t *testing.T, dst string, env ...string) (written, output string, err error) {
	t.Helper()
	cmd := exec.Command("sh", headersScript, "../../nginx.conf", dst)
	cmd.Env = append([]string{"PATH=" + os.Getenv("PATH")}, env...)
	out, err := cmd.CombinedOutput()
	b, readErr := os.ReadFile(dst)
	if readErr != nil && !os.IsNotExist(readErr) {
		t.Fatal(readErr)
	}
	return string(b), string(out), err
}

func changedConf(t *testing.T, env ...string) *nginxconf.Config {
	t.Helper()
	written, out, err := runHeadersScript(t, env...)
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	conf, err := nginxconf.Parse(written)
	if err != nil {
		t.Fatal(err)
	}
	return conf
}

func TestHeadersScriptLeavesTheDefaultAlone(t *testing.T) {
	for _, env := range [][]string{nil, {"OPENDOCS_SCRIPT_SRC=", "OPENDOCS_FRAME_ANCESTORS=", "OPENDOCS_REFERRER_POLICY="}, {"OPENDOCS_FRAME_ANCESTORS='none'"}} {
		if written, out, err := runHeadersScript(t, env...); err != nil || written != "" {
			t.Errorf("%q: wrote %d bytes, error %v: %s", env, len(written), err, out)
		}
	}
}

func TestHeadersScriptChangesOnlyWhatIsSet(t *testing.T) {
	base, err := nginxconf.Parse(read(t, "../../nginx.conf"))
	if err != nil {
		t.Fatal(err)
	}
	const hosts = "https://voices.example.com https://*.cdn.example.com:8443/v1/ blob: 'unsafe-eval' 'sha256-ab+/c='"
	const parents = "https://intranet.example.com https://*.partner.example"
	for _, tc := range []struct {
		env        string
		page, sand [2]string
		referrer   string
	}{
		{env: "OPENDOCS_SCRIPT_SRC=" + hosts, page: [2]string{"'self' ", "'self' " + hosts + " "}},
		{
			env:  "OPENDOCS_FRAME_ANCESTORS=" + parents,
			page: [2]string{"frame-ancestors 'none'", "frame-ancestors " + parents},
			sand: [2]string{"frame-ancestors 'self'", "frame-ancestors 'self' " + parents},
		},
		{env: "OPENDOCS_REFERRER_POLICY=strict-origin", referrer: "strict-origin"},
	} {
		conf := changedConf(t, tc.env)
		if len(conf.Locations) != len(base.Locations) {
			t.Fatalf("%s: %d locations; want %d", tc.env, len(conf.Locations), len(base.Locations))
		}
		for i, l := range conf.Locations {
			change := tc.page
			if strings.Contains(l.Pattern, "sandbox") {
				change = tc.sand
			}
			for _, h := range base.Locations[i].Headers {
				want := h.Value
				switch {
				case h.Name == "Content-Security-Policy" && change[0] != "":
					want = strings.Replace(want, change[0], change[1], 1)
				case h.Name == "Referrer-Policy" && tc.referrer != "":
					want = tc.referrer
				}
				if got := l.Header(h.Name); got != want {
					t.Errorf("%s: %s sends %s %q; want %q", tc.env, l.Pattern, h.Name, got, want)
				}
			}
		}
	}
}

func TestHeadersScriptRefusesUnsafeValues(t *testing.T) {
	for _, tc := range []struct{ env, code string }{
		{`OPENDOCS_SCRIPT_SRC=https://a.example"; add_header X "y`, "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=https://a.example; default-src *", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=https://a.example\nhttps://b.example", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=$host", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=a|b", "OD-HDR-001"},
		{`OPENDOCS_SCRIPT_SRC=a\1`, "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=self", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=unsafe-eval", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=sha256-abc=", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC='strict-dynamic'", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC='unsafe-inline'", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC='", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=https//a.example", "OD-HDR-001"},
		{"OPENDOCS_SCRIPT_SRC=*", "OD-HDR-001"},
		{"OPENDOCS_FRAME_ANCESTORS='self'", "OD-HDR-002"},
		{"OPENDOCS_FRAME_ANCESTORS=self", "OD-HDR-002"},
		{"OPENDOCS_FRAME_ANCESTORS=*", "OD-HDR-002"},
		{"OPENDOCS_FRAME_ANCESTORS=https:", "OD-HDR-002"},
		{"OPENDOCS_FRAME_ANCESTORS=https://*", "OD-HDR-002"},
		{"OPENDOCS_FRAME_ANCESTORS=a&b", "OD-HDR-002"},
		{"OPENDOCS_FRAME_ANCESTORS=https://a.example, https://b.example", "OD-HDR-002"},
		{"OPENDOCS_REFERRER_POLICY=never", "OD-HDR-003"},
	} {
		written, out, err := runHeadersScript(t, tc.env)
		if err == nil || written != "" || !strings.Contains(out, tc.code) {
			t.Errorf("%q: error %v, wrote %d bytes, said %q; want %s", tc.env, err, len(written), out, tc.code)
		}
	}
}

func TestHeadersScriptRerunsAndUndoesItsOwnFile(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "default.conf")
	original := read(t, "../../nginx.conf")
	if err := os.WriteFile(dst, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	env := []string{"OPENDOCS_SCRIPT_SRC=https://a.example", "OPENDOCS_FRAME_ANCESTORS=https://b.example", "OPENDOCS_REFERRER_POLICY=origin"}
	first, out, err := runHeadersScriptOn(t, dst, env...)
	if err != nil || first == original {
		t.Fatalf("first run: %v: %s", err, out)
	}
	if again, out, err := runHeadersScriptOn(t, dst, env...); err != nil || again != first {
		t.Errorf("second run changed the file: %v: %s", err, out)
	}
	if unset, out, err := runHeadersScriptOn(t, dst); err != nil || unset != original {
		t.Errorf("unsetting did not restore nginx.conf: %v: %s", err, out)
	}
}

func TestHeadersScriptKeepsAnOperatorsFile(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "default.conf")
	const own = "server { listen 8443; }\n"
	if err := os.WriteFile(dst, []byte(own), 0o644); err != nil {
		t.Fatal(err)
	}
	got, out, err := runHeadersScriptOn(t, dst, "OPENDOCS_REFERRER_POLICY=origin")
	if err == nil || got != own || !strings.Contains(out, "OD-HDR-004") {
		t.Errorf("error %v, file %q, said %q; want OD-HDR-004 and the file kept", err, got, out)
	}
	if got, out, err := runHeadersScriptOn(t, dst); err != nil || got != own {
		t.Errorf("with nothing set: %v, file %q: %s", err, got, out)
	}
}

func TestHeadersScriptReportsAnUnwritableFile(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "missing", "default.conf")
	cmd := exec.Command("sh", headersScript, "../../nginx.conf", dst)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "OPENDOCS_REFERRER_POLICY=origin"}
	if out, err := cmd.CombinedOutput(); err == nil || !strings.Contains(string(out), "OD-HDR-005") {
		t.Errorf("error %v, said %q; want OD-HDR-005", err, out)
	}
}

func TestImageRunsTheHeadersScript(t *testing.T) {
	dockerfile := read(t, "../../Dockerfile")
	for _, need := range []string{
		"COPY nginx.conf /etc/nginx/conf.d/default.conf",
		"COPY nginx.conf /etc/opendocs/nginx.conf",
		"COPY --chmod=755 docker/40-opendocs-headers.sh /docker-entrypoint.d/",
	} {
		if !strings.Contains(dockerfile, need) {
			t.Errorf("the Dockerfile lacks %q", need)
		}
	}
}

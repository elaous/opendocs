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
	dst := filepath.Join(t.TempDir(), "default.conf")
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
	for _, env := range [][]string{nil, {"OPENDOCS_SCRIPT_SRC=", "OPENDOCS_FRAME_ANCESTORS=", "OPENDOCS_REFERRER_POLICY="}} {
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
	const hosts = "https://voices.example.com https://*.cdn.example.com:8443/v1/ 'sha256-ab+/c='"
	const parents = "'self' https://intranet.example.com"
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
		{env: "OPENDOCS_FRAME_ANCESTORS='none'"},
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

func TestImageRunsTheHeadersScript(t *testing.T) {
	info, err := os.Stat(headersScript)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&0o111 == 0 {
		t.Error("nginx skips an entrypoint script that is not executable")
	}
	dockerfile := read(t, "../../Dockerfile")
	for _, need := range []string{
		"COPY nginx.conf /etc/nginx/conf.d/default.conf",
		"COPY nginx.conf /etc/opendocs/nginx.conf",
		"COPY docker/40-opendocs-headers.sh /docker-entrypoint.d/",
	} {
		if !strings.Contains(dockerfile, need) {
			t.Errorf("the Dockerfile lacks %q", need)
		}
	}
}

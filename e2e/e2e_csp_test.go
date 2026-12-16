//go:build e2e && !(js && wasm)

package e2e

import (
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/elaous/gojiberry/e2etest"
	"github.com/elaous/gojiberry/wasmserve"
	"github.com/elaous/opendocs/encstore"
	"github.com/elaous/opendocs/internal/nginxconf"
)

func siteWithNginxHeaders(t *testing.T) *e2etest.Site {
	t.Helper()
	src, err := os.ReadFile("../../nginx.conf")
	if err != nil {
		t.Fatal(err)
	}
	conf, err := nginxconf.Parse(string(src))
	if err != nil {
		t.Fatal(err)
	}
	site := e2etest.NewSite(t)
	files := http.FileServer(http.Dir(site.Dir()))
	site.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if loc := conf.Match(r.URL.Path); loc != nil {
			for _, h := range loc.Headers {
				w.Header().Set(h.Name, h.Value)
			}
		}
		if strings.HasPrefix(r.URL.Path, "/d/") || strings.HasPrefix(r.URL.Path, "/f/") {
			http.ServeFile(w, r, site.Dir()+"/index.html")
			return
		}
		files.ServeHTTP(w, r)
	}))
	return site
}

func TestPageWorksUnderTheNginxPolicy(t *testing.T) {
	t.Setenv("GOJIBERRY_REQUIRE_BROWSER", "1")
	d := siteWithNginxHeaders(t).OpenURL(t, "/index.html?lang=en")
	d.WaitSelector("canvas")
	d.OK(strings.Contains(d.Str(`(() => { const x = new XMLHttpRequest(); x.open("HEAD", "/main.wasm", false); x.send(); return x.getResponseHeader("Content-Security-Policy") || ""; })()`), "script-src"), "the served policy reaches the browser")

	d.Eval(`window.__violations = []; document.addEventListener("securitypolicyviolation", e => window.__violations.push(e.violatedDirective + " " + e.blockedURI))`, nil)
	d.Eval(`{ const s = document.createElement("script"); s.src = "https://scripts.invalid/x.js"; document.head.appendChild(s); }`, nil)
	d.WaitFor("the external script is refused", `window.__violations.some(v => v.startsWith("script-src"))`)

	d.Click(`button[data-tab="scripts"]`)
	d.WaitSelector("#scripts-source")
	d.Fill("#scripts-source", `editor.log("ran");`)
	d.Click("#scripts-run")
	d.WaitFor("the script finished", `(document.getElementById('scripts-message')||{}).textContent === 'The script finished.'`)
	d.OK(d.Str(`Array.from(document.querySelectorAll('#scripts-log li')).map(l => l.textContent).join('|')`) == "ran", "the Scripts tab runs under the served policy")
	d.OK(d.Int(`window.__violations.filter(v => !v.includes("scripts.invalid")).length`) == 0, "no other violation was reported: "+d.Str(`window.__violations.join(",")`))
	d.NoErrors()

	d.Eval(`{ const s = document.createElement("script"); s.textContent = "window.__ran = 1"; document.body.appendChild(s); const i = document.createElement("div"); i.innerHTML = '<img src="x" onerror="window.__ran = 2">'; document.body.appendChild(i); }`, nil)
	d.WaitFor("both inline forms are refused", `window.__violations.some(v => v.startsWith("script-src-elem inline")) && window.__violations.some(v => v.startsWith("script-src-attr inline"))`)
	d.OK(d.Str(`typeof window.__ran`) == "undefined", "no inline script ran")
}

func TestRecoverySheetPrintsUnderTheNginxPolicy(t *testing.T) {
	t.Setenv("GOJIBERRY_REQUIRE_BROWSER", "1")
	sheet := encstore.RecoverySheet(encstore.SheetText{Title: "Recovery"}, "label", "secret", "fingerprint")
	d := siteWithNginxHeaders(t).OpenURL(t, "/index.html?lang=en&nosw")
	d.WaitSelector("canvas")
	d.OnNewDocument(`window.print = () => { window.__printed = (window.__printed || 0) + 1 }`)
	d.Eval(`{ const f = document.createElement("iframe"); f.id = "sheet"; f.src = URL.createObjectURL(new Blob([`+strconv.Quote(string(sheet))+`], {type: "text/html"})); document.body.appendChild(f); }`, nil)
	d.WaitFor("the sheet loaded", `document.getElementById("sheet").contentDocument && !!document.getElementById("sheet").contentDocument.getElementById("print")`)
	d.WaitFor("the sheet asked to print", `document.getElementById("sheet").contentWindow.__printed >= 1`)
}

func TestSandboxFileDoesNothingAtTopLevelOrInAForeignFrame(t *testing.T) {
	t.Setenv("GOJIBERRY_REQUIRE_BROWSER", "1")
	site := siteWithNginxHeaders(t)
	d := site.OpenURL(t, "/sandbox.html")
	d.Sleep(500)
	d.OK(d.Str(`typeof window.editor`) == "undefined", "the bridge did not start at top level")

	c := site.OpenURL(t, "/index.html?lang=en&nosw")
	c.WaitSelector("canvas")
	c.Eval(`window.heard = []; addEventListener("message", e => heard.push(e.data)); const f = document.createElement("iframe"); f.setAttribute("sandbox", "allow-scripts"); f.src = "sandbox.html"; document.body.appendChild(f)`, nil)
	c.WaitFor("the sandbox file starts in a sandboxed frame of the page", `heard.some(m => m.startsWith('{"op":"ready"'))`)

	other := e2etest.NewPageSite(t, map[string]string{"/": `<!doctype html><script>window.heard = []; addEventListener("message", e => heard.push(e.data))</script><iframe sandbox="allow-scripts" src="` + site.URL + `/sandbox.html"></iframe>`})
	o := other.OpenURL(t, "/")
	o.Sleep(1500)
	o.OK(o.Int(`window.heard.length`) == 0, "a foreign page cannot frame the sandbox: "+o.Str(`window.heard.join(",")`))
}
func TestScriptsTabWorksOfflineUnderTheServiceWorker(t *testing.T) {
	t.Setenv("GOJIBERRY_REQUIRE_BROWSER", "1")
	site := siteWithNginxHeaders(t)
	makefile, err := os.ReadFile("../../Makefile")
	if err != nil {
		t.Fatal(err)
	}
	extra := regexp.MustCompile(`wasmdist -shell (\S+)`).FindStringSubmatch(string(makefile))
	if extra == nil {
		t.Fatal("the Makefile passes no -shell to wasmdist")
	}
	sw, err := wasmserve.ServiceWorker(os.DirFS(site.Dir()), append(append([]string{}, wasmserve.DefaultShell...), strings.Split(extra[1], ",")...), wasmserve.DefaultLazy...)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(site.Dir()+"/sw.js", sw, 0o644); err != nil {
		t.Fatal(err)
	}
	d := site.OpenURL(t, "/index.html?lang=en")
	d.WaitFor("the worker is active", `navigator.serviceWorker.ready.then(() => window.__swReady = true) && true`)
	d.WaitFor("the worker is ready", `window.__swReady === true`)
	d.Reload()
	d.Offline(true)
	d.Reload()
	d.WaitSelector("canvas")
	d.Click(`button[data-tab="scripts"]`)
	d.WaitSelector("#scripts-source")
	d.Fill("#scripts-source", `editor.log("offline");`)
	d.Click("#scripts-run")
	d.WaitFor("the script finished", `(document.getElementById('scripts-message')||{}).textContent === 'The script finished.'`)
	d.OK(d.Str(`Array.from(document.querySelectorAll('#scripts-log li')).map(l => l.textContent).join('|')`) == "offline", "the Scripts tab runs with no network")
}

func TestOnlineScriptFrameKeepsTheSandboxAttributeAndAnOpaqueDestination(t *testing.T) {
	t.Setenv("GOJIBERRY_REQUIRE_BROWSER", "1")
	site := siteWithNginxHeaders(t)
	other := e2etest.NewPageSite(t, map[string]string{"/": `<!doctype html><script>parent.postMessage(JSON.stringify({op: "log", message: "ARRIVED origin=" + self.origin}), "*")</script>`})
	d := site.OpenURL(t, "/index.html?lang=en")
	d.WaitSelector("canvas")
	d.Click(`button[data-tab="scripts"]`)
	d.WaitSelector("#scripts-source")
	log := func() string {
		return d.Str(`Array.from(document.querySelectorAll('#scripts-log li')).map(l => l.textContent).join('|')`)
	}
	d.Fill("#scripts-source", `await new Promise(() => {});`)
	d.Click("#scripts-run")
	d.WaitFor("the frame runs", `!document.getElementById('scripts-stop').disabled`)
	d.OK(d.Str(`document.querySelector("iframe").getAttribute("sandbox") || ""`) == "allow-scripts", "online, the frame carries the sandbox attribute")
	d.Click("#scripts-stop")
	d.WaitFor("it is stopped", `(document.getElementById('scripts-message')||{}).textContent === 'The script was stopped.'`)

	for name, nav := range map[string]string{
		"location": `location.href = "` + other.URL + `/";`,
		"meta":     `const m = document.createElement("meta"); m.httpEquiv = "refresh"; m.content = "0;url=` + other.URL + `/"; document.head.appendChild(m);`,
	} {
		d.Fill("#scripts-source", nav+` await new Promise(r => setTimeout(r, 1500));`)
		d.Click("#scripts-run")
		d.WaitFor(name+" arrived", `Array.from(document.querySelectorAll('#scripts-log li')).some(l => l.textContent.startsWith("ARRIVED"))`)
		d.OK(log() == "ARRIVED origin=null", name+": the destination is an opaque origin: "+log())
		d.Eval(`document.getElementById('scripts-stop') && !document.getElementById('scripts-stop').disabled && document.getElementById('scripts-stop').click()`, nil)
		d.WaitFor(name+" stopped", `!document.getElementById('scripts-stop') || document.getElementById('scripts-stop').disabled`)
	}
}

//go:build e2e && !(js && wasm)

package main

import (
	"strings"
	"testing"

	"github.com/elaous/gojiberry/e2etest"
)

func TestAboutTabShowsTheCreditAndTheSourceLink(t *testing.T) {
	d := e2etest.NewSite(t).Open(t, "?lang=en")
	d.Click(`button[data-tab="about"]`)
	d.WaitSelector("#about-credit")
	d.OK(strings.Contains(d.Text("#about-credit"), "github.com/elaous/gojiberry"), "the credit names the repository")
	d.WaitSelector("#about-credit-xango")
	d.OK(strings.Contains(d.Text("#about-credit-xango"), "Made with the Xangô project, github.com/elaous/xango"), "the Xangô credit")
	d.OK(strings.Contains(d.Text("#about-licence"), "Affero"), "the licence is named")
	d.OK(d.Attr("#about-source", "href") == "https://github.com/elaous/opendocs", "the source link")
	d.OK(d.Attr("#about-gojiberry", "href") == "https://github.com/elaous/gojiberry", "the Gojiberry link")
	d.OK(d.Attr("#about-xango", "href") == "https://github.com/elaous/xango", "the Xangô link")
	d.OK(strings.HasSuffix(d.Attr("#about-licence-text", "href"), "/LICENSE"), "the licence link")
	d.OK(strings.HasSuffix(d.Attr("#about-commercial", "href"), "/COMMERCIAL.md"), "the commercial licence link")
	d.NoErrors()
}

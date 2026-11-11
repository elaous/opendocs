//go:build js && wasm

package main

import (
	"github.com/elaous/gojiberry/xango"
)

const (
	projectRepo    = "https://github.com/elaous/opendocs"
	projectLicence = projectRepo + "/blob/main/LICENSE"
	projectNotice  = projectRepo + "/blob/main/NOTICE"
	gojiberryRepo  = "https://github.com/elaous/gojiberry"
)

func aboutLink(id, href, text string) xango.Node {
	return xango.El("li", nil, xango.El("a", []xango.Attr{xango.A("id", id), xango.A("href", href), xango.A("target", "_blank"), xango.A("rel", "noopener noreferrer")}, xango.Text(text)))
}

// aboutPanel is the About tab: what this is, the licence, the credit to keep and where the source is.
func aboutPanel() xango.Node {
	return xango.Frag(
		xango.El("h4", []xango.Attr{xango.A("class", "gj-doc-title")}, xango.Text(T("about.title", "About OpenDocs"))),
		para("about-what", T("about.what", "OpenDocs is a document editor that runs in your browser. Your documents stay on this device unless you choose to share them."), false),
		para("about-licence", T("about.licence", "The OpenDocs source code is free software under the MIT licence."), false),
		para("about-credit", T("about.credit", "Made with the Gojiberry project, github.com/elaous/gojiberry. Keep this credit in copies and in changed versions."), false),
		xango.El("ul", []xango.Attr{xango.A("id", "about-links"), xango.A("style", "font-size:13px")},
			aboutLink("about-source", projectRepo, T("about.source", "Source code")),
			aboutLink("about-licence-text", projectLicence, T("about.licenceText", "Licence (MIT)")),
			aboutLink("about-notice", projectNotice, T("about.notice", "Notice and credit")),
			aboutLink("about-gojiberry", gojiberryRepo, T("about.gojiberry", "Gojiberry project")),
		),
	)
}

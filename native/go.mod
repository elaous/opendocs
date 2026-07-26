module github.com/elaous/OnDesign/native

go 1.26.0

replace github.com/elaous/OnDesign => ..

replace github.com/elaous/gojiberry => ../../gojiberry

replace github.com/elaous/gojiberry/goxgio => ../../gojiberry/goxgio

require (
	gioui.org v0.10.1
	github.com/elaous/OnDesign v0.0.0-00010101000000-000000000000
	github.com/elaous/gojiberry v0.0.0
	github.com/elaous/gojiberry/goxgio v0.0.0-00010101000000-000000000000
)

require (
	gioui.org/shader v1.0.8 // indirect
	github.com/go-text/typesetting v0.3.4 // indirect
	github.com/gomutex/godocx v0.1.5 // indirect
	github.com/phpdave11/gofpdi v1.0.14-0.20211212211723-1f10f9844311 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/signintech/gopdf v0.37.0 // indirect
	github.com/speedata/hyphenation v1.0.2 // indirect
	golang.org/x/exp/shiny v0.0.0-20250408133849-7e4ce0ab07d0 // indirect
	golang.org/x/image v0.44.0 // indirect
	golang.org/x/net v0.56.0 // indirect
	golang.org/x/sys v0.46.0 // indirect
	golang.org/x/text v0.40.0 // indirect
)

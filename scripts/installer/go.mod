module installateur

// go 1.20 volontairement : le même code doit compiler avec le Go récent
// (Windows 10/11, interface WebView2) et avec Go 1.20 (Windows 7/8,
// interface native), Go >= 1.21 exigeant Windows 10+.
go 1.20

require github.com/jchv/go-webview2 v0.0.0-20260205173254-56598839c808

require (
	github.com/jchv/go-winloader v0.0.0-20250406163304-c1995be93bd1 // indirect
	golang.org/x/sys v0.0.0-20210218145245-beda7e5e158e // indirect
)

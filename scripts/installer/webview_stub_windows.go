//go:build windows && !webview2

package main

// Build Windows 7/8 (Go 1.20, sans étiquette webview2) : WebView2 n'est
// plus supporté sur ces systèmes, l'interface native modernisée est
// utilisée directement.
func runWebViewUI(eng *engine, uninstall bool) bool { return false }

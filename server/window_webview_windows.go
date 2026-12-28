//go:build windows && webview2

package main

import (
	"path/filepath"

	webview2 "github.com/jchv/go-webview2"
)

// Fenêtre propre Windows 10/11 : WebView2 intégré. Taille validée contre
// la zone de travail visible avant création (jamais plus grande que
// l'écran, boutons toujours visibles), position/taille mémorisées.
// Retourne false si le runtime WebView2 est absent, pour repli.
func openAppWindow(url, dataDir string) bool {
	scale := enableWindowDPI()
	rect := initialWindowRect(dataDir, scale)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:    false,
		DataPath: filepath.Join(dataDir, "webview2"),
		WindowOptions: webview2.WindowOptions{
			Title:  "Cabinet Pédiatrie — Dr MHIRI Kais",
			Width:  uint(rect.W),
			Height: uint(rect.H),
			Center: false, // position explicite ci-dessous, jamais hors écran
		},
	})
	if w == nil {
		return false
	}
	defer w.Destroy()
	hwnd := uintptr(w.Window())
	placeWindow(hwnd, rect)
	done := make(chan struct{})
	go watchWindowRect(hwnd, dataDir, done)
	w.Navigate(url)
	w.Run()
	close(done)
	return true
}

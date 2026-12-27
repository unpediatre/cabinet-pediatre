//go:build windows && webview2

package main

import (
	"path/filepath"

	webview2 "github.com/jchv/go-webview2"
)

// Fenêtre propre Windows 10/11 : WebView2 intégré (runtime présent
// d'origine sur Windows 10/11, aucun Chrome requis). Le profil
// (IndexedDB/localStorage de l'app) vit dans le dossier de données du
// cabinet, donc les fiches locales persistent entre les lancements.
// Retourne false si le runtime WebView2 est absent, pour repli.
func openAppWindow(url, dataDir string) bool {
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:    false,
		DataPath: filepath.Join(dataDir, "webview2"),
		WindowOptions: webview2.WindowOptions{
			Title:  "Cabinet Pédiatrie — Dr MHIRI Kais",
			Width:  1280,
			Height: 860,
			Center: true,
		},
	})
	if w == nil {
		return false
	}
	defer w.Destroy()
	w.Navigate(url)
	w.Run()
	return true
}

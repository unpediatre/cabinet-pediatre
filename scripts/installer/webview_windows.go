//go:build windows && webview2

package main

// Interface moderne Windows 10/11 : HTML/CSS dans WebView2 (même moteur
// que Tauri, runtime présent d'origine sur Windows 10/11), servie par le
// mini-serveur local à jeton de server.go. Retourne false si le runtime
// WebView2 est absent : l'appelant bascule alors sur l'interface native.

import (
	"os"

	webview2 "github.com/jchv/go-webview2"
)

func runWebViewUI(eng *engine, uninstall bool) bool {
	scale := enableDPIAware()
	srv, err := newInstallerServer(eng, uninstall, false)
	if err != nil {
		return false
	}
	defer srv.Close()

	// Profil WebView2 éphémère (supprimé à la fermeture) : l'installateur
	// ne laisse aucune trace dans le dossier de données du cabinet.
	dataPath, err := os.MkdirTemp("", "cabinet-installer-webview2-")
	if err != nil {
		return false
	}
	defer os.RemoveAll(dataPath)

	title := welcomeTitle(eng.inst, uninstall) + " — Cabinet Pédiatrie " + appVersion
	instW, instH := fitInstallerSize(980, 720, scale)
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:    false,
		DataPath: dataPath,
		WindowOptions: webview2.WindowOptions{
			Title:  title,
			Width:  uint(instW),
			Height: uint(instH),
			IconId: 1, // icône embarquée (rsrc_windows_amd64.syso)
			Center: false,
		},
	})
	if w == nil {
		return false // runtime WebView2 absent -> interface native
	}
	defer w.Destroy()

	hwnd := uintptr(w.Window())
	placeInstallerWindow(hwnd, instW, instH)
	srv.owner = hwnd
	if icon := loadWindowIcon(); icon != 0 {
		procSendMessage.Call(hwnd, wmSetIcon, 1, icon)
		procSendMessage.Call(hwnd, wmSetIcon, 0, icon)
	}
	srv.onQuit = func() { w.Dispatch(func() { w.Terminate() }) }
	// Sélecteur de dossier sur le thread interface (dialogue modal).
	srv.browseOnUI = func(initial string) (string, error) {
		type result struct {
			path string
			err  error
		}
		ch := make(chan result, 1)
		w.Dispatch(func() {
			path, err := eng.plat.BrowseFolder(hwnd, initial)
			ch <- result{path, err}
		})
		r := <-ch
		return r.path, r.err
	}
	w.Navigate(srv.URL())
	w.Run()
	return true
}

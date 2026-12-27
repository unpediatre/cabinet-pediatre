//go:build darwin

package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

// macOS : fenêtre propre via le mode application d'un navigateur Chromium
// installé (Chrome, Edge, Brave, Chromium), avec un profil dédié persistant
// dans le dossier de données — même approche que Windows 7/8. Le processus
// séparé (profil distinct) bloque jusqu'à la fermeture de la fenêtre, puis
// l'application se termine, comme sous Windows. Sans navigateur Chromium,
// repli sur le navigateur par défaut (Safari) : le serveur reste actif.
func openAppWindow(url, dataDir string) bool {
	candidates := []string{
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	}
	home, _ := os.UserHomeDir()
	for _, c := range candidates {
		// Aussi chercher dans ~/Applications (installation par utilisateur).
		for _, p := range []string{c, filepath.Join(home, c[1:])} {
			if _, err := os.Stat(p); err != nil {
				continue
			}
			profile := filepath.Join(dataDir, "browser-profile")
			cmd := exec.Command(p,
				"--app="+url,
				"--user-data-dir="+profile,
				"--no-first-run",
				"--window-size=1280,860",
			)
			if err := cmd.Run(); err == nil {
				return true
			}
			return false
		}
	}
	return false
}

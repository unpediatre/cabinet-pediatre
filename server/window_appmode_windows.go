//go:build windows && !webview2

package main

import (
	"os"
	"strconv"
	"os/exec"
	"path/filepath"
)

// Fenêtre propre sans WebView2 (variante Windows 7/8, où le runtime
// WebView2 n'est pas garanti) : mode application (--app) d'Edge ou de
// Chrome s'ils sont installés — fenêtre sans onglets ni barre d'adresse,
// profil dédié persistant dans le dossier de données du cabinet.
// Firefox n'a pas d'équivalent --app : repli navigateur par défaut
// (retour false) dans ce cas. Bloque jusqu'à la fermeture de la fenêtre.
func openAppWindow(url, dataDir string) bool {
	candidates := []string{}
	for _, base := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")} {
		if base == "" {
			continue
		}
		candidates = append(candidates,
			filepath.Join(base, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(base, "Google", "Chrome", "Application", "chrome.exe"),
		)
	}
	scale := enableWindowDPI()
	rect := initialWindowRect(dataDir, scale)
	// Chrome/Edge attendent des pixels logiques : convertir.
	if scale > 0 {
		rect = winRect{X: int(float64(rect.X) / scale), Y: int(float64(rect.Y) / scale), W: int(float64(rect.W) / scale), H: int(float64(rect.H) / scale)}
	}
	profile := filepath.Join(dataDir, "fenetre-app")
	for _, exe := range candidates {
		if _, err := os.Stat(exe); err != nil {
			continue
		}
		cmd := exec.Command(exe,
			"--app="+url,
			"--user-data-dir="+profile,
			"--window-size=" + itoa(rect.W) + "," + itoa(rect.H),
			"--window-position=" + itoa(rect.X) + "," + itoa(rect.Y),
			"--no-first-run",
			"--disable-extensions",
		)
		if err := cmd.Start(); err != nil {
			continue
		}
		cmd.Wait()
		return true
	}
	return false
}

func itoa(v int) string { return strconv.Itoa(v) }

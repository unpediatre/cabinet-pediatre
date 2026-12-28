//go:build !windows

package main

// Plateforme de démonstration (Linux/macOS) : permet de lancer la vraie
// interface HTML de l'installateur, de la tester et de la capturer, avec
// une installation simulée dans un dossier temporaire. Jamais compilée
// dans les exécutables Windows.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type demoPlatform struct {
	root     string // dossier temporaire de la démo
	existing string // version "existante" simulée ("" = première installation)
	running  bool   // application simulée en cours d'exécution
	delay    time.Duration
}

func (d *demoPlatform) DataDir() string {
	// Chemin affiché tel quel dans l'interface de capture.
	return `C:\Users\DrMhiri\AppData\Roaming\CabinetPediatrie`
}

// Chemins Windows affichés dans l'interface ; sur Linux ce sont de simples
// noms de dossiers créés dans le répertoire temporaire de la démo.
func (d *demoPlatform) DefaultDir() string {
	return `C:\Users\DrMhiri\AppData\Local\Programs\CabinetPediatrie`
}
func (d *demoPlatform) LegacyDir() string {
	return `C:\Users\DrMhiri\AppData\Local\CabinetPediatrie`
}
func (d *demoPlatform) RegInstall() (string, string) {
	if d.existing == "" {
		return "", ""
	}
	return d.DefaultDir(), d.existing
}
func (d *demoPlatform) ExeExists(dir string) bool {
	if d.existing != "" && dir == d.DefaultDir() {
		return true // installation existante simulée
	}
	_, err := os.Stat(filepath.Join(dir, appExeName))
	return err == nil
}
func (d *demoPlatform) AppRunning() bool { return d.running }
func (d *demoPlatform) CloseApp() bool {
	time.Sleep(400 * time.Millisecond)
	d.running = false
	return true
}
func (d *demoPlatform) BrowseFolder(owner uintptr, initial string) (string, error) {
	return `C:\Users\DrMhiri\Documents\CabinetPediatrie`, nil
}
func (d *demoPlatform) MakeShortcut(lnk, target, dir string) error {
	os.MkdirAll(filepath.Dir(lnk), 0755)
	return os.WriteFile(lnk, []byte("[raccourci simulé] "+target), 0644)
}
func (d *demoPlatform) RemoveShortcut(lnk string) { os.Remove(lnk) }
func (d *demoPlatform) DesktopShortcut() string {
	return filepath.Join(d.root, "Bureau", shortcutName)
}
func (d *demoPlatform) StartMenuShortcut() string {
	return filepath.Join(d.root, "MenuDemarrer", shortcutName)
}
func (d *demoPlatform) FirewallAllow() error {
	time.Sleep(600 * time.Millisecond)
	return nil
}
func (d *demoPlatform) WriteRegistry(dir string) error { return nil }
func (d *demoPlatform) DeleteRegistry() error          { return nil }
func (d *demoPlatform) Launch(exe string) error {
	if _, err := os.Stat(exe); err != nil {
		return fmt.Errorf("exécutable introuvable : %s", exe)
	}
	return nil // pas de lancement réel en démo
}
func (d *demoPlatform) SelfPath() string {
	p, _ := os.Executable()
	return p
}
func (d *demoPlatform) RemoveSelfLater() {}
func (d *demoPlatform) StepPause()       { time.Sleep(d.delay) }
func (d *demoPlatform) NormalizeDir(dir string) string {
	dir = strings.TrimSpace(dir)
	if strings.Contains(dir, `\`) {
		return cleanWinPath(dir)
	}
	return filepath.Clean(dir)
}
func (d *demoPlatform) ValidateDir(dir string) error {
	// Même validation que sous Windows pour les chemins Windows.
	if isAbsWinPath(dir) || strings.Contains(dir, `\`) {
		return validateInstallDir(dir, d.DataDir())
	}
	if dir == "" || dir == "." || !filepath.IsAbs(dir) {
		return fmt.Errorf("indiquez un dossier d'installation absolu")
	}
	return nil
}

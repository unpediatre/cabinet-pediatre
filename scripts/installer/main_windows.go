//go:build windows

// Installateur Cabinet Pédiatrie 1.5.0 (Windows).
//
//   - Windows 10/11 : interface moderne HTML/CSS en WebView2 (comme Tauri),
//     repli automatique sur l'interface native si le runtime est absent.
//   - Windows 7/8   : interface native modernisée (styles visuels, DPI,
//     progression, installation asynchrone).
//   - Mise à jour en place : seul le programme est remplacé, les données
//     (%APPDATA%\CabinetPediatrie), réglages et appairage sont conservés.
//   - Silencieux : /S [/D=<dossier>] ; désinstallation : /uninstall
//     (silencieuse avec /S, suppression des données avec /DELETEDATA).
package main

import (
	"os"
	"path/filepath"
	"runtime"
	"unsafe"
)

func main() {
	runtime.LockOSThread() // interface + COM sur le thread principal
	opts := parseArgs(os.Args[1:])
	eng := newEngine(newPlatform())
	if opts.Uninstall && eng.inst.Dir == "" {
		eng.inst.Dir = filepath.Dir(eng.plat.SelfPath())
	}

	if opts.Silent {
		os.Exit(runSilent(eng, opts))
	}

	// Une seule fenêtre d'installation à la fois.
	mutex, _, _ := procCreateMutex.Call(0, 0,
		uintptr(unsafe.Pointer(utf16("CabinetPediatrieInstallerMutex"))))
	if mutex != 0 {
		if err, _, _ := procGetLastError.Call(); err == 183 { // ERROR_ALREADY_EXISTS
			procMessageBox.Call(0, uintptr(unsafe.Pointer(utf16(
				"L'assistant d'installation de Cabinet Pédiatrie est déjà ouvert."))),
				uintptr(unsafe.Pointer(utf16("Cabinet Pédiatrie"))), 0x40)
			return
		}
	}

	if runWebViewUI(eng, opts.Uninstall) {
		return
	}
	runNativeUI(eng, opts.Uninstall)
}

// runSilent : codes de sortie 0 = succès, 1 = échec, 2 = application
// impossible à fermer.
func runSilent(eng *engine, opts cliOptions) int {
	if eng.plat.AppRunning() && !eng.plat.CloseApp() {
		return 2
	}
	if opts.Uninstall {
		if err := eng.uninstall(opts.DeleteData); err != nil {
			return 1
		}
		return 0
	}
	dir := opts.Dir
	if dir == "" {
		dir = eng.inst.Dir
	}
	err := eng.install(installOptions{
		Dir: dir, Desktop: true, StartMenu: true,
		Firewall: false, CloseAppConfirmed: true,
	})
	if err != nil {
		return 1
	}
	return 0
}

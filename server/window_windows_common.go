//go:build windows

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"
)

// Aides fenêtre Windows communes aux variantes WebView2 (10/11) et
// mode application (7/8) : conscience DPI, zone de travail, taille et
// position mémorisées validées contre l'écran actuel.

var (
	winUser32          = syscall.NewLazyDLL("user32.dll")
	procSetDpiContext2 = winUser32.NewProc("SetProcessDpiAwarenessContext")
	procSetDpiAware2   = winUser32.NewProc("SetProcessDPIAware")
	procGetDpiSystem   = winUser32.NewProc("GetDpiForSystem")
	procSystemParams   = winUser32.NewProc("SystemParametersInfoW")
	procGetWindowRect  = winUser32.NewProc("GetWindowRect")
	procSetWindowPos   = winUser32.NewProc("SetWindowPos")
	procIsZoomed       = winUser32.NewProc("IsZoomed")
	procIsIconic       = winUser32.NewProc("IsIconic")
)

type rect32 struct{ Left, Top, Right, Bottom int32 }

// enableWindowDPI déclare la conscience DPI (par moniteur v2 si
// disponible, sinon système, compatible Windows 7) et retourne l'échelle.
func enableWindowDPI() float64 {
	if procSetDpiContext2.Find() == nil {
		procSetDpiContext2.Call(uintptr(^uintptr(3))) // PER_MONITOR_AWARE_V2 = -4
	} else {
		procSetDpiAware2.Call()
	}
	if procGetDpiSystem.Find() == nil {
		dpi, _, _ := procGetDpiSystem.Call()
		if dpi >= 72 && dpi <= 480 {
			return float64(dpi) / 96.0
		}
	}
	return 1
}

// workArea retourne la zone de travail de l'écran principal
// (SPI_GETWORKAREA = 0x0030), barre des tâches exclue.
func workArea() winRect {
	var rc rect32
	r, _, _ := procSystemParams.Call(0x0030, 0, uintptr(unsafe.Pointer(&rc)), 0)
	if r == 0 || rc.Right <= rc.Left || rc.Bottom <= rc.Top {
		return winRect{X: 0, Y: 0, W: 1280, H: 720}
	}
	return winRect{X: int(rc.Left), Y: int(rc.Top),
		W: int(rc.Right - rc.Left), H: int(rc.Bottom - rc.Top)}
}

// initialWindowRect : position/taille mémorisées si encore valides sur
// l'écran actuel, sinon fenêtre centrée tenant dans la zone visible.
func initialWindowRect(dataDir string, scale float64) winRect {
	work := workArea()
	if b, err := os.ReadFile(filepath.Join(dataDir, "fenetre.json")); err == nil {
		var saved winRect
		if json.Unmarshal(b, &saved) == nil {
			if r, ok := clampRect(saved, work); ok {
				return r
			}
		}
	}
	return fitWindow(1280, 860, scale, work)
}

func saveWindowRect(dataDir string, r winRect) {
	if b, err := json.Marshal(r); err == nil {
		os.WriteFile(filepath.Join(dataDir, "fenetre.json"), b, 0600)
	}
}

// watchWindowRect mémorise taille/position pendant la vie de la fenêtre
// (hors plein écran/réduite), pour les restaurer au prochain lancement.
func watchWindowRect(hwnd uintptr, dataDir string, done <-chan struct{}) {
	var last winRect
	t := time.NewTicker(700 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-done:
			return
		case <-t.C:
			if z, _, _ := procIsZoomed.Call(hwnd); z != 0 {
				continue
			}
			if i, _, _ := procIsIconic.Call(hwnd); i != 0 {
				continue
			}
			var rc rect32
			if r, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&rc))); r == 0 {
				continue
			}
			cur := winRect{X: int(rc.Left), Y: int(rc.Top),
				W: int(rc.Right - rc.Left), H: int(rc.Bottom - rc.Top)}
			if cur.W >= 640 && cur.H >= 480 && cur != last {
				last = cur
				saveWindowRect(dataDir, cur)
			}
		}
	}
}

// placeWindow positionne la fenêtre exactement sur le rectangle validé
// (SWP_NOZORDER | SWP_NOACTIVATE = 0x0004 | 0x0010).
func placeWindow(hwnd uintptr, r winRect) {
	procSetWindowPos.Call(hwnd, 0, uintptr(r.X), uintptr(r.Y),
		uintptr(r.W), uintptr(r.H), 0x0004|0x0010)
}

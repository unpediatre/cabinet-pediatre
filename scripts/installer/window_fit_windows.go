//go:build windows

package main

import "unsafe"

// Zone de travail visible et plafonnement de la fenêtre installateur :
// jamais plus grande que l'écran, boutons toujours visibles, même à
// 125/150 % sur un petit écran.

var (
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
	procSetWindowPosInst     = user32.NewProc("SetWindowPos")
)

type instRect struct{ X, Y, W, H int }
type rect32Inst struct{ Left, Top, Right, Bottom int32 }

func installerWorkArea() instRect {
	var rc rect32Inst
	r, _, _ := procSystemParametersInfo.Call(0x0030, 0, uintptr(unsafe.Pointer(&rc)), 0) // SPI_GETWORKAREA
	if r == 0 || rc.Right <= rc.Left || rc.Bottom <= rc.Top {
		return instRect{0, 0, 1280, 720}
	}
	return instRect{int(rc.Left), int(rc.Top), int(rc.Right - rc.Left), int(rc.Bottom - rc.Top)}
}

// fitInstallerSize : taille logique souhaitée mise à l'échelle, plafonnée
// à 94 % de la zone de travail.
func fitInstallerSize(desW, desH int, scale float64) (int, int) {
	if scale <= 0 {
		scale = 1
	}
	work := installerWorkArea()
	w := int(float64(desW) * scale)
	h := int(float64(desH) * scale)
	if max := work.W * 94 / 100; w > max {
		w = max
	}
	if max := work.H * 94 / 100; h > max {
		h = max
	}
	return w, h
}

func placeInstallerWindow(hwnd uintptr, w, h int) {
	work := installerWorkArea()
	x := work.X + (work.W-w)/2
	y := work.Y + (work.H-h)/2
	procSetWindowPosInst.Call(hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 0x0004|0x0010)
}

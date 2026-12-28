//go:build windows

package main

// Interface native modernisée : repli Windows 7/8 (WebView2 n'y est plus
// supporté) et repli si le runtime WebView2 est absent sous Windows 10/11.
// Par rapport à la v1.4 : styles visuels comctl32 v6 (boutons/thème
// Windows actuels au lieu du rendu Windows 95), conscience DPI (plus de
// fenêtre floue à 125/150 %), icône, barre de progression, et surtout
// installation dans une goroutine — la fenêtre ne gèle plus.

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

const (
	wsOverlapped  = 0x00CF0000
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000
	wsChild       = 0x40000000
	wsVisible     = 0x10000000
	wsBorder      = 0x00800000
	wsTabStop     = 0x00010000
	bsPushButton  = 0x00000000
	bsAutoCheck   = 0x00000003
	bsDefPush     = 0x00000001
	esAutoHScroll = 0x00000080
	ssLeft        = 0x00000000
	wmDestroy     = 0x0002
	wmClose       = 0x0010
	wmCommand     = 0x0111
	wmSetFont     = 0x0030
	wmSetIcon     = 0x0080
	wmCtlColor    = 0x0138 // WM_CTLCOLORSTATIC
	wmAppProgress = 0x8000 + 1
	swShow        = 5
	swHide        = 0
	bmGetCheck    = 0x00F0
	bmSetCheck    = 0x00F1
	bstChecked    = 1
	mbYesNo       = 0x00000004
	mbIconWarn    = 0x00000030
	mbIconError   = 0x00000010
	idYes         = 6
	pbmSetPos     = 0x0402
	pbmSetRange32 = 0x0406
)

const (
	idBack = 101 + iota
	idNext
	idCancel
	idBrowse
	idPathEdit
	idDesktop
	idStartMenu
	idFirewall
	idLaunch
	idDeleteData
)

var (
	procRegisterClassEx = user32.NewProc("RegisterClassExW")
	procCreateWindowEx  = user32.NewProc("CreateWindowExW")
	procDefWindowProc   = user32.NewProc("DefWindowProcW")
	procShowWindow      = user32.NewProc("ShowWindow")
	procUpdateWindow    = user32.NewProc("UpdateWindow")
	procGetMessage      = user32.NewProc("GetMessageW")
	procTranslateMsg    = user32.NewProc("TranslateMessage")
	procDispatchMsg     = user32.NewProc("DispatchMessageW")
	procPostQuit        = user32.NewProc("PostQuitMessage")
	procSetWindowText   = user32.NewProc("SetWindowTextW")
	procGetWindowText   = user32.NewProc("GetWindowTextW")
	procEnableWindow    = user32.NewProc("EnableWindow")
	procDestroyWindow   = user32.NewProc("DestroyWindow")
	procGetSystemMetric = user32.NewProc("GetSystemMetrics")
	procLoadCursor      = user32.NewProc("LoadCursorW")
	procCreateFont      = gdi32.NewProc("CreateFontW")
	procCreateBrush     = gdi32.NewProc("CreateSolidBrush")
	procSetTextColor    = gdi32.NewProc("SetTextColor")
	procSetBkMode       = gdi32.NewProc("SetBkMode")
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
}

type actCtx struct {
	cbSize                 uint32
	dwFlags                uint32
	lpSource               *uint16
	wProcessorArchitecture uint16
	wLangID                uint16
	lpAssemblyDirectory    *uint16
	lpResourceName         *uint16
	lpApplicationName      *uint16
	hModule                uintptr
}

type initCommonControlsEx struct {
	dwSize uint32
	dwICC  uint32
}

// enableVisualStyles active comctl32 v6 via un contexte d'activation
// (équivalent du manifest, sans outil de génération de ressources).
func enableVisualStyles() {
	manifest := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<assembly xmlns="urn:schemas-microsoft-com:asm.v1" manifestVersion="1.0">
  <dependency><dependentAssembly>
    <assemblyIdentity type="win32" name="Microsoft.Windows.Common-Controls"
      version="6.0.0.0" processorArchitecture="amd64"
      publicKeyToken="6595b64144ccf1df" language="*"/>
  </dependentAssembly></dependency>
</assembly>`
	f, err := os.CreateTemp("", "cabinet-installer-*.manifest")
	if err != nil {
		return
	}
	path := f.Name()
	f.WriteString(manifest)
	f.Close()
	defer os.Remove(path)
	ac := actCtx{cbSize: uint32(unsafe.Sizeof(actCtx{})), lpSource: utf16(path)}
	ctx, _, _ := procCreateActCtx.Call(uintptr(unsafe.Pointer(&ac)))
	if ctx != ^uintptr(0) && ctx != 0 {
		var cookie uintptr
		procActivateActCtx.Call(ctx, uintptr(unsafe.Pointer(&cookie)))
		// Contexte gardé actif toute la vie du processus (contrôles thématisés).
	}
	icc := initCommonControlsEx{dwSize: uint32(unsafe.Sizeof(initCommonControlsEx{})),
		dwICC: 0x00000020 | 0x00004000} // ICC_PROGRESS_CLASS | ICC_STANDARD_CLASSES
	procInitCommonCtrls.Call(uintptr(unsafe.Pointer(&icc)))
}

// enableDPIAware déclare la conscience DPI et retourne le facteur d'échelle.
func enableDPIAware() float64 {
	if procSetDpiContext.Find() == nil {
		// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = -4
		procSetDpiContext.Call(uintptr(^uintptr(3)))
	} else {
		procSetDpiAware.Call()
	}
	if procGetDpiForSystem.Find() == nil {
		dpi, _, _ := procGetDpiForSystem.Call()
		if dpi >= 72 && dpi <= 480 {
			return float64(dpi) / 96.0
		}
	}
	return 1
}

func loadWindowIcon() uintptr {
	f, err := os.CreateTemp("", "cabinet-*.ico")
	if err != nil {
		return 0
	}
	path := f.Name()
	f.Write(appIcon)
	f.Close()
	defer os.Remove(path)
	icon, _, _ := procLoadImage.Call(0, uintptr(unsafe.Pointer(utf16(path))),
		1, 32, 32, 0x00000010) // IMAGE_ICON, LR_LOADFROMFILE
	return icon
}

type nativeUI struct {
	eng       *engine
	uninstall bool
	scale     float64

	hwnd      uintptr
	hTitle    uintptr
	hBody     uintptr
	hPathLbl  uintptr
	hPath     uintptr
	hBrowse   uintptr
	hDesktop  uintptr
	hStart    uintptr
	hFirewall uintptr
	hLaunch   uintptr
	hDelete   uintptr
	hStatus   uintptr
	hProgress uintptr
	btnBack   uintptr
	btnNext   uintptr
	btnCancel uintptr
	bgBrush   uintptr

	page     int // 0 accueil, 1 dossier/options, 2 terminé
	done     bool
	running  bool
	finalDir string
}

func (u *nativeUI) px(v int) int { return int(float64(v) * u.scale) }

func (u *nativeUI) create(class, text string, style uint32, x, y, w, h, id int) uintptr {
	hwnd, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16(class))),
		uintptr(unsafe.Pointer(utf16(text))),
		uintptr(wsChild|wsVisible|style),
		uintptr(u.px(x)), uintptr(u.px(y)), uintptr(u.px(w)), uintptr(u.px(h)),
		u.hwnd, uintptr(id), 0, 0)
	return hwnd
}

func setText(hwnd uintptr, s string) {
	procSetWindowText.Call(hwnd, uintptr(unsafe.Pointer(utf16(s))))
}

func getText(hwnd uintptr) string {
	buf := make([]uint16, 1024)
	n, _, _ := procGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf[:n])
}

func showCtl(hwnd uintptr, visible bool) {
	if visible {
		procShowWindow.Call(hwnd, swShow)
	} else {
		procShowWindow.Call(hwnd, swHide)
	}
}

func isChecked(hwnd uintptr) bool {
	r, _, _ := procSendMessage.Call(hwnd, bmGetCheck, 0, 0)
	return r == bstChecked
}

func setChecked(hwnd uintptr, on bool) {
	v := uintptr(0)
	if on {
		v = bstChecked
	}
	procSendMessage.Call(hwnd, bmSetCheck, v, 0)
}

func (u *nativeUI) messageBox(text, title string, flags uint32) int {
	r, _, _ := procMessageBox.Call(u.hwnd, uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16(title))), uintptr(flags))
	return int(r)
}

func (u *nativeUI) refresh() {
	inst := u.eng.inst
	if u.uninstall {
		setText(u.hTitle, "Désinstallation de Cabinet Pédiatrie")
		if u.done {
			setText(u.hBody, "Désinstallation terminée.")
			showCtl(u.hDelete, false)
			setText(u.btnNext, "Terminer")
		} else {
			setText(u.hBody, "Le programme va être retiré de :\r\n"+inst.Dir+
				"\r\n\r\nPar défaut, vos données patients et réglages sont CONSERVÉS dans :\r\n"+
				u.eng.plat.DataDir()+
				"\r\n\r\nCochez la case ci-dessous uniquement si vous voulez aussi les supprimer définitivement.")
			showCtl(u.hDelete, true)
			setText(u.btnNext, "Désinstaller")
		}
		for _, h := range []uintptr{u.hPathLbl, u.hPath, u.hBrowse, u.hDesktop, u.hStart, u.hFirewall, u.hLaunch, u.btnBack} {
			showCtl(h, false)
		}
		return
	}
	switch u.page {
	case 0:
		setText(u.hTitle, welcomeTitle(inst, false)+" "+appVersion)
		setText(u.hBody, welcomeText(inst))
		for _, h := range []uintptr{u.hPathLbl, u.hPath, u.hBrowse, u.hDesktop, u.hStart, u.hFirewall, u.hLaunch, u.hDelete, u.btnBack} {
			showCtl(h, false)
		}
		setText(u.btnNext, "Suivant >")
	case 1:
		setText(u.hTitle, "Dossier d'installation")
		if inst.Update {
			setText(u.hBody, "Mise à jour en place : le dossier de l'installation existante est repris. "+
				"Seul le programme sera remplacé, vos données et l'appairage multiposte sont conservés.")
		} else {
			setText(u.hBody, "Choisissez le dossier où Cabinet Pédiatrie sera installé. "+
				"Le chemin proposé est dans votre dossier utilisateur : aucun droit administrateur requis.")
		}
		for _, h := range []uintptr{u.hPathLbl, u.hPath, u.hBrowse, u.hDesktop, u.hStart, u.hFirewall, u.btnBack} {
			showCtl(h, true)
		}
		showCtl(u.hLaunch, false)
		showCtl(u.hDelete, false)
		if inst.Update {
			setText(u.btnNext, "Mettre à jour")
		} else {
			setText(u.btnNext, "Installer")
		}
	case 2:
		setText(u.hTitle, "Terminé")
		if inst.Update {
			setText(u.hBody, "Mise à jour terminée : Cabinet Pédiatrie "+appVersion+
				" est installé dans :\r\n"+u.finalDir+
				"\r\n\r\nVos données, réglages et l'appairage multiposte ont été conservés.")
		} else {
			setText(u.hBody, "Installation terminée : Cabinet Pédiatrie "+appVersion+
				" est installé dans :\r\n"+u.finalDir+
				"\r\n\r\nMot de passe par défaut : 0000 (à changer dans l'application, Données).")
		}
		for _, h := range []uintptr{u.hPathLbl, u.hPath, u.hBrowse, u.hDesktop, u.hStart, u.hFirewall, u.hDelete, u.btnBack} {
			showCtl(h, false)
		}
		showCtl(u.hLaunch, true)
		setText(u.btnNext, "Terminer")
	}
}

func (u *nativeUI) setRunning(running bool) {
	u.running = running
	for _, h := range []uintptr{u.btnBack, u.btnNext, u.btnCancel, u.hBrowse, u.hPath,
		u.hDesktop, u.hStart, u.hFirewall, u.hDelete} {
		enable := uintptr(1)
		if running {
			enable = 0
		}
		procEnableWindow.Call(h, enable)
	}
	showCtl(u.hProgress, running)
	if running {
		procSendMessage.Call(u.hProgress, pbmSetRange32, 0, 100)
		procSendMessage.Call(u.hProgress, pbmSetPos, 0, 0)
	}
}

// onProgressUpdate est appelé sur le thread interface (via PostMessage).
func (u *nativeUI) onProgressUpdate() {
	p := u.eng.snapshot()
	procSendMessage.Call(u.hProgress, pbmSetPos, uintptr(p.Percent), 0)
	if p.Step != "" {
		setText(u.hStatus, p.Step)
	}
	if p.Done {
		u.setRunning(false)
		setText(u.hStatus, "")
		if p.Error != "" {
			u.messageBox(p.Error, "Cabinet Pédiatrie", mbIconError)
			return
		}
		u.done = true
		u.finalDir = p.Dir
		if !u.uninstall {
			u.page = 2
		}
		u.refresh()
	}
}

func (u *nativeUI) confirmCloseApp() bool {
	if !u.eng.plat.AppRunning() {
		return true
	}
	r := u.messageBox("Cabinet Pédiatrie est en cours d'exécution.\r\n\r\n"+
		"L'application doit être fermée pour continuer. Assurez-vous qu'aucune "+
		"synchronisation secrétaire n'est en cours, puis cliquez Oui pour la fermer maintenant.",
		"Application ouverte", mbYesNo|mbIconWarn)
	return r == idYes
}

func (u *nativeUI) onNext() {
	if u.running {
		return
	}
	if u.uninstall {
		if u.done {
			procPostQuit.Call(0)
			return
		}
		if u.messageBox("Désinstaller Cabinet Pédiatrie ?", "Confirmation", mbYesNo|mbIconWarn) != idYes {
			return
		}
		if !u.confirmCloseApp() {
			return
		}
		deleteData := isChecked(u.hDelete)
		u.setRunning(true)
		go u.eng.uninstall(deleteData)
		return
	}
	switch u.page {
	case 0:
		u.page = 1
		u.refresh()
	case 1:
		dir := strings.TrimSpace(getText(u.hPath))
		if err := u.eng.plat.ValidateDir(u.eng.plat.NormalizeDir(dir)); err != nil {
			u.messageBox(err.Error(), "Cabinet Pédiatrie", mbIconWarn)
			return
		}
		if !u.confirmCloseApp() {
			return
		}
		opts := installOptions{
			Dir: dir, Desktop: isChecked(u.hDesktop),
			StartMenu: isChecked(u.hStart), Firewall: isChecked(u.hFirewall),
			CloseAppConfirmed: true,
		}
		u.setRunning(true)
		go u.eng.install(opts) // hors thread interface : aucun gel
	case 2:
		if isChecked(u.hLaunch) {
			u.eng.plat.Launch(filepath.Join(u.finalDir, appExeName))
		}
		procPostQuit.Call(0)
	}
}

func (u *nativeUI) wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmAppProgress:
		u.onProgressUpdate()
		return 0
	case wmCtlColor:
		procSetTextColor.Call(wParam, 0x003A3217) // encre #17323A en BGR
		procSetBkMode.Call(wParam, 1)             // TRANSPARENT
		return u.bgBrush
	case wmCommand:
		switch int(wParam & 0xFFFF) {
		case idNext:
			u.onNext()
		case idBack:
			if u.page > 0 && !u.running {
				u.page--
				u.refresh()
			}
		case idCancel:
			if !u.running {
				procPostQuit.Call(0)
			}
		case idBrowse:
			if chosen, err := u.eng.plat.BrowseFolder(u.hwnd, getText(u.hPath)); err == nil {
				setText(u.hPath, chosen)
			}
		}
		return 0
	case wmClose:
		if u.running {
			u.messageBox("Une opération est en cours, veuillez patienter quelques secondes.",
				"Cabinet Pédiatrie", mbIconWarn)
			return 0
		}
		procPostQuit.Call(0)
		return 0
	case wmDestroy:
		procPostQuit.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

// runNativeUI affiche l'assistant natif et bloque jusqu'à fermeture.
func runNativeUI(eng *engine, uninstall bool) {
	enableVisualStyles()
	u := &nativeUI{eng: eng, uninstall: uninstall, scale: enableDPIAware()}
	u.bgBrush, _, _ = procCreateBrush.Call(0x00FAFAF7) // #F7FAFA en BGR

	hInstance, _, _ := procGetModuleHandle.Call(0)
	icon := loadWindowIcon()
	cursor, _, _ := procLoadCursor.Call(0, 32512) // IDC_ARROW
	className := utf16("CabinetPediatrieInstaller")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(u.wndProc),
		hInstance:     hInstance,
		hIcon:         icon,
		hIconSm:       icon,
		hCursor:       cursor,
		hbrBackground: u.bgBrush,
		lpszClassName: className,
	}
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	title := welcomeTitle(eng.inst, uninstall) + " " + appVersion
	// Échelle réduite si l'écran est petit : fenêtre et contrôles
	// tiennent toujours dans la zone de travail visible.
	work := installerWorkArea()
	if maxScale := float64(work.W) / 660; u.scale > maxScale {
		u.scale = maxScale
	}
	if maxScale := float64(work.H) / 568; u.scale > maxScale {
		u.scale = maxScale
	}
	winW, winH := u.px(640), u.px(548)
	x := work.X + (work.W-winW)/2
	y := work.Y + (work.H-winH)/2
	u.hwnd, _, _ = procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16(title))),
		uintptr(wsCaption|wsSysMenu|wsMinimizeBox),
		uintptr(x), uintptr(y), uintptr(winW), uintptr(winH), 0, 0, hInstance, 0)
	if icon != 0 {
		procSendMessage.Call(u.hwnd, wmSetIcon, 1, icon) // ICON_BIG
		procSendMessage.Call(u.hwnd, wmSetIcon, 0, icon) // ICON_SMALL
	}

	u.hTitle = u.create("STATIC", "", ssLeft, 28, 24, 580, 32, 0)
	u.hBody = u.create("STATIC", "", ssLeft, 28, 66, 580, 150, 0)
	u.hPathLbl = u.create("STATIC", "Dossier d'installation :", ssLeft, 28, 224, 340, 22, 0)
	u.hPath = u.create("EDIT", eng.inst.Dir, wsBorder|wsTabStop|esAutoHScroll, 28, 250, 452, 30, idPathEdit)
	u.hBrowse = u.create("BUTTON", "Parcourir…", bsPushButton|wsTabStop, 490, 250, 118, 30, idBrowse)
	u.hDesktop = u.create("BUTTON", "Créer un raccourci sur le bureau", bsAutoCheck|wsTabStop, 28, 294, 420, 24, idDesktop)
	u.hStart = u.create("BUTTON", "Créer un raccourci dans le menu Démarrer", bsAutoCheck|wsTabStop, 28, 322, 460, 24, idStartMenu)
	u.hFirewall = u.create("BUTTON", "Autoriser le pare-feu (poste du médecin, port 8765, réseau privé)", bsAutoCheck|wsTabStop, 28, 350, 580, 24, idFirewall)
	u.hLaunch = u.create("BUTTON", "Lancer Cabinet Pédiatrie maintenant", bsAutoCheck|wsTabStop, 28, 294, 420, 24, idLaunch)
	u.hDelete = u.create("BUTTON", "Supprimer aussi définitivement les données patients et réglages", bsAutoCheck|wsTabStop, 28, 294, 580, 24, idDeleteData)
	u.hStatus = u.create("STATIC", "", ssLeft, 28, 392, 580, 22, 0)
	u.hProgress = u.create("msctls_progress32", "", 0, 28, 418, 580, 18, 0)
	showCtl(u.hProgress, false)
	u.btnBack = u.create("BUTTON", "< Retour", bsPushButton|wsTabStop, 332, 448, 88, 34, idBack)
	u.btnNext = u.create("BUTTON", "Suivant >", bsDefPush|wsTabStop, 428, 448, 92, 34, idNext)
	u.btnCancel = u.create("BUTTON", "Annuler", bsPushButton|wsTabStop, 528, 448, 92, 34, idCancel)

	setChecked(u.hDesktop, true)
	setChecked(u.hStart, true)
	setChecked(u.hLaunch, true)

	font, _, _ := procCreateFont.Call(uintptr(-u.px(15)), 0, 0, 0, 400, 0, 0, 0, 0, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI")))) // CLEARTYPE_QUALITY=5
	titleFont, _, _ := procCreateFont.Call(uintptr(-u.px(21)), 0, 0, 0, 600, 0, 0, 0, 0, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI Semibold"))))
	for _, h := range []uintptr{u.hBody, u.hPathLbl, u.hPath, u.hBrowse, u.hDesktop, u.hStart,
		u.hFirewall, u.hLaunch, u.hDelete, u.hStatus, u.btnBack, u.btnNext, u.btnCancel} {
		procSendMessage.Call(h, wmSetFont, font, 1)
	}
	procSendMessage.Call(u.hTitle, wmSetFont, titleFont, 1)

	// Progression : la goroutine d'installation poste un message, le
	// thread interface met à jour barre et statut.
	eng.onProgress = func() {
		procPostMessage.Call(u.hwnd, wmAppProgress, 0, 0)
	}

	u.refresh()
	procShowWindow.Call(u.hwnd, swShow)
	procUpdateWindow.Call(u.hwnd)

	var m winMsg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMsg.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
}

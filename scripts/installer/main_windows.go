// Assistant d'installation Cabinet Pédiatrie (Windows).
// Installation classique en étapes, choix du dossier, et mise à jour
// en place quand une installation existante est détectée : seul le
// programme est remplacé, les données (%APPDATA%\CabinetPediatrie)
// et l'appairage multiposte sont conservés.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed app.exe
var appExe []byte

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
	swShow        = 5
	swHide        = 0
	bmGetCheck    = 0x00F0
	bmSetCheck    = 0x00F1
	bstChecked    = 1
	mbYesNo       = 0x00000004
	mbIconWarn    = 0x00000030
	mbIconInfo    = 0x00000040
	mbIconError   = 0x00000010
	idYes         = 6
	cwUseDefault  = -2147483648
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
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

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
	procSendMessage     = user32.NewProc("SendMessageW")
	procEnableWindow    = user32.NewProc("EnableWindow")
	procMessageBox      = user32.NewProc("MessageBoxW")
	procDestroyWindow   = user32.NewProc("DestroyWindow")
	procGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
	procCreateFont      = gdi32.NewProc("CreateFontW")
	procBrowseFolder    = shell32.NewProc("SHBrowseForFolderW")
	procGetPathFromID   = shell32.NewProc("SHGetPathFromIDListW")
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

type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	ptX     int32
	ptY     int32
}

type browseInfo struct {
	hwndOwner      uintptr
	pidlRoot       uintptr
	pszDisplayName *uint16
	lpszTitle      *uint16
	ulFlags        uint32
	lpfn           uintptr
	lParam         uintptr
	iImage         int32
}

var (
	hwndMain    uintptr
	hTitle      uintptr
	hBody       uintptr
	hPathLabel  uintptr
	hPath       uintptr
	hBrowse     uintptr
	hDesktop    uintptr
	hStartMenu  uintptr
	hFirewall   uintptr
	hLaunch     uintptr
	hDeleteData uintptr
	hStatus     uintptr
	btnBack     uintptr
	btnNext     uintptr
	btnCancel   uintptr

	page        int // 0 accueil, 1 dossier/options, 2 terminé
	uninstall   bool
	inst        installation
	installDir  string
	installDone bool
)

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func createControl(class, text string, style uint32, x, y, w, h int, id int) uintptr {
	hwnd, _, _ := procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(utf16(class))),
		uintptr(unsafe.Pointer(utf16(text))),
		uintptr(wsChild|wsVisible|style),
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		hwndMain, uintptr(id), 0, 0)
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

func show(hwnd uintptr, visible bool) {
	if visible {
		procShowWindow.Call(hwnd, swShow)
	} else {
		procShowWindow.Call(hwnd, swHide)
	}
}

func checked(hwnd uintptr) bool {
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

func messageBox(text, title string, flags uint32) int {
	r, _, _ := procMessageBox.Call(hwndMain, uintptr(unsafe.Pointer(utf16(text))),
		uintptr(unsafe.Pointer(utf16(title))), uintptr(flags))
	return int(r)
}

func dataDir() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(base, "CabinetPediatrie")
}

func defaultDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(base, "Programs", "CabinetPediatrie")
}

func legacyDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Local")
	}
	return filepath.Join(base, "CabinetPediatrie")
}

func exeExists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "CabinetPediatrie.exe"))
	return err == nil
}

func regQuery(value string) string {
	out, err := exec.Command("reg", "query", `HKCU\Software\CabinetPediatrie`, "/v", value).Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.Contains(line, "REG_SZ") {
			parts := strings.SplitN(line, "REG_SZ", 2)
			return strings.TrimSpace(parts[1])
		}
	}
	return ""
}

func regAdd(key, value, data string) {
	exec.Command("reg", "add", key, "/v", value, "/t", "REG_SZ", "/d", data, "/f").Run()
}

func appRunning() bool {
	out, err := exec.Command("tasklist", "/FI", "IMAGENAME eq CabinetPediatrie.exe", "/NH").Output()
	return err == nil && strings.Contains(string(out), "CabinetPediatrie.exe")
}

func closeRunningApp() bool {
	exec.Command("taskkill", "/IM", "CabinetPediatrie.exe", "/T").Run()
	for i := 0; i < 20; i++ {
		if !appRunning() {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	exec.Command("taskkill", "/IM", "CabinetPediatrie.exe", "/T", "/F").Run()
	time.Sleep(500 * time.Millisecond)
	return !appRunning()
}

func makeShortcut(lnk, target, dir string) {
	ps := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.Description='Cabinet Pédiatrie multiposte';$s.Save()`,
		strings.ReplaceAll(lnk, "'", "''"), strings.ReplaceAll(target, "'", "''"), strings.ReplaceAll(dir, "'", "''"))
	exec.Command("powershell", "-NoProfile", "-Command", ps).Run()
}

func doInstall(dir string, desktop, startMenu, firewall bool) error {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	exe := filepath.Join(dir, "CabinetPediatrie.exe")
	tmp := exe + ".nouveau"
	if err := os.WriteFile(tmp, appExe, 0755); err != nil {
		return err
	}
	if err := os.Rename(tmp, exe); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("remplacement impossible : l'application est peut-être encore ouverte. Fermez-la puis réessayez. (%v)", err)
	}
	// Désinstalleur : copie de cet installateur, mode /uninstall.
	if self, err := os.Executable(); err == nil {
		if data, err := os.ReadFile(self); err == nil {
			os.WriteFile(filepath.Join(dir, "Desinstaller.exe"), data, 0755)
		}
	}
	os.WriteFile(filepath.Join(dir, "version.txt"),
		[]byte("Cabinet Pédiatrie "+appVersion+" ("+variant+")\n"), 0644)

	regAdd(`HKCU\Software\CabinetPediatrie`, "InstallDir", dir)
	regAdd(`HKCU\Software\CabinetPediatrie`, "Version", appVersion)
	uk := `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\CabinetPediatrie`
	regAdd(uk, "DisplayName", "Cabinet Pédiatrie")
	regAdd(uk, "DisplayVersion", appVersion)
	regAdd(uk, "Publisher", "Dr Kais Mhiri")
	regAdd(uk, "InstallLocation", dir)
	regAdd(uk, "DisplayIcon", exe)
	regAdd(uk, "UninstallString", `"`+filepath.Join(dir, "Desinstaller.exe")+`" /uninstall`)

	home, _ := os.UserHomeDir()
	if desktop {
		makeShortcut(filepath.Join(home, "Desktop", "Cabinet Pédiatrie.lnk"), exe, dir)
	}
	if startMenu {
		programs := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
		os.MkdirAll(programs, 0755)
		makeShortcut(filepath.Join(programs, "Cabinet Pédiatrie.lnk"), exe, dir)
	}
	if firewall {
		rule := `netsh advfirewall firewall add rule name="Cabinet Pediatrie multiposte" dir=in action=allow protocol=TCP localport=8765 profile=private`
		exec.Command("powershell", "-NoProfile", "-Command",
			"Start-Process cmd -Verb RunAs -ArgumentList '/c "+rule+"'").Run()
	}
	return nil
}

func doUninstall(deleteData bool) error {
	dir := inst.Dir
	if dir == "" {
		dir = filepath.Dir(mustExecutable())
	}
	if appRunning() {
		if !closeRunningApp() {
			return fmt.Errorf("fermez d'abord Cabinet Pédiatrie, puis relancez la désinstallation")
		}
	}
	home, _ := os.UserHomeDir()
	os.Remove(filepath.Join(home, "Desktop", "Cabinet Pédiatrie.lnk"))
	os.Remove(filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", "Cabinet Pédiatrie.lnk"))
	os.Remove(filepath.Join(dir, "CabinetPediatrie.exe"))
	os.Remove(filepath.Join(dir, "version.txt"))
	exec.Command("reg", "delete", `HKCU\Software\CabinetPediatrie`, "/f").Run()
	exec.Command("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\CabinetPediatrie`, "/f").Run()
	if deleteData {
		os.RemoveAll(dataDir())
	}
	// Le désinstalleur se supprime lui-même après la fermeture.
	self := mustExecutable()
	exec.Command("cmd", "/c", "ping 127.0.0.1 -n 3 > nul & del \""+self+"\"").Start()
	return nil
}

func mustExecutable() string {
	p, _ := os.Executable()
	return p
}

func refreshPage() {
	if uninstall {
		setText(hTitle, "Désinstallation de Cabinet Pédiatrie")
		setText(hBody, "Le programme va être retiré de :\r\n"+inst.Dir+"\r\n\r\n"+
			"Par défaut, vos données patients et réglages sont CONSERVÉS dans :\r\n"+dataDir()+
			"\r\n\r\nCochez la case ci-dessous uniquement si vous voulez aussi les supprimer définitivement.")
		show(hPathLabel, false)
		show(hPath, false)
		show(hBrowse, false)
		show(hDesktop, false)
		show(hStartMenu, false)
		show(hFirewall, false)
		show(hLaunch, false)
		show(hDeleteData, !installDone)
		show(btnBack, false)
		setText(btnNext, "Désinstaller")
		if installDone {
			setText(hBody, "Désinstallation terminée.")
			show(hDeleteData, false)
			setText(btnNext, "Terminer")
		}
		return
	}
	switch page {
	case 0:
		if inst.Update {
			setText(hTitle, "Mise à jour — Cabinet Pédiatrie "+appVersion)
		} else {
			setText(hTitle, "Installation — Cabinet Pédiatrie "+appVersion)
		}
		setText(hBody, welcomeText(inst))
		show(hPathLabel, false)
		show(hPath, false)
		show(hBrowse, false)
		show(hDesktop, false)
		show(hStartMenu, false)
		show(hFirewall, false)
		show(hLaunch, false)
		show(hDeleteData, false)
		show(btnBack, false)
		setText(btnNext, "Suivant >")
	case 1:
		setText(hTitle, "Dossier d'installation")
		if inst.Update {
			setText(hBody, "Mise à jour en place : le dossier de l'installation existante est repris. "+
				"Seul le programme sera remplacé, vos données et l'appairage multiposte sont conservés.")
		} else {
			setText(hBody, "Choisissez le dossier où Cabinet Pédiatrie sera installé. "+
				"Le chemin proposé est dans votre dossier utilisateur : aucun droit administrateur requis.")
		}
		show(hPathLabel, true)
		show(hPath, true)
		show(hBrowse, true)
		show(hDesktop, true)
		show(hStartMenu, true)
		show(hFirewall, true)
		show(hLaunch, false)
		show(hDeleteData, false)
		show(btnBack, true)
		if inst.Update {
			setText(btnNext, "Mettre à jour")
		} else {
			setText(btnNext, "Installer")
		}
	case 2:
		setText(hTitle, "Terminé")
		if inst.Update {
			setText(hBody, "Mise à jour terminée : Cabinet Pédiatrie "+appVersion+
				" est installé dans :\r\n"+installDir+
				"\r\n\r\nVos données, réglages et l'appairage multiposte ont été conservés.")
		} else {
			setText(hBody, "Installation terminée : Cabinet Pédiatrie "+appVersion+
				" est installé dans :\r\n"+installDir+
				"\r\n\r\nMot de passe par défaut : 0000 (à changer dans l'application, 🗄️ Données).")
		}
		show(hPathLabel, false)
		show(hPath, false)
		show(hBrowse, false)
		show(hDesktop, false)
		show(hStartMenu, false)
		show(hFirewall, false)
		show(hLaunch, true)
		show(hDeleteData, false)
		show(btnBack, false)
		setText(btnNext, "Terminer")
	}
}

func onNext() {
	if uninstall {
		if installDone {
			procPostQuit.Call(0)
			return
		}
		if messageBox("Désinstaller Cabinet Pédiatrie ?", "Confirmation", mbYesNo|mbIconWarn) != idYes {
			return
		}
		if err := doUninstall(checked(hDeleteData)); err != nil {
			messageBox(err.Error(), "Désinstallation", mbIconError)
			return
		}
		installDone = true
		refreshPage()
		return
	}
	switch page {
	case 0:
		page = 1
		refreshPage()
	case 1:
		dir := strings.TrimSpace(getText(hPath))
		if dir == "" {
			messageBox("Indiquez un dossier d'installation.", "Cabinet Pédiatrie", mbIconWarn)
			return
		}
		if appRunning() {
			r := messageBox("Cabinet Pédiatrie est en cours d'exécution.\r\n\r\n"+
				"Pour la mise à jour, l'application doit être fermée. "+
				"Assurez-vous qu'aucune synchronisation secrétaire n'est en cours, "+
				"puis cliquez Oui pour la fermer maintenant et continuer.",
				"Application ouverte", mbYesNo|mbIconWarn)
			if r != idYes {
				return
			}
			if !closeRunningApp() {
				messageBox("Impossible de fermer l'application. Fermez-la manuellement puis réessayez.",
					"Cabinet Pédiatrie", mbIconError)
				return
			}
		}
		setText(hStatus, "Installation en cours…")
		procEnableWindow.Call(btnNext, 0)
		err := doInstall(dir, checked(hDesktop), checked(hStartMenu), checked(hFirewall))
		procEnableWindow.Call(btnNext, 1)
		setText(hStatus, "")
		if err != nil {
			messageBox(err.Error(), "Installation", mbIconError)
			return
		}
		installDir = dir
		installDone = true
		page = 2
		refreshPage()
	case 2:
		if checked(hLaunch) {
			exec.Command(filepath.Join(installDir, "CabinetPediatrie.exe")).Start()
		}
		procPostQuit.Call(0)
	}
}

func browseFolder() {
	display := make([]uint16, 260)
	bi := browseInfo{
		hwndOwner:      hwndMain,
		pszDisplayName: &display[0],
		lpszTitle:      utf16("Choisissez le dossier d'installation de Cabinet Pédiatrie"),
		ulFlags:        0x00000001 | 0x00000040, // BIF_RETURNONLYFSDIRS | BIF_NEWDIALOGSTYLE
	}
	pidl, _, _ := procBrowseFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return
	}
	buf := make([]uint16, 1024)
	procGetPathFromID.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	chosen := syscall.UTF16ToString(buf)
	if chosen != "" {
		if !strings.HasSuffix(strings.ToLower(chosen), "cabinetpediatrie") {
			chosen = filepath.Join(chosen, "CabinetPediatrie")
		}
		setText(hPath, chosen)
	}
}

func wndProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmCommand:
		switch int(wParam & 0xFFFF) {
		case idNext:
			onNext()
		case idBack:
			if page > 0 {
				page--
				refreshPage()
			}
		case idCancel:
			procPostQuit.Call(0)
		case idBrowse:
			browseFolder()
		}
		return 0
	case wmClose:
		procPostQuit.Call(0)
		return 0
	case wmDestroy:
		procPostQuit.Call(0)
		return 0
	}
	r, _, _ := procDefWindowProc.Call(hwnd, uintptr(message), wParam, lParam)
	return r
}

func main() {
	args := os.Args[1:]
	silent := false
	silentDir := ""
	for _, a := range args {
		if a == "/uninstall" {
			uninstall = true
		}
		if a == "/S" {
			silent = true
		}
		if strings.HasPrefix(a, "/D=") {
			silentDir = strings.TrimPrefix(a, "/D=")
		}
	}
	inst = detectInstallation(regQuery("InstallDir"), regQuery("Version"),
		legacyDir(), defaultDir(), exeExists)
	if uninstall && inst.Dir == "" {
		inst.Dir = filepath.Dir(mustExecutable())
	}

	if silent {
		dir := silentDir
		if dir == "" {
			dir = inst.Dir
		}
		if appRunning() && !closeRunningApp() {
			os.Exit(2)
		}
		if err := doInstall(dir, true, true, false); err != nil {
			os.Exit(1)
		}
		return
	}

	hInstance, _, _ := procGetModuleHandle.Call(0)
	className := utf16("CabinetPediatrieInstaller")
	wc := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInstance,
		hbrBackground: 6, // COLOR_WINDOW+1
		lpszClassName: className,
	}
	procRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	title := "Installation de Cabinet Pédiatrie " + appVersion
	if uninstall {
		title = "Désinstallation de Cabinet Pédiatrie"
	} else if inst.Update {
		title = "Mise à jour de Cabinet Pédiatrie " + appVersion
	}
	hwndMain, _, _ = procCreateWindowEx.Call(0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(utf16(title))),
		uintptr(wsOverlapped&^0x00040000|wsCaption|wsSysMenu|wsMinimizeBox),
		120, 90, 580, 440, 0, 0, hInstance, 0)

	hTitle = createControl("STATIC", "", ssLeft, 24, 18, 520, 28, 0)
	hBody = createControl("STATIC", "", ssLeft, 24, 56, 520, 150, 0)
	hPathLabel = createControl("STATIC", "Dossier d'installation :", ssLeft, 24, 214, 300, 20, 0)
	hPath = createControl("EDIT", inst.Dir, wsBorder|wsTabStop|esAutoHScroll, 24, 238, 420, 26, idPathEdit)
	hBrowse = createControl("BUTTON", "Parcourir…", bsPushButton|wsTabStop, 454, 238, 100, 26, idBrowse)
	hDesktop = createControl("BUTTON", "Créer un raccourci sur le bureau", bsAutoCheck|wsTabStop, 24, 276, 360, 22, idDesktop)
	hStartMenu = createControl("BUTTON", "Créer un raccourci dans le menu Démarrer", bsAutoCheck|wsTabStop, 24, 300, 400, 22, idStartMenu)
	hFirewall = createControl("BUTTON", "Autoriser le pare-feu (poste du médecin, port 8765, réseau privé)", bsAutoCheck|wsTabStop, 24, 324, 520, 22, idFirewall)
	hLaunch = createControl("BUTTON", "Lancer Cabinet Pédiatrie maintenant", bsAutoCheck|wsTabStop, 24, 276, 400, 22, idLaunch)
	hDeleteData = createControl("BUTTON", "Supprimer aussi définitivement les données patients et réglages", bsAutoCheck|wsTabStop, 24, 276, 520, 22, idDeleteData)
	hStatus = createControl("STATIC", "", ssLeft, 24, 356, 300, 20, 0)
	btnBack = createControl("BUTTON", "< Retour", bsPushButton|wsTabStop, 300, 366, 80, 30, idBack)
	btnNext = createControl("BUTTON", "Suivant >", bsDefPush|wsTabStop, 386, 366, 90, 30, idNext)
	btnCancel = createControl("BUTTON", "Annuler", bsPushButton|wsTabStop, 482, 366, 80, 30, idCancel)

	setChecked(hDesktop, true)
	setChecked(hStartMenu, true)
	setChecked(hLaunch, true)

	font, _, _ := procCreateFont.Call(uintptr(^uintptr(0)-14), 0, 0, 0, 400, 0, 0, 0, 0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	titleFont, _, _ := procCreateFont.Call(uintptr(^uintptr(0)-19), 0, 0, 0, 700, 0, 0, 0, 0, 0, 0, 0, 0,
		uintptr(unsafe.Pointer(utf16("Segoe UI"))))
	for _, h := range []uintptr{hBody, hPathLabel, hPath, hBrowse, hDesktop, hStartMenu,
		hFirewall, hLaunch, hDeleteData, hStatus, btnBack, btnNext, btnCancel} {
		procSendMessage.Call(h, wmSetFont, font, 1)
	}
	procSendMessage.Call(hTitle, wmSetFont, titleFont, 1)

	refreshPage()
	procShowWindow.Call(hwndMain, swShow)
	procUpdateWindow.Call(hwndMain)

	var m msg
	for {
		r, _, _ := procGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMsg.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMsg.Call(uintptr(unsafe.Pointer(&m)))
	}
}

//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type winPlatform struct{}

func newPlatform() platformOps { return winPlatform{} }

func (winPlatform) DataDir() string {
	base := os.Getenv("APPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Roaming")
	}
	return filepath.Join(base, "CabinetPediatrie")
}

func localAppData() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, "AppData", "Local")
	}
	return base
}

func (winPlatform) DefaultDir() string {
	return filepath.Join(localAppData(), "Programs", "CabinetPediatrie")
}

func (winPlatform) LegacyDir() string {
	return filepath.Join(localAppData(), "CabinetPediatrie")
}

func (winPlatform) RegInstall() (string, string) {
	return regGetString(regKeyApp, "InstallDir"), regGetString(regKeyApp, "Version")
}

func (winPlatform) ExeExists(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, appExeName))
	return err == nil
}

func (winPlatform) AppRunning() bool { return len(appPIDs()) > 0 }

// CloseApp : fermeture propre (WM_CLOSE) d'abord, forcée seulement si
// l'application ne répond pas après 5 secondes.
func (winPlatform) CloseApp() bool {
	pids := appPIDs()
	if len(pids) == 0 {
		return true
	}
	closeAppWindows(pids)
	for i := 0; i < 20; i++ {
		if len(appPIDs()) == 0 {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	for _, pid := range appPIDs() {
		terminatePID(pid)
	}
	for i := 0; i < 12; i++ {
		if len(appPIDs()) == 0 {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	return len(appPIDs()) == 0
}

func (winPlatform) NormalizeDir(dir string) string { return cleanWinPath(dir) }

func (p winPlatform) ValidateDir(dir string) error {
	return validateInstallDir(dir, p.DataDir())
}

func (winPlatform) StepPause() {}

func (winPlatform) DesktopShortcut() string {
	dir := knownFolder(&folderIDDesktop)
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, "Desktop")
	}
	return filepath.Join(dir, shortcutName)
}

func (winPlatform) StartMenuShortcut() string {
	dir := knownFolder(&folderIDPrograms)
	if dir == "" {
		dir = filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
	}
	return filepath.Join(dir, shortcutName)
}

func (winPlatform) RemoveShortcut(lnk string) { os.Remove(lnk) }

// MakeShortcut crée le raccourci via IShellLinkW (instantané, sans
// PowerShell). Repli PowerShell masqué si COM échoue.
func (winPlatform) MakeShortcut(lnk, target, dir string) error {
	if err := os.MkdirAll(filepath.Dir(lnk), 0755); err != nil {
		return err
	}
	if err := makeShortcutCOM(lnk, target, dir); err == nil {
		return nil
	}
	ps := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.Description='Cabinet Pédiatrie multiposte';$s.Save()`,
		strings.ReplaceAll(lnk, "'", "''"), strings.ReplaceAll(target, "'", "''"),
		strings.ReplaceAll(dir, "'", "''"))
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

var (
	clsidShellLink = guid{0x00021401, 0x0000, 0x0000, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidShellLinkW  = guid{0x000214F9, 0x0000, 0x0000, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidPersistFile = guid{0x0000010B, 0x0000, 0x0000, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	clsidFileOpen  = guid{0xDC1C5A9C, 0xE88A, 0x4DDE, [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iidFileOpenDlg = guid{0xD57C7288, 0xD4AD, 0x4768, [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
)

func makeShortcutCOM(lnk, target, dir string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer coInit()()
	link, err := coCreate(&clsidShellLink, &iidShellLinkW)
	if err != nil {
		return err
	}
	defer comRelease(link)
	// IShellLinkW : SetDescription 7, SetWorkingDirectory 9,
	// SetIconLocation 17, SetPath 20.
	if hr := comCall(link, 20, uintptr(unsafe.Pointer(utf16(target)))); int32(hr) < 0 {
		return fmt.Errorf("SetPath : HRESULT 0x%08X", uint32(hr))
	}
	comCall(link, 9, uintptr(unsafe.Pointer(utf16(dir))))
	comCall(link, 7, uintptr(unsafe.Pointer(utf16("Cabinet Pédiatrie multiposte"))))
	comCall(link, 17, uintptr(unsafe.Pointer(utf16(target))), 0)
	pf, err := comQueryInterface(link, &iidPersistFile)
	if err != nil {
		return err
	}
	defer comRelease(pf)
	// IPersistFile::Save = 6.
	if hr := comCall(pf, 6, uintptr(unsafe.Pointer(utf16(lnk))), 1); int32(hr) < 0 {
		return fmt.Errorf("Save : HRESULT 0x%08X", uint32(hr))
	}
	return nil
}

// BrowseFolder : sélecteur moderne IFileOpenDialog (FOS_PICKFOLDERS),
// repli SHBrowseForFolder. Le dossier retourné est le dossier
// d'installation final (suffixe CabinetPediatrie ajouté si absent).
func (winPlatform) BrowseFolder(owner uintptr, initial string) (string, error) {
	chosen, err := browseFolderModern(owner)
	if err != nil || chosen == "" {
		chosen, err = browseFolderLegacy(owner)
		if err != nil || chosen == "" {
			return "", fmt.Errorf("annulé")
		}
	}
	if !strings.HasSuffix(strings.ToLower(chosen), "cabinetpediatrie") {
		chosen = filepath.Join(chosen, "CabinetPediatrie")
	}
	return chosen, nil
}

func browseFolderModern(owner uintptr) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer coInit()()
	dlg, err := coCreate(&clsidFileOpen, &iidFileOpenDlg)
	if err != nil {
		return "", err
	}
	defer comRelease(dlg)
	// IFileDialog : GetOptions 10, SetOptions 9, SetTitle 17,
	// SetOkButtonLabel 18, GetResult 20 ; IModalWindow::Show 3.
	var opts uint32
	comCall(dlg, 10, uintptr(unsafe.Pointer(&opts)))
	const fosPickFolders, fosForceFS, fosPathMustExist = 0x20, 0x40, 0x800
	comCall(dlg, 9, uintptr(opts|fosPickFolders|fosForceFS|fosPathMustExist))
	comCall(dlg, 17, uintptr(unsafe.Pointer(utf16("Choisissez le dossier d'installation de Cabinet Pédiatrie"))))
	comCall(dlg, 18, uintptr(unsafe.Pointer(utf16("Choisir ce dossier"))))
	hr := comCall(dlg, 3, owner)
	if int32(hr) < 0 { // annulation : HRESULT_FROM_WIN32(ERROR_CANCELLED)
		return "", fmt.Errorf("annulé")
	}
	var item unsafe.Pointer
	if hr := comCall(dlg, 20, uintptr(unsafe.Pointer(&item))); int32(hr) < 0 || item == nil {
		return "", fmt.Errorf("GetResult : HRESULT 0x%08X", uint32(hr))
	}
	defer comRelease(item)
	// IShellItem::GetDisplayName 5, SIGDN_FILESYSPATH = 0x80058000.
	var p *uint16
	if hr := comCall(item, 5, 0x80058000, uintptr(unsafe.Pointer(&p))); int32(hr) < 0 || p == nil {
		return "", fmt.Errorf("GetDisplayName : HRESULT 0x%08X", uint32(hr))
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	var buf []uint16
	for i := 0; i < 4096; i++ {
		c := *(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + uintptr(i*2)))
		if c == 0 {
			break
		}
		buf = append(buf, c)
	}
	return syscall.UTF16ToString(buf), nil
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

func browseFolderLegacy(owner uintptr) (string, error) {
	display := make([]uint16, 260)
	bi := browseInfo{
		hwndOwner:      owner,
		pszDisplayName: &display[0],
		lpszTitle:      utf16("Choisissez le dossier d'installation de Cabinet Pédiatrie"),
		ulFlags:        0x00000001 | 0x00000040 | 0x00000010, // RETURNONLYFSDIRS|NEWDIALOGSTYLE|EDITBOX
	}
	pidl, _, _ := procBrowseFolder.Call(uintptr(unsafe.Pointer(&bi)))
	if pidl == 0 {
		return "", fmt.Errorf("annulé")
	}
	defer procCoTaskMemFree.Call(pidl)
	buf := make([]uint16, 1024)
	procGetPathFromID.Call(pidl, uintptr(unsafe.Pointer(&buf[0])))
	chosen := syscall.UTF16ToString(buf)
	if chosen == "" {
		return "", fmt.Errorf("annulé")
	}
	return chosen, nil
}

// FirewallAllow ajoute la règle pare-feu (port 8765, réseau privé) via une
// élévation UAC, attendue et vérifiée — l'utilisateur voit le résultat.
func (winPlatform) FirewallAllow() error {
	rule := fmt.Sprintf(`netsh advfirewall firewall add rule name="Cabinet Pediatrie multiposte" dir=in action=allow protocol=TCP localport=%d profile=private`, firewallPort)
	ps := "try { $p = Start-Process cmd -Verb RunAs -WindowStyle Hidden -Wait -PassThru -ArgumentList '/c " +
		rule + "'; exit $p.ExitCode } catch { exit 1223 }"
	cmd := exec.Command("powershell", "-NoProfile", "-WindowStyle", "Hidden", "-Command", ps)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("confirmation administrateur refusée ou règle non créée")
	}
	return nil
}

func (winPlatform) WriteRegistry(dir string) error {
	exe := filepath.Join(dir, appExeName)
	if err := regSetString(regKeyApp, "InstallDir", dir); err != nil {
		return err
	}
	regSetString(regKeyApp, "Version", appVersion)
	regSetString(regKeyUninst, "DisplayName", "Cabinet Pédiatrie")
	regSetString(regKeyUninst, "DisplayVersion", appVersion)
	regSetString(regKeyUninst, "Publisher", publisherName)
	regSetString(regKeyUninst, "InstallLocation", dir)
	regSetString(regKeyUninst, "DisplayIcon", exe)
	regSetString(regKeyUninst, "UninstallString",
		`"`+filepath.Join(dir, uninstaller)+`" /uninstall`)
	regSetString(regKeyUninst, "QuietUninstallString",
		`"`+filepath.Join(dir, uninstaller)+`" /uninstall /S`)
	regSetDWORD(regKeyUninst, "NoModify", 1)
	regSetDWORD(regKeyUninst, "NoRepair", 1)
	if st, err := os.Stat(exe); err == nil {
		regSetDWORD(regKeyUninst, "EstimatedSize", uint32(st.Size()/1024))
	}
	return nil
}

func (winPlatform) DeleteRegistry() error {
	regDeleteTree(regKeyApp)
	regDeleteTree(regKeyUninst)
	return nil
}

func (winPlatform) Launch(exe string) error {
	cmd := exec.Command(exe)
	cmd.Dir = filepath.Dir(exe)
	return cmd.Start()
}

func (winPlatform) SelfPath() string {
	p, _ := os.Executable()
	return p
}

// RemoveSelfLater : uniquement si nous sommes le désinstalleur installé
// (Desinstaller.exe) — ne jamais supprimer un installateur téléchargé.
func (p winPlatform) RemoveSelfLater() {
	self := p.SelfPath()
	if !equalFoldASCII(filepath.Base(self), uninstaller) {
		return
	}
	dir := filepath.Dir(self)
	script := fmt.Sprintf(`ping 127.0.0.1 -n 3 > nul & del "%s" & rmdir "%s"`, self, dir)
	cmd := exec.Command("cmd", "/c", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Start()
}

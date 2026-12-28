//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Accès Win32 directs (aucun processus externe reg.exe / tasklist.exe /
// powershell.exe pour les opérations courantes : c'est ce qui provoquait
// les fenêtres console fugaces et les gels de la v1.4).

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	ole32    = syscall.NewLazyDLL("ole32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")

	procGetModuleHandle  = kernel32.NewProc("GetModuleHandleW")
	procCreateMutex      = kernel32.NewProc("CreateMutexW")
	procGetLastError     = kernel32.NewProc("GetLastError")
	procToolhelpSnapshot = kernel32.NewProc("CreateToolhelp32Snapshot")
	procProcess32First   = kernel32.NewProc("Process32FirstW")
	procProcess32Next    = kernel32.NewProc("Process32NextW")
	procOpenProcess      = kernel32.NewProc("OpenProcess")
	procTerminateProcess = kernel32.NewProc("TerminateProcess")
	procCloseHandle      = kernel32.NewProc("CloseHandle")
	procGetCurrentPid    = kernel32.NewProc("GetCurrentProcessId")
	procCreateActCtx     = kernel32.NewProc("CreateActCtxW")
	procActivateActCtx   = kernel32.NewProc("ActivateActCtx")
	procSetDpiAware      = user32.NewProc("SetProcessDPIAware")
	procSetDpiContext    = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetDpiForSystem  = user32.NewProc("GetDpiForSystem")
	procEnumWindows      = user32.NewProc("EnumWindows")
	procWindowPid        = user32.NewProc("GetWindowThreadProcessId")
	procPostMessage      = user32.NewProc("PostMessageW")
	procSendMessage      = user32.NewProc("SendMessageW")
	procMessageBox       = user32.NewProc("MessageBoxW")
	procLoadImage        = user32.NewProc("LoadImageW")
	procRegCreateKeyEx   = advapi32.NewProc("RegCreateKeyExW")
	procRegOpenKeyEx     = advapi32.NewProc("RegOpenKeyExW")
	procRegQueryValueEx  = advapi32.NewProc("RegQueryValueExW")
	procRegSetValueEx    = advapi32.NewProc("RegSetValueExW")
	procRegCloseKey      = advapi32.NewProc("RegCloseKey")
	procRegDeleteTree    = advapi32.NewProc("RegDeleteTreeW")
	procCoInitializeEx   = ole32.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32.NewProc("CoUninitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")
	procCoTaskMemFree    = ole32.NewProc("CoTaskMemFree")
	procKnownFolderPath  = shell32.NewProc("SHGetKnownFolderPath")
	procBrowseFolder     = shell32.NewProc("SHBrowseForFolderW")
	procGetPathFromID    = shell32.NewProc("SHGetPathFromIDListW")
	procInitCommonCtrls  = comctl32.NewProc("InitCommonControlsEx")
)

func utf16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func utf16Bytes(s string) []uint16 {
	u, _ := syscall.UTF16FromString(s) // inclut le zéro final
	return u
}

// --- Registre (HKCU) --------------------------------------------------------

const hkeyCurrentUser = uintptr(0x80000001)

func regSetString(subKey, name, value string) error {
	var h uintptr
	r, _, _ := procRegCreateKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(utf16(subKey))),
		0, 0, 0, 0x0002, 0, uintptr(unsafe.Pointer(&h)), 0) // KEY_SET_VALUE
	if r != 0 {
		return fmt.Errorf("registre : ouverture de %s impossible (code %d)", subKey, r)
	}
	defer procRegCloseKey.Call(h)
	u := utf16Bytes(value)
	r, _, _ = procRegSetValueEx.Call(h, uintptr(unsafe.Pointer(utf16(name))), 0, 1, // REG_SZ
		uintptr(unsafe.Pointer(&u[0])), uintptr(len(u)*2))
	if r != 0 {
		return fmt.Errorf("registre : écriture de %s impossible (code %d)", name, r)
	}
	return nil
}

func regSetDWORD(subKey, name string, value uint32) {
	var h uintptr
	r, _, _ := procRegCreateKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(utf16(subKey))),
		0, 0, 0, 0x0002, 0, uintptr(unsafe.Pointer(&h)), 0)
	if r != 0 {
		return
	}
	defer procRegCloseKey.Call(h)
	procRegSetValueEx.Call(h, uintptr(unsafe.Pointer(utf16(name))), 0, 4, // REG_DWORD
		uintptr(unsafe.Pointer(&value)), 4)
}

func regGetString(subKey, name string) string {
	var h uintptr
	r, _, _ := procRegOpenKeyEx.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(utf16(subKey))),
		0, 0x0001, uintptr(unsafe.Pointer(&h))) // KEY_QUERY_VALUE
	if r != 0 {
		return ""
	}
	defer procRegCloseKey.Call(h)
	buf := make([]uint16, 1024)
	size := uint32(len(buf) * 2)
	var typ uint32
	r, _, _ = procRegQueryValueEx.Call(h, uintptr(unsafe.Pointer(utf16(name))), 0,
		uintptr(unsafe.Pointer(&typ)), uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&size)))
	if r != 0 || typ != 1 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func regDeleteTree(subKey string) {
	procRegDeleteTree.Call(hkeyCurrentUser, uintptr(unsafe.Pointer(utf16(subKey))))
}

// --- Processus --------------------------------------------------------------

type processEntry32 struct {
	dwSize              uint32
	cntUsage            uint32
	th32ProcessID       uint32
	th32DefaultHeapID   uintptr
	th32ModuleID        uint32
	cntThreads          uint32
	th32ParentProcessID uint32
	pcPriClassBase      int32
	dwFlags             uint32
	szExeFile           [260]uint16
}

// appPIDs liste les PID de CabinetPediatrie.exe (hors ce processus).
func appPIDs() []uint32 {
	snap, _, _ := procToolhelpSnapshot.Call(0x00000002, 0) // TH32CS_SNAPPROCESS
	if snap == ^uintptr(0) {
		return nil
	}
	defer procCloseHandle.Call(snap)
	self, _, _ := procGetCurrentPid.Call()
	var entry processEntry32
	entry.dwSize = uint32(unsafe.Sizeof(entry))
	var pids []uint32
	r, _, _ := procProcess32First.Call(snap, uintptr(unsafe.Pointer(&entry)))
	for r != 0 {
		name := syscall.UTF16ToString(entry.szExeFile[:])
		if equalFoldASCII(name, appExeName) && uintptr(entry.th32ProcessID) != self {
			pids = append(pids, entry.th32ProcessID)
		}
		entry.dwSize = uint32(unsafe.Sizeof(entry))
		r, _, _ = procProcess32Next.Call(snap, uintptr(unsafe.Pointer(&entry)))
	}
	return pids
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 32
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 32
		}
		if ca != cb {
			return false
		}
	}
	return true
}

// closeAppWindows demande poliment la fermeture (WM_CLOSE) aux fenêtres
// des processus de l'application, comme un clic sur la croix.
func closeAppWindows(pids []uint32) {
	target := make(map[uint32]bool, len(pids))
	for _, p := range pids {
		target[p] = true
	}
	cb := syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		procWindowPid.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if target[pid] {
			procPostMessage.Call(hwnd, 0x0010, 0, 0) // WM_CLOSE
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
}

func terminatePID(pid uint32) {
	h, _, _ := procOpenProcess.Call(0x0001, 0, uintptr(pid)) // PROCESS_TERMINATE
	if h != 0 {
		procTerminateProcess.Call(h, 0)
		procCloseHandle.Call(h)
	}
}

// --- COM minimal ------------------------------------------------------------

type guid struct {
	data1 uint32
	data2 uint16
	data3 uint16
	data4 [8]byte
}

// comCall appelle la méthode d'indice idx de la vtable de l'objet COM.
func comCall(obj unsafe.Pointer, idx int, args ...uintptr) uintptr {
	vtable := *(*unsafe.Pointer)(obj)
	fn := *(*uintptr)(unsafe.Add(vtable, idx*int(unsafe.Sizeof(uintptr(0)))))
	all := append([]uintptr{uintptr(obj)}, args...)
	r, _, _ := syscall.SyscallN(fn, all...)
	return r
}

func comRelease(obj unsafe.Pointer) {
	if obj != nil {
		comCall(obj, 2) // IUnknown::Release
	}
}

func comQueryInterface(obj unsafe.Pointer, iid *guid) (unsafe.Pointer, error) {
	var out unsafe.Pointer
	hr := comCall(obj, 0, uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&out)))
	if int32(hr) < 0 || out == nil {
		return nil, fmt.Errorf("QueryInterface : HRESULT 0x%08X", uint32(hr))
	}
	return out, nil
}

// coInit initialise COM (apartment) sur le thread courant.
// Retourne une fonction de nettoyage (à appeler sur le même thread).
func coInit() func() {
	hr, _, _ := procCoInitializeEx.Call(0, 0x2) // COINIT_APARTMENTTHREADED
	if int32(hr) < 0 {
		// RPC_E_CHANGED_MODE : COM déjà initialisé autrement sur ce thread,
		// on peut l'utiliser tel quel, sans CoUninitialize.
		return func() {}
	}
	return func() { procCoUninitialize.Call() }
}

func coCreate(clsid, iid *guid) (unsafe.Pointer, error) {
	var obj unsafe.Pointer
	hr, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(clsid)), 0, 0x1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(iid)), uintptr(unsafe.Pointer(&obj)))
	if int32(hr) < 0 || obj == nil {
		return nil, fmt.Errorf("CoCreateInstance : HRESULT 0x%08X", uint32(hr))
	}
	return obj, nil
}

// knownFolder résout un dossier connu (Bureau, menu Démarrer…), en tenant
// compte des redirections OneDrive, contrairement à %USERPROFILE%\Desktop.
func knownFolder(id *guid) string {
	var p *uint16
	hr, _, _ := procKnownFolderPath.Call(uintptr(unsafe.Pointer(id)), 0, 0,
		uintptr(unsafe.Pointer(&p)))
	if int32(hr) < 0 || p == nil {
		return ""
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	// Conversion UTF-16 jusqu'au zéro final.
	var buf []uint16
	for i := 0; ; i++ {
		c := *(*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(p)) + uintptr(i*2)))
		if c == 0 {
			break
		}
		buf = append(buf, c)
		if i > 4096 {
			break
		}
	}
	return syscall.UTF16ToString(buf)
}

var (
	folderIDDesktop  = guid{0xB4BFCC3A, 0xDB2C, 0x424C, [8]byte{0xB0, 0xD0, 0x7F, 0xE9, 0x9A, 0x87, 0xC6, 0x41}}
	folderIDPrograms = guid{0xA77F5D77, 0x2E2B, 0x44C3, [8]byte{0xA6, 0xA2, 0xAB, 0xA6, 0x01, 0x05, 0x4A, 0x51}}
)

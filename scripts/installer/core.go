package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Le programme à installer, embarqué dans l'installateur.
// (Remplacer app.exe par l'app finale puis recompiler : voir README.md.)
//
//go:embed app.exe
var appExe []byte

// Icône de la fenêtre (repli natif et WebView2).
//
//go:embed cabinet-pediatrie.ico
var appIcon []byte

// platformOps regroupe tout ce qui touche au système. Implémentations :
// platform_windows.go (réel) et platform_other.go (démo Linux, captures).
type platformOps interface {
	DataDir() string    // %APPDATA%\CabinetPediatrie (données patients)
	DefaultDir() string // dossier d'installation proposé
	LegacyDir() string  // ancien emplacement (avant 1.4)
	RegInstall() (dir, version string)
	ExeExists(dir string) bool
	AppRunning() bool
	CloseApp() bool // fermeture propre, puis forcée si nécessaire
	BrowseFolder(owner uintptr, initial string) (string, error)
	MakeShortcut(lnk, target, dir string) error
	RemoveShortcut(lnk string)
	DesktopShortcut() string
	StartMenuShortcut() string
	FirewallAllow() error // règle pare-feu port 8765 (confirmation UAC)
	WriteRegistry(dir string) error
	DeleteRegistry() error
	Launch(exe string) error
	SelfPath() string
	RemoveSelfLater() // désinstalleur : se supprime après fermeture
	StepPause()       // démo uniquement : ralentit pour voir la progression
	NormalizeDir(dir string) string
	ValidateDir(dir string) error
}

type installOptions struct {
	Dir       string `json:"dir"`
	Desktop   bool   `json:"desktop"`
	StartMenu bool   `json:"startMenu"`
	Firewall  bool   `json:"firewall"`
	// CloseAppConfirmed : l'utilisateur a confirmé la fermeture de
	// l'application en cours d'exécution (sinon l'API répond 409).
	CloseAppConfirmed bool `json:"closeAppConfirmed"`
}

// progress est l'état d'avancement partagé avec l'interface.
type progress struct {
	Running bool     `json:"running"`
	Done    bool     `json:"done"`
	Percent int      `json:"percent"`
	Step    string   `json:"step"`
	Log     []string `json:"log"`
	Error   string   `json:"error,omitempty"`
	Dir     string   `json:"dir,omitempty"`
}

type engine struct {
	plat platformOps
	inst installation

	mu   sync.Mutex
	prog progress
	// onProgress est appelé à chaque évolution (interface native :
	// PostMessage ; interface web : rien, l'UI interroge /api/progress).
	onProgress func()
}

func newEngine(plat platformOps) *engine {
	regDir, regVer := plat.RegInstall()
	inst := detectInstallation(regDir, regVer, plat.LegacyDir(), plat.DefaultDir(), plat.ExeExists)
	return &engine{plat: plat, inst: inst}
}

func (e *engine) snapshot() progress {
	e.mu.Lock()
	defer e.mu.Unlock()
	p := e.prog
	p.Log = append([]string(nil), e.prog.Log...)
	return p
}

func (e *engine) report(percent int, step string) {
	e.mu.Lock()
	if percent >= 0 {
		e.prog.Percent = percent
	}
	if step != "" {
		e.prog.Step = step
		e.prog.Log = append(e.prog.Log, step)
	}
	cb := e.onProgress
	e.mu.Unlock()
	if cb != nil {
		cb()
	}
}

func (e *engine) begin(dir string) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.prog.Running {
		return false
	}
	e.prog = progress{Running: true, Dir: dir}
	return true
}

func (e *engine) finish(err error) {
	e.mu.Lock()
	e.prog.Running = false
	e.prog.Done = true
	if err != nil {
		e.prog.Error = err.Error()
	} else {
		e.prog.Percent = 100
	}
	cb := e.onProgress
	e.mu.Unlock()
	if cb != nil {
		cb()
	}
}

// install exécute l'installation/mise à jour. À appeler dans une goroutine
// (jamais sur le thread de l'interface : c'était la cause du gel de la v1.4).
func (e *engine) install(opts installOptions) error {
	dir := e.plat.NormalizeDir(opts.Dir)
	if !e.begin(dir) {
		return fmt.Errorf("une opération est déjà en cours")
	}
	err := e.doInstall(opts, dir)
	e.finish(err)
	return err
}

func (e *engine) doInstall(opts installOptions, dir string) error {
	if err := e.plat.ValidateDir(dir); err != nil {
		return err
	}
	e.plat.StepPause()
	if e.plat.AppRunning() {
		e.report(4, "Fermeture de Cabinet Pédiatrie en cours d'exécution…")
		if !e.plat.CloseApp() {
			return fmt.Errorf("impossible de fermer l'application : fermez-la manuellement puis réessayez")
		}
	}
	e.report(8, "Préparation du dossier d'installation…")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("création du dossier impossible : %v", err)
	}
	e.plat.StepPause()

	// Écriture du programme par blocs, avec progression réelle, dans un
	// fichier temporaire renommé ensuite : une coupure ne laisse jamais
	// un exécutable tronqué à la place de l'ancien.
	exe := filepath.Join(dir, appExeName)
	tmp := exe + ".nouveau"
	e.report(12, "Copie du programme (version "+appVersion+")…")
	if err := writeWithProgress(tmp, appExe, func(done, total int) {
		e.report(12+58*done/total, "")
	}); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("copie du programme impossible : %v", err)
	}
	if err := replaceFile(tmp, exe); err != nil {
		os.Remove(tmp)
		return fmt.Errorf("remplacement impossible : l'application est peut-être encore ouverte. Fermez-la puis réessayez. (%v)", err)
	}
	e.plat.StepPause()

	e.report(74, "Installation du désinstalleur…")
	if self := e.plat.SelfPath(); self != "" {
		if data, err := os.ReadFile(self); err == nil {
			// Échec non bloquant : le programme reste utilisable.
			os.WriteFile(filepath.Join(dir, uninstaller), data, 0755)
		}
	}
	os.WriteFile(filepath.Join(dir, "version.txt"),
		[]byte("Cabinet Pédiatrie "+appVersion+" ("+variant+")\n"), 0644)
	e.plat.StepPause()

	e.report(82, "Enregistrement dans Windows (Applications installées)…")
	if err := e.plat.WriteRegistry(dir); err != nil {
		e.report(-1, "Avertissement : enregistrement Windows incomplet ("+err.Error()+")")
	}
	e.plat.StepPause()

	if opts.Desktop {
		e.report(88, "Création du raccourci sur le bureau…")
		if err := e.plat.MakeShortcut(e.plat.DesktopShortcut(), exe, dir); err != nil {
			e.report(-1, "Avertissement : raccourci bureau non créé ("+err.Error()+")")
		}
		e.plat.StepPause()
	}
	if opts.StartMenu {
		e.report(92, "Création du raccourci dans le menu Démarrer…")
		if err := e.plat.MakeShortcut(e.plat.StartMenuShortcut(), exe, dir); err != nil {
			e.report(-1, "Avertissement : raccourci menu Démarrer non créé ("+err.Error()+")")
		}
		e.plat.StepPause()
	}
	if opts.Firewall {
		e.report(96, "Autorisation du pare-feu (port 8765, réseau privé) — confirmez la demande Windows si elle s'affiche…")
		if err := e.plat.FirewallAllow(); err != nil {
			e.report(-1, "Avertissement : règle pare-feu non créée ("+err.Error()+"). Le multiposte pourra la demander plus tard.")
		}
	}
	e.report(100, "Installation terminée.")
	return nil
}

// uninstall retire le programme. Les données ne sont supprimées que si
// deleteData est explicitement vrai.
func (e *engine) uninstall(deleteData bool) error {
	dir := e.inst.Dir
	if dir == "" {
		dir = filepath.Dir(e.plat.SelfPath())
	}
	if !e.begin(dir) {
		return fmt.Errorf("une opération est déjà en cours")
	}
	err := e.doUninstall(dir, deleteData)
	e.finish(err)
	return err
}

func (e *engine) doUninstall(dir string, deleteData bool) error {
	if e.plat.AppRunning() {
		e.report(6, "Fermeture de Cabinet Pédiatrie en cours d'exécution…")
		if !e.plat.CloseApp() {
			return fmt.Errorf("fermez d'abord Cabinet Pédiatrie, puis relancez la désinstallation")
		}
	}
	e.report(20, "Suppression des raccourcis…")
	e.plat.RemoveShortcut(e.plat.DesktopShortcut())
	e.plat.RemoveShortcut(e.plat.StartMenuShortcut())
	e.plat.StepPause()

	e.report(45, "Suppression du programme…")
	os.Remove(filepath.Join(dir, appExeName))
	os.Remove(filepath.Join(dir, appExeName+".nouveau"))
	os.Remove(filepath.Join(dir, "version.txt"))
	e.plat.StepPause()

	e.report(70, "Nettoyage de l'enregistrement Windows…")
	e.plat.DeleteRegistry()
	e.plat.StepPause()

	if deleteData {
		e.report(88, "Suppression définitive des données patients et réglages…")
		if err := os.RemoveAll(e.plat.DataDir()); err != nil {
			return fmt.Errorf("suppression des données incomplète : %v", err)
		}
	} else {
		e.report(88, "Données patients et réglages conservés dans "+e.plat.DataDir())
	}
	e.report(100, "Désinstallation terminée.")
	// Le désinstalleur (copie de cet exécutable) se supprime après fermeture.
	e.plat.RemoveSelfLater()
	return nil
}

func writeWithProgress(path string, data []byte, onChunk func(done, total int)) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	const chunk = 256 * 1024
	for done := 0; done < len(data); {
		n := chunk
		if done+n > len(data) {
			n = len(data) - done
		}
		if _, err := f.Write(data[done : done+n]); err != nil {
			f.Close()
			return err
		}
		done += n
		if onChunk != nil {
			onChunk(done, len(data))
		}
	}
	return f.Close()
}

// replaceFile remplace dst par src, avec quelques réessais : sous Windows,
// un exécutable qui vient de se fermer peut rester verrouillé un instant
// (antivirus, indexation) — la v1.4 échouait alors sans réessayer.
func replaceFile(src, dst string) error {
	var err error
	for i := 0; i < 12; i++ {
		if err = os.Rename(src, dst); err == nil {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return err
}

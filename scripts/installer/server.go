package main

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"time"
)

// Interface moderne (WebView2 sous Windows 10/11) servie par un mini-serveur
// local éphémère :
//   - écoute uniquement sur 127.0.0.1, port aléatoire ;
//   - jeton aléatoire de 32 octets exigé sur chaque appel API
//     (en-tête X-Installer-Token), comparaison en temps constant ;
//   - aucune commande arbitraire : seuls les champs typés ci-dessous sont
//     acceptés (DisallowUnknownFields), le chemin est validé côté serveur ;
//   - l'installation tourne dans une goroutine, l'interface interroge
//     /api/progress : plus aucun gel de la fenêtre.

//go:embed ui.html
var uiHTML []byte

type installerServer struct {
	eng       *engine
	uninstall bool
	demo      bool
	token     string
	owner     uintptr // fenêtre parente (sélecteur de dossier)
	onQuit    func()
	// browseOnUI, si défini (WebView2), exécute le sélecteur de dossier
	// sur le thread de l'interface, comme l'exige Windows pour un dialogue
	// modal rattaché à la fenêtre.
	browseOnUI func(initial string) (string, error)
	http       *http.Server
	ln         net.Listener
}

func newInstallerServer(eng *engine, uninstall, demo bool) (*installerServer, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &installerServer{
		eng: eng, uninstall: uninstall, demo: demo,
		token: hex.EncodeToString(raw), ln: ln,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleUI)
	mux.HandleFunc("/api/state", s.auth(s.handleState))
	mux.HandleFunc("/api/browse", s.auth(s.handleBrowse))
	mux.HandleFunc("/api/install", s.auth(s.handleInstall))
	mux.HandleFunc("/api/uninstall", s.auth(s.handleUninstall))
	mux.HandleFunc("/api/progress", s.auth(s.handleProgress))
	mux.HandleFunc("/api/launch", s.auth(s.handleLaunch))
	mux.HandleFunc("/api/quit", s.auth(s.handleQuit))
	s.http = &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	go s.http.Serve(ln)
	return s, nil
}

// URL à ouvrir dans la fenêtre WebView2 (le jeton n'y figure qu'une fois,
// l'interface le renvoie ensuite en en-tête).
func (s *installerServer) URL() string {
	return fmt.Sprintf("http://%s/?t=%s", s.ln.Addr().String(), s.token)
}

func (s *installerServer) Close() { s.http.Close() }

func (s *installerServer) auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		got := r.Header.Get("X-Installer-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "jeton invalide"})
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// decodeStrict lit un corps JSON borné, champs inconnus refusés.
func decodeStrict(w http.ResponseWriter, r *http.Request, v interface{}) bool {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "méthode non autorisée"})
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16*1024))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "requête invalide"})
		return false
	}
	return true
}

func (s *installerServer) handleUI(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	// La page elle-même exige le jeton : un autre programme local ne peut
	// ni voir l'interface ni deviner les appels.
	got := r.URL.Query().Get("t")
	if subtle.ConstantTimeCompare([]byte(got), []byte(s.token)) != 1 {
		http.Error(w, "Accès refusé", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy",
		"default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src data:")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Write(uiHTML)
}

func (s *installerServer) handleState(w http.ResponseWriter, r *http.Request) {
	mode := "install"
	if s.uninstall {
		mode = "uninstall"
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"version":         appVersion,
		"variant":         variant,
		"mode":            mode,
		"update":          s.eng.inst.Update,
		"existingVersion": s.eng.inst.Version,
		"dir":             s.eng.inst.Dir,
		"dataDir":         s.eng.plat.DataDir(),
		"appRunning":      s.eng.plat.AppRunning(),
		"demo":            s.demo,
	})
}

func (s *installerServer) handleBrowse(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Initial string `json:"initial"`
	}
	if !decodeStrict(w, r, &body) {
		return
	}
	var path string
	var err error
	if s.browseOnUI != nil {
		path, err = s.browseOnUI(body.Initial)
	} else {
		path, err = s.eng.plat.BrowseFolder(s.owner, body.Initial)
	}
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{"cancelled": true})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"path": path})
}

func (s *installerServer) handleInstall(w http.ResponseWriter, r *http.Request) {
	var opts installOptions
	if !decodeStrict(w, r, &opts) {
		return
	}
	dir := s.eng.plat.NormalizeDir(opts.Dir)
	if err := s.eng.plat.ValidateDir(dir); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if s.eng.plat.AppRunning() && !opts.CloseAppConfirmed {
		writeJSON(w, http.StatusConflict, map[string]string{"code": "app_running"})
		return
	}
	if s.eng.snapshot().Running {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "une opération est déjà en cours"})
		return
	}
	go s.eng.install(opts) // hors thread interface : aucun gel
	writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
}

func (s *installerServer) handleUninstall(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeleteData        bool `json:"deleteData"`
		CloseAppConfirmed bool `json:"closeAppConfirmed"`
	}
	if !decodeStrict(w, r, &body) {
		return
	}
	if s.eng.plat.AppRunning() && !body.CloseAppConfirmed {
		writeJSON(w, http.StatusConflict, map[string]string{"code": "app_running"})
		return
	}
	if s.eng.snapshot().Running {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "une opération est déjà en cours"})
		return
	}
	go s.eng.uninstall(body.DeleteData)
	writeJSON(w, http.StatusAccepted, map[string]bool{"started": true})
}

func (s *installerServer) handleProgress(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.eng.snapshot())
}

func (s *installerServer) handleLaunch(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if !decodeStrict(w, r, &body) {
		return
	}
	// Seul l'exécutable que nous venons d'installer peut être lancé,
	// chemin reconstruit côté serveur (jamais fourni par l'interface).
	p := s.eng.snapshot()
	if !p.Done || p.Error != "" || p.Dir == "" {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "installation non terminée"})
		return
	}
	exe := filepath.Join(p.Dir, appExeName)
	if err := s.eng.plat.Launch(exe); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"launched": true})
}

func (s *installerServer) handleQuit(w http.ResponseWriter, r *http.Request) {
	var body struct{}
	if !decodeStrict(w, r, &body) {
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"bye": true})
	if s.onQuit != nil {
		go s.onQuit()
	}
}

// Cabinet Pédiatrie — version multiposte (réseau local du cabinet).
// Binaire unique : sert l'application embarquée et l'API de synchronisation.
// L'ordinateur du médecin héberge les données ; le poste secrétaire s'y
// connecte par le réseau local avec un code d'appairage. Aucun cloud.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed app.html
var appHTML []byte

//go:embed multiposte.js
var multiposteJS []byte

// Module Médicaments : base AMM DPM embarquée (référence publique,
// locale à chaque poste, jamais synchronisée ni mêlée aux données
// patients). Accessible aux deux rôles.
//
//go:embed medicaments.js
var medicamentsJS []byte

// Choix de l'aspect de l'interface (premier lancement) + icônes Tabler.
// Couche visuelle uniquement : aucune fonction ni donnée touchée.
//
//go:embed aspect.js
var aspectJS []byte

const port = 8765

// Clés synchronisées (magasins CP_STORES de l'app + mots de passe).
var syncKeys = []string{
	"pediavax_patients", "mhiri_rdv", "mhiri_rappels", "mhiri_conges",
	"pediavax_jardins", "pediavax_cliniques",
	"cnam_patients", "cnam_consultations", "cnam_archives", "cnam_params",
	"cp_auth",
}

// Clés accessibles au poste secrétaire. Tout le reste (CNAM, mots de passe)
// ne quitte jamais le serveur vers ce poste. Les patients sont en outre
// filtrés champ par champ (voir adminFields).
var secretaireKeys = map[string]bool{
	"pediavax_patients": true, "mhiri_rdv": true, "mhiri_rappels": true,
	"mhiri_conges": true, "pediavax_jardins": true, "pediavax_cliniques": true,
}

// Champs administratifs d'une fiche patient (les seuls visibles par la
// secrétaire, conformément à l'écran d'import de l'app d'origine).
var adminFields = []string{"id", "num", "nom", "prenom", "sexe", "ddn", "adresse", "tel", "cnam", "createdAt"}

type Store struct {
	Value     json.RawMessage `json:"value"`
	Rev       int64           `json:"rev"`
	UpdatedAt string          `json:"updatedAt"`
	UpdatedBy string          `json:"updatedBy"`
}

type Device struct {
	// ID stable généré par le poste client et conservé entre les
	// reconnexions : ré-appairer le même poste remplace son jeton au
	// lieu d'ajouter un poste fantôme au compteur (correctif 1.5.2,
	// compteur « 8 postes appairés » sans aucun appairage réel).
	ID         string `json:"id,omitempty"`
	Name       string `json:"name"`
	TokenHash  string `json:"tokenHash"`
	PairedAt   string `json:"pairedAt"`
	LastSeenAt string `json:"lastSeenAt,omitempty"`
	LastIP     string `json:"lastIp,omitempty"`
}

type DB struct {
	Stores   map[string]*Store `json:"stores"`
	Devices  []Device          `json:"devices"`
	Sharing  bool              `json:"sharing"`
	PairCode string            `json:"pairCode"`
}

type Session struct {
	Role   string
	Device string
	Expiry time.Time
}

type Server struct {
	mu        sync.Mutex
	db        *DB
	dataPath  string
	journal   *os.File
	sessions  map[string]*Session
	pairFails map[string][]time.Time
	lanLn     net.Listener
}

func hash(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func randToken() string {
	b := make([]byte, 24)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func dataDir() string {
	if d := os.Getenv("CABINET_DATA_DIR"); d != "" {
		return d
	}
	base, err := os.UserConfigDir()
	if err != nil {
		base = "."
	}
	return filepath.Join(base, "CabinetPediatrie")
}

func (s *Server) saveLocked() {
	b, _ := json.MarshalIndent(s.db, "", " ")
	tmp := s.dataPath + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err == nil {
		os.Rename(tmp, s.dataPath)
	}
}

// cleanDevicesLocked supprime les appairages fantômes accumulés avant
// la 1.5.2 : chaque connexion réussie ajoutait un poste, sans
// déduplication ni révocation, donc les essais répétés du même poste
// gonflaient le compteur et laissaient des jetons orphelins valides.
// Règles, sans casser l'appairage réel en cours :
//   - même ID stable : seul le plus récent est conservé ;
//   - anciens postes sans ID, même nom : seul le plus récent est
//     conservé (c'est le jeton que le poste détient après sa dernière
//     connexion ; un éventuel autre poste du même nom se ré-appaire
//     en une fois avec le code affiché chez le médecin) ;
//   - jeton vide ou en double exact : supprimé.
//
// Retourne le nombre de postes supprimés. Appeler sous s.mu.
func (s *Server) cleanDevicesLocked() int {
	seenID := map[string]bool{}
	seenName := map[string]bool{}
	seenHash := map[string]bool{}
	kept := make([]Device, 0, len(s.db.Devices))
	removed := 0
	// Du plus récent au plus ancien : le premier vu gagne.
	for i := len(s.db.Devices) - 1; i >= 0; i-- {
		d := s.db.Devices[i]
		switch {
		case d.TokenHash == "" || seenHash[d.TokenHash]:
			removed++
		case d.ID != "" && seenID[d.ID]:
			removed++
		case d.ID == "" && seenName[d.Name]:
			removed++
		default:
			seenHash[d.TokenHash] = true
			if d.ID != "" {
				seenID[d.ID] = true
			} else {
				seenName[d.Name] = true
			}
			kept = append(kept, d)
		}
	}
	// Remettre dans l'ordre chronologique.
	for i, j := 0, len(kept)-1; i < j; i, j = i+1, j-1 {
		kept[i], kept[j] = kept[j], kept[i]
	}
	s.db.Devices = kept
	return removed
}

func (s *Server) logJournal(format string, args ...interface{}) {
	line := time.Now().Format("2006-01-02 15:04:05") + " " + fmt.Sprintf(format, args...) + "\n"
	if s.journal != nil {
		s.journal.WriteString(line)
	}
	log.Print(strings.TrimSpace(line))
}

func writeJSON(w http.ResponseWriter, code int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func isLoopback(r *http.Request) bool {
	// Crochet de test uniquement (jamais actif sans la variable) :
	// simule un poste distant du réseau local.
	if os.Getenv("CABINET_SIMULATE_LAN") == "1" && r.Header.Get("X-Simulate-LAN") == "1" {
		return false
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func (s *Server) session(r *http.Request) *Session {
	tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if tok == "" {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	sess := s.sessions[hash(tok)]
	if sess == nil || time.Now().After(sess.Expiry) {
		return nil
	}
	return sess
}

func localIPs() []string {
	var out []string
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
				out = append(out, ipn.IP.String())
			}
		}
	}
	sort.Strings(out)
	return out
}

// ---------- filtrage secrétaire ----------

func filterPatientsForSecretaire(raw json.RawMessage) json.RawMessage {
	var arr []map[string]interface{}
	if json.Unmarshal(raw, &arr) != nil {
		return json.RawMessage("[]")
	}
	out := make([]map[string]interface{}, 0, len(arr))
	for _, p := range arr {
		m := map[string]interface{}{}
		for _, f := range adminFields {
			if v, ok := p[f]; ok {
				m[f] = v
			}
		}
		out = append(out, m)
	}
	b, _ := json.Marshal(out)
	return b
}

// Fusionne les fiches (champs admin) envoyées par la secrétaire dans les
// fiches complètes du serveur, sans jamais toucher aux données médicales.
func mergePatientsFromSecretaire(current, incoming json.RawMessage, deleted []string) json.RawMessage {
	var cur []map[string]interface{}
	var inc []map[string]interface{}
	json.Unmarshal(current, &cur)
	json.Unmarshal(incoming, &inc)
	del := map[string]bool{}
	for _, d := range deleted {
		del[d] = true
	}
	byID := map[string]int{}
	out := []map[string]interface{}{}
	for _, p := range cur {
		id := fmt.Sprint(p["id"])
		if del[id] {
			continue
		}
		byID[id] = len(out)
		out = append(out, p)
	}
	for _, p := range inc {
		id := fmt.Sprint(p["id"])
		admin := map[string]interface{}{}
		for _, f := range adminFields {
			if v, ok := p[f]; ok {
				admin[f] = v
			}
		}
		if idx, ok := byID[id]; ok {
			for k, v := range admin {
				out[idx][k] = v
			}
		} else if !del[id] {
			byID[id] = len(out)
			out = append(out, admin)
		}
	}
	b, _ := json.Marshal(out)
	return b
}

// Fusion par enregistrement pour les magasins tableaux : union par id,
// l'enregistrement entrant gagne, suppressions explicites appliquées.
// Retourne la valeur fusionnée et la liste des ids en conflit (modifiés
// des deux côtés depuis baseRev — détecté par l'appelant via rev).
func mergeArrayStore(current, incoming json.RawMessage, deleted []string) json.RawMessage {
	var cur []json.RawMessage
	var inc []json.RawMessage
	if json.Unmarshal(current, &cur) != nil {
		cur = nil
	}
	if json.Unmarshal(incoming, &inc) != nil {
		return current
	}
	del := map[string]bool{}
	for _, d := range deleted {
		del[d] = true
	}
	idOf := func(raw json.RawMessage) string {
		var m map[string]interface{}
		if json.Unmarshal(raw, &m) == nil && m["id"] != nil {
			return fmt.Sprint(m["id"])
		}
		return ""
	}
	byID := map[string]int{}
	out := []json.RawMessage{}
	seen := map[string]bool{}
	for _, rec := range cur {
		id := idOf(rec)
		if id != "" && del[id] {
			continue
		}
		if id != "" {
			byID[id] = len(out)
		}
		seen[string(rec)] = true
		out = append(out, rec)
	}
	for _, rec := range inc {
		id := idOf(rec)
		if id != "" && del[id] {
			continue
		}
		if id != "" {
			if idx, ok := byID[id]; ok {
				out[idx] = rec
				continue
			}
			byID[id] = len(out)
			out = append(out, rec)
		} else if !seen[string(rec)] {
			seen[string(rec)] = true
			out = append(out, rec)
		}
	}
	if out == nil {
		out = []json.RawMessage{}
	}
	b, _ := json.Marshal(out)
	return b
}

// ---------- handlers ----------

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/index.html" {
		http.NotFound(w, r)
		return
	}
	html := string(appHTML)
	// Injecter avant le DERNIER </body> : le code de l'app contient des
	// gabarits d'impression avec leurs propres </body></html> dans des
	// chaînes JavaScript. Remplacer la première occurrence insérait le
	// script (et son </script>) au milieu du bloc appCode, qui devenait
	// syntaxiquement invalide : aucun gestionnaire de bouton n'était
	// défini et tous les boutons restaient inactifs.
	inject := `<script src="/multiposte.js"></script><script src="/medicaments.js"></script><script src="/aspect.js"></script>`
	if i := strings.LastIndex(html, "</body>"); i >= 0 {
		html = html[:i] + inject + html[i:]
	} else {
		html += inject
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(html))
}

func (s *Server) handleLocalStatus(w http.ResponseWriter, r *http.Request) {
	if !isLoopback(r) {
		writeJSON(w, 403, map[string]string{"error": "réservé à ce poste"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	counts := map[string]int{}
	for k, st := range s.db.Stores {
		var arr []json.RawMessage
		if json.Unmarshal(st.Value, &arr) == nil {
			counts[k] = len(arr)
		}
	}
	list := make([]map[string]string, 0, len(s.db.Devices))
	for _, d := range s.db.Devices {
		list = append(list, map[string]string{
			"id": d.ID, "name": d.Name, "pairedAt": d.PairedAt,
			"lastSeenAt": d.LastSeenAt, "lastIp": d.LastIP,
		})
	}
	writeJSON(w, 200, map[string]interface{}{
		"sharing": s.db.Sharing, "pairCode": s.db.PairCode,
		"ips": localIPs(), "port": port, "counts": counts,
		"devices": len(s.db.Devices), "deviceList": list,
	})
}

func (s *Server) handleSharing(w http.ResponseWriter, r *http.Request) {
	if !isLoopback(r) {
		writeJSON(w, 403, map[string]string{"error": "réservé à ce poste"})
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
		Regen   bool `json:"regen"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	s.mu.Lock()
	s.db.Sharing = body.Enabled
	if body.Enabled && (s.db.PairCode == "" || body.Regen) {
		n := make([]byte, 3)
		rand.Read(n)
		s.db.PairCode = fmt.Sprintf("%06d", (int(n[0])<<16|int(n[1])<<8|int(n[2]))%1000000)
	}
	code := s.db.PairCode
	s.saveLocked()
	s.mu.Unlock()
	s.refreshLAN()
	s.logJournal("Partage réseau local: %v", body.Enabled)
	writeJSON(w, 200, map[string]interface{}{"sharing": body.Enabled, "pairCode": code, "ips": localIPs(), "port": port})
}

// L'écoute est toujours sur 0.0.0.0 (sinon le basculement à chaud est
// impossible sous Windows), mais tout accès non local est refusé tant que
// le partage n'est pas activé par le médecin sur ce poste.
func (s *Server) refreshLAN() {}

func (s *Server) gate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopback(r) {
			s.mu.Lock()
			sharing := s.db.Sharing
			s.mu.Unlock()
			if !sharing {
				writeJSON(w, 403, map[string]string{"error": "partage cabinet désactivé sur le poste du médecin"})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// handleRevokeDevice révoque un poste appairé (réservé au poste du
// médecin, boucle locale) : son jeton cesse immédiatement de
// fonctionner, le compteur diminue d'autant.
func (s *Server) handleRevokeDevice(w http.ResponseWriter, r *http.Request) {
	if !isLoopback(r) {
		writeJSON(w, 403, map[string]string{"error": "réservé à ce poste"})
		return
	}
	var body struct {
		ID       string `json:"id"`
		PairedAt string `json:"pairedAt"`
		All      bool   `json:"all"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	s.mu.Lock()
	defer s.mu.Unlock()
	before := len(s.db.Devices)
	if body.All {
		s.db.Devices = nil
	} else {
		kept := s.db.Devices[:0]
		for _, d := range s.db.Devices {
			match := (body.ID != "" && d.ID == body.ID) ||
				(body.ID == "" && body.PairedAt != "" && d.ID == "" && d.PairedAt == body.PairedAt)
			if !match {
				kept = append(kept, d)
			}
		}
		s.db.Devices = kept
	}
	removed := before - len(s.db.Devices)
	if removed > 0 {
		s.saveLocked()
		s.logJournal("Poste(s) révoqué(s) par le médecin : %d (restent %d)", removed, len(s.db.Devices))
	}
	writeJSON(w, 200, map[string]interface{}{"removed": removed, "devices": len(s.db.Devices)})
}

func (s *Server) handlePair(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code     string `json:"code"`
		Name     string `json:"name"`
		DeviceID string `json:"deviceId"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	s.mu.Lock()
	defer s.mu.Unlock()
	// Anti-force-brute : 5 échecs / 5 minutes par adresse.
	now := time.Now()
	fails := s.pairFails[host][:0]
	for _, t := range s.pairFails[host] {
		if now.Sub(t) < 5*time.Minute {
			fails = append(fails, t)
		}
	}
	s.pairFails[host] = fails
	if len(fails) >= 5 {
		writeJSON(w, 429, map[string]string{"error": "trop de tentatives, réessayez dans quelques minutes"})
		return
	}
	if !s.db.Sharing || s.db.PairCode == "" ||
		subtle.ConstantTimeCompare([]byte(body.Code), []byte(s.db.PairCode)) != 1 {
		s.pairFails[host] = append(s.pairFails[host], now)
		s.logJournal("Appairage refusé depuis %s", host)
		writeJSON(w, 401, map[string]string{"error": "code d'appairage incorrect"})
		return
	}
	tok := randToken()
	name := body.Name
	if name == "" {
		name = "Poste " + host
	}
	// Correctif 1.5.2 : ré-appairer le même poste remplace son jeton,
	// il ne s'ajoute plus au compteur. Correspondance par ID stable,
	// ou, pour un ancien poste sans ID, par nom.
	idx := -1
	for i, d := range s.db.Devices {
		if (body.DeviceID != "" && d.ID == body.DeviceID) ||
			(body.DeviceID != "" && d.ID == "" && d.Name == name) ||
			(body.DeviceID == "" && d.ID == "" && d.Name == name) {
			idx = i
			break
		}
	}
	dev := Device{ID: body.DeviceID, Name: name, TokenHash: hash(tok),
		PairedAt: now.Format(time.RFC3339), LastSeenAt: now.Format(time.RFC3339), LastIP: host}
	if idx >= 0 {
		dev.PairedAt = s.db.Devices[idx].PairedAt // date du premier appairage
		s.db.Devices[idx] = dev
		s.logJournal("Poste ré-appairé (jeton remplacé, compteur inchangé): %s (%s)", name, host)
	} else {
		s.db.Devices = append(s.db.Devices, dev)
		s.logJournal("Nouveau poste appairé: %s (%s)", name, host)
	}
	// Code à usage unique : régénéré après chaque appairage réussi,
	// pour qu'un code vu ou noté ne serve pas à appairer un autre poste.
	n := make([]byte, 3)
	rand.Read(n)
	s.db.PairCode = fmt.Sprintf("%06d", (int(n[0])<<16|int(n[1])<<8|int(n[2]))%1000000)
	s.saveLocked()
	writeJSON(w, 200, map[string]string{"deviceToken": tok})
}

func (s *Server) deviceOK(r *http.Request) (string, bool) {
	if isLoopback(r) {
		return "Ce poste", true
	}
	tok := r.Header.Get("X-Device-Token")
	if tok == "" {
		return "", false
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, d := range s.db.Devices {
		if subtle.ConstantTimeCompare([]byte(hash(tok)), []byte(d.TokenHash)) == 1 {
			// Dernière activité visible dans le panneau, sauvegarde
			// limitée à une fois par minute et par poste.
			if t, err := time.Parse(time.RFC3339, d.LastSeenAt); err != nil || time.Since(t) > time.Minute {
				s.db.Devices[i].LastSeenAt = time.Now().Format(time.RFC3339)
				s.db.Devices[i].LastIP = host
				s.saveLocked()
			}
			return d.Name, true
		}
	}
	return "", false
}

func (s *Server) checkPassword(role, pw string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.db.Stores["cp_auth"]; ok {
		var auth map[string]string
		if json.Unmarshal(st.Value, &auth) == nil && auth[role] != "" {
			return subtle.ConstantTimeCompare([]byte(hash("cabinet-pediatrie|"+pw)), []byte(auth[role])) == 1
		}
	}
	return pw == "0000"
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	dev, ok := s.deviceOK(r)
	if !ok {
		writeJSON(w, 401, map[string]string{"error": "poste non appairé"})
		return
	}
	var body struct {
		Role     string `json:"role"`
		Password string `json:"password"`
	}
	json.NewDecoder(r.Body).Decode(&body)
	if body.Role != "medecin" && body.Role != "secretaire" {
		writeJSON(w, 400, map[string]string{"error": "rôle inconnu"})
		return
	}
	// Le rôle médecin n'est accepté que depuis ce poste (le serveur),
	// sauf si le Dr active un jour l'accès distant médecin.
	if body.Role == "medecin" && !isLoopback(r) {
		writeJSON(w, 403, map[string]string{"error": "le rôle médecin n'est accessible que sur l'ordinateur du médecin"})
		return
	}
	if !s.checkPassword(body.Role, body.Password) {
		s.logJournal("Connexion refusée (%s) depuis %s", body.Role, dev)
		writeJSON(w, 401, map[string]string{"error": "mot de passe incorrect"})
		return
	}
	tok := randToken()
	s.mu.Lock()
	s.sessions[hash(tok)] = &Session{Role: body.Role, Device: dev, Expiry: time.Now().Add(12 * time.Hour)}
	s.mu.Unlock()
	writeJSON(w, 200, map[string]string{"token": tok, "role": body.Role})
}

func (s *Server) handlePull(w http.ResponseWriter, r *http.Request) {
	sess := s.session(r)
	if sess == nil {
		writeJSON(w, 401, map[string]string{"error": "session expirée, reconnectez-vous"})
		return
	}
	var since map[string]int64
	json.NewDecoder(r.Body).Decode(&since)
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[string]interface{}{}
	for _, k := range syncKeys {
		if sess.Role == "secretaire" && !secretaireKeys[k] {
			continue
		}
		st := s.db.Stores[k]
		if st == nil || st.Rev <= since[k] {
			continue
		}
		val := st.Value
		if sess.Role == "secretaire" && k == "pediavax_patients" {
			val = filterPatientsForSecretaire(val)
		}
		out[k] = map[string]interface{}{"value": val, "rev": st.Rev, "updatedBy": st.UpdatedBy}
	}
	writeJSON(w, 200, map[string]interface{}{"stores": out})
}

func (s *Server) handlePush(w http.ResponseWriter, r *http.Request) {
	sess := s.session(r)
	if sess == nil {
		writeJSON(w, 401, map[string]string{"error": "session expirée, reconnectez-vous"})
		return
	}
	var body struct {
		Key       string          `json:"key"`
		Value     json.RawMessage `json:"value"`
		BaseRev   int64           `json:"baseRev"`
		Deleted   []string        `json:"deleted"`
		Migration bool            `json:"migration"`
	}
	if json.NewDecoder(r.Body).Decode(&body) != nil || body.Value == nil {
		writeJSON(w, 400, map[string]string{"error": "requête invalide"})
		return
	}
	known := false
	for _, k := range syncKeys {
		if k == body.Key {
			known = true
		}
	}
	if !known {
		writeJSON(w, 400, map[string]string{"error": "magasin inconnu"})
		return
	}
	if sess.Role == "secretaire" && !secretaireKeys[body.Key] {
		s.logJournal("Écriture refusée: secrétaire -> %s", body.Key)
		writeJSON(w, 403, map[string]string{"error": "ce poste n'a pas accès à ces données"})
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.db.Stores[body.Key]
	conflict := false
	var merged json.RawMessage
	if cur == nil || body.Migration && cur.Rev == 0 {
		merged = body.Value
		if sess.Role == "secretaire" && body.Key == "pediavax_patients" {
			merged = mergePatientsFromSecretaire(json.RawMessage("[]"), body.Value, body.Deleted)
		}
	} else {
		conflict = cur.Rev != body.BaseRev
		if sess.Role == "secretaire" && body.Key == "pediavax_patients" {
			merged = mergePatientsFromSecretaire(cur.Value, body.Value, body.Deleted)
		} else if isArray(body.Value) && isArray(cur.Value) {
			merged = mergeArrayStore(cur.Value, body.Value, body.Deleted)
		} else {
			merged = body.Value // objets (congés, réglages) : dernier écrivain
		}
	}
	rev := int64(1)
	if cur != nil {
		rev = cur.Rev + 1
	}
	s.db.Stores[body.Key] = &Store{Value: merged, Rev: rev,
		UpdatedAt: time.Now().Format(time.RFC3339), UpdatedBy: sess.Role + " (" + sess.Device + ")"}
	s.saveLocked()
	if conflict {
		s.logJournal("Conflit fusionné sur %s par %s (base rev %d, serveur rev %d) — aucun enregistrement perdu, entrant prioritaire",
			body.Key, sess.Role, body.BaseRev, rev-1)
	} else {
		s.logJournal("Maj %s rev %d par %s", body.Key, rev, sess.Role)
	}
	respVal := merged
	if sess.Role == "secretaire" && body.Key == "pediavax_patients" {
		respVal = filterPatientsForSecretaire(merged)
	}
	writeJSON(w, 200, map[string]interface{}{"rev": rev, "conflict": conflict, "value": respVal})
}

func isArray(raw json.RawMessage) bool {
	t := strings.TrimSpace(string(raw))
	return strings.HasPrefix(t, "[")
}

func (s *Server) mux() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("/", s.handleIndex)
	m.HandleFunc("/multiposte.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(multiposteJS)
	})
	m.HandleFunc("/medicaments.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(medicamentsJS)
	})
	m.HandleFunc("/aspect.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(aspectJS)
	})
	m.HandleFunc("/api/local/status", s.handleLocalStatus)
	m.HandleFunc("/api/local/sharing", s.handleSharing)
	m.HandleFunc("/api/local/devices/revoke", s.handleRevokeDevice)
	m.HandleFunc("/api/pair", s.handlePair)
	m.HandleFunc("/api/login", s.handleLogin)
	m.HandleFunc("/api/pull", s.handlePull)
	m.HandleFunc("/api/push", s.handlePush)
	return cors(s.gate(m))
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Device-Token")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == "OPTIONS" {
			w.WriteHeader(204)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func openBrowser(url string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Start()
}

func main() {
	noOpen := flag.Bool("no-open", false, "ne pas ouvrir le navigateur")
	flag.Parse()
	dir := dataDir()
	os.MkdirAll(dir, 0700)
	s := &Server{
		db:        &DB{Stores: map[string]*Store{}},
		dataPath:  filepath.Join(dir, "cabinet-data.json"),
		sessions:  map[string]*Session{},
		pairFails: map[string][]time.Time{},
	}
	if b, err := os.ReadFile(s.dataPath); err == nil {
		json.Unmarshal(b, s.db)
		if s.db.Stores == nil {
			s.db.Stores = map[string]*Store{}
		}
	}
	if jf, err := os.OpenFile(filepath.Join(dir, "journal.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
		s.journal = jf
	}
	// Nettoyage des appairages fantômes accumulés avant la 1.5.2
	// (compteur gonflé, jetons orphelins) : voir cleanDevicesLocked.
	if removed := s.cleanDevicesLocked(); removed > 0 {
		s.saveLocked()
		s.logJournal("Nettoyage appairages : %d poste(s) fantôme(s) supprimé(s), %d poste(s) réel(s) conservé(s).", removed, len(s.db.Devices))
	}
	// Écoute principale : 0.0.0.0 si le partage est déjà activé, sinon
	// boucle locale seulement. Le basculement à chaud passe par refreshLAN
	// quand le port loopback le permet ; sinon redémarrage de l'app.
	addr := "0.0.0.0:" + strconv.Itoa(port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		// Déjà lancé : ouvrir simplement le navigateur sur l'instance existante.
		fmt.Println("Cabinet Pédiatrie semble déjà ouvert.")
		if !*noOpen {
			u := "http://127.0.0.1:" + strconv.Itoa(port) + "/"
			if !openAppWindow(u, dir) {
				openBrowser(u)
			}
		}
		return
	}
	url := "http://127.0.0.1:" + strconv.Itoa(port) + "/"
	fmt.Println("Cabinet Pédiatrie — multiposte")
	fmt.Println("Application :", url)
	if s.db.Sharing {
		fmt.Println("Partage cabinet activé, adresses locales :", strings.Join(localIPs(), ", "))
	}
	go func() {
		if err := http.Serve(ln, s.mux()); err != nil {
			log.Fatal(err)
		}
	}()
	if *noOpen {
		fmt.Println("Serveur seul (-no-open). Ctrl+C pour quitter.")
		select {}
	}
	// Fenêtre propre de l'application (WebView2 sous Windows 10/11,
	// mode application du navigateur sous Windows 7/8). Bloque jusqu'à
	// la fermeture de la fenêtre, puis l'application se termine —
	// comme l'application d'origine. Sur le poste du médecin, la
	// fenêtre doit donc rester ouverte pour la secrétaire.
	if openAppWindow(url, dir) {
		s.logJournal("Fenêtre de l'application fermée, arrêt.")
		return
	}
	fmt.Println("Fenêtre propre indisponible : ouverture dans le navigateur.")
	fmt.Println("Laissez cette fenêtre ouverte pendant l'utilisation. Ctrl+C pour quitter.")
	openBrowser(url)
	select {}
}

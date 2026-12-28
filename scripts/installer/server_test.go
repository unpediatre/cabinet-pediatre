//go:build !windows

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func demoServer(t *testing.T, existing string, running, uninstall bool) (*installerServer, *demoPlatform) {
	t.Helper()
	root := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(root)
	t.Cleanup(func() { os.Chdir(wd) })
	plat := &demoPlatform{root: root, existing: existing, running: running}
	srv, err := newInstallerServer(newEngine(plat), uninstall, true)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(srv.Close)
	return srv, plat
}

func call(t *testing.T, srv *installerServer, method, path, token string, body interface{}) (int, map[string]interface{}) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		json.NewEncoder(&buf).Encode(body)
	}
	url := "http://" + srv.ln.Addr().String() + path
	req, _ := http.NewRequest(method, url, &buf)
	if token != "" {
		req.Header.Set("X-Installer-Token", token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func waitDone(t *testing.T, srv *installerServer) map[string]interface{} {
	t.Helper()
	for i := 0; i < 200; i++ {
		_, p := call(t, srv, "GET", "/api/progress", srv.token, nil)
		if p["done"] == true {
			return p
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("opération jamais terminée")
	return nil
}

func TestTokenRequired(t *testing.T) {
	srv, _ := demoServer(t, "", false, false)
	if code, _ := call(t, srv, "GET", "/api/state", "", nil); code != 401 {
		t.Fatalf("sans jeton : 401 attendu, obtenu %d", code)
	}
	if code, _ := call(t, srv, "GET", "/api/state", "mauvais-jeton", nil); code != 401 {
		t.Fatalf("mauvais jeton : 401 attendu, obtenu %d", code)
	}
	code, state := call(t, srv, "GET", "/api/state", srv.token, nil)
	if code != 200 || state["version"] != appVersion || state["update"] != false {
		t.Fatalf("état inattendu : %d %+v", code, state)
	}
	// La page exige aussi le jeton.
	resp, err := http.Get("http://" + srv.ln.Addr().String() + "/")
	if err != nil || resp.StatusCode != 401 {
		t.Fatalf("page sans jeton : 401 attendu, obtenu %v", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestInstallFlowUpdate(t *testing.T) {
	srv, plat := demoServer(t, "1.4.0", false, false)
	_, state := call(t, srv, "GET", "/api/state", srv.token, nil)
	if state["update"] != true || state["existingVersion"] != "1.4.0" {
		t.Fatalf("mise à jour 1.4.0 attendue : %+v", state)
	}
	code, _ := call(t, srv, "POST", "/api/install", srv.token, map[string]interface{}{
		"dir": plat.DefaultDir(), "desktop": true, "startMenu": true, "firewall": true,
	})
	if code != 202 {
		t.Fatalf("install : 202 attendu, obtenu %d", code)
	}
	p := waitDone(t, srv)
	if p["error"] != nil && p["error"] != "" {
		t.Fatalf("installation en erreur : %+v", p)
	}
	if p["percent"].(float64) != 100 {
		t.Fatalf("100 %% attendu : %+v", p)
	}
	if _, err := os.Stat(plat.DefaultDir() + "/" + appExeName); err != nil {
		t.Fatalf("programme non copié : %v", err)
	}
	// Lancement autorisé seulement après installation réussie.
	if code, _ := call(t, srv, "POST", "/api/launch", srv.token, map[string]interface{}{}); code != 200 {
		t.Fatalf("launch : 200 attendu, obtenu %d", code)
	}
}

func TestInstallRejectsBadPathAndUnknownFields(t *testing.T) {
	srv, _ := demoServer(t, "", false, false)
	code, out := call(t, srv, "POST", "/api/install", srv.token, map[string]interface{}{
		"dir": `C:\Windows\Cabinet`,
	})
	if code != 400 || !strings.Contains(out["error"].(string), "système") {
		t.Fatalf("dossier système : 400 attendu, obtenu %d %+v", code, out)
	}
	// Aucune commande arbitraire : champ inconnu refusé.
	code, _ = call(t, srv, "POST", "/api/install", srv.token, map[string]interface{}{
		"dir": `C:\Users\Dr\Cabinet`, "command": "calc.exe",
	})
	if code != 400 {
		t.Fatalf("champ inconnu : 400 attendu, obtenu %d", code)
	}
}

func TestAppRunningNeedsConfirmation(t *testing.T) {
	srv, plat := demoServer(t, "1.4.0", true, false)
	code, out := call(t, srv, "POST", "/api/install", srv.token, map[string]interface{}{
		"dir": plat.DefaultDir(),
	})
	if code != 409 || out["code"] != "app_running" {
		t.Fatalf("409 app_running attendu, obtenu %d %+v", code, out)
	}
	code, _ = call(t, srv, "POST", "/api/install", srv.token, map[string]interface{}{
		"dir": plat.DefaultDir(), "closeAppConfirmed": true,
	})
	if code != 202 {
		t.Fatalf("après confirmation : 202 attendu, obtenu %d", code)
	}
	if p := waitDone(t, srv); p["error"] != nil && p["error"] != "" {
		t.Fatalf("erreur : %+v", p)
	}
	if plat.running {
		t.Fatal("l'application simulée aurait dû être fermée")
	}
}

func TestUninstallKeepsDataByDefault(t *testing.T) {
	srv, plat := demoServer(t, "1.4.0", false, true)
	// Programme présent, données présentes.
	os.MkdirAll(plat.DefaultDir(), 0755)
	os.WriteFile(plat.DefaultDir()+"/"+appExeName, []byte("x"), 0755)
	os.MkdirAll(plat.DataDir(), 0755)
	os.WriteFile(plat.DataDir()+"/patients.db", []byte("données"), 0644)

	code, _ := call(t, srv, "POST", "/api/uninstall", srv.token,
		map[string]interface{}{"deleteData": false})
	if code != 202 {
		t.Fatalf("uninstall : 202 attendu, obtenu %d", code)
	}
	if p := waitDone(t, srv); p["error"] != nil && p["error"] != "" {
		t.Fatalf("erreur : %+v", p)
	}
	if _, err := os.Stat(plat.DefaultDir() + "/" + appExeName); !os.IsNotExist(err) {
		t.Fatal("le programme aurait dû être supprimé")
	}
	if _, err := os.Stat(plat.DataDir() + "/patients.db"); err != nil {
		t.Fatal("les données auraient dû être conservées")
	}
}

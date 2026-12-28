package main

import "testing"

func TestCompareVersions(t *testing.T) {
	if compareVersions("1.5.0", "1.4.0") != 1 {
		t.Fatal("1.5.0 > 1.4.0")
	}
	if compareVersions("", "1.5.0") != -1 {
		t.Fatal("inconnue < 1.5.0")
	}
	if compareVersions("1.5.0", "1.5.0") != 0 {
		t.Fatal("égales")
	}
}

func TestDetectUpdateRegistry(t *testing.T) {
	inst := detectInstallation(`C:\Apps\Cabinet`, "1.4.0", `C:\Old`, `C:\Defaut`,
		func(d string) bool { return d == `C:\Apps\Cabinet` })
	if !inst.Update || inst.Dir != `C:\Apps\Cabinet` || inst.Version != "1.4.0" {
		t.Fatalf("mise à jour registre attendue, obtenu %+v", inst)
	}
}

func TestDetectUpdateLegacy(t *testing.T) {
	inst := detectInstallation("", "", `C:\Users\Dr\AppData\Local\CabinetPediatrie`, `C:\Defaut`,
		func(d string) bool { return d == `C:\Users\Dr\AppData\Local\CabinetPediatrie` })
	if !inst.Update {
		t.Fatalf("mise à jour ancien emplacement attendue, obtenu %+v", inst)
	}
}

func TestDetectFresh(t *testing.T) {
	inst := detectInstallation(`C:\Apps\Cabinet`, "1.4.0", `C:\Old`, `C:\Defaut`,
		func(d string) bool { return false })
	if inst.Update || inst.Dir != `C:\Defaut` {
		t.Fatalf("première installation attendue, obtenu %+v", inst)
	}
}

func TestParseArgs(t *testing.T) {
	o := parseArgs([]string{"/S", `/D=C:\Mon Cabinet\CabinetPediatrie`})
	if !o.Silent || o.Uninstall || o.Dir != `C:\Mon Cabinet\CabinetPediatrie` {
		t.Fatalf("silencieux + /D= attendus, obtenu %+v", o)
	}
	o = parseArgs([]string{"/uninstall", "/S", "/DELETEDATA"})
	if !o.Uninstall || !o.Silent || !o.DeleteData {
		t.Fatalf("désinstallation silencieuse attendue, obtenu %+v", o)
	}
	o = parseArgs(nil)
	if o.Silent || o.Uninstall || o.Dir != "" {
		t.Fatalf("aucun argument attendu, obtenu %+v", o)
	}
}

func TestCleanWinPath(t *testing.T) {
	cases := map[string]string{
		`C:\Users\Dr\..\Dr\Cabinet\`: `C:\Users\Dr\Cabinet`,
		`c:/Users/Dr/Cabinet`:        `c:\Users\Dr\Cabinet`,
		`C:\\Users\\Dr`:              `C:\Users\Dr`,
	}
	for in, want := range cases {
		if got := cleanWinPath(in); got != want {
			t.Errorf("cleanWinPath(%q) = %q, attendu %q", in, got, want)
		}
	}
}

func TestValidateInstallDir(t *testing.T) {
	data := `C:\Users\Dr\AppData\Roaming\CabinetPediatrie`
	valid := []string{
		`C:\Users\Dr\AppData\Local\Programs\CabinetPediatrie`,
		`D:\Cabinet\CabinetPediatrie`,
	}
	for _, d := range valid {
		if err := validateInstallDir(d, data); err != nil {
			t.Errorf("dossier valide refusé %q : %v", d, err)
		}
	}
	invalid := []string{
		"", "relatif\\Cabinet", `C:\`, `C:\Windows\Cabinet`,
		`C:\Program Files\Cabinet`, `\\serveur\partage\Cabinet`,
		data, data + `\programme`, `C:\Users\Dr\AppData\Roaming`,
		`C:\Cabinet"injection`, `C:\Cabinet*`,
	}
	for _, d := range invalid {
		if err := validateInstallDir(d, data); err == nil {
			t.Errorf("dossier dangereux accepté : %q", d)
		}
	}
}

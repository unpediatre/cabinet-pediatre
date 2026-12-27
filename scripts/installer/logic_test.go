package main

import "testing"

func TestCompareVersions(t *testing.T) {
	if compareVersions("1.4.0", "1.3.9") != 1 {
		t.Fatal("1.4.0 > 1.3.9")
	}
	if compareVersions("", "1.4.0") != -1 {
		t.Fatal("inconnue < 1.4.0")
	}
	if compareVersions("1.4.0", "1.4.0") != 0 {
		t.Fatal("égales")
	}
}

func TestDetectUpdateRegistry(t *testing.T) {
	inst := detectInstallation(`C:\Apps\Cabinet`, "1.3.0", `C:\Old`, `C:\Defaut`,
		func(d string) bool { return d == `C:\Apps\Cabinet` })
	if !inst.Update || inst.Dir != `C:\Apps\Cabinet` || inst.Version != "1.3.0" {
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
	inst := detectInstallation(`C:\Apps\Cabinet`, "1.3.0", `C:\Old`, `C:\Defaut`,
		func(d string) bool { return false })
	if inst.Update || inst.Dir != `C:\Defaut` {
		t.Fatalf("première installation attendue, obtenu %+v", inst)
	}
}

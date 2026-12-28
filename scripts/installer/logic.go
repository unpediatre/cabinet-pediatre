package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Version livrée par cet installateur.
const appVersion = "1.5.0"

// variant est renseigné à la compilation (-ldflags -X main.variant=...).
var variant = "Windows 10/11"

const (
	appExeName    = "CabinetPediatrie.exe"
	uninstaller   = "Desinstaller.exe"
	firewallPort  = 8765
	regKeyApp     = `Software\CabinetPediatrie`
	regKeyUninst  = `Software\Microsoft\Windows\CurrentVersion\Uninstall\CabinetPediatrie`
	shortcutName  = "Cabinet Pédiatrie.lnk"
	publisherName = "Dr Kais Mhiri"
)

// compareVersions compare deux versions "x.y.z" : -1, 0 ou 1.
// Une version inconnue ("") est considérée comme la plus ancienne.
func compareVersions(a, b string) int {
	pa, pb := parseVersion(a), parseVersion(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func parseVersion(v string) [3]int {
	var out [3]int
	parts := strings.Split(strings.TrimSpace(v), ".")
	for i := 0; i < len(parts) && i < 3; i++ {
		n, err := strconv.Atoi(strings.TrimSpace(parts[i]))
		if err == nil {
			out[i] = n
		}
	}
	return out
}

// installation décrit une installation existante détectée.
type installation struct {
	Dir     string `json:"dir"`     // dossier proposé (existant ou par défaut)
	Version string `json:"version"` // version existante ("" si inconnue)
	Update  bool   `json:"update"`  // true si une installation existante a été détectée
}

// detectInstallation choisit le dossier proposé : celui de l'installation
// existante (registre, sinon ancien emplacement) pour une mise à jour en
// place, sinon le dossier par défaut pour une première installation.
func detectInstallation(regDir, regVersion, legacyDir, defaultDir string, exeExists func(dir string) bool) installation {
	if regDir != "" && exeExists(regDir) {
		return installation{Dir: regDir, Version: regVersion, Update: true}
	}
	if legacyDir != "" && exeExists(legacyDir) {
		return installation{Dir: legacyDir, Version: regVersion, Update: true}
	}
	return installation{Dir: defaultDir, Update: false}
}

// --- Arguments ligne de commande -------------------------------------------

type cliOptions struct {
	Uninstall  bool
	Silent     bool
	Dir        string // /D=...
	DeleteData bool   // /DELETEDATA (désinstallation silencieuse uniquement)
}

// parseArgs reconnaît les commutateurs historiques de l'installateur :
// /uninstall, /S (silencieux), /D=<dossier>. Insensible à la casse,
// accepte aussi la forme -S / -uninstall. Tout le reste est ignoré.
func parseArgs(args []string) cliOptions {
	var o cliOptions
	for _, a := range args {
		low := strings.ToLower(strings.TrimSpace(a))
		switch {
		case low == "/uninstall" || low == "-uninstall" || low == "--uninstall":
			o.Uninstall = true
		case low == "/s" || low == "-s" || low == "--silent" || low == "/silent":
			o.Silent = true
		case low == "/deletedata" || low == "-deletedata":
			o.DeleteData = true
		case strings.HasPrefix(low, "/d="):
			o.Dir = strings.Trim(a[3:], `"`)
		case strings.HasPrefix(low, "-d="):
			o.Dir = strings.Trim(a[3:], `"`)
		}
	}
	return o
}

// --- Validation du dossier d'installation ----------------------------------

// cleanWinPath normalise un chemin Windows (séparateurs, segments . et ..)
// sans toucher au disque : logique pure, testable hors Windows.
func cleanWinPath(p string) string {
	p = strings.TrimSpace(strings.Trim(p, `"`))
	p = strings.ReplaceAll(p, "/", `\`)
	for strings.Contains(p, `\\`) && !strings.HasPrefix(p, `\\`) {
		p = strings.ReplaceAll(p, `\\`, `\`)
	}
	drive := ""
	rest := p
	if len(p) >= 2 && p[1] == ':' {
		drive, rest = p[:2], p[2:]
	}
	var segs []string
	for _, s := range strings.Split(rest, `\`) {
		switch s {
		case "", ".":
		case "..":
			if len(segs) > 0 {
				segs = segs[:len(segs)-1]
			}
		default:
			segs = append(segs, s)
		}
	}
	if drive != "" {
		return drive + `\` + strings.Join(segs, `\`)
	}
	return strings.Join(segs, `\`)
}

func isAbsWinPath(p string) bool {
	return len(p) >= 3 && p[1] == ':' && p[2] == '\\' &&
		((p[0] >= 'A' && p[0] <= 'Z') || (p[0] >= 'a' && p[0] <= 'z'))
}

// validateInstallDir refuse les dossiers dangereux ou inutilisables.
// dataDir est le dossier des données patients (%APPDATA%\CabinetPediatrie) :
// installer le programme dedans (ou au-dessus) risquerait de mélanger
// programme et données, et une désinstallation pourrait les emporter.
func validateInstallDir(dir, dataDir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return fmt.Errorf("indiquez un dossier d'installation")
	}
	if strings.ContainsAny(dir, "\"*?<>|\x00") {
		return fmt.Errorf("le chemin contient des caractères interdits")
	}
	if strings.HasPrefix(dir, `\\`) {
		return fmt.Errorf("l'installation sur un partage réseau n'est pas prise en charge : choisissez un dossier local")
	}
	clean := cleanWinPath(dir)
	if !isAbsWinPath(clean) {
		return fmt.Errorf("le chemin doit être absolu (par exemple C:\\Users\\...\\CabinetPediatrie)")
	}
	low := strings.ToLower(clean)
	if len(clean) <= 3 { // racine du disque, ex. C:\
		return fmt.Errorf("choisissez un sous-dossier, pas la racine du disque")
	}
	// Dossiers système : écriture refusée sans administrateur, et dangereux.
	rest := low[3:]
	for _, sys := range []string{"windows", "windows\\system32", "program files", "program files (x86)", "programdata"} {
		if rest == sys || strings.HasPrefix(rest, sys+`\`) {
			return fmt.Errorf("ce dossier système n'est pas utilisable sans droits administrateur : choisissez un dossier dans votre profil utilisateur")
		}
	}
	if dataDir != "" {
		dl := strings.ToLower(cleanWinPath(dataDir))
		if low == dl || strings.HasPrefix(low, dl+`\`) || strings.HasPrefix(dl, low+`\`) {
			return fmt.Errorf("ce dossier contient vos données patients : choisissez un autre dossier pour le programme")
		}
	}
	return nil
}

// --- Textes -----------------------------------------------------------------

func welcomeTitle(inst installation, uninstall bool) string {
	if uninstall {
		return "Désinstallation de Cabinet Pédiatrie"
	}
	if inst.Update {
		return "Mise à jour de Cabinet Pédiatrie"
	}
	return "Installation de Cabinet Pédiatrie"
}

// welcomeText est le texte de la première page (interface native).
func welcomeText(inst installation) string {
	if inst.Update {
		old := inst.Version
		if old == "" {
			old = "existante"
		}
		return "Mise à jour de Cabinet Pédiatrie\r\n\r\n" +
			"Une installation existante a été détectée dans :\r\n" + inst.Dir + "\r\n\r\n" +
			"Cet assistant va mettre à jour le programme de la version " + old +
			" vers la version " + appVersion + " (" + variant + ").\r\n\r\n" +
			"Seul le programme est remplacé : vos données patients, vos réglages, " +
			"vos mots de passe et l'appairage multiposte sont conservés tels quels.\r\n\r\n" +
			"Cliquez sur Suivant pour continuer."
	}
	return "Bienvenue dans l'installation de Cabinet Pédiatrie\r\n\r\n" +
		"Version " + appVersion + " (" + variant + ") — gestion de cabinet pédiatrique " +
		"hors ligne, multiposte médecin/secrétaire sur le réseau local, " +
		"section Médicaments intégrée.\r\n\r\n" +
		"Aucune donnée ne sort du cabinet : pas de cloud, pas d'abonnement. " +
		"Aucun droit administrateur n'est requis.\r\n\r\n" +
		"Cliquez sur Suivant pour choisir le dossier d'installation."
}

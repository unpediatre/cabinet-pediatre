package main

import (
	"strconv"
	"strings"
)

// Version livrée par cet installateur.
const appVersion = "1.4.0"

// variant est renseigné à la compilation (-ldflags -X main.variant=...).
var variant = "Windows 10/11"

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
	Dir     string // dossier d'installation existant ("" si aucune)
	Version string // version existante ("" si inconnue)
	Update  bool   // true si une installation existante a été détectée
}

// detectInstallation choisit le dossier proposé : celui de l'installation
// existante (registre, sinon ancien emplacement) pour une mise à jour,
// sinon le dossier par défaut pour une première installation.
func detectInstallation(regDir, regVersion, legacyDir, defaultDir string, exeExists func(dir string) bool) installation {
	if regDir != "" && exeExists(regDir) {
		return installation{Dir: regDir, Version: regVersion, Update: true}
	}
	if legacyDir != "" && exeExists(legacyDir) {
		return installation{Dir: legacyDir, Version: regVersion, Update: true}
	}
	return installation{Dir: defaultDir, Update: false}
}

// welcomeText est le texte de la première page de l'assistant.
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

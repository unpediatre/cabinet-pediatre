// Installeur Cabinet Pédiatrie Multiposte (Windows 10/11, 64 bits).
// Installe dans le dossier utilisateur (aucun droit administrateur requis),
// crée un raccourci sur le bureau et propose la règle de pare-feu.
package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed app.exe
var appExe []byte

func main() {
	fmt.Println("════════════════════════════════════════════════════")
	fmt.Println("  Cabinet Pédiatrie — version multiposte")
	fmt.Println("  Installation (Windows 10 ou 11 uniquement)")
	fmt.Println("════════════════════════════════════════════════════")
	base, err := os.UserHomeDir()
	if err != nil {
		base = os.Getenv("USERPROFILE")
	}
	dir := filepath.Join(base, "AppData", "Local", "CabinetPediatrie")
	if err := os.MkdirAll(dir, 0755); err != nil {
		fatal(err)
	}
	exe := filepath.Join(dir, "CabinetPediatrie.exe")
	if err := os.WriteFile(exe, appExe, 0755); err != nil {
		fatal(fmt.Errorf("écriture impossible (application déjà ouverte ? fermez-la puis réessayez) : %w", err))
	}
	fmt.Println("✓ Application installée dans", dir)

	// Raccourci bureau via PowerShell (COM WScript.Shell).
	desktop := filepath.Join(base, "Desktop")
	lnk := filepath.Join(desktop, "Cabinet Pédiatrie.lnk")
	ps := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.Description='Cabinet Pédiatrie multiposte';$s.Save()`,
		strings.ReplaceAll(lnk, "'", "''"), strings.ReplaceAll(exe, "'", "''"), strings.ReplaceAll(dir, "'", "''"))
	if err := exec.Command("powershell", "-NoProfile", "-Command", ps).Run(); err == nil {
		fmt.Println("✓ Raccourci « Cabinet Pédiatrie » créé sur le bureau")
	} else {
		fmt.Println("⚠ Raccourci non créé : lancez", exe)
	}

	// Règle de pare-feu (nécessaire seulement sur le poste du médecin,
	// pour que la secrétaire puisse se connecter). Demande l'élévation.
	fmt.Println()
	fmt.Println("Sur l'ordinateur du MÉDECIN, Windows doit autoriser les")
	fmt.Println("connexions du poste secrétaire (port 8765, réseau local).")
	fmt.Print("Ajouter la règle de pare-feu maintenant ? [o/N] ")
	reader := bufio.NewReader(os.Stdin)
	ans, _ := reader.ReadString('\n')
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(ans)), "o") {
		rule := fmt.Sprintf(`netsh advfirewall firewall add rule name="Cabinet Pediatrie multiposte" dir=in action=allow protocol=TCP localport=8765 profile=private`)
		cmd := exec.Command("powershell", "-NoProfile", "-Command",
			"Start-Process cmd -Verb RunAs -ArgumentList '/c "+rule+"'")
		if err := cmd.Run(); err == nil {
			fmt.Println("✓ Règle demandée (acceptez la fenêtre d'autorisation Windows si elle apparaît).")
		} else {
			fmt.Println("⚠ Règle non ajoutée. Au premier partage, Windows affichera")
			fmt.Println("  une fenêtre : cliquez « Autoriser l'accès » (réseaux privés).")
		}
	} else {
		fmt.Println("→ Au premier partage, Windows affichera une fenêtre :")
		fmt.Println("  cliquez « Autoriser l'accès » (réseaux privés uniquement).")
	}

	fmt.Println()
	fmt.Println("Installation terminée. Lancement de l'application…")
	fmt.Println("(L'application s'ouvre dans sa propre fenêtre. Sur le poste du médecin, laissez-la ouverte pour la secrétaire.)")
	exec.Command(exe).Start()
	fmt.Print("Appuyez sur Entrée pour fermer cet installeur.")
	reader.ReadString('\n')
}

func fatal(err error) {
	fmt.Println("❌", err)
	fmt.Print("Appuyez sur Entrée pour fermer.")
	bufio.NewReader(os.Stdin).ReadString('\n')
	os.Exit(1)
}

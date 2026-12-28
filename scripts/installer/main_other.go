//go:build !windows

package main

// Démo Linux/macOS de l'interface moderne (tests et captures) :
//   go run . -mode install|update|uninstall [-running] [-delay 450]
// Affiche l'URL locale à ouvrir (jeton inclus).

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	mode := flag.String("mode", "update", "install | update | uninstall")
	running := flag.Bool("running", false, "simuler l'application en cours d'exécution")
	delay := flag.Int("delay", 450, "pause simulée entre étapes (ms)")
	flag.Parse()

	root, err := os.MkdirTemp("", "cabinet-installer-demo-")
	if err != nil {
		panic(err)
	}
	os.Chdir(root)
	plat := &demoPlatform{
		root:    root,
		running: *running,
		delay:   time.Duration(*delay) * time.Millisecond,
	}
	uninstall := false
	switch *mode {
	case "update":
		plat.existing = "1.4.0"
	case "uninstall":
		plat.existing = "1.4.0"
		uninstall = true
	case "install":
	default:
		fmt.Fprintln(os.Stderr, "mode inconnu :", *mode)
		os.Exit(2)
	}
	eng := newEngine(plat)
	srv, err := newInstallerServer(eng, uninstall, true)
	if err != nil {
		panic(err)
	}
	srv.onQuit = func() { fmt.Println("QUIT"); os.Exit(0) }
	fmt.Println("URL", srv.URL())
	select {}
}

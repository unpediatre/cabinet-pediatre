//go:build !windows && !darwin

package main

// Hors Windows (tests) : pas de fenêtre propre, repli navigateur.
func openAppWindow(url, dataDir string) bool { return false }

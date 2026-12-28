package main

import "testing"

// Résolutions et mises à l'échelle courantes, zone de travail = écran
// moins barre des tâches (~48 px physiques).
func TestFitWindow(t *testing.T) {
	cases := []struct {
		name       string
		workW      int
		workH      int
		scale      float64
	}{
		{"1920x1080 100%", 1920, 1032, 1},
		{"1920x1080 125%", 1920, 1032, 1.25},
		{"1920x1080 150%", 1920, 1032, 1.5},
		{"1366x768 100%", 1366, 720, 1},
		{"1366x768 125%", 1366, 720, 1.25},
		{"1280x720 150%", 1280, 672, 1.5},
		{"1024x600 petit", 1024, 552, 1},
		{"2560x1440 125%", 2560, 1392, 1.25},
	}
	for _, c := range cases {
		work := winRect{X: 0, Y: 0, W: c.workW, H: c.workH}
		r := fitWindow(1280, 860, c.scale, work)
		if r.X < work.X || r.Y < work.Y || r.X+r.W > work.X+work.W || r.Y+r.H > work.Y+work.H {
			t.Errorf("%s : fenêtre %+v hors zone %+v", c.name, r, work)
		}
		if r.W <= 0 || r.H <= 0 {
			t.Errorf("%s : taille invalide %+v", c.name, r)
		}
		// Centrée à 1 px près.
		if dx := (work.W - r.W) / 2; r.X-dx > 1 || dx-r.X > 1 {
			t.Errorf("%s : non centrée horizontalement %+v", c.name, r)
		}
	}
	// Sur grand écran, la taille souhaitée logique est respectée.
	r := fitWindow(1280, 860, 1, winRect{W: 1920, H: 1032})
	if r.W != 1280 || r.H != 860 {
		t.Errorf("grand écran : attendu 1280x860, obtenu %dx%d", r.W, r.H)
	}
}

func TestClampRect(t *testing.T) {
	work := winRect{X: 0, Y: 0, W: 1366, H: 720}
	// Ancienne fenêtre plus grande que l'écran : ramenée dedans.
	r, ok := clampRect(winRect{X: -300, Y: -200, W: 1920, H: 1290}, work)
	if !ok || r.X < 0 || r.Y < 0 || r.X+r.W > work.W || r.Y+r.H > work.H {
		t.Errorf("clamp grande fenêtre : %+v ok=%v", r, ok)
	}
	// Position mémorisée valide : inchangée.
	r, ok = clampRect(winRect{X: 100, Y: 50, W: 1100, H: 650}, work)
	if !ok || r != (winRect{X: 100, Y: 50, W: 1100, H: 650}) {
		t.Errorf("clamp valide : %+v ok=%v", r, ok)
	}
	// Trop petite ou absurde : rejetée.
	if _, ok = clampRect(winRect{X: 0, Y: 0, W: 100, H: 100}, work); ok {
		t.Error("clamp trop petite acceptée")
	}
}

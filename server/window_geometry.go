package main

// Géométrie de fenêtre sûre : la fenêtre ne doit jamais dépasser la zone
// de travail visible (écran moins barre des tâches), sinon les boutons
// réduire/agrandir/fermer sortent de l'écran. Toutes les valeurs sont en
// pixels physiques de la zone de travail, après déclaration DPI.

type winRect struct {
	X, Y, W, H int
}

// fitWindow centre une fenêtre de taille souhaitée (desW x desH, en pixels
// logiques à 96 dpi) dans la zone de travail work, en la réduisant si
// besoin pour tenir dans 94 % de la zone, avec une taille minimale
// raisonnable qui ne dépasse elle-même jamais la zone.
func fitWindow(desW, desH int, scale float64, work winRect) winRect {
	if scale <= 0 {
		scale = 1
	}
	w := int(float64(desW) * scale)
	h := int(float64(desH) * scale)
	maxW := work.W * 94 / 100
	maxH := work.H * 94 / 100
	if w > maxW {
		w = maxW
	}
	if h > maxH {
		h = maxH
	}
	minW := int(900 * scale)
	minH := int(600 * scale)
	if minW > work.W {
		minW = work.W
	}
	if minH > work.H {
		minH = work.H
	}
	if w < minW {
		w = minW
	}
	if h < minH {
		h = minH
	}
	if w > work.W {
		w = work.W
	}
	if h > work.H {
		h = work.H
	}
	return winRect{
		X: work.X + (work.W-w)/2,
		Y: work.Y + (work.H-h)/2,
		W: w, H: h,
	}
}

// clampRect ramène un rectangle mémorisé dans la zone de travail actuelle :
// taille plafonnée à la zone, position ajustée pour que la barre de titre
// et les boutons restent entièrement visibles. Retourne false si le
// rectangle est inutilisable (trop petit, écran disparu).
func clampRect(r winRect, work winRect) (winRect, bool) {
	if r.W < 640 || r.H < 480 {
		return winRect{}, false
	}
	if r.W > work.W {
		r.W = work.W
	}
	if r.H > work.H {
		r.H = work.H
	}
	if r.X < work.X {
		r.X = work.X
	}
	if r.Y < work.Y {
		r.Y = work.Y
	}
	if r.X+r.W > work.X+work.W {
		r.X = work.X + work.W - r.W
	}
	if r.Y+r.H > work.Y+work.H {
		r.Y = work.Y + work.H - r.H
	}
	// Intersection minimale avec la zone : sinon l'écran a changé.
	if r.X+r.W <= work.X || r.Y+r.H <= work.Y || r.X >= work.X+work.W || r.Y >= work.Y+work.H {
		return winRect{}, false
	}
	return r, true
}

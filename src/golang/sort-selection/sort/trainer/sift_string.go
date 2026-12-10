package sort_trainer

import "poke-repertoire/src/golang/structures"

// Sift fait descendre a[i] à sa place dans le tas a[:n]
func SiftString(a []structures.Dresseur, i int, n int) {
	for {
		enfant := 2*i + 1 //enfant de gauche
		if enfant >= n {
			return
		}
		//Choisir le plus grand des deux enfants
		droit := enfant + 1
		if droit < n && a[droit].Nom > a[enfant].Nom {
			enfant = droit
		}
		if a[i].Nom >= a[enfant].Nom {
			return
		}
		a[i], a[enfant] = a[enfant], a[i]
		i = enfant
	}
}

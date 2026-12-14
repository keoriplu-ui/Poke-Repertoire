package sort_trainer

import "poke-repertoire/src/golang/structures"

// Sift fait descendre a[i] à sa place dans le tas a[:n]
func Sift(a []structures.Dresseur, i int, n int) {
	for {
		enfant := 2*i + 1 //enfant de gauche
		if enfant >= n {
			return
		}
		//Choisir le plus grand des deux enfants
		droit := enfant + 1
		if droit < n && a[droit].IndexComparison > a[enfant].IndexComparison {
			enfant = droit
		}
		if a[i].IndexComparison >= a[enfant].IndexComparison {
			return
		}
		a[i], a[enfant] = a[enfant], a[i]
		i = enfant
	}
}

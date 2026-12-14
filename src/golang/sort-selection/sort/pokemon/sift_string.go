package sort_pokemon

import "poke-repertoire/src/golang/structures"

// SiftString fait descendre a[i] à sa place dans le tas a[:n] pour les chaînes de caractères
func SiftString(a []structures.Pokemon, i int, n int) {
	for {
		enfant := 2*i + 1 //enfant de gauche
		if enfant >= n {
			return
		}
		//Choisir le plus grand des deux enfants
		droit := enfant + 1
		if droit < n && a[droit].Name > a[enfant].Name {
			enfant = droit
		}
		if a[i].Name >= a[enfant].Name {
			return
		}
		a[i], a[enfant] = a[enfant], a[i]
		i = enfant
	}
}

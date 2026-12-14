package sort_trainer

import (
	"poke-repertoire/src/golang/structures"
	"slices"
)

// Alphabet tri les dresseurs dans l'ordre alphabétique avec un tri par tas
func Alphabet(a []structures.Trainers, order string) {
	//Trie la tranche en place par ordre croissant
	n := len(a)
	// 1. Construire un tas max, en partant du dernier nœud ayant un enfant
	for i := n/2 - 1; i >= 0; i-- {
		SiftString(a, i, n)
	}
	// 2. Placer le maximum à la fin, puis réparer le tas restant.
	for end := n - 1; end > 0; end-- {
		a[0], a[end] = a[end], a[0]
		SiftString(a, 0, end)
	}
	//retourner la liste si order est "decroissant"
	if order == "Decroissant" {
		slices.Reverse(a)
	}
}

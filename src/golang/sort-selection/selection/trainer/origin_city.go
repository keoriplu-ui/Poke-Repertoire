package trainer

import "poke-repertoire/src/golang/structures"

func OriginCity(trainers []structures.Dresseur, city string) []structures.Dresseur {
	new := []structures.Dresseur{}
	for _, trainer := range trainers {
		if city == trainer.Ville_d_origine {
			new = append(new, trainer)
		}
	}
	return new
}
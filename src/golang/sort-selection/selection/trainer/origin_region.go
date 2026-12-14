package trainer

import "poke-repertoire/src/golang/structures"

//OriginRegion renvoie une liste de dresseurs ne contenant que la région sélectionnée
func OriginRegion(trainers []structures.Trainers, region string) []structures.Trainers {
	new := []structures.Trainers{}
	for _, trainer := range trainers {
		if region == trainer.Origin_region {
			new = append(new, trainer)
		}
	}
	return new
}

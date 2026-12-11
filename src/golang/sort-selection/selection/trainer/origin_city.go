package trainer

import "poke-repertoire/src/golang/structures"

func OriginCity(trainers []structures.Trainers, city string) []structures.Trainers {
	new := []structures.Trainers{}
	for _, trainer := range trainers {
		if city == trainer.Origin_city {
			new = append(new, trainer)
		}
	}
	return new
}

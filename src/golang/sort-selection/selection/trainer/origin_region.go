package trainer

import "poke-repertoire/src/golang/structures"

func OriginRegion(trainers []structures.Trainers, region string) []structures.Trainers {
	new := []structures.Trainers{}
	for _, trainer := range trainers {
		if region == trainer.Origin_region {
			new = append(new, trainer)
		}
	}
	return new
}

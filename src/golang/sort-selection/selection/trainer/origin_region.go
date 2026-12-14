package trainer

import "poke-repertoire/src/golang/structures"

func OriginRegion(trainers []structures.Dresseur, region string) []structures.Dresseur {
	new := []structures.Dresseur{}
	for _, trainer := range trainers {
		if region == trainer.Region_d_origine {
			new = append(new, trainer)
		}
	}
	return new
}
package trainer

import (
	"poke-repertoire/src/golang/structures"
	"strings"
)

func Name(trainers []structures.Dresseur, name string) []structures.Dresseur {
	new := []structures.Dresseur{}
	for _, trainer := range trainers {
		if strings.EqualFold(name, trainer.Nom) {
			new = append(new, trainer)
		}
	}
	return new
}
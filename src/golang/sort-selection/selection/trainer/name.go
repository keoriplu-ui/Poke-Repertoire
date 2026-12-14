package trainer

import (
	"poke-repertoire/src/golang/structures"
	"strings"
)

//Name renvoie une liste de dresseurs ne contenant que le nom sélectionné
func Name(trainers []structures.Trainers, name string) []structures.Trainers {
	new := []structures.Trainers{}
	for _, trainer := range trainers {
		if strings.EqualFold(name, trainer.Name) {
			new = append(new, trainer)
		}
	}
	return new
}

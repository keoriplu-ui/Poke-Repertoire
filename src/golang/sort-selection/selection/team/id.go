package equipe

import (
	"poke-repertoire/src/golang/structures"
	"strconv"
)

//SelectionId renvoie une liste d'équipes ne contenant que l'Id sélectionnée
func SelectionId(id string, e []structures.Teams) ([]structures.Teams, string) {
	id_nombre, err := strconv.Atoi(id)
	if err != nil {
		return e, err.Error()
	}
	for _, equipe := range e {
		if equipe.Id == id_nombre {
			return []structures.Teams{equipe}, ""
		}
	}
	return e, "Aucune des équipes ne possède cet id"
}

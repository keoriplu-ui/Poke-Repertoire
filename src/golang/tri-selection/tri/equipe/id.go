package equipe

import (
	"poke-repertoire/src/golang/structures"
	"strconv"
)
func estNombre(s string) bool {
	for _, car := range s {
		if car < '0' || car > '9' {
			return false
		}
	}
	return true
}

func Selection_Id(id string, e []structures.Equipe) ([]structures.Equipe, string) {
	id_nombre, err := strconv.Atoi(id)
	if err != nil {
		return e, err.Error()
	}
	for _, equipe := range e {
		if equipe.Id == id_nombre {
			return []structures.Equipe{equipe}, ""
		}
	}
	return e, "Aucune des équipes ne possède cet id"
}

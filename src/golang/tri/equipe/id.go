package equipe

import (
	"poke-repertoire/src/golang/structure_donnee"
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

func Selection_Id(id string, e []structure_donnee.Equipe) ([]structure_donnee.Equipe, string) {
	id_nombre, err := strconv.Atoi(id)
	if err != nil {
		return e, err.Error()
	}
	for _, equipe := range e {
		if equipe.Id == id_nombre {
			return []structure_donnee.Equipe{equipe}, ""
		}
	}
	return e, "Aucune des équipes ne possède cet id"
}

package equipe

import (
	"fmt"
	"poke-repertoire/src/golang/recuperation/recuperation_equipe/recuperation_separe"
	"poke-repertoire/src/golang/structure_donnee"
)

func RecuperationEquipe() ([]structure_donnee.Equipe, string) {
	equipes, err := Get_team_link()
	if err != "" {
		fmt.Println(err)
		return []structure_donnee.Equipe{}, err
	}
	equipes, err = Get_teams(equipes)
	if err != "" {
		fmt.Println(err)
		return []structure_donnee.Equipe{}, err
	}
	return equipes, ""
}

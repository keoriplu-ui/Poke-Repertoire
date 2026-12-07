package equipe

import (
	"fmt"
	"poke-repertoire/src/golang/structures"
)

func Get_team() ([]structures.Equipe, string) {
	equipes, err := Get_team_link()
	if err != "" {
		fmt.Println(err)
		return []structures.Equipe{}, err
	}
	equipes, err = Get_teams(equipes)
	if err != "" {
		fmt.Println(err)
		return []structures.Equipe{}, err
	}
	return equipes, ""
}

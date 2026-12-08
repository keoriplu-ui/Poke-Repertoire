package equipe

import (
	"fmt"
	"poke-repertoire/src/golang/structures"
)

func Get_team() ([]structures.Teams, string) {
	equipes, err := Get_team_link()
	if err != "" {
		fmt.Println(err)
		return []structures.Teams{}, err
	}
	equipes, err = Get_teams(equipes)
	if err != "" {
		fmt.Println(err)
		return []structures.Teams{}, err
	}
	return equipes, ""
}

package get_team

import (
	"fmt"
	"poke-repertoire/src/golang/structures"
)

func AllTeam() ([]structures.Teams, string) {
	equipes, err := GetTeamLink()
	if err != "" {
		fmt.Println(err)
		return []structures.Teams{}, err
	}
	equipes, err = GetTeamPoke(equipes)
	if err != "" {
		fmt.Println(err)
		return []structures.Teams{}, err
	}
	return equipes, ""
}

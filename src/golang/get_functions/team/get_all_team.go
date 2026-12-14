package get_team

import (
	"fmt"
	"poke-repertoire/src/golang/structures"
)
//AllTeam permet de récupérer toutes les équipes de l'API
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

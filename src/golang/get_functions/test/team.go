package test_recuperation

import (
	"fmt"
	get_team "poke-repertoire/src/golang/get_functions/team"
)

//Test_get_teams affiche le résultat de la récupération de toutes les équipes
func Test_get_teams() {
	equipes, err := get_team.AllTeam()
	if err != "" {
		fmt.Println(err)
		fmt.Println("a")
		return
	}
	for _, team := range equipes {
		fmt.Println(team.Team_Pokemon)
	}
}

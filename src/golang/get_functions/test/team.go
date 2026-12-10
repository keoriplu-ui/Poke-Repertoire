package test_recuperation

import (
	"fmt"
	"poke-repertoire/src/golang/get_functions/team"
)

func Test_get_teams() {
	equipes, err := team.Get_team_link()
	if err != "" {
		fmt.Println(err)
		fmt.Println("a")
		return
	}
	for _, team := range equipes {
		fmt.Println(team.Team_Pokemon)
	}
}

package test_recuperation

import (
	"fmt"
	equipe "poke-repertoire/src/golang/get_functions/team"
)

func Test_get_teams() {
	equipes, err := equipe.Get_team_link()
	if err != "" {
		fmt.Println(err)
		fmt.Println("a")
		return
	}
	for _, equipe := range equipes {
		fmt.Println(equipe.Equipe_pokemon)
	}
}

package test_recuperation

import (
	"fmt"
	"poke-repertoire/src/golang/recuperation/equipe"
)

func TestRecuperationEquipe() {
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

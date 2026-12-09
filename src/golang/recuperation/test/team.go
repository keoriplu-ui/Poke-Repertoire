package test_recuperation

import (
	"fmt"
	"poke-repertoire/src/golang/recuperation/team"
)

func TestRecuperationEquipe() {
	equipes, err := equipe.Get_team()
	if err != "" {
		fmt.Println(err)
		fmt.Println("a")
		return
	}
	for _, equipe := range equipes {
		fmt.Println(equipe.Equipe_pokemon)
	}
}

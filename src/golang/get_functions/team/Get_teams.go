package team

import (
	"fmt"
	"poke-repertoire/src/golang/structures"
)

func Get_teams(equipes []structures.Teams) ([]structures.Teams, string) {

	for index, equipe := range equipes {
		ajout_pokemons := []structures.Pokemon{}
		for _, lien := range equipe.Team_link {
			pokemon, err := Get_pokemons_for_team(lien)
			if err != "" {
				fmt.Println(err)
				continue
			}
			ajout_pokemons = append(ajout_pokemons, pokemon)
		}
		equipes[index].Team_Pokemon = append(equipes[index].Team_Pokemon, ajout_pokemons...)
	}
	return equipes, ""
}

package equipe

import (
	"fmt"
	"poke-repertoire/src/golang/structures"
)

func Get_teams(equipes []structures.Teams) ([]structures.Teams, string) {

	for index, equipe := range equipes {
		ajout_pokemons := []structures.Pokemon{}
		for _, lien := range equipe.Equipe_lien {
			pokemon, err := Get_pokemons_for_team(lien)
			if err != "" {
				fmt.Println(err)
				continue
			}
			ajout_pokemons = append(ajout_pokemons, pokemon)
		}
		equipes[index].Equipe_pokemon = append(equipes[index].Equipe_pokemon, ajout_pokemons...)
	}
	return equipes, ""
}

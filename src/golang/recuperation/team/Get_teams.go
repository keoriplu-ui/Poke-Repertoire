package equipe

import (
	"fmt"
	"poke-repertoire/src/golang/structures"
)

func Get_teams(equipes []structures.Equipe) ([]structures.Equipe, string) {

	for index, equipe := range equipes {
		ajout_pokemons := []structures.Pokemon{}
		for _, lien := range equipe.Equipe_lien {
			pokemon, err := Get_pokemons(lien)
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

package equipe

import (
	"fmt"
	"poke-repertoire/src/golang/structure_donnee"
)

func Get_teams(equipes []structure_donnee.Equipe) ([]structure_donnee.Equipe, string) {

	for index, equipe := range equipes {
		ajout_pokemons := []structure_donnee.Pokemon{}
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

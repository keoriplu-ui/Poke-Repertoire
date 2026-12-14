package get_team

import (
	"fmt"
	"poke-repertoire/src/golang/get_functions/pokemon"
	"poke-repertoire/src/golang/structures"
)

//GetTeamPoke récupère les pokémons à partir de leur liens pour chaques équipes
func GetTeamPoke(equipes []structures.Teams) ([]structures.Teams, string) {

	for index, equipe := range equipes {
		ajout_pokemons := []structures.Pokemon{}
		for _, lien := range equipe.Team_link {
			pokemon, err := get_pokemons.Get_pokemon(lien)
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

package selection_pokemon

import (
	"poke-repertoire/src/golang/structures"
	"strings"
)

// Name renvoie une liste de pokémons ne contenant que le nom sélectionné
func Name(pokemons []structures.Pokemon, name string) []structures.Pokemon {
	if name == "" {
		return pokemons
	}
	new := []structures.Pokemon{}
	for _, pokemon := range pokemons {
		if strings.EqualFold(name, pokemon.Name) {
			new = append(new, pokemon)
		}
	}
	return new
}

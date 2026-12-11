package pokemon

import (
	"poke-repertoire/src/golang/structures"
	"strings"
)

func Name(pokemons []structures.Pokemon, name string) []structures.Pokemon {
	new := []structures.Pokemon{}
	for _, pokemon := range pokemons {
		if strings.EqualFold(name, pokemon.Name) {
			new = append(new, pokemon)
		}
	}
	return new
}

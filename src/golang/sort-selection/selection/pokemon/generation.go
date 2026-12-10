package pokemon

import "poke-repertoire/src/golang/structures"

func Generation(pokemons []structures.Pokemon, gen int) []structures.Pokemon {
	new := []structures.Pokemon{}
	for _, pokemon := range pokemons {
		if gen == pokemon.Generation {
			new = append(new, pokemon)
		}
	}
	return new
}

package selection_pokemon

import "poke-repertoire/src/golang/structures"

//Generation renvoie une liste de pokémons ne contenant que la génération sélectionnée
func Generation(pokemons []structures.Pokemon, gen int) []structures.Pokemon {
	if gen == 0 {
		return pokemons
	}
	new := []structures.Pokemon{}
	for _, pokemon := range pokemons {
		if gen == pokemon.Generation {
			new = append(new, pokemon)
		}
	}
	return new
}

package pokemon

import "poke-repertoire/src/golang/structures"

func SpeAttack(pokemons []structures.Pokemon, attack string) []structures.Pokemon {
	new := []structures.Pokemon{}
	for _, pokemon := range pokemons {
		if attack == pokemon.Attaque_signature {
			new = append(new, pokemon)
		}
	}
	return new
}

package selection_pokemon

import "poke-repertoire/src/golang/structures"

//SpeAttack renvoie une liste de pokémons ne contenant que l'attaque signature sélectionnée
func SpeAttack(pokemons []structures.Pokemon, attack string) []structures.Pokemon {
	if attack == "" {
		return pokemons
	}
	new := []structures.Pokemon{}
	for _, pokemon := range pokemons {
		if attack == pokemon.Signature_attack {
			new = append(new, pokemon)
		}
	}
	return new
}

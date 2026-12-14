package pokemon

import "poke-repertoire/src/golang/structures"

//Type renvoie une liste de pokemons ne contenant que le ou les types sélectionnées
func Type(pokemons []structures.Pokemon, type1 string, type2 string) []structures.Pokemon {
	new := []structures.Pokemon{}
	for _, pokemon := range pokemons {
		if type2 == "" {
			if type1 == pokemon.First_type || type1 == pokemon.Second_type {
				new = append(new, pokemon)
			}
		} else {
			if type1 == pokemon.First_type && type2 == pokemon.Second_type || type2 == pokemon.First_type && type1 == pokemon.Second_type {
				new = append(new, pokemon)
			}
		}
	}
	return new
}

package all_changes

import (
	selection_pokemon "poke-repertoire/src/golang/sort-selection/selection/pokemon"
	sort_pokemon "poke-repertoire/src/golang/sort-selection/sort/pokemon"
	"poke-repertoire/src/golang/structures"
	"poke-repertoire/src/golang/structures/data"
)

func AllChangePokemon(po []structures.Pokemon, data data.DataPoke) []structures.Pokemon {
	//Génération
	new := selection_pokemon.Generation(po, data.Generation)
	//Nom
	new = selection_pokemon.Name(new, data.Name)
	//Signature attack
	new = selection_pokemon.SpeAttack(new, data.Attack)
	//Type
	new = selection_pokemon.Type(new, data.Type1, data.Type2)
	switch {
	case data.Organisation == "Id":
		sort_pokemon.Id(new, data.Ascending)
	case data.Organisation == "Alphabet":
		sort_pokemon.Alphabet(new, data.Ascending)
	}
	return new
}

package get_pokemons

import (
	"encoding/json"
	"fmt"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"time"
)

//Get_pokemons permet de récupérer tous les pokémons de l'API
func Get_pokemons() ([]structures.Pokemon, string) {
	client := http.Client{Timeout: 100 * time.Second}
	reponse, err := client.Get("https://poke-repertoire.vercel.app/api/pokemons")
	if err != nil {
		fmt.Println(err)
		return []structures.Pokemon{}, err.Error()
	}
	if reponse.StatusCode != 200 {
		fmt.Println(err)
		reponse.Body.Close()
		return []structures.Pokemon{}, reponse.Status
	}
	var pokemons []structures.Pokemon
	err = json.NewDecoder(reponse.Body).Decode(&pokemons)
	reponse.Body.Close()
	if err != nil {
		fmt.Println(err)
		return []structures.Pokemon{}, err.Error()
	}
	return pokemons, ""
}

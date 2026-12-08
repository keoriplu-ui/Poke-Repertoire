package recuperation_pokemon

import (
	"encoding/json"
	"fmt"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"time"
)

func Recuperation_pokemon() ([]structures.Pokemon, string) {
	client := http.Client{Timeout: 60 * time.Second}
	reponse, err := client.Get("https://https//poke-repertoire.vercel.app/api/pokemon/")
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

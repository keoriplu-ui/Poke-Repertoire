package equipe

import (
	"encoding/json"
	"fmt"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"time"
)

func Get_pokemons_for_team(lien string) (structures.Pokemon, string) {
	client := http.Client{Timeout: 60 * time.Second}
	reponse, err := client.Get(lien)
	if err != nil {
		fmt.Println(err)
		return structures.Pokemon{}, err.Error()
	}
	if reponse.StatusCode != 200 {
		fmt.Println(err)
		reponse.Body.Close()
		return structures.Pokemon{}, reponse.Status
	}
	var pokemons []structures.Pokemon
	err = json.NewDecoder(reponse.Body).Decode(&pokemons)
	reponse.Body.Close()
	if err != nil {
		fmt.Println(err)
		return structures.Pokemon{}, err.Error()
	}
	return pokemons[0], ""
}

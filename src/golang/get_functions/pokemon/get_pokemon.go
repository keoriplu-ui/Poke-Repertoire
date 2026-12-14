package get_pokemons

import (
    "encoding/json"
    "fmt"
    "net/http"
    "poke-repertoire/src/golang/structures"
    "time"
)
//Get_pokemon récupére un seul pokémon à l'aide d'un lien
func Get_pokemon(lien string) (structures.Pokemon, string) {
    client := http.Client{Timeout: 30 * time.Second}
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
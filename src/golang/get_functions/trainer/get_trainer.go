package get_trainer

import (
    "encoding/json"
    "fmt"
    "net/http"
    get_pokemons "poke-repertoire/src/golang/get_functions/pokemon"
    "poke-repertoire/src/golang/structures"
    "time"
)

//Get_trainers récupère tous les dresseurs de l'API
func Get_trainers() ([]structures.Trainers, string) {
    client := http.Client{Timeout: 100 * time.Second}
    reponse, err := client.Get("https://poke-repertoire.vercel.app/api/trainers")
    if err != nil {
        fmt.Println(err)
        return []structures.Trainers{}, err.Error()
    }
    if reponse.StatusCode != 200 {
        fmt.Println(err)
        reponse.Body.Close()
        return []structures.Trainers{}, reponse.Status
    }
    var dresseurs []structures.Trainers
    err = json.NewDecoder(reponse.Body).Decode(&dresseurs)
    reponse.Body.Close()
    if err != nil {
        fmt.Println(err)
        return []structures.Trainers{}, err.Error()
    }
    for i := 0; i < len(dresseurs); i++ {
        best_buddy, err := get_pokemons.Get_pokemon(dresseurs[i].Best_buddy_link)
        if err != "" {
            fmt.Println(err)
            return []structures.Trainers{}, err
        }
        dresseurs[i].Best_buddy = best_buddy
        id := len(dresseurs[i].Team) - 1
        for rune(dresseurs[i].Team[id]) != '/' {
            id--
        }
        dresseurs[i].Team = dresseurs[i].Team[id+1:]
    }
    return dresseurs, ""
}
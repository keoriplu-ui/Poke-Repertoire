package recuperation_dresseur

import (
	"encoding/json"
	"fmt"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"time"
)

func Recuperation_Dresseur() ([]structures.Dresseur, string) {
	client := http.Client{Timeout: 60 * time.Second}
	reponse, err := client.Get("https://poke-repertoire.vercel.app/api/trainers")
	if err != nil {
		fmt.Println(err)
		return []structures.Dresseur{}, err.Error()
	}
	if reponse.StatusCode != 200 {
		fmt.Println(err)
		reponse.Body.Close()
		return []structures.Dresseur{}, reponse.Status
	}
	var dresseurs []structures.Dresseur
	err = json.NewDecoder(reponse.Body).Decode(&dresseurs)
	reponse.Body.Close()
	if err != nil {
		fmt.Println(err)
		return []structures.Dresseur{}, err.Error()
	}
	return dresseurs, ""
}

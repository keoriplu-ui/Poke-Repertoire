package recuperation_dresseur

import (
	"encoding/json"
	"fmt"
	"net/http"
	"poke-repertoire/src/golang/structure_donnee"
	"time"
)

func Recuperation_Dresseur() ([]structure_donnee.Dresseur, string) {
	client := http.Client{Timeout: 60 * time.Second}
	reponse, err := client.Get("https://poke-repertoire.vercel.app/api/trainers")
	if err != nil {
		fmt.Println(err)
		return []structure_donnee.Dresseur{}, err.Error()
	}
	if reponse.StatusCode != 200 {
		fmt.Println(err)
		reponse.Body.Close()
		return []structure_donnee.Dresseur{}, reponse.Status
	}
	var dresseurs []structure_donnee.Dresseur
	err = json.NewDecoder(reponse.Body).Decode(&dresseurs)
	reponse.Body.Close()
	if err != nil {
		fmt.Println(err)
		return []structure_donnee.Dresseur{}, err.Error()
	}
	return dresseurs, ""
}

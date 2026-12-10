package get_trainer

import (
	"encoding/json"
	"fmt"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"time"
)

func Get_trainers() ([]structures.Trainers, string) {
	client := http.Client{Timeout: 60 * time.Second}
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
	return dresseurs, ""
}

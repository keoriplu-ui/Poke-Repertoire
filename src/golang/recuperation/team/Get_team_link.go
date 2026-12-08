package equipe

import (
	"encoding/json"
	"fmt"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"time"
)

func Get_team_link() ([]structures.Equipe, string) {
	client := http.Client{Timeout: 60 * time.Second}
	reponse, err := client.Get("https://poke-repertoire.vercel.app/api/teams")
	if err != nil {
		fmt.Println(err)
		return []structures.Equipe{}, err.Error()
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != 200 {
		fmt.Println(err)
		return []structures.Equipe{}, reponse.Status
	}
	var equipes []structures.Equipe
	err = json.NewDecoder(reponse.Body).Decode(&equipes)
	if err != nil {
		fmt.Println(err)
		return []structures.Equipe{}, err.Error()
	}
	return equipes, ""
}

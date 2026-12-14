package get_team

import (
	"encoding/json"
	"fmt"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"time"
)

func GetTeamLink() ([]structures.Teams, string) {
	client := http.Client{Timeout: 100 * time.Second}
	reponse, err := client.Get("https://poke-repertoire.vercel.app/api/teams")
	if err != nil {
		fmt.Println(err)
		return []structures.Teams{}, err.Error()
	}
	defer reponse.Body.Close()

	if reponse.StatusCode != 200 {
		fmt.Println(err)
		return []structures.Teams{}, reponse.Status
	}
	var equipes []structures.Teams
	err = json.NewDecoder(reponse.Body).Decode(&equipes)
	if err != nil {
		fmt.Println(err)
		return []structures.Teams{}, err.Error()
	}
	return equipes, ""
}

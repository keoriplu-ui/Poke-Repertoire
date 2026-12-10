package handlers

import (
	"log"
	"net/http"
	"poke-repertoire/src/golang/get_functions/team"
	"text/template"
)

func Teams(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./src/html-css/teams.html")
	if err != nil {
		log.Println("Erreur template :", err)
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}
	teams, erreur := team.Team()
	if erreur != "" {
		log.Println(erreur)
		http.Error(w, "Erreur lors de la récupération des équipes", http.StatusInternalServerError)
		return
	}

	err = t.Execute(w, teams)
	if err != nil {
		log.Println("Erreur execution :", err)
	}
}

package handlers

import (
	"log"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"text/template"
)

//Teams affiche toutes les équipes du Poke-Répertoire
func Teams(te []structures.Teams, e string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		t, err := template.ParseFiles(
			"./src/html-css/teams.html",
			"./src/html-css/pokemon.html")
		if err != nil {
			log.Println("Erreur template :", err)
			http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
			return
		}
		if e != "" {
			log.Println(e)
			http.Error(w, "Erreur lors de la récupération des équipes", http.StatusInternalServerError)
			return
		}

		err = t.Execute(w, te)
		if err != nil {
			log.Println("Erreur execution :", err)
		}
	}
}

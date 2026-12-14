package handlers

import (
	"log"
	"net/http"
	"text/template"
)

//Home affiche la page d'accueil du Poke-Répertoire
func Home(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./src/html-css/index.html")
	if err != nil {
		log.Println("Erreur template :", err)
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}

	err = t.Execute(w, nil)
	if err != nil {
		log.Println("Erreur execution :", err)
	}
}

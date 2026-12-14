package handlers

import (
	"log"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"text/template"
)

//Trainers affiche tous les dresseurs du Poke-Répertoire
func Trainers(tr []structures.Trainers, e string) func(response_writer http.ResponseWriter, request *http.Request) {
	return func(response_writer http.ResponseWriter, request *http.Request) {
		template, err := template.ParseFiles(
			"./src/html-css/trainers.html",
			"./src/html-css/pokemon.html")
		if err != nil {
			log.Println("Erreur template :", err)
			http.Error(response_writer, "Erreur lors du chargement de la page", http.StatusInternalServerError)
			return
		}
		if e != "" {
			log.Println(e)
			http.Error(response_writer, "Erreur lors de la récupération des dresseurs", http.StatusInternalServerError)
			return
		}

		err = template.Execute(response_writer, tr)
		if err != nil {
			log.Println("Erreur execution :", err)
		}
	}
}

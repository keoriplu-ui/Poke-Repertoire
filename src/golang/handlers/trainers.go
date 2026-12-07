package handlers

import (
	"log"
	"net/http"
	dresseur "poke-repertoire/src/golang/recuperation/dresseur"
	"text/template"
)

func Trainers(response_writer http.ResponseWriter, request *http.Request) {
	template, err := template.ParseFiles("./src/html-css/dresseurs.html")
	if err != nil {
		log.Println("Erreur template :", err)
		http.Error(response_writer, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}
	trainers, erreur := dresseur.Recuperation_Dresseur()
	if erreur != "" {
		log.Println(erreur)
		http.Error(response_writer, "Erreur lors de la récupération des dresseurs", http.StatusInternalServerError)
	}

	err = template.Execute(response_writer, trainers)
	if err != nil {
		log.Println("Erreur execution :", err)
	}
}

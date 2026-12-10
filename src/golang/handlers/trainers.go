package handlers

import (
	"log"
	"net/http"
	"poke-repertoire/src/golang/get_functions/trainer"
	"text/template"
)

func Trainers(response_writer http.ResponseWriter, request *http.Request) {
	template, err := template.ParseFiles("./src/html-css/trainers.html")
	if err != nil {
		log.Println("Erreur template :", err)
		http.Error(response_writer, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}
	trainers, erreur := get_trainer.Get_trainers()
	if erreur != "" {
		log.Println(erreur)
		http.Error(response_writer, "Erreur lors de la récupération des dresseurs", http.StatusInternalServerError)
		return
	}
	
	err = template.Execute(response_writer, trainers)
	if err != nil {
		log.Println("Erreur execution :", err)
	}
}

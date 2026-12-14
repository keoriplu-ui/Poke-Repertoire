package handlers

import (
	"log"
	"net/http"
	"poke-repertoire/src/golang/structures"
	"text/template"
)

//Pokemons affiche la page avec tous les pokémons du Poke-Répertoire
func Pokemons(po []structures.Pokemon, e string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		t, err := template.ParseFiles(
			"./src/html-css/pokemons.html",
			"./src/html-css/pokemon.html")
		if err != nil {
			log.Println("Erreur template :", err)
			http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
			return
		}
		if e != "" {
			log.Println(e)
			http.Error(w, "Erreur lors de la récupération des pokémons", http.StatusInternalServerError)
			return
		}

		err = t.Execute(w, po)
		if err != nil {
			log.Println("Erreur execution :", err)
		}
	}
}

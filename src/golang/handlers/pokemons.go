package handlers

import (
	"log"
	"net/http"
	recuperation_pokemon "poke-repertoire/src/golang/get_functions/pokemon"
	"text/template"
)

func Pokemons(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./src/html-css/pokemons.html")
	if err != nil {
		log.Println("Erreur template :", err)
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}
	Pokemons, erreur := recuperation_pokemon.Get_pokemons()
	if erreur != "" {
		log.Println(erreur)
		http.Error(w, "Erreur lors de la récupération des équipes", http.StatusInternalServerError)
	}

	err = t.Execute(w, Pokemons)
	if err != nil {
		log.Println("Erreur execution :", err)
	}
}

package handlers

import (
	"log"
	"net/http"
	"poke-repertoire/src/golang/sort-selection/all_changes"
	"poke-repertoire/src/golang/structures"
	"poke-repertoire/src/golang/structures/data"
	"strconv"
	"text/template"
)

// Pokemons affiche la page avec tous les pokémons du Poke-Répertoire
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
		nom := r.FormValue("nom")
		gen, err := strconv.Atoi(r.FormValue("generation"))
		if err != nil {
			http.Error(w, "Âge invalide", http.StatusBadRequest)
			return
		}
		attack := r.FormValue("attaque_spe")
		type1 := r.FormValue("type1")
		type2 := r.FormValue("type2")
		organisation := r.FormValue("organisation")
		ascending := r.FormValue("ordre")

		data := data.DataPoke{
			Name:         nom,
			Generation:   gen,
			Attack:       attack,
			Type1:        type1,
			Type2:        type2,
			Organisation: organisation,
			Ascending:    ascending,
		}

		po_tri := all_changes.AllChangePokemon(po, data)

		if e != "" {
			log.Println(e)
			http.Error(w, "Erreur lors de la récupération des pokémons", http.StatusInternalServerError)
			return
		}

		err = t.Execute(w, []any{data , po_tri})
		if err != nil {
			log.Println("Erreur execution :", err)
		}
	}
}

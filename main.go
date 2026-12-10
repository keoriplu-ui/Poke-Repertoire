package main

import (
	"fmt"
	"log"
	"net/http"
	"poke-repertoire/src/golang/handlers"
)

func main() {
	//Créer des variables avec tous les dresseurs, pokemons et équipes ici
	fmt.Println("Serveur lancé : http://localhost:8080")

	// Gestion des fichiers CSS et HTML statiques
	http.Handle("/html-css/", http.StripPrefix("/html-css/", http.FileServer(http.Dir("./src/html-css"))))

	// Gestion des images
	http.Handle("/pictures/", http.StripPrefix("/pictures/", http.FileServer(http.Dir("./src/pictures"))))

	// Page d'accueil
	http.HandleFunc("/", handlers.Home)

	//Page des équipes
	http.HandleFunc("/teams", handlers.Teams)

	//Page des pokémons
	http.HandleFunc("/pokemons", handlers.Pokemons)

	//Page des dresseurs
	http.HandleFunc("/trainers", handlers.Trainers)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

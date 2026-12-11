package main

import (
	"fmt"
	"log"
	"net/http"
	"poke-repertoire/src/golang/ways"
)

func main() {
	//Créer des variables avec tous les dresseurs, pokemons et équipes ici
	
		ways.AllWays()

	fmt.Println("Serveur lancé : http://localhost:8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

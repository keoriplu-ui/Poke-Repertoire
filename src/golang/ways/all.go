package ways

import (
	"net/http"
	get_pokemons "poke-repertoire/src/golang/get_functions/pokemon"
	get_team "poke-repertoire/src/golang/get_functions/team"
	get_trainer "poke-repertoire/src/golang/get_functions/trainer"
	"poke-repertoire/src/golang/handlers"
)

//Allways définit toutes les routes du Poke-Répertoire et charge les données de l'API au lancement du serveur
func AllWays() {

	pokemons, error_poke := get_pokemons.Get_pokemons()
	trainers, error_trai := get_trainer.Get_trainers()
	teams, error_teams := get_team.AllTeam()

	// Gestion des fichiers CSS et HTML statiques
	http.Handle("/html-css/", http.StripPrefix("/html-css/", http.FileServer(http.Dir("./src/html-css"))))

	// Gestion des images
	http.Handle("/pictures/", http.StripPrefix("/pictures/", http.FileServer(http.Dir("./src/pictures"))))

	// Page d'accueil
	http.HandleFunc("/", handlers.Home)

	//Page des équipes
	http.HandleFunc("/teams", handlers.Teams(teams, error_teams))

	//Page des pokémons
	http.HandleFunc("/pokemons", handlers.Pokemons(pokemons, error_poke))

	//Page des dresseurs
	http.HandleFunc("/trainers", handlers.Trainers(trainers, error_trai))
}

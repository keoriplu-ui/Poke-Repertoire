package test_recuperation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	recuperation_pokemon "poke-repertoire/src/golang/get_functions/pokemon"
	"poke-repertoire/src/golang/structures"
	"testing"
)
//Test
func Test_get_pokemons(t *testing.T) {
	t.Run("Succès - Récupération des pokémons", func(t *testing.T) {
		mockPokemons := []structures.Pokemon{
			{Id: 1, Name: "Bulbizarre"},
			{Id: 4, Name: "Salamèche"},
		}

		// Création d'un faux serveur HTTP local pour simuler l'API
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(mockPokemons)
		}))
		defer server.Close()

		pokemons, errMsg := recuperation_pokemon.Get_pokemons()

		if errMsg != "" {
			t.Errorf("Aucune erreur attendue, mais reçu : %s", errMsg)
		}
		if len(pokemons) != len(mockPokemons) {
			t.Fatalf("Attendu %d pokémons, mais reçu %d", len(mockPokemons), len(pokemons))
		}
		if pokemons[0].Name != "Bulbizarre" {
			t.Errorf("Attendu 'Bulbizarre', mais reçu '%s'", pokemons[0].Name)
		}
	})

	t.Run("Erreur HTTP - Statut différent de 200", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		pokemons, errMsg := recuperation_pokemon.Get_pokemons()

		if errMsg == "" {
			t.Error("Un message d'erreur 404 était attendu, mais reçu chaîne vide")
		}
		if len(pokemons) != 0 {
			t.Errorf("Liste vide attendue, mais reçu %d éléments", len(pokemons))
		}
	})

	t.Run("Erreur JSON - Réponse malformée", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("{json_invalide"))
		}))
		defer server.Close()

		pokemons, errMsg := recuperation_pokemon.Get_pokemons()

		if errMsg == "" {
			t.Error("Une erreur de décodage JSON était attendue, mais reçu chaîne vide")
		}
		if len(pokemons) != 0 {
			t.Errorf("Liste vide attendue, mais reçu %d éléments", len(pokemons))
		}
	})

	t.Run("Erreur Réseau - URL invalide", func(t *testing.T) {
		pokemons, errMsg := recuperation_pokemon.Get_pokemons()

		if errMsg == "" {
			t.Error("Une erreur réseau était attendue, mais reçu chaîne vide")
		}
		if len(pokemons) != 0 {
			t.Errorf("Liste vide attendue, mais reçu %d éléments", len(pokemons))
		}
	})
}

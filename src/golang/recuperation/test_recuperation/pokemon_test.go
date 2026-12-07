package test_recuperation

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"poke-repertoire/src/golang/recuperation/recuperation_pokemon"
	"poke-repertoire/src/golang/structure_donnee"
	"testing"
)

func TestRecuperation_pokemon(t *testing.T) {
	t.Run("Succès - Récupération des pokémons", func(t *testing.T) {
		mockPokemons := []structure_donnee.Pokemon{
			{Id: 1, Nom: "Bulbizarre"},
			{Id: 4, Nom: "Salamèche"},
		}

		// Création d'un faux serveur HTTP local pour simuler l'API
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(mockPokemons)
		}))
		defer server.Close()

		pokemons, errMsg := recuperation_pokemon.Recuperation_pokemon(server.URL)

		if errMsg != "" {
			t.Errorf("Aucune erreur attendue, mais reçu : %s", errMsg)
		}
		if len(pokemons) != len(mockPokemons) {
			t.Fatalf("Attendu %d pokémons, mais reçu %d", len(mockPokemons), len(pokemons))
		}
		if pokemons[0].Nom != "Bulbizarre" {
			t.Errorf("Attendu 'Bulbizarre', mais reçu '%s'", pokemons[0].Nom)
		}
	})

	t.Run("Erreur HTTP - Statut différent de 200", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()

		pokemons, errMsg := recuperation_pokemon.Recuperation_pokemon(server.URL)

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

		pokemons, errMsg := recuperation_pokemon.Recuperation_pokemon(server.URL)

		if errMsg == "" {
			t.Error("Une erreur de décodage JSON était attendue, mais reçu chaîne vide")
		}
		if len(pokemons) != 0 {
			t.Errorf("Liste vide attendue, mais reçu %d éléments", len(pokemons))
		}
	})

	t.Run("Erreur Réseau - URL invalide", func(t *testing.T) {
		pokemons, errMsg := recuperation_pokemon.Recuperation_pokemon("http://url-invalide.local")

		if errMsg == "" {
			t.Error("Une erreur réseau était attendue, mais reçu chaîne vide")
		}
		if len(pokemons) != 0 {
			t.Errorf("Liste vide attendue, mais reçu %d éléments", len(pokemons))
		}
	})
}

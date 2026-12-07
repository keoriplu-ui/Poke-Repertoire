
package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

func main() {
	fmt.Println("Serveur lancé : http://localhost:8080")

	// Gestion des fichiers CSS et HTML statiques
	http.Handle("/html-css/", http.StripPrefix("/html-css/",http.FileServer(http.Dir("./src/html-css"))))

	// Gestion des images
	http.Handle("/images/", http.StripPrefix("/images/",http.FileServer(http.Dir("./src/images"))))

	// Page d'accueil
	http.HandleFunc("/", homeHandler)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	t, err := template.ParseFiles("./src/html-css/index.html")
	if err != nil {
		log.Println("Erreur template :", err)
		http.Error(w, "Erreur lors du chargement de la page", http.StatusInternalServerError)
		return
	}

	err = t.Execute(w, 10)
	if err != nil {
		log.Println("Erreur execution :", err)
	}
}

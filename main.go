package main

import (
	"fmt"
	"log"
	"net/http"
)

const adresse = ":8080"

func main() {
	mux := http.NewServeMux()

	// Page d'accueil (provisoire : texte brut en attendant les templates).
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "DataDex Valorant")
	})

	log.Printf("Serveur lancé sur http://localhost%s", adresse)
	log.Fatal(http.ListenAndServe(adresse, mux))
}

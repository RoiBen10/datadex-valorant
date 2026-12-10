package main

import (
	"log"
	"net/http"
)

const adresse = ":8080"

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", accueilHandler)

	log.Printf("Serveur lancé sur http://localhost%s", adresse)
	log.Fatal(http.ListenAndServe(adresse, mux))
}

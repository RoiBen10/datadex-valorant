package main

import (
	"log"
	"net/http"
	"strings"
)

const adresse = ":8080"

func main() {
	mux := http.NewServeMux()

	// Fichiers statiques (CSS, images locales), sans listing des dossiers.
	fichiers := http.StripPrefix("/static/", http.FileServer(http.Dir("static")))
	mux.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			introuvableHandler(w, r)
			return
		}
		fichiers.ServeHTTP(w, r)
	})

	mux.HandleFunc("GET /{$}", accueilHandler)

	// Toute autre route : page 404.
	mux.HandleFunc("/", introuvableHandler)

	log.Printf("Serveur lancé sur http://localhost%s", adresse)
	log.Fatal(http.ListenAndServe(adresse, mux))
}

package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// render affiche la page templates/<page>.html dans le layout commun.
// Le rendu se fait d'abord dans un buffer : si le template échoue,
// on renvoie une erreur 500 propre au lieu d'une page à moitié écrite.
func render(w http.ResponseWriter, page string, data any) {
	tmpl, err := template.ParseFiles(
		filepath.Join("templates", "layout.html"),
		filepath.Join("templates", page+".html"),
	)
	if err != nil {
		log.Printf("template %s : %v", page, err)
		http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		log.Printf("rendu %s : %v", page, err)
		http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

// accueilHandler affiche la page d'accueil.
func accueilHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "accueil", nil)
}

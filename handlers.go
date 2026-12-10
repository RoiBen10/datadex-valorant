package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// PageErreur contient les données affichées par templates/erreur.html.
type PageErreur struct {
	Code    int
	Titre   string
	Message string
}

// render affiche la page templates/<page>.html dans le layout commun (HTTP 200).
func render(w http.ResponseWriter, page string, data any) {
	renderAvecCode(w, http.StatusOK, page, data)
}

// renderAvecCode affiche une page avec le code HTTP voulu.
// Le rendu se fait d'abord dans un buffer : si le template échoue,
// on renvoie une erreur 500 propre au lieu d'une page à moitié écrite.
func renderAvecCode(w http.ResponseWriter, code int, page string, data any) {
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
	w.WriteHeader(code)
	buf.WriteTo(w)
}

// renderErreur affiche la page d'erreur avec le code HTTP et un message.
func renderErreur(w http.ResponseWriter, code int, msg string) {
	renderAvecCode(w, code, "erreur", PageErreur{
		Code:    code,
		Titre:   titreErreur(code),
		Message: msg,
	})
}

// titreErreur donne un titre lisible pour les codes HTTP utilisés par le site.
func titreErreur(code int) string {
	switch code {
	case http.StatusNotFound:
		return "Page introuvable"
	case http.StatusServiceUnavailable:
		return "Service indisponible"
	default:
		return "Une erreur est survenue"
	}
}

// accueilHandler affiche la page d'accueil.
func accueilHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "accueil", nil)
}

// introuvableHandler répond 404 pour toute route inconnue.
func introuvableHandler(w http.ResponseWriter, r *http.Request) {
	renderErreur(w, http.StatusNotFound, "Cette page n'existe pas ou a été déplacée.")
}

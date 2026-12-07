package main

import (
	"log"
	"net/http"
	"text/template"
)

var templates = make(map[string]*template.Template)

//Une table « nom de fichier -> template chargé »

func loadPages() {
	// Liste des fichiers à charger
	Pages := []string{
		"page/layout.html",
		"page/acceuil.html",
		"pages/sites.html",
		"pages/classification.html",
		"pages/erreur.html",
	}
	for _, file := range Pages {
		//Parcours les pages
		page := template.Must(template.ParseFiles(file))
		//template.ParseFiles(file) lit et compile le fichier
		name := file[len("templates/"):]
		templates[name] = page
	}
}

func render(w http.ResponseWriter, status int, page string, data any) {
	//affiche une page avec des parametres
	tmpl, ok := templates[page]
	if !ok {
		http.Error(w, "Template introuvable", http.StatusInternalServerError)
		return
	}
	// Exécuter le template et écrire la réponse
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	err := tmpl.Execute(w, data)
	if err != nil {
		log.Println("Erreur d'exécution du template :", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
	}

}

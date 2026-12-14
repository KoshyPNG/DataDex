package dino

import (
	"bytes"
	"log"
	"net/http"
	"path/filepath"
	"text/template"

	assets "dino/page"
)

var templates = make(map[string]*template.Template)

// Une table « nom de fichier -> template chargé »

func LoadPages() {
	// Liste des fichiers à charger
	Pages := []string{
		"accueil.html",
		"dinosaures.html",
		"favoris.html",
		"sites.html",
		"periodes.html",
		"erreur.html",
		"apropos.html",
		"dino_detail.html",
	}
	for _, file := range Pages {
		//Parcours les pages
		page := template.Must(template.ParseFS(assets.Files, "template.html", file))
		name := filepath.Base(file)
		templates[name] = page
	}
}

func Afficher(w http.ResponseWriter, status int, page string, data any) {
	// affiche une page avec des parametres
	tmpl, ok := templates[page]
	if !ok {
		http.Error(w, "Template introuvable", http.StatusInternalServerError)
		return
	}
	var body bytes.Buffer
	if err := tmpl.Execute(&body, data); err != nil {
		log.Println("Erreur d'exécution du template :", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(body.Bytes())

}

func HandleAPropos(w http.ResponseWriter, r *http.Request) {
	Afficher(w, http.StatusOK, "apropos.html", map[string]any{})
}

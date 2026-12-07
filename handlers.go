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

func afficher(w http.ResponseWriter, status int, page string, data any) {
	//affiche une page avec des parametres
	tmpl, ok := templates[page]
	if !ok {
		http.Error(w, "Template introuvable", http.StatusInternalServerError)
		return
	}
	// execute le template et ecrit la reponse
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	err := tmpl.Execute(w, data)
	if err != nil {
		log.Println("Erreur d'exécution du template :", err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
	}

}

// debut des handlers
var apiURL = getenv("API_URL", "http://localhost:9000")

func handleSites(w http.ResponseWriter, r *http.Request) {
	var sites []Site
	err := getJSON(apiURL+"/api/v1/sites/", &sites)
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		handleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	afficher(w, http.StatusOK, "sites.html", map[string]any{"Sites": sites})
	// on renvoie la page avec la table de donnee pour remplir le html
}

func handleDinosaurs(w http.ResponseWriter, r *http.Request) {
	var dino []Dinosaur
	err := getJSON(apiURL+"/api/v1/dinosaurs/", &dino)
	// on fait une variable dino qui est vide et on appel le json pour la remplir
	if err != nil {
		handleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	afficher(w, http.StatusOK, "dinosaurs.html", map[string]any{"Dinosaurs": dino})
	// on renvoie la page avec la table de donnee pour remplir le html
}

func handleAccueil(w http.ResponseWriter, r *http.Request) {
	var dino []Dinosaur
	err := getJSON(apiURL+"/api/v1/dinosaurs/", &dino)
	// on fait une variable dino qui est vide et on appel le json pour la remplir
	if err != nil {
		handleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}

	var sites []Site
	err = getJSON(apiURL+"/api/v1/sites/", &sites)
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		handleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	var periodes []Periode
	err = getJSON(apiURL+"/api/v1/periods/", &sites)
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		handleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}

	// Afficher la page
	afficher(w, http.StatusOK, "artist.html", map[string]any{
		"Dinosaurs": dino,
		"Sites":     sites,
		"Periodes":  periodes,
	})
}

// erreurs

type Erreur struct {
	Status  int
	Title   string
	Message string
}

// Déterminer le statut HTTP autre que les erreurs de base
func getStatusFor(err error) int {
	if err == ErrNotFound {
		return http.StatusNotFound
	}
	if err == ErrBadGateway {
		return http.StatusBadGateway
	}
	return http.StatusGatewayTimeout
}

// Afficher une page d'erreur
func afficherError(w http.ResponseWriter, status int) {
	p := Erreur{Status: status}

	switch status {
	case http.StatusNotFound:
		p.Title = "Page introuvable"
		p.Message = "Cette page n'existe pas."
	case http.StatusBadGateway:
		p.Title = "Service indisponible"
		p.Message = "Le service de données ne répond pas correctement."
	case http.StatusGatewayTimeout:
		p.Title = "Service trop lent"
		p.Message = "Le service de données met trop de temps à répondre."
	default:
		p.Title = "Erreur"
		p.Message = "Une erreur est survenue."
	}

	afficher(w, status, "error.html", p)
}

// Gérer les erreurs en affichant une page d'erreur
func handleError(w http.ResponseWriter, err error) {
	log.Println("Erreur :", err)
	status := getStatusFor(err)
	afficherError(w, status)
}

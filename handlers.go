package dino

import (
	"log"
	"net/http"
	"text/template"

	api "dino/api"
)

var templates = make(map[string]*template.Template)

//Une table « nom de fichier -> template chargé »

func LoadPages() {
	// Liste des fichiers à charger
	Pages := []string{
		"page/template.html",
		"page/accueil.html",
		"page/dinosaurs.html",
		"page/favorites.html",
		"page/sites.html",
		"page/erreur.html",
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
<<<<<<< Updated upstream
var apiURL = api.Getenv("API_URL", "http://localhost:9000")

func HandleSites(w http.ResponseWriter, r *http.Request) {
	var sites []api.Site
	err := api.GetJSON(apiURL+"/sites/", &sites)
=======
var apiURL = Getenv("API_URL", "http://localhost:9000")

func HandleSites(w http.ResponseWriter, r *http.Request) {
	var sites []Site
	err := GetJSON(apiURL+"/sites/", &sites)
>>>>>>> Stashed changes
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	afficher(w, http.StatusOK, "sites.html", map[string]any{"Sites": sites})
	// on renvoie la page avec la table de donnee pour remplir le html
}

func HandleDinosaurs(w http.ResponseWriter, r *http.Request) {
<<<<<<< Updated upstream
	var dino []api.Dinosaur
	err := api.GetJSON(apiURL+"/dinosaurs/", &dino)
=======
	var dino []Dinosaur
	err := GetJSON(apiURL+"/dinosaurs/", &dino)
>>>>>>> Stashed changes
	// on fait une variable dino qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	afficher(w, http.StatusOK, "dinosaurs.html", map[string]any{"Dinosaurs": dino})
	// on renvoie la page avec la table de donnee pour remplir le html
}

func HandleAccueil(w http.ResponseWriter, r *http.Request) {
<<<<<<< Updated upstream
	var dino []api.Dinosaur
	err := api.GetJSON(apiURL+"/dinosaurs/", &dino)
=======
	var dino []Dinosaur
	err := GetJSON(apiURL+"/dinosaurs/", &dino)
>>>>>>> Stashed changes
	// on fait une variable dino qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}

<<<<<<< Updated upstream
	var sites []api.Site
	err = api.GetJSON(apiURL+"/sites/", &sites)
=======
	var sites []Site
	err = GetJSON(apiURL+"/sites/", &sites)
>>>>>>> Stashed changes
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
<<<<<<< Updated upstream
	var periodes []api.Periode
	err = api.GetJSON(apiURL+"/periods/", &periodes)
=======
	var periodes []Periode
	err = GetJSON(apiURL+"/periods/", &periodes)
>>>>>>> Stashed changes
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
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
	if err == api.ErrNotFound {
		return http.StatusNotFound
	}
	if err == api.ErrBadGateway {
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
func HandleError(w http.ResponseWriter, err error) {
	log.Println("Erreur :", err)
	status := getStatusFor(err)
	afficherError(w, status)
}

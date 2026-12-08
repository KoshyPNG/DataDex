package dino

import (
	api "dino/api"
	"embed"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"text/template"

	api "dino/api"
	"strconv"
)

//go:embed page/*.html
var pageFiles embed.FS

var templates = make(map[string]*template.Template)

//Une table « nom de fichier -> template chargé »

func LoadPages() {
	// Liste des fichiers à charger
	Pages := []string{
		"page/accueil.html",
		"page/dinosaurs.html",
		"page/favorites.html",
		"page/sites.html",
		"page/periods.html",
		"page/erreur.html",
	}
	for _, file := range Pages {
		//Parcours les pages
		page := template.Must(template.ParseFS(pageFiles, "page/template.html", file))
		name := filepath.Base(file)
		templates[name] = page
	}
}

func Afficher(w http.ResponseWriter, status int, page string, data any) {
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
var apiURL = api.Getenv("API_URL", "https://dinofyi.com/api/v1")

func HandleSites(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}

	var response api.PaginatedResponse[api.Site]
	err = api.GetJSON(apiURL+"/sites/?page="+strconv.Itoa(page), &response)
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	sites := response.Results
	setSitePercentages(sites)
	afficher(w, http.StatusOK, "sites.html", map[string]any{
		"avant": page - 1,
		"ici":   page,
		"apres": page + 1,
		"Sites": sites})
	// on renvoie la page avec la table de donnee pour remplir le html
}

func setSitePercentages(sites []api.Site) {
	maxDiscoveries := 0
	for _, site := range sites {
		if site.Nombre_decouvertes > maxDiscoveries {
			maxDiscoveries = site.Nombre_decouvertes
		}
	}
	if maxDiscoveries == 0 {
		return
	}
	for i := range sites {
		sites[i].Pourcentage = float64(sites[i].Nombre_decouvertes) * 100 / float64(maxDiscoveries)
	}
}

func HandleDinosaurs(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	var response api.PaginatedResponse[api.Dinosaur]
	err = api.GetJSON(apiURL+"/dinosaurs/?page="+strconv.Itoa(page), &response)
	// on fait une variable dino qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	dino := response.Results
	afficher(w, http.StatusOK, "dinosaurs.html", map[string]any{
		"avant":     page - 1,
		"ici":       page,
		"apres":     page + 1,
		"Dinosaurs": dino})
	// on renvoie la page avec la table de donnee pour remplir le html
}

func HandlePeriods(w http.ResponseWriter, r *http.Request) {
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1
	}
	var response api.PaginatedResponse[api.Periode]
	err = api.GetJSON(apiURL+"/periods/?page="+strconv.Itoa(page), &response)
	// on fait une variable periode qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	periodes := response.Results
	afficher(w, http.StatusOK, "periods.html", map[string]any{
		"avant":    page - 1,
		"ici":      page,
		"apres":    page + 1,
		"Periodes": periodes})
	// on renvoie la page avec la table de donnee pour remplir le html
}

func HandleAccueil(w http.ResponseWriter, r *http.Request) {
	var dinosaurResponse api.PaginatedResponse[api.Dinosaur]
	err := api.GetJSON(apiURL+"/dinosaurs/", &dinosaurResponse)
	// on fait une variable dino qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	dino := dinosaurResponse.Results

	var siteResponse api.PaginatedResponse[api.Site]
	err = api.GetJSON(apiURL+"/sites/", &siteResponse)
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	sites := siteResponse.Results

	var periodResponse api.PaginatedResponse[api.Periode]
	err = api.GetJSON(apiURL+"/periods/", &periodResponse)
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	periodes := periodResponse.Results

	// Afficher la page
	Afficher(w, http.StatusOK, "accueil.html", map[string]any{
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

	Afficher(w, status, "erreur.html", p)
}

// Gérer les erreurs en affichant une page d'erreur
func HandleError(w http.ResponseWriter, err error) {
	log.Println("Erreur :", err)
	status := getStatusFor(err)
	afficherError(w, status)
}

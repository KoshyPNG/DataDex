package dino

import (
	"bytes"
	api "dino/api"
	"embed"
	"errors"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"
)

//go:embed page/*
var pageFiles embed.FS

//go:embed page/style.css
var styleFile []byte

var templates = make(map[string]*template.Template)

//Une table « nom de fichier -> template chargé »

func LoadPages() {
	// Liste des fichiers à charger
	Pages := []string{
		"page/accueil.html",
		"page/dinosaures.html",
		"page/favoris.html",
		"page/sites.html",
		"page/periodes.html",
		"page/erreur.html",
	}
	for _, file := range Pages {
		//Parcours les pages
		page := template.Must(template.ParseFS(pageFiles, "page/modele.html", file))
		name := filepath.Base(file)
		templates[name] = page
	}

	// Conserves les noms anglais utilises par les anciens handlers/tests.
	templates["dinosaurs.html"] = templates["dinosaures.html"]
	templates["favorites.html"] = templates["favoris.html"]
	templates["periods.html"] = templates["periodes.html"]
}

func Afficher(w http.ResponseWriter, status int, page string, data any) {
	//affiche une page avec des parametres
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

func HandleStyle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(styleFile)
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
	Afficher(w, http.StatusOK, "sites.html", map[string]any{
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

	search := strings.TrimSpace(r.URL.Query().Get("q"))
	var dinosaures []api.Dinosaur

	if search != "" {
		dinosaures = make([]api.Dinosaur, 0)
		for _, currentPage := range []int{1, 2} {
			values := url.Values{}
			values.Set("search", search)
			values.Set("page", strconv.Itoa(currentPage))

			var response api.PaginatedResponse[api.Dinosaur]
			if err := api.GetJSON(apiURL+"/dinosaurs/?"+values.Encode(), &response); err != nil {
				HandleError(w, err)
				return
			}
			dinosaures = append(dinosaures, response.Results...)
		}
	} else {
		var response api.PaginatedResponse[api.Dinosaur]
		values := url.Values{}
		values.Set("page", strconv.Itoa(page))
		if err := api.GetJSON(apiURL+"/dinosaurs/?"+values.Encode(), &response); err != nil {
			HandleError(w, err)
			return
		}
		dinosaures = response.Results
	}

	Afficher(w, http.StatusOK, "dinosaurs.html", map[string]any{
		"avant":      page - 1,
		"ici":        page,
		"apres":      page + 1,
		"Dinosaures": dinosaures,
		"Dinosaurs":  dinosaures,
		"Recherche":  search,
		"Query":      search,
	})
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
	Afficher(w, http.StatusOK, "periods.html", map[string]any{
		"avant":    page - 1,
		"ici":      page,
		"apres":    page + 1,
		"Periodes": periodes})
	// on renvoie la page avec la table de donnee pour remplir le html
}

func HandleFavorites(w http.ResponseWriter, r *http.Request) {
	var response api.PaginatedResponse[api.Dinosaur]
	err := api.GetJSON(apiURL+"/favorites/", &response)
	// on fait une variable dino qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	dinosaures := response.Results
	Afficher(w, http.StatusOK, "favorites.html", map[string]any{
		"Dinosaurs":  dinosaures,
		"Dinosaures": dinosaures,
	})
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
	if errors.Is(err, api.ErrNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, api.ErrBadGateway) {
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

func HandleNotFound(w http.ResponseWriter, _ *http.Request) {
	afficherError(w, http.StatusNotFound)
}

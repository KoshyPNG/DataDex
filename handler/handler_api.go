package dino

import (
	api "dino/api"
	assets "dino/page"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

var apiURL = api.Getenv("API_URL", "https://dinofyi.com/api/v1")

//prend l'environnement de l'api si il est defini sinon prend l'url par defaut

// renvoie le css quand le main le demande
func HandleStyle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(assets.Style)
} // ecrit le css avec son header et statut

func HandleBackground(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, assets.Files, "background.jpg")
}

func HandleSites(w http.ResponseWriter, r *http.Request) {
	// 1. Lire l'URL, par exemple : /sites?page=2&q=montana
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1 // page absente, invalide ou négative : on prend la page 1
	}
	recherche := strings.TrimSpace(r.URL.Query().Get("q"))

	// 2. Préparer les paramètres envoyés à l'API
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	if recherche != "" {
		params.Set("search", recherche)
	} //on prend la page et la recherche dans l'url et on les met dans les parametres pour l'api
	filtre := LireFiltreSites(r)
	for k, v := range filtre.Values() {
		params[k] = v
	}
	minimumDecouvertes := 0
	if filtre.Nombre_decouvertes != "" {
		minimumDecouvertes, err = strconv.Atoi(filtre.Nombre_decouvertes)
		if err != nil || minimumDecouvertes < 0 {
			http.Error(w, "Nombre minimum de découvertes invalide", http.StatusBadRequest)
			return
		}
	}

	// 3. Appeler l'API (un seul appel, avec ou sans recherche)
	var reponse api.PaginatedResponse[api.Site]
	err = api.GetJSON(apiURL+"/sites/?"+params.Encode(), &reponse)
	if err != nil {
		HandleError(w, err)
		return
	} // met le get json dans une page de la bonne taille grace a paginatedresponse

	sites := reponse.Results
	if filtre.Nombre_decouvertes != "" {
		sites = make([]api.Site, 0, len(reponse.Results))
		for _, site := range reponse.Results {
			if site.Nombre_decouvertes >= minimumDecouvertes {
				sites = append(sites, site)
			}
		}
	}

	// 4. Afficher la page
	Afficher(w, http.StatusOK, "sites.html", map[string]any{
		"Sites":  sites,
		"Query":  recherche,
		"Filtre": filtre,
		"avant":  page - 1,
		"ici":    page,
		"apres":  page + 1,
	})
} // on affiche la page avec les resultats de l'api et les parametres de la page et la pagination.

func HandleDinosaures(w http.ResponseWriter, r *http.Request) {
	// 1. Lire l'URL, par exemple : /sites?page=2&q=montana
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1 // page absente, invalide ou négative : on prend la page 1
	}
	recherche := strings.TrimSpace(r.URL.Query().Get("q"))

	// 2. Préparer les paramètres envoyés à l'API
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	if recherche != "" {
		params.Set("search", recherche)
	} //on prend la page et la recherche dans l'url et on les met dans les parametres pour l'api
	filtre := LireFiltreDino(r)
	for k, v := range filtre.Values() {
		params[k] = v
	}

	// 3. Appeler l'API (un seul appel, avec ou sans recherche)
	var reponse api.PaginatedResponse[api.Dinosaur]
	err = api.GetJSON(apiURL+"/dinosaurs/?"+params.Encode(), &reponse)
	if err != nil {
		HandleError(w, err)
		return
	} // met le get json dans une page de la bonne taille grace a paginatedresponse

	favoris, err := LireFavoris()
	if err != nil {
		log.Println("Erreur de lecture des favoris :", err)
		http.Error(w, "Impossible de lire les favoris", http.StatusInternalServerError)
		return
	}
	favorisActifs := make(map[string]bool, len(favoris))
	for _, slug := range favoris {
		favorisActifs[slug] = true
	}

	// 4. Afficher la page
	Afficher(w, http.StatusOK, "dinosaures.html", map[string]any{
		"Dinosaures": reponse.Results,
		"Query":      recherche,
		"Filtre":     filtre,
		"Favoris":    favorisActifs,
		"avant":      page - 1,
		"ici":        page,
		"apres":      page + 1,
	})
} // on affiche la page avec les resultats de l'api et les parametres de la page et la pagination.

func HandlePeriodes(w http.ResponseWriter, r *http.Request) {
	// 1. Lire l'URL, par exemple : /sites?page=2&q=montana
	page, err := strconv.Atoi(r.URL.Query().Get("page"))
	if err != nil || page < 1 {
		page = 1 // page absente, invalide ou négative : on prend la page 1
	}
	recherche := strings.TrimSpace(r.URL.Query().Get("q"))

	// 2. Préparer les paramètres envoyés à l'API
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	if recherche != "" {
		params.Set("search", recherche)
	} //on prend la page et la recherche dans l'url et on les met dans les parametres pour l'api

	// 3. Appeler l'API (un seul appel, avec ou sans recherche)
	var reponse api.PaginatedResponse[api.Periode]
	err = api.GetJSON(apiURL+"/periods/?"+params.Encode(), &reponse)
	if err != nil {
		HandleError(w, err)
		return
	} // met le get json dans une page de la bonne taille grace a paginatedresponse

	// 4. Afficher la page
	Afficher(w, http.StatusOK, "periodes.html", map[string]any{
		"Periodes": reponse.Results,
		"Query":    recherche,
		"avant":    page - 1,
		"ici":      page,
		"apres":    page + 1,
	})
} // on affiche la page avec les resultats de l'api et les parametres de la page et la pagination.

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

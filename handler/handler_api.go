package dino

import (
	api "dino/api"
	assets "dino/page"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// L'adresse de l'API est configurée dans api.ClientInstance.

// renvoie le css quand le main le demande
func HandleStyle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(assets.Style)
} // ecrit le css avec son header et statut

func HandleBackground(w http.ResponseWriter, r *http.Request) {
	http.ServeFileFS(w, r, assets.Files, "background.jpg")
}

func HandleAccueil(w http.ResponseWriter, r *http.Request) {
	dinosaurResponse, err := api.ClientInstance.GetDinosaurPage(url.Values{
		"page":  {"1"},
		"limit": {strconv.Itoa(api.ClientInstance.NbDinosAff)},
	})
	// on fait une variable dino qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	dino := dinosaurResponse.Results

	siteResponse, err := api.ClientInstance.GetSitePage(url.Values{
		"page":  {"1"},
		"limit": {strconv.Itoa(api.ClientInstance.NbSitesAff)},
	})
	// on fait une variable site qui est vide et on appel le json pour la remplir
	if err != nil {
		HandleError(w, err)
		//si il y a une erreur on appel la fonction
		return
	}
	sites := siteResponse.Results

	var periodResponse api.PaginatedResponse[api.Periode]
	err = api.GetJSON(strings.TrimRight(api.ClientInstance.BaseURL, "/")+"/periods/", &periodResponse)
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

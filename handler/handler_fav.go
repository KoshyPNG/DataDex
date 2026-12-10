package dino

import (
	api "dino/api"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func HandleFavoris(w http.ResponseWriter, r *http.Request) {
	slugs, err := LireFavoris()
	if err != nil {
		log.Println("Erreur de lecture des favoris :", err)
		http.Error(w, "Impossible de lire les favoris", http.StatusInternalServerError)
		return
	}

	dinosaures := make([]api.Dinosaur, 0, len(slugs))
	for _, slug := range slugs {
		var dinosaure api.Dinosaur
		if err := api.GetJSON(apiURL+"/dinosaurs/"+url.PathEscape(slug), &dinosaure); err != nil {
			HandleError(w, err)
			return
		}
		dinosaures = append(dinosaures, dinosaure)
	}

	Afficher(w, http.StatusOK, "favoris.html", map[string]any{
		"Dinosaures": dinosaures,
	})
}

func HandleToggleFavori(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Formulaire invalide", http.StatusBadRequest)
		return
	}

	slug := strings.TrimSpace(r.FormValue("slug"))
	if slug == "" {
		http.Error(w, "Slug manquant", http.StatusBadRequest)
		return
	}
	if err := BasculerFavori(slug); err != nil {
		log.Println("Erreur d'enregistrement des favoris :", err)
		http.Error(w, "Impossible d'enregistrer le favori", http.StatusInternalServerError)
		return
	}

	destination := "/dinosaurs"
	switch r.FormValue("return") {
	case "/favoris":
		destination = "/favoris"
	case "/dinosaurs":
		params := url.Values{}
		if recherche := strings.TrimSpace(r.FormValue("q")); recherche != "" {
			params.Set("q", recherche)
		}
		if requestedPage, err := strconv.Atoi(r.FormValue("page")); err == nil && requestedPage > 1 {
			params.Set("page", strconv.Itoa(requestedPage))
		}
		if encoded := params.Encode(); encoded != "" {
			destination += "?" + encoded
		}
	}
	http.Redirect(w, r, destination, http.StatusSeeOther)
}

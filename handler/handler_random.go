package dino

import (
	api "dino/api"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func HandleRandomDino(w http.ResponseWriter, r *http.Request) {
	slug, err := api.Dino_page_id(strconv.Itoa(rand.Intn(6142)))
	if err != nil {
		HandleError(w, err)
		return
	}

	var dino api.Dinosaur
	endpoint := strings.TrimRight(api.ClientInstance.BaseURL, "/") + "/dinosaurs/" + url.PathEscape(slug) + "/"
	err = api.GetJSON(endpoint, &dino)
	if err != nil {
		HandleError(w, err)
		return
	}

	favoris, err := LireFavoris()
	if err != nil {
		log.Println("Erreur de lecture des favoris :", err)
		http.Error(w, "Impossible de lire les favoris", http.StatusInternalServerError)
		return
	}
	favorisActifs := make(map[string]bool, len(favoris))
	for _, s := range favoris {
		favorisActifs[s] = true
	}

	Afficher(w, http.StatusOK, "dinosaures.html", map[string]any{
		"Dinosaures": []api.Dinosaur{dino}, // une liste d'un seul élément
		"Query":      "",
		"Filtre":     LireFiltreDino(r), // vide, mais le template l'utilise
		"Favoris":    favorisActifs,
		"Limit":      LireLimit(r, api.ClientInstance.NbDinosAff),
		"Retour":     cheminRetourSansLimit(r),
		"Page":       1,
		"Total":      1,
		"avant":      false,
		"apres":      false,
	})
}

func HandleRandomSite(w http.ResponseWriter, r *http.Request) {
	slug, err := api.Site_page_id(strconv.Itoa(rand.Intn(5827)))
	if err != nil {
		HandleError(w, err)
		return
	}

	var site api.Site
	endpoint := strings.TrimRight(api.ClientInstance.BaseURL, "/") + "/sites/" + url.PathEscape(slug) + "/"
	err = api.GetJSON(endpoint, &site)
	if err != nil {
		HandleError(w, err)
		return
	}

	favoris, err := LireFavoris()
	if err != nil {
		log.Println("Erreur de lecture des favoris :", err)
		http.Error(w, "Impossible de lire les favoris", http.StatusInternalServerError)
		return
	}
	favorisActifs := make(map[string]bool, len(favoris))
	for _, s := range favoris {
		favorisActifs[s] = true
	}

	Afficher(w, http.StatusOK, "sites.html", map[string]any{
		"Sites":   []api.Site{site}, // une liste d'un seul élément
		"Query":   "",
		"Filtre":  LireFiltreSites(r), // vide, mais le template l'utilise
		"Favoris": favorisActifs,
		"Limit":   LireLimit(r, api.ClientInstance.NbSitesAff),
		"Retour":  cheminRetourSansLimit(r),
		"Page":    1,
		"Total":   1,
		"avant":   false,
		"apres":   false,
	})
}

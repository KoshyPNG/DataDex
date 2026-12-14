package dino

import (
	api "dino/api"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func HandleDinosaures(w http.ResponseWriter, r *http.Request) {
	page, err := lirePage(r)
	if err != nil {
		http.Error(w, "Numéro de page invalide", http.StatusBadRequest)
		return
	}
	limit := LireLimit(r, api.ClientInstance.NbDinosAff)
	recherche := strings.TrimSpace(r.URL.Query().Get("q"))
	filtre := LireFiltreDino(r)

	params := url.Values{
		"page":  {strconv.Itoa(page)},
		"limit": {strconv.Itoa(limit)},
	}
	if recherche != "" {
		params.Set("search", recherche)
	}
	for key, values := range filtre.Values() {
		params[key] = values
	}

	reponse, err := api.ClientInstance.GetDinosaurPage(params)
	if err != nil {
		HandleError(w, err)
		return
	}
	total := api.PageCount(reponse.Count, limit)
	if page > max(total, 1) {
		navigation := url.Values{
			"page":  {strconv.Itoa(max(total, 1))},
			"limit": {strconv.Itoa(limit)},
		}
		if recherche != "" {
			navigation.Set("q", recherche)
		}
		for key, values := range filtre.Values() {
			navigation[key] = values
		}
		http.Redirect(w, r, "/dinosaurs?"+navigation.Encode(), http.StatusSeeOther)
		return
	}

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

	navigation := url.Values{
		"limit": {strconv.Itoa(limit)},
	}
	if recherche != "" {
		navigation.Set("q", recherche)
	}
	for key, values := range filtre.Values() {
		navigation[key] = values
	}
	urlAvant := cloneValues(navigation)
	urlAvant.Set("page", strconv.Itoa(page-1))
	urlApres := cloneValues(navigation)
	urlApres.Set("page", strconv.Itoa(page+1))

	Afficher(w, http.StatusOK, "dinosaures.html", map[string]any{
		"Dinosaures": reponse.Results,
		"Query":      recherche,
		"Filtre":     filtre,
		"Favoris":    favorisActifs,
		"Limit":      limit,
		"Retour":     cheminRetourSansLimit(r),
		"Page":       page,
		"Total":      total,
		"avant":      page > 1,
		"apres":      page < total,
		"urlAvant":   urlAvant,
		"urlApres":   urlApres,
		"LienAvant":  template.URL("?" + urlAvant.Encode()),
		"LienApres":  template.URL("?" + urlApres.Encode()),
	})
}

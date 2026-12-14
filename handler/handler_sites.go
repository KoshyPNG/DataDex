package dino

import (
	api "dino/api"
	"html/template"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

func HandleSites(w http.ResponseWriter, r *http.Request) {
	page, err := lirePage(r)
	if err != nil {
		http.Error(w, "Numéro de page invalide", http.StatusBadRequest)
		return
	}
	limit := LireLimit(r, api.ClientInstance.NbSitesAff)
	recherche := strings.TrimSpace(r.URL.Query().Get("q"))
	filtre := LireFiltreSites(r)
	minimumDecouvertes := 0
	if filtre.Nombre_decouvertes != "" {
		minimumDecouvertes, err = strconv.Atoi(filtre.Nombre_decouvertes)
		if err != nil || minimumDecouvertes < 0 {
			http.Error(w, "Nombre minimum de découvertes invalide", http.StatusBadRequest)
			return
		}
	}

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

	reponse, err := api.ClientInstance.GetSitePage(params)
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
		if filtre.Pays != "" {
			navigation.Set("country", filtre.Pays)
		}
		if filtre.Nombre_decouvertes != "" {
			navigation.Set("min_discoveries", filtre.Nombre_decouvertes)
		}
		http.Redirect(w, r, "/sites?"+navigation.Encode(), http.StatusSeeOther)
		return
	}

	// L'API ignore min_discoveries : filtre la copie locale de la page reçue.
	sites := slices.Clone(reponse.Results)
	if filtre.Nombre_decouvertes != "" {
		filtres := make([]api.Site, 0, len(sites))
		for _, site := range sites {
			if site.Nombre_decouvertes >= minimumDecouvertes {
				filtres = append(filtres, site)
			}
		}
		sites = filtres
	}

	navigation := url.Values{
		"limit": {strconv.Itoa(limit)},
	}
	if recherche != "" {
		navigation.Set("q", recherche)
	}
	if filtre.Pays != "" {
		navigation.Set("country", filtre.Pays)
	}
	if filtre.Nombre_decouvertes != "" {
		navigation.Set("min_discoveries", filtre.Nombre_decouvertes)
	}
	urlAvant := cloneValues(navigation)
	urlAvant.Set("page", strconv.Itoa(page-1))
	urlApres := cloneValues(navigation)
	urlApres.Set("page", strconv.Itoa(page+1))

	Afficher(w, http.StatusOK, "sites.html", map[string]any{
		"Sites":     sites,
		"Query":     recherche,
		"Filtre":    filtre,
		"Limit":     limit,
		"Retour":    cheminRetourSansLimit(r),
		"Page":      page,
		"Total":     total,
		"avant":     page > 1,
		"apres":     page < total,
		"urlAvant":  urlAvant,
		"urlApres":  urlApres,
		"LienAvant": template.URL("?" + urlAvant.Encode()),
		"LienApres": template.URL("?" + urlApres.Encode()),
	})
}

package dino

import (
	api "dino/api"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func HandlePeriodes(w http.ResponseWriter, r *http.Request) {
	page, err := lirePage(r)
	if err != nil {
		http.Error(w, "Numéro de page invalide", http.StatusBadRequest)
		return
	}
	recherche := strings.TrimSpace(r.URL.Query().Get("q"))

	// Prépare les paramètres envoyés à l'API.
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	if recherche != "" {
		params.Set("search", recherche)
	}

	var reponse api.PaginatedResponse[api.Periode]
	err = api.GetJSON(strings.TrimRight(api.ClientInstance.BaseURL, "/")+"/periods/?"+params.Encode(), &reponse)
	if err != nil {
		HandleError(w, err)
		return
	}

	Afficher(w, http.StatusOK, "periodes.html", map[string]any{
		"Periodes": reponse.Results,
		"Query":    recherche,
		"avant":    page - 1,
		"ici":      page,
		"apres":    page + 1,
	})
}

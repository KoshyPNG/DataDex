package dino

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func Site_page_id(id string) (string, error) {
	index, err := strconv.Atoi(id)
	if err != nil || index < 0 {
		return "", ErrInvalidID
	}

	limit := ClientInstance.NbSitesAff
	if limit != 10 && limit != 20 && limit != 40 {
		limit = 20
	}
	params := url.Values{
		"page":  {strconv.Itoa(index/limit + 1)},
		"limit": {strconv.Itoa(limit)},
	}
	response, err := ClientInstance.GetSitePage(params)
	if err != nil {
		return "", err
	}
	offset := index % limit
	if offset >= len(response.Results) {
		return "", ErrNotFound
	}
	return response.Results[offset].Slug, nil
}

func Site_get(w http.ResponseWriter, r *http.Request) {
	slug, err := Site_page_id(r.URL.Query().Get("id"))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidID):
			http.Error(w, "Invalid id parameter", http.StatusBadRequest)
		case errors.Is(err, ErrNotFound):
			http.Error(w, "Site not found", http.StatusNotFound)
		default:
			http.Error(w, "Error fetching site data", http.StatusBadGateway)
		}
		return
	}

	var site Site
	endpoint := strings.TrimRight(ClientInstance.BaseURL, "/") + "/sites/" + url.PathEscape(slug) + "/"
	if err := GetJSON(endpoint, &site); err != nil {
		http.Error(w, "Error fetching site data", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(site); err != nil {
		http.Error(w, "Error encoding site data", http.StatusInternalServerError)
	}
}

package dino

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

func periode_page_id(id string) (string, error) {
	index, err := strconv.Atoi(id)
	if err != nil || index < 0 {
		return "", ErrInvalidID
	}

	var response PaginatedResponse[Periode]
	endpoint := strings.TrimRight(ClientInstance.BaseURL, "/") + "/periods/"
	if err := GetJSON(endpoint, &response); err != nil {
		return "", err
	}
	if index >= len(response.Results) {
		return "", ErrNotFound
	}
	return response.Results[index].Slug, nil
}

func Periode_get(w http.ResponseWriter, r *http.Request) {
	slug, err := periode_page_id(r.URL.Query().Get("id"))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidID):
			http.Error(w, "Invalid id parameter", http.StatusBadRequest)
		case errors.Is(err, ErrNotFound):
			http.Error(w, "Period not found", http.StatusNotFound)
		default:
			http.Error(w, "Error fetching period data", http.StatusBadGateway)
		}
		return
	}

	var periode Periode
	endpoint := strings.TrimRight(ClientInstance.BaseURL, "/") + "/periods/" + slug + "/"
	if err := GetJSON(endpoint, &periode); err != nil {
		http.Error(w, "Error fetching period data", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(periode); err != nil {
		http.Error(w, "Error encoding period data", http.StatusInternalServerError)
	}
}

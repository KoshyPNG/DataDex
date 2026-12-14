package dino

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func Dino_page_id(id string) (string, error) {
	index, err := strconv.Atoi(id)
	if err != nil || index < 0 {
		return "", ErrInvalidID
	}

	limit := ClientInstance.NbDinosAff
	if limit != 10 && limit != 20 && limit != 40 {
		limit = 20
	}
	params := url.Values{
		"page":  {strconv.Itoa(index/limit + 1)},
		"limit": {strconv.Itoa(limit)},
	}
	response, err := ClientInstance.GetDinosaurPage(params)
	if err != nil {
		return "", err
	}
	offset := index % limit
	if offset >= len(response.Results) {
		return "", ErrNotFound
	}
	return response.Results[offset].Slug, nil
}

func Dino_get(w http.ResponseWriter, r *http.Request) {
	slug, err := Dino_page_id(r.URL.Query().Get("id"))
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidID):
			http.Error(w, "Invalid id parameter", http.StatusBadRequest)
		case errors.Is(err, ErrNotFound):
			http.Error(w, "Dinosaur not found", http.StatusNotFound)
		default:
			http.Error(w, "Error fetching dinosaur data", http.StatusBadGateway)
		}
		return
	}

	var dinosaur Dinosaur
	endpoint := strings.TrimRight(ClientInstance.BaseURL, "/") + "/dinosaurs/" + url.PathEscape(slug) + "/"
	if err := GetJSON(endpoint, &dinosaur); err != nil {
		http.Error(w, "Error fetching dinosaur data", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(dinosaur); err != nil {
		http.Error(w, "Error encoding dinosaur data", http.StatusInternalServerError)
	}
}

package dino

import (
	api "dino/api"
	"net/http"
	"net/url"
)

var apiURL = "http://localhost:8000"

func HandleDinoDetail(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	if slug == "" {
		HandleNotFound(w, r)
		return
	}

	var dinosaur api.Dinosaur
	if err := api.GetJSON(apiURL+"/dinosaurs/"+url.PathEscape(slug)+"/", &dinosaur); err != nil {
		HandleError(w, err)
		return
	}

	Afficher(w, http.StatusOK, "dino_detail.html", map[string]any{
		"Dinosaure": dinosaur,
	})
}

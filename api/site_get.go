package dino

import (
	"log"
	"net/http"
	"strconv"
	"encoding/json"
)

func Site_page_id(id string) string {
	int_id, err := strconv.Atoi(id)
	if err != nil {
		log.Fatal(err)
	}
	if int_id < 0 || int_id >= 5828 {
		log.Fatal("Invalid Site ID")
	}
	page := int_id/20  + 1
	reste := page%20

	resp, err := http.Get(Url + "sites/?page=" + strconv.Itoa(page))
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()
	var p struct {
		Results []Site `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		log.Fatal(err)
	}
	site := p.Results[reste]
	return site.Slug
}

func Site_get(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}
}
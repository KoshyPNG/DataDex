package dino

import (
	"log"
	"net/http"
	"strconv"
	"encoding/json"
)

func site_page_id(id string) string {
	int_id, err := strconv.Atoi(id)
	if err != nil {
		log.Fatal(err)
	}
	if int_id < 0 || int_id > 5827 {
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
	id = site_page_id(id)
	var site Site
	err := GetJSON(Url + "sites/" + id, &site)
	if err != nil {
		http.Error(w, "Error fetching site data", http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(site)
	if err != nil {
		http.Error(w, "Error encoding site data", http.StatusInternalServerError)
		return
	}
}
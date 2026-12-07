package dino

import (
	"log"
	"net/http"
	"strconv"
	"encoding/json"
)

func Periode_page_id(id string) string {
	int_id, err := strconv.Atoi(id)

	if int_id < 0 || int_id > 15 {
		log.Fatal("Invalid Periode ID")
	}

	resp, err := http.Get(Url + "periods/")
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()
	var p struct {
		Results []Periode `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		log.Fatal(err)
	}
	periode := p.Results[int_id]
	return periode.Slug
}

func Periode_get(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}
}
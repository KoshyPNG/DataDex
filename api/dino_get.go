package dino

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

func dino_page_id(id string) string {
	int_id, err := strconv.Atoi(id)
	if err != nil {
		log.Fatal(err)
	}
	if int_id < 0 || int_id > 6142 {
		log.Fatal("Invalid Dino ID")
	}
	page := int_id/20 + 1
	reste := page % 20

	resp, err := http.Get(Url + "dinosaurs/?page=" + strconv.Itoa(page))
	if err != nil {
		log.Fatal(err)
	}

	defer resp.Body.Close()
	var p struct {
		Results []Dinosaur `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&p); err != nil {
		log.Fatal(err)
	}
	dino := p.Results[reste]
	return dino.Slug
}

func Dino_get(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == ""  {
		http.Error(w, "Missing id parameter", http.StatusBadRequest)
		return
	}
	id = dino_page_id(id)
	var dino Dinosaur
	err := GetJSON(Url + "dinosaurs/" + id, &dino)
	if err != nil {
		http.Error(w, "Error fetching dinosaur data", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(dino)
	if err != nil {
		http.Error(w, "Error encoding dinosaur data", http.StatusInternalServerError)
		return
	}
}

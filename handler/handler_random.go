package dino

import (
	api "dino/api"
	"log"
	"math/rand"
	"net/http"
	"strconv"
)

func HandleRandomDino(w http.ResponseWriter, r *http.Request) {
	slug := api.Dino_page_id(strconv.Itoa(rand.Intn(6142)))

	var dino api.Dinosaur
	err := api.GetJSON(APIURL+"/dinosaurs/"+slug+"/", &dino)
	if err != nil {
		HandleError(w, err)
		return
	}

	favoris, err := LireFavoris()
	if err != nil {
		log.Println("Erreur de lecture des favoris :", err)
		http.Error(w, "Impossible de lire les favoris", http.StatusInternalServerError)
		return
	}
	favorisActifs := make(map[string]bool, len(favoris))
	for _, s := range favoris {
		favorisActifs[s] = true
	}

	Afficher(w, http.StatusOK, "dinosaures.html", map[string]any{
		"Dinosaures": []api.Dinosaur{dino}, // une liste d'un seul élément
		"Query":      "",
		"Filtre":     LireFiltreDino(r), // vide, mais le template l'utilise
		"Favoris":    favorisActifs,
		"ici":        1,
		"apres":      2,
	})
}

func HandleRandomSite(w http.ResponseWriter, r *http.Request) {
	slug := api.Site_page_id(strconv.Itoa(rand.Intn(5828)))

	var site api.Site
	err := api.GetJSON(APIURL+"/sites/"+slug+"/", &site)
	if err != nil {
		HandleError(w, err)
		return
	}

	favoris, err := LireFavoris()
	if err != nil {
		log.Println("Erreur de lecture des favoris :", err)
		http.Error(w, "Impossible de lire les favoris", http.StatusInternalServerError)
		return
	}
	favorisActifs := make(map[string]bool, len(favoris))
	for _, s := range favoris {
		favorisActifs[s] = true
	}

	Afficher(w, http.StatusOK, "sites.html", map[string]any{
		"Sites":   []api.Site{site}, // une liste d'un seul élément
		"Query":   "",
		"Filtre":  LireFiltreSites(r), // vide, mais le template l'utilise
		"Favoris": favorisActifs,
		"ici":     1,
		"apres":   2,
	})
}

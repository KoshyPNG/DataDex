package dino

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"
)

var ErrNotFound = errors.New("ressource introuvable")
var ErrBadGateway = errors.New("reponse inattendue de l'API")
var ErrInvalidID = errors.New("identifiant invalide")

var httpClient = &http.Client{Timeout: 3 * time.Second}

func Getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

type Dinosaur struct {
	Nom              string `json:"name"`
	Nom_Scientifique string `json:"scientific_name"`
	Classification   string `json:"classification"`
	Periode          string `json:"period"`
	Alimentation     string `json:"diet"`
	Hauteur          string `json:"height_m"`
	Longueur         string `json:"length_m"`
	Poids            string `json:"weight_kg"`
	Slug             string `json:"slug"`
}

type Periode struct {
	Nom            string `json:"name"`
	Ere            string `json:"era"`
	Annee_debut    string `json:"start_mya"`
	Annee_fin      string `json:"end_mya"`
	Description    string `json:"description"`
	Nombre_especes int    `json:"species_count"`
	Slug           string `json:"slug"`
}

type Site struct {
	Nom                string `json:"formation_name"`
	Pays               string `json:"country_name"`
	Nombre_decouvertes int    `json:"discovery_count"`
	Latitude           string `json:"latitude"`
	Longitude          string `json:"longitude"`
	Slug               string `json:"slug"`
}

type PaginatedResponse[T any] struct {
	Count   int `json:"count"`
	Results []T `json:"results"`
} //prend le count des reponses et affiche que les resultats necessaire pour la page

func GetJSON(url string, destination any) error {
	req, err := http.NewRequest("GET", url, nil)
	//fait une nouvelle requete pour get localhost 9000
	if err != nil {
		return err
	}
	//remplie le header
	req.Header.Set("Accept", "application/json")

	key := os.Getenv("API_KEY")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	// envoie la requete et attent la reponse
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	//gestions des erreurs
	if resp.StatusCode == 404 {
		return ErrNotFound
	}
	if resp.StatusCode != 200 {
		return ErrBadGateway
	}
	err = json.NewDecoder(resp.Body).Decode(destination)
	if err != nil {
		return ErrBadGateway
	}
	return nil
}

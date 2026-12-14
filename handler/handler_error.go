package dino

import (
	api "dino/api"
	"errors"
	"log"
	"net/http"
)

//___________handleError__________________

type Erreur struct {
	Status  int
	Title   string
	Message string
}

// Déterminer le statut HTTP autre que les erreurs de base
func GetStatusFor(err error) int {
	if errors.Is(err, api.ErrInvalidID) {
		return http.StatusBadRequest
	}
	if errors.Is(err, api.ErrNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, api.ErrBadGateway) {
		return http.StatusBadGateway
	}
	return http.StatusGatewayTimeout
}

// Afficher une page d'erreur
func AfficherError(w http.ResponseWriter, status int) {
	p := Erreur{Status: status}

	switch status {
	case http.StatusNotFound:
		p.Title = "Page introuvable"
		p.Message = "Cette page n'existe pas."
	case http.StatusBadGateway:
		p.Title = "Service indisponible"
		p.Message = "Le service de données ne répond pas correctement."
	case http.StatusGatewayTimeout:
		p.Title = "Service trop lent"
		p.Message = "Le service de données met trop de temps à répondre."
	default:
		p.Title = "Erreur"
		p.Message = "Une erreur est survenue."
	}

	Afficher(w, status, "erreur.html", p)
}

// Gérer les erreurs en affichant une page d'erreur
func HandleError(w http.ResponseWriter, err error) {
	log.Println("Erreur :", err)
	status := GetStatusFor(err)
	AfficherError(w, status)
}

func HandleNotFound(w http.ResponseWriter, _ *http.Request) {
	AfficherError(w, http.StatusNotFound)
}

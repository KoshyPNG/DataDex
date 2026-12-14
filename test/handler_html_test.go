package dino_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	handler "dino/handler"
)

func TestLoadPages(t *testing.T) {
	handler.LoadPages()

	for _, name := range []string{
		"accueil.html",
		"dinosaures.html",
		"favoris.html",
		"sites.html",
		"periodes.html",
		"erreur.html",
	} {
		response := httptest.NewRecorder()
		handler.Afficher(response, http.StatusOK, name, map[string]any{})
		if response.Code != http.StatusOK {
			t.Errorf("template %q was not loaded: status = %d", name, response.Code)
		}
	}
}

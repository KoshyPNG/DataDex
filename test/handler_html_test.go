package dino_test

import (
	api "dino/api"
	handler "dino/handler"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestPagesRender(t *testing.T) {
	handler.LoadPages()

	tests := []struct {
		name string
		data map[string]any
	}{
		{
			name: "periodes.html",
			data: map[string]any{
				"Periodes": []api.Periode{{Nom: "Jurassique", Ere: "Mésozoïque"}},
			},
		},
		{
			name: "dinosaures.html",
			data: map[string]any{
				"Dinosaures": []api.Dinosaur{{Nom: "Test", Periode: "jurassic-early"}},
				"Favoris":    map[string]bool{},
				"Filtre":     handler.Filtredino{},
				"Limit":      20,
				"Retour":     "/dinosaurs",
				"Page":       1,
				"Total":      1,
				"avant":      false,
				"apres":      false,
				"urlAvant":   url.Values{"page": {"1"}},
				"urlApres":   url.Values{"page": {"2"}},
			},
		},
		{
			name: "favoris.html",
			data: map[string]any{
				"Dinosaures": []api.Dinosaur{{Nom: "Test", Periode: "jurassic-early"}},
				"Favoris":    map[string]bool{},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.Afficher(response, http.StatusOK, test.name, test.data)
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
			}
		})
	}
}

package dino_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	api "dino/api"
	handler "dino/handler"
)

func TestPagesRender(t *testing.T) {
	handler.LoadPages()

	tests := []struct {
		name string
		data any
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

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.Afficher(response, http.StatusOK, tt.name, tt.data)
			if response.Code != http.StatusOK {
				t.Fatalf("render template %q: status = %d, want %d", tt.name, response.Code, http.StatusOK)
			}
		})
	}
}

func TestHandleDinosaursSearch(t *testing.T) {
	var receivedSearch string
	var pages []string
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSearch = r.URL.Query().Get("search")
		page := r.URL.Query().Get("page")
		pages = append(pages, page)
		w.Header().Set("Content-Type", "application/json")
		body := `{"count":2,"results":[{"name":"Tyrannosaurus rex","scientific_name":"Tyrannosaurus rex","slug":"tyrannosaurus-rex"}]}`
		if _, err := io.WriteString(w, body); err != nil {
			t.Errorf("write test API response: %v", err)
		}
	}))
	defer apiServer.Close()

	originalAPIURL := handler.APIURL
	handler.APIURL = apiServer.URL
	defer func() { handler.APIURL = originalAPIURL }()
	handler.LoadPages()

	request := httptest.NewRequest(http.MethodGet, "/dinosaurs?q=+Tyrannosaurus+rex+", nil)
	response := httptest.NewRecorder()
	handler.HandleDinosaures(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if receivedSearch != "Tyrannosaurus rex" {
		t.Errorf("API search = %q, want %q", receivedSearch, "Tyrannosaurus rex")
	}
	if len(pages) != 1 || pages[0] != "1" {
		t.Errorf("requested pages = %v, want only page 1", pages)
	}
	if body := response.Body.String(); !strings.Contains(body, `value="Tyrannosaurus rex"`) ||
		!strings.Contains(body, "<h3>Tyrannosaurus rex</h3>") {
		t.Errorf("response did not preserve the search and show its result: %s", body)
	}
}

func TestHandleToggleFavoritePersistsAndRedirects(t *testing.T) {
	originalPath := handler.CheminFichierFavoris
	handler.CheminFichierFavoris = filepath.Join(t.TempDir(), "favorites.json")
	defer func() { handler.CheminFichierFavoris = originalPath }()

	toggle := func(fields url.Values) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/favoris/toggle", strings.NewReader(fields.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		handler.HandleToggleFavori(response, request)
		return response
	}

	added := toggle(url.Values{
		"slug":   {"tyrannosaurus-rex"},
		"return": {"/dinosaurs"},
		"q":      {"Tyrannosaurus rex"},
		"page":   {"2"},
	})
	if added.Code != http.StatusSeeOther {
		t.Fatalf("add status = %d, want %d", added.Code, http.StatusSeeOther)
	}
	if got, want := added.Header().Get("Location"), "/dinosaurs?page=2&q=Tyrannosaurus+rex"; got != want {
		t.Errorf("add redirect = %q, want %q", got, want)
	}
	if favoris, err := handler.LireFavoris(); err != nil || len(favoris) != 1 || favoris[0] != "tyrannosaurus-rex" {
		t.Fatalf("saved favorites = %v, error = %v", favoris, err)
	}

	removed := toggle(url.Values{
		"slug":   {"tyrannosaurus-rex"},
		"return": {"/favoris"},
	})
	if removed.Code != http.StatusSeeOther || removed.Header().Get("Location") != "/favoris" {
		t.Errorf("remove response = %d, %q; want redirect to /favoris", removed.Code, removed.Header().Get("Location"))
	}
	if favoris, err := handler.LireFavoris(); err != nil || len(favoris) != 0 {
		t.Errorf("favorites after removal = %v, error = %v; want empty", favoris, err)
	}
}

func TestHandleFavoritesRendersSavedDinosaurs(t *testing.T) {
	originalPath := handler.CheminFichierFavoris
	handler.CheminFichierFavoris = filepath.Join(t.TempDir(), "favorites.json")
	defer func() { handler.CheminFichierFavoris = originalPath }()
	if err := handler.BasculerFavori("tyrannosaurus-rex"); err != nil {
		t.Fatalf("save favorite: %v", err)
	}

	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dinosaurs/tyrannosaurus-rex" {
			t.Errorf("API path = %q, want %q", r.URL.Path, "/dinosaurs/tyrannosaurus-rex")
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := io.WriteString(w, `{"name":"Tyrannosaurus rex","slug":"tyrannosaurus-rex"}`); err != nil {
			t.Errorf("write test API response: %v", err)
		}
	}))
	defer apiServer.Close()

	originalAPIURL := handler.APIURL
	handler.APIURL = apiServer.URL
	defer func() { handler.APIURL = originalAPIURL }()
	handler.LoadPages()

	response := httptest.NewRecorder()
	handler.HandleFavoris(response, httptest.NewRequest(http.MethodGet, "/favoris", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "<h3>Tyrannosaurus rex</h3>") {
		t.Errorf("favorites page did not render the saved dinosaur: %s", response.Body.String())
	}
}

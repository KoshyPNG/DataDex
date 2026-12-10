package dino

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	api "dino/api"
)

func TestPagesRender(t *testing.T) {
	LoadPages()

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
			tmpl, ok := templates[tt.name]
			if !ok {
				t.Fatalf("template %q not loaded", tt.name)
			}
			if err := tmpl.Execute(io.Discard, tt.data); err != nil {
				t.Fatalf("execute template %q: %v", tt.name, err)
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

	originalAPIURL := apiURL
	apiURL = apiServer.URL
	defer func() { apiURL = originalAPIURL }()
	LoadPages()

	request := httptest.NewRequest(http.MethodGet, "/dinosaurs?q=+Tyrannosaurus+rex+", nil)
	response := httptest.NewRecorder()
	HandleDinosaures(response, request)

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
	originalPath := cheminFichierFavoris
	cheminFichierFavoris = filepath.Join(t.TempDir(), "favorites.json")
	defer func() { cheminFichierFavoris = originalPath }()

	toggle := func(fields url.Values) *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/favoris/toggle", strings.NewReader(fields.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		HandleToggleFavori(response, request)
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
	if favoris, err := LireFavoris(); err != nil || len(favoris) != 1 || favoris[0] != "tyrannosaurus-rex" {
		t.Fatalf("saved favorites = %v, error = %v", favoris, err)
	}

	removed := toggle(url.Values{
		"slug":   {"tyrannosaurus-rex"},
		"return": {"/favoris"},
	})
	if removed.Code != http.StatusSeeOther || removed.Header().Get("Location") != "/favoris" {
		t.Errorf("remove response = %d, %q; want redirect to /favoris", removed.Code, removed.Header().Get("Location"))
	}
	if favoris, err := LireFavoris(); err != nil || len(favoris) != 0 {
		t.Errorf("favorites after removal = %v, error = %v; want empty", favoris, err)
	}
}

func TestHandleFavoritesRendersSavedDinosaurs(t *testing.T) {
	originalPath := cheminFichierFavoris
	cheminFichierFavoris = filepath.Join(t.TempDir(), "favorites.json")
	defer func() { cheminFichierFavoris = originalPath }()
	if err := BasculerFavori("tyrannosaurus-rex"); err != nil {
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

	originalAPIURL := apiURL
	apiURL = apiServer.URL
	defer func() { apiURL = originalAPIURL }()
	LoadPages()

	response := httptest.NewRecorder()
	HandleFavoris(response, httptest.NewRequest(http.MethodGet, "/favoris", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if !strings.Contains(response.Body.String(), "<h3>Tyrannosaurus rex</h3>") {
		t.Errorf("favorites page did not render the saved dinosaur: %s", response.Body.String())
	}
}

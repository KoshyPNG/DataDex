package dino_test

import (
	handler "dino/handler"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestHandleDinosaursSearch(t *testing.T) {
	var receivedSearch string
	var pages []string
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSearch = r.URL.Query().Get("search")
		pages = append(pages, r.URL.Query().Get("page"))
		w.Header().Set("Content-Type", "application/json")
		if _, err := io.WriteString(w, `{"count":2,"results":[{"name":"Tyrannosaurus rex","scientific_name":"Tyrannosaurus rex","slug":"tyrannosaurus-rex"}]}`); err != nil {
			t.Errorf("write test API response: %v", err)
		}
	}))
	defer apiServer.Close()

	useAPIClient(t, apiServer.URL, time.Minute)
	useTempWorkingDirectory(t)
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
	useTempWorkingDirectory(t)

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
	if favorites, err := handler.LireFavoris(); err != nil || len(favorites) != 1 || favorites[0] != "tyrannosaurus-rex" {
		t.Fatalf("saved favorites = %v, error = %v", favorites, err)
	}

	removed := toggle(url.Values{
		"slug":   {"tyrannosaurus-rex"},
		"return": {"/favoris"},
	})
	if removed.Code != http.StatusSeeOther || removed.Header().Get("Location") != "/favoris" {
		t.Errorf("remove response = %d, %q; want redirect to /favoris", removed.Code, removed.Header().Get("Location"))
	}
	if favorites, err := handler.LireFavoris(); err != nil || len(favorites) != 0 {
		t.Errorf("favorites after removal = %v, error = %v; want empty", favorites, err)
	}
}

func TestHandleFavoritesRendersSavedDinosaurs(t *testing.T) {
	useTempWorkingDirectory(t)
	if err := handler.BasculerFavori("tyrannosaurus-rex"); err != nil {
		t.Fatalf("save favorite: %v", err)
	}

	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/dinosaurs/tyrannosaurus-rex/" {
			t.Errorf("API path = %q, want %q", r.URL.Path, "/dinosaurs/tyrannosaurus-rex/")
		}
		w.Header().Set("Content-Type", "application/json")
		if _, err := io.WriteString(w, `{"name":"Tyrannosaurus rex","slug":"tyrannosaurus-rex"}`); err != nil {
			t.Errorf("write test API response: %v", err)
		}
	}))
	defer apiServer.Close()

	useAPIClient(t, apiServer.URL, time.Minute)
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

package dino

import (
	"io"
	"net/http"
	"net/http/httptest"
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
			},
		},
		{
			name: "favorites.html",
			data: map[string]any{
				"Dinosaures": []api.Dinosaur{{Nom: "Test", Periode: "jurassic-early"}},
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
		body := `{"count":2,"results":[{"name":"Tyrannosaurus rex","scientific_name":"Tyrannosaurus rex"}]}`
		if page == "2" {
			body = `{"count":2,"results":[{"name":"Tyrannosaurus bataar","scientific_name":"Tyrannosaurus bataar"}]}`
		}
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
	if len(pages) != 2 || pages[1] != "2" {
		t.Errorf("requested pages = %v, want first page and page 2", pages)
	}
	if body := response.Body.String(); !strings.Contains(body, `value="Tyrannosaurus rex"`) ||
		!strings.Contains(body, "<h3>Tyrannosaurus rex</h3>") ||
		!strings.Contains(body, "<h3>Tyrannosaurus bataar</h3>") {
		t.Errorf("response did not preserve the search and show its result: %s", body)
	}
}

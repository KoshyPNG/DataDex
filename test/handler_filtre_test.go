package dino_test

import (
	"net/http/httptest"
	"testing"

	handler "dino/handler"
)

func TestLireFiltreDino(t *testing.T) {
	request := httptest.NewRequest(
		"GET",
		"/dinosaurs?period=%20jurassic%20&diet=herbivore",
		nil,
	)

	values := handler.LireFiltreDino(request).Values()
	expected := map[string]string{
		"period": "jurassic",
		"diet":   "herbivore",
	}
	for key, want := range expected {
		if got := values.Get(key); got != want {
			t.Errorf("filter %q = %q, want %q", key, got, want)
		}
	}
}

func TestLireFiltreSites(t *testing.T) {
	request := httptest.NewRequest(
		"GET",
		"/sites?country=Canada&min_discoveries=%203%20",
		nil,
	)

	filtre := handler.LireFiltreSites(request)
	if filtre.Pays != "Canada" {
		t.Errorf("country filter = %q, want %q", filtre.Pays, "Canada")
	}
	if filtre.Nombre_decouvertes != "3" {
		t.Errorf("minimum discoveries filter = %q, want %q", filtre.Nombre_decouvertes, "3")
	}
	if got := filtre.Values().Get("country"); got != "canada" {
		t.Errorf("API country parameter = %q, want %q", got, "canada")
	}
	if got := (handler.Filtresites{Pays: "United States"}).Values().Get("country"); got != "united-states" {
		t.Errorf("API country parameter = %q, want %q", got, "united-states")
	}
	if got := filtre.Values().Get("min_discoveries"); got != "" {
		t.Errorf("API minimum discoveries parameter = %q, want empty", got)
	}
}

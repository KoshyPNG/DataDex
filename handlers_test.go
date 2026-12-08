package dino

import (
	"io"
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
			name: "periods.html",
			data: map[string]any{
				"Periodes": []api.Periode{{Nom: "Jurassique", Ere: "Mésozoïque"}},
			},
		},
		{
			name: "dinosaurs.html",
			data: map[string]any{
				"Dinosaurs": []api.Dinosaur{{Nom: "Test", Periode: "jurassic-early"}},
			},
		},
		{
			name: "favorites.html",
			data: map[string]any{
				"Dinos": []api.Dinosaur{{Nom: "Test", Periode: "jurassic-early"}},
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

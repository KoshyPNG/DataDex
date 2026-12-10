package dino

import "testing"

func TestLoadPages(t *testing.T) {
	LoadPages()

	for _, name := range []string{
		"accueil.html",
		"dinosaures.html",
		"favoris.html",
		"sites.html",
		"periodes.html",
		"erreur.html",
	} {
		if _, ok := templates[name]; !ok {
			t.Errorf("template %q was not loaded", name)
		}
	}
}

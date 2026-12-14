package dino

import (
	"encoding/json"
	"os"
	"strings"
)

// CheminFichierFavoris contient l'emplacement du fichier JSON des favoris.
var CheminFichierFavoris = "favoris.json"

// LireFavoris retourne les slugs des dinosaures enregistrés comme favoris.
func LireFavoris() ([]string, error) {
	contenu, err := os.ReadFile(CheminFichierFavoris)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	if len(strings.TrimSpace(string(contenu))) == 0 {
		return []string{}, nil
	}

	var favoris []string
	err = json.Unmarshal(contenu, &favoris)
	if err != nil {
		return nil, err
	}
	return favoris, nil
}

// BasculerFavori ajoute un favori ou le retire s'il est déjà enregistré.
func BasculerFavori(slug string) error {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return os.ErrInvalid
	}

	favoris, err := LireFavoris()
	if err != nil {
		return err
	}

	for i, favori := range favoris {
		if favori == slug {
			favoris = append(favoris[:i], favoris[i+1:]...)
			return ecrireFavoris(favoris)
		}
	}

	return ecrireFavoris(append(favoris, slug))
}

// ecrireFavoris sauvegarde la liste des favoris dans le fichier JSON.
func ecrireFavoris(favoris []string) error {
	contenu, err := json.MarshalIndent(favoris, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(CheminFichierFavoris, contenu, 0600)
}
